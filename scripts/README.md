# Keycloak Setup Scripts

This directory contains POSIX-compliant shell scripts for automating Keycloak configuration.

## setup-keycloak.sh

POSIX-compliant shell script for configuring Keycloak realms and clients via REST API.

### Features

- **POSIX Compliant**: Works with sh, dash, bash, ash, and other POSIX shells
- **Secure**: File-based credential input prevents exposure in process lists
- **Complete**: Supports realm creation, client configuration, and user management
- **Validated**: Syntax checked and tested

### Usage

```bash
# Initialize realm and client
./scripts/setup-keycloak.sh init \
  -u https://keycloak.example.com \
  -r kubernetes \
  -P /path/to/admin-password.txt \
  -c kubectl-oidc

# Create test user
./scripts/setup-keycloak.sh user \
  -u https://keycloak.example.com \
  -r kubernetes \
  -P /path/to/admin-password.txt \
  -n testuser \
  -p /path/to/user-password.txt

# Validate configuration
./scripts/setup-keycloak.sh validate \
  -u https://keycloak.example.com \
  -r kubernetes \
  -c kubectl-oidc
```

### Options

- `-u <url>` - Keycloak base URL (required)
- `-r <realm>` - Realm name (default: kubernetes)
- `-c <client-id>` - Client ID (default: kubectl-oidc)
- `-a <admin-user>` - Admin username (default: admin)
- `-P <file>` - Admin password file (required for init/user)
- `-n <username>` - Username for user creation (required for user command)
- `-p <file>` - User password file (required for user command)
- `-d` - Enable debug output
- `-h` - Show help

### Security Notes

- **Never pass passwords as command-line arguments** - Always use file-based input (`-P`, `-p`)
- Password files should be stored in `${HOME}/` not `/tmp/` for better security
- Files are sanitized to handle CRLF line endings
- Credentials are never logged or exposed in process lists

### Requirements

- POSIX-compliant shell (sh, dash, bash, ash, etc.)
- `curl` for HTTP requests
- `grep`, `sed`, `tr` for text processing
- Valid HTTPS connection to Keycloak server

### Testing

```bash
# Syntax check
sh -n scripts/setup-keycloak.sh

# POSIX compliance check (if checkbashisms is installed)
checkbashisms scripts/setup-keycloak.sh

# Test with debug output
./scripts/setup-keycloak.sh validate -u https://keycloak.example.com -d
```

### Examples

#### Complete Setup Workflow

```bash
# 1. Create password files
echo "admin-secret-password" > ~/keycloak-admin-password.txt
echo "user-test-password" > ~/keycloak-user-password.txt
chmod 600 ~/keycloak-admin-password.txt ~/keycloak-user-password.txt

# 2. Initialize Keycloak
./scripts/setup-keycloak.sh init \
  -u https://keycloak.dev \
  -P ~/keycloak-admin-password.txt

# 3. Create test user
./scripts/setup-keycloak.sh user \
  -u https://keycloak.dev \
  -P ~/keycloak-admin-password.txt \
  -n testuser \
  -p ~/keycloak-user-password.txt

# 4. Validate setup
./scripts/setup-keycloak.sh validate -u https://keycloak.dev

# 5. Clean up password files
rm -f ~/keycloak-admin-password.txt ~/keycloak-user-password.txt
```

#### Using with /etc/hosts and Private Domains

```bash
# /etc/hosts entry
# 192.168.1.100  keycloak.dev

# Use your private domain with valid TLS cert
./scripts/setup-keycloak.sh init \
  -u https://keycloak.dev \
  -P ~/admin-password.txt
```

### Troubleshooting

**Authentication Failed**
- Verify admin username and password
- Check that password file has no extra whitespace
- Ensure Keycloak is accessible at the specified URL

**Realm Already Exists**
- Use a different realm name with `-r`
- Or delete the existing realm via Keycloak Admin Console

**Client Already Exists**
- Use a different client ID with `-c`
- Or delete the existing client via Keycloak Admin Console

**TLS Certificate Errors**
- Ensure you're using HTTPS URLs
- Verify TLS certificate is valid
- For private domains, ensure certificate is properly configured
