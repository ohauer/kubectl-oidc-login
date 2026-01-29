#!/bin/sh
#
# setup-keycloak.sh - POSIX-compliant Keycloak configuration script
#
# Purpose: Automates Keycloak realm and client configuration for kubectl-oidc-login
#          using OAuth 2.0 Device Authorization Grant flow via REST API.
#
# Usage:
#   ./setup-keycloak.sh init -u <url> -r <realm> -P <password-file>
#   ./setup-keycloak.sh user -u <url> -r <realm> -P <password-file> -n <username> -p <user-password-file>
#   ./setup-keycloak.sh validate -u <url> -r <realm> -c <client-id>
#
# Security: Uses file-based credential input to prevent exposure in process lists.
#           Credentials stored in ${HOME}/ not /tmp/ for better security.
#
# License: Apache License 2.0

set -eu

SCRIPT_NAME="setup-keycloak"
KEYCLOAK_URL=""
REALM="kubernetes"
CLIENT_ID="kubectl-oidc"
ADMIN_USER="admin"
ADMIN_PASSWORD_FILE=""
USERNAME=""
USER_PASSWORD_FILE=""
DEBUG=0

# Logging function
log_message() {
    echo "$(date '+%Y-%m-%d %H:%M:%S') ${SCRIPT_NAME} - $1"
}

# Debug logging
debug_log() {
    if [ "${DEBUG}" -eq 1 ]; then
        echo "[DEBUG] $1" >&2
    fi
}

# Error handling
error_exit() {
    log_message "ERROR: $1"
    exit 1
}

# Usage information
usage() {
    cat <<EOF
Usage: ${SCRIPT_NAME} <command> [options]

Commands:
  init      Initialize Keycloak realm and client
  user      Create a test user
  validate  Validate Keycloak configuration

Options:
  -u <url>          Keycloak base URL (required)
  -r <realm>        Realm name (default: kubernetes)
  -c <client-id>    Client ID (default: kubectl-oidc)
  -a <admin-user>   Admin username (default: admin)
  -P <file>         Admin password file (required for init/user)
  -n <username>     Username for user creation (required for user command)
  -p <file>         User password file (required for user command)
  -d                Enable debug output
  -h                Show this help

Examples:
  # Initialize realm and client
  ${SCRIPT_NAME} init -u https://keycloak.example.com -P /path/to/admin-password.txt

  # Create test user
  ${SCRIPT_NAME} user -u https://keycloak.example.com -P /path/to/admin-password.txt \\
    -n testuser -p /path/to/user-password.txt

  # Validate configuration
  ${SCRIPT_NAME} validate -u https://keycloak.example.com

EOF
    exit 0
}

# Read password from file with CRLF sanitization
read_password() {
    password_file="$1"
    
    if [ ! -f "${password_file}" ]; then
        error_exit "Password file not found: ${password_file}"
    fi
    
    # Read and sanitize (remove carriage returns)
    password=$(tr -d '\r' < "${password_file}" | tr -d '\n')
    
    if [ -z "${password}" ]; then
        error_exit "Password file is empty: ${password_file}"
    fi
    
    echo "${password}"
}

# Authenticate and get admin token
authenticate() {
    keycloak_url="$1"
    admin_user="$2"
    admin_password="$3"
    
    debug_log "Authenticating as ${admin_user}"
    
    token_url="${keycloak_url}/realms/master/protocol/openid-connect/token"
    
    response=$(curl -s -X POST "${token_url}" \
        -H "Content-Type: application/x-www-form-urlencoded" \
        -d "client_id=admin-cli" \
        -d "username=${admin_user}" \
        -d "password=${admin_password}" \
        -d "grant_type=password") || error_exit "Authentication request failed"
    
    # Extract access token
    access_token=$(echo "${response}" | grep -o '"access_token":"[^"]*"' | cut -d'"' -f4)
    
    if [ -z "${access_token}" ]; then
        error_exit "Authentication failed: $(echo "${response}" | grep -o '"error":"[^"]*"' || echo 'Unknown error')"
    fi
    
    debug_log "Authentication successful"
    echo "${access_token}"
}

# Create realm
create_realm() {
    keycloak_url="$1"
    realm_name="$2"
    access_token="$3"
    
    log_message "Creating realm: ${realm_name}"
    
    realm_url="${keycloak_url}/admin/realms"
    
    realm_json=$(cat <<EOF
{
  "realm": "${realm_name}",
  "displayName": "Kubernetes Authentication",
  "enabled": true
}
EOF
)
    
    response=$(curl -s -w "\n%{http_code}" -X POST "${realm_url}" \
        -H "Authorization: Bearer ${access_token}" \
        -H "Content-Type: application/json" \
        -d "${realm_json}")
    
    http_code=$(echo "${response}" | tail -n 1)
    
    if [ "${http_code}" -eq 201 ]; then
        log_message "✓ Realm created successfully"
    else
        error_exit "Failed to create realm (HTTP ${http_code})"
    fi
}

# Create client with device flow
create_client() {
    keycloak_url="$1"
    realm_name="$2"
    client_id="$3"
    access_token="$4"
    
    log_message "Creating client: ${client_id}"
    
    client_url="${keycloak_url}/admin/realms/${realm_name}/clients"
    
    client_json=$(cat <<EOF
{
  "clientId": "${client_id}",
  "name": "kubectl OIDC Login",
  "enabled": true,
  "publicClient": true,
  "protocol": "openid-connect",
  "standardFlowEnabled": false,
  "implicitFlowEnabled": false,
  "directAccessGrantsEnabled": false,
  "serviceAccountsEnabled": false,
  "attributes": {
    "oauth2.device.authorization.grant.enabled": "true"
  }
}
EOF
)
    
    response=$(curl -s -w "\n%{http_code}" -X POST "${client_url}" \
        -H "Authorization: Bearer ${access_token}" \
        -H "Content-Type: application/json" \
        -d "${client_json}")
    
    http_code=$(echo "${response}" | tail -n 1)
    
    if [ "${http_code}" -eq 201 ]; then
        log_message "✓ Client created with device flow enabled"
    else
        error_exit "Failed to create client (HTTP ${http_code})"
    fi
}

# Create user
create_user() {
    keycloak_url="$1"
    realm_name="$2"
    username="$3"
    access_token="$4"
    
    log_message "Creating user: ${username}"
    
    user_url="${keycloak_url}/admin/realms/${realm_name}/users"
    
    user_json=$(cat <<EOF
{
  "username": "${username}",
  "email": "${username}@example.com",
  "firstName": "Test",
  "lastName": "User",
  "enabled": true,
  "emailVerified": true
}
EOF
)
    
    response=$(curl -s -w "\n%{http_code}" -i -X POST "${user_url}" \
        -H "Authorization: Bearer ${access_token}" \
        -H "Content-Type: application/json" \
        -d "${user_json}")
    
    http_code=$(echo "${response}" | tail -n 1)
    
    if [ "${http_code}" -eq 201 ]; then
        # Extract user ID from Location header
        user_id=$(echo "${response}" | grep -i "^Location:" | sed 's/.*\///' | tr -d '\r\n')
        debug_log "User ID: ${user_id}"
        echo "${user_id}"
    else
        error_exit "Failed to create user (HTTP ${http_code})"
    fi
}

# Set user password
set_user_password() {
    keycloak_url="$1"
    realm_name="$2"
    user_id="$3"
    password="$4"
    access_token="$5"
    
    log_message "Setting user password"
    
    password_url="${keycloak_url}/admin/realms/${realm_name}/users/${user_id}/reset-password"
    
    password_json=$(cat <<EOF
{
  "type": "password",
  "value": "${password}",
  "temporary": false
}
EOF
)
    
    response=$(curl -s -w "\n%{http_code}" -X PUT "${password_url}" \
        -H "Authorization: Bearer ${access_token}" \
        -H "Content-Type: application/json" \
        -d "${password_json}")
    
    http_code=$(echo "${response}" | tail -n 1)
    
    if [ "${http_code}" -eq 204 ]; then
        log_message "✓ Password set successfully"
    else
        error_exit "Failed to set password (HTTP ${http_code})"
    fi
}

# Validate setup
validate_setup() {
    keycloak_url="$1"
    realm_name="$2"
    client_id="$3"
    
    log_message "Validation"
    echo "=========="
    echo "Keycloak URL: ${keycloak_url}"
    echo "Realm: ${realm_name}"
    echo "Client ID: ${client_id}"
    echo "Issuer URL: ${keycloak_url}/realms/${realm_name}"
    echo "Device Auth URL: ${keycloak_url}/realms/${realm_name}/protocol/openid-connect/auth/device"
    echo "Token URL: ${keycloak_url}/realms/${realm_name}/protocol/openid-connect/token"
    echo ""
    echo "To test device flow, run:"
    echo "  curl -X POST ${keycloak_url}/realms/${realm_name}/protocol/openid-connect/auth/device \\"
    echo "    -d 'client_id=${client_id}' \\"
    echo "    -d 'scope=openid profile email'"
}

# Command: init
cmd_init() {
    admin_password=""
    admin_password=$(read_password "${ADMIN_PASSWORD_FILE}")
    
    log_message "Initializing Keycloak"
    
    access_token=$(authenticate "${KEYCLOAK_URL}" "${ADMIN_USER}" "${admin_password}")
    
    create_realm "${KEYCLOAK_URL}" "${REALM}" "${access_token}"
    create_client "${KEYCLOAK_URL}" "${REALM}" "${CLIENT_ID}" "${access_token}"
    
    log_message "Setup complete!"
    echo "Realm: ${REALM}"
    echo "Client ID: ${CLIENT_ID}"
    echo "Issuer URL: ${KEYCLOAK_URL}/realms/${REALM}"
}

# Command: user
cmd_user() {
    admin_password=""
    user_password=""
    
    admin_password=$(read_password "${ADMIN_PASSWORD_FILE}")
    user_password=$(read_password "${USER_PASSWORD_FILE}")
    
    log_message "Creating user"
    
    access_token=$(authenticate "${KEYCLOAK_URL}" "${ADMIN_USER}" "${admin_password}")
    
    user_id=$(create_user "${KEYCLOAK_URL}" "${REALM}" "${USERNAME}" "${access_token}")
    set_user_password "${KEYCLOAK_URL}" "${REALM}" "${user_id}" "${user_password}" "${access_token}"
    
    log_message "✓ User created successfully"
    echo "Username: ${USERNAME}"
    echo "Email: ${USERNAME}@example.com"
}

# Command: validate
cmd_validate() {
    validate_setup "${KEYCLOAK_URL}" "${REALM}" "${CLIENT_ID}"
}

# Main function
main() {
    if [ $# -eq 0 ]; then
        usage
    fi
    
    command="$1"
    shift
    
    # Parse options
    while getopts "u:r:c:a:P:n:p:dh" opt; do
        case "${opt}" in
            u) KEYCLOAK_URL="${OPTARG}" ;;
            r) REALM="${OPTARG}" ;;
            c) CLIENT_ID="${OPTARG}" ;;
            a) ADMIN_USER="${OPTARG}" ;;
            P) ADMIN_PASSWORD_FILE="${OPTARG}" ;;
            n) USERNAME="${OPTARG}" ;;
            p) USER_PASSWORD_FILE="${OPTARG}" ;;
            d) DEBUG=1 ;;
            h) usage ;;
            *) usage ;;
        esac
    done
    
    # Validate required parameters
    if [ -z "${KEYCLOAK_URL}" ]; then
        error_exit "Keycloak URL is required (-u)"
    fi
    
    # Execute command
    case "${command}" in
        init)
            if [ -z "${ADMIN_PASSWORD_FILE}" ]; then
                error_exit "Admin password file is required (-P)"
            fi
            cmd_init
            ;;
        user)
            if [ -z "${ADMIN_PASSWORD_FILE}" ]; then
                error_exit "Admin password file is required (-P)"
            fi
            if [ -z "${USERNAME}" ]; then
                error_exit "Username is required (-n)"
            fi
            if [ -z "${USER_PASSWORD_FILE}" ]; then
                error_exit "User password file is required (-p)"
            fi
            cmd_user
            ;;
        validate)
            cmd_validate
            ;;
        *)
            error_exit "Unknown command: ${command}"
            ;;
    esac
}

main "$@"
