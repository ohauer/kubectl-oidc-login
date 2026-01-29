# Keycloak Setup Guide

This guide provides step-by-step instructions for manually configuring Keycloak 26.x to work with kubectl-oidc-login using the OAuth 2.0 Device Authorization Grant flow.

## Prerequisites

- Keycloak 26.x installed and running
- Admin access to Keycloak
- HTTPS enabled (required for production)

## Overview

The setup process involves:
1. Creating a dedicated realm for Kubernetes authentication
2. Configuring a public client with device flow enabled
3. Creating test users and assigning roles
4. Testing the device flow with curl

## Step 1: Create a Realm

A realm in Keycloak is an isolated space for managing users, clients, and authentication policies.

### Via Admin Console

1. Log in to Keycloak Admin Console: `https://keycloak.example.com/admin`
2. Click the realm dropdown (top-left, shows "master")
3. Click **"Create Realm"**
4. Enter realm details:
   - **Realm name**: `kubernetes`
   - **Enabled**: ON
5. Click **"Create"**

### Via Admin REST API

```bash
# Get admin access token
ADMIN_TOKEN=$(curl -s -X POST "https://keycloak.example.com/realms/master/protocol/openid-connect/token" \
  -d "client_id=admin-cli" \
  -d "username=admin" \
  -d "password=admin" \
  -d "grant_type=password" | jq -r '.access_token')

# Create realm
curl -X POST "https://keycloak.example.com/admin/realms" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "realm": "kubernetes",
    "enabled": true,
    "displayName": "Kubernetes Authentication"
  }'
```

## Step 2: Configure Client for Device Flow

### Via Admin Console

1. In the **kubernetes** realm, navigate to **Clients** → **Create client**

2. **General Settings**:
   - **Client type**: OpenID Connect
   - **Client ID**: `kubectl-oidc`
   - Click **"Next"**

3. **Capability config**:
   - **Client authentication**: OFF (public client)
   - **Authorization**: OFF
   - **Authentication flow**:
     - Standard flow: OFF
     - Direct access grants: OFF
     - Implicit flow: OFF
     - Service accounts roles: OFF
     - **OAuth 2.0 Device Authorization Grant**: ON ✓
   - Click **"Next"**

4. **Login settings**:
   - Leave all fields empty (not needed for device flow)
   - Click **"Save"**

5. **Advanced Settings** (optional):
   - Navigate to **Advanced** tab
   - **Access Token Lifespan**: 5 minutes (default)
   - **Client Session Idle**: 30 minutes
   - **Client Session Max**: 10 hours

### Via Admin REST API

```bash
# Create client
curl -X POST "https://keycloak.example.com/admin/realms/kubernetes/clients" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "clientId": "kubectl-oidc",
    "name": "kubectl OIDC Login",
    "description": "kubectl plugin for device flow authentication",
    "enabled": true,
    "publicClient": true,
    "protocol": "openid-connect",
    "standardFlowEnabled": false,
    "implicitFlowEnabled": false,
    "directAccessGrantsEnabled": false,
    "serviceAccountsEnabled": false,
    "attributes": {
      "oauth2.device.authorization.grant.enabled": "true",
      "access.token.lifespan": "300"
    }
  }'
```

## Step 3: Configure Client Scopes (Optional)

Client scopes define what information is included in tokens.

### Via Admin Console

1. Navigate to **Client scopes** → **Create client scope**
2. Create a scope for Kubernetes groups:
   - **Name**: `kubernetes-groups`
   - **Type**: Default
   - **Protocol**: openid-connect
   - Click **"Save"**

3. Add a mapper:
   - Navigate to **Mappers** tab → **Add mapper** → **By configuration**
   - Select **"Group Membership"**
   - **Name**: `groups`
   - **Token Claim Name**: `groups`
   - **Full group path**: OFF
   - **Add to ID token**: ON
   - **Add to access token**: ON
   - **Add to userinfo**: ON
   - Click **"Save"**

4. Assign scope to client:
   - Navigate to **Clients** → **kubectl-oidc** → **Client scopes** tab
   - Click **"Add client scope"**
   - Select `kubernetes-groups`
   - Choose **"Default"**
   - Click **"Add"**

## Step 4: Create Test Users

### Via Admin Console

1. Navigate to **Users** → **Add user**
2. Enter user details:
   - **Username**: `testuser`
   - **Email**: `testuser@example.com`
   - **First name**: `Test`
   - **Last name**: `User`
   - **Email verified**: ON
   - **Enabled**: ON
3. Click **"Create"**

4. Set password:
   - Navigate to **Credentials** tab
   - Click **"Set password"**
   - **Password**: `testpassword`
   - **Temporary**: OFF
   - Click **"Save"**

### Via Admin REST API

```bash
# Create user
USER_ID=$(curl -s -X POST "https://keycloak.example.com/admin/realms/kubernetes/users" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "testuser@example.com",
    "firstName": "Test",
    "lastName": "User",
    "enabled": true,
    "emailVerified": true
  }' -i | grep -oP '(?<=users/)[a-f0-9-]+')

# Set password
curl -X PUT "https://keycloak.example.com/admin/realms/kubernetes/users/${USER_ID}/reset-password" \
  -H "Authorization: Bearer ${ADMIN_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "type": "password",
    "value": "testpassword",
    "temporary": false
  }'
```

## Step 5: Create Roles and Groups (Optional)

For Kubernetes RBAC integration, create roles and groups.

### Via Admin Console

1. **Create Role**:
   - Navigate to **Realm roles** → **Create role**
   - **Role name**: `kubernetes-admin`
   - Click **"Save"**

2. **Create Group**:
   - Navigate to **Groups** → **Create group**
   - **Name**: `kubernetes-admins`
   - Click **"Create"**

3. **Assign Role to Group**:
   - Select the group → **Role mapping** tab
   - Click **"Assign role"**
   - Select `kubernetes-admin`
   - Click **"Assign"**

4. **Add User to Group**:
   - Navigate to **Users** → select user → **Groups** tab
   - Click **"Join Group"**
   - Select `kubernetes-admins`
   - Click **"Join"**

## Step 6: Test Device Flow with curl

### 1. Request Device Code

```bash
RESPONSE=$(curl -s -X POST \
  "https://keycloak.example.com/realms/kubernetes/protocol/openid-connect/auth/device" \
  -d "client_id=kubectl-oidc" \
  -d "scope=openid profile email")

echo "$RESPONSE" | jq .
```

**Expected Response:**
```json
{
  "device_code": "GmRhmhcxhwAzkoEqiMEg_DnyEysNkuNhszIySk9eS",
  "user_code": "WDJB-MJHT",
  "verification_uri": "https://keycloak.example.com/realms/kubernetes/device",
  "verification_uri_complete": "https://keycloak.example.com/realms/kubernetes/device?user_code=WDJB-MJHT",
  "expires_in": 600,
  "interval": 5
}
```

### 2. Extract Values

```bash
DEVICE_CODE=$(echo "$RESPONSE" | jq -r '.device_code')
USER_CODE=$(echo "$RESPONSE" | jq -r '.user_code')
VERIFICATION_URI=$(echo "$RESPONSE" | jq -r '.verification_uri')
INTERVAL=$(echo "$RESPONSE" | jq -r '.interval')

echo "Visit: $VERIFICATION_URI"
echo "Enter code: $USER_CODE"
```

### 3. Complete Authentication in Browser

1. Open the verification URI in a browser
2. Enter the user code when prompted
3. Log in with username: `testuser`, password: `testpassword`
4. Review and approve the requested permissions

### 4. Poll for Token

```bash
# Poll until user completes authentication
while true; do
  TOKEN_RESPONSE=$(curl -s -X POST \
    "https://keycloak.example.com/realms/kubernetes/protocol/openid-connect/token" \
    -d "grant_type=urn:ietf:params:oauth:grant-type:device_code" \
    -d "device_code=${DEVICE_CODE}" \
    -d "client_id=kubectl-oidc")
  
  ERROR=$(echo "$TOKEN_RESPONSE" | jq -r '.error // empty')
  
  if [ -z "$ERROR" ]; then
    echo "Success! Tokens received:"
    echo "$TOKEN_RESPONSE" | jq .
    break
  elif [ "$ERROR" = "authorization_pending" ]; then
    echo "Waiting for user authentication..."
    sleep $INTERVAL
  elif [ "$ERROR" = "slow_down" ]; then
    echo "Polling too fast, slowing down..."
    INTERVAL=$((INTERVAL + 5))
    sleep $INTERVAL
  else
    echo "Error: $ERROR"
    echo "$TOKEN_RESPONSE" | jq .
    break
  fi
done
```

**Expected Success Response:**
```json
{
  "access_token": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer",
  "expires_in": 300,
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_expires_in": 1800,
  "id_token": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...",
  "scope": "openid profile email"
}
```

### 5. Decode and Verify Token

```bash
ACCESS_TOKEN=$(echo "$TOKEN_RESPONSE" | jq -r '.access_token')

# Decode JWT (requires jq)
echo "$ACCESS_TOKEN" | cut -d. -f2 | base64 -d 2>/dev/null | jq .
```

**Expected Token Claims:**
```json
{
  "exp": 1738281900,
  "iat": 1738281600,
  "iss": "https://keycloak.example.com/realms/kubernetes",
  "sub": "f1234567-89ab-cdef-0123-456789abcdef",
  "typ": "Bearer",
  "azp": "kubectl-oidc",
  "preferred_username": "testuser",
  "email": "testuser@example.com",
  "email_verified": true,
  "groups": ["kubernetes-admins"]
}
```

## Step 7: Test Token Refresh

```bash
REFRESH_TOKEN=$(echo "$TOKEN_RESPONSE" | jq -r '.refresh_token')

curl -s -X POST \
  "https://keycloak.example.com/realms/kubernetes/protocol/openid-connect/token" \
  -d "grant_type=refresh_token" \
  -d "refresh_token=${REFRESH_TOKEN}" \
  -d "client_id=kubectl-oidc" | jq .
```

## Troubleshooting

### Device Flow Not Available

**Error**: `"error": "invalid_grant"` or device endpoint returns 404

**Solution**: Ensure OAuth 2.0 Device Authorization Grant is enabled:
- Admin Console → Clients → kubectl-oidc → Capability config
- Check "OAuth 2.0 Device Authorization Grant" is ON

### User Code Expired

**Error**: `"error": "expired_token"`

**Solution**: Device codes expire after 10 minutes (default). Request a new device code and complete authentication faster.

### Invalid Client

**Error**: `"error": "invalid_client"`

**Solution**: 
- Verify client_id is correct: `kubectl-oidc`
- Ensure client is enabled in Keycloak
- Check realm name is correct: `kubernetes`

### Token Missing Groups Claim

**Problem**: Token doesn't contain `groups` claim

**Solution**:
- Verify user is member of a group
- Check client scope `kubernetes-groups` is assigned to client
- Ensure group mapper is configured correctly

### HTTPS Certificate Issues

**Error**: `curl: (60) SSL certificate problem`

**Solution** (for testing only):
```bash
# Add -k flag to curl (insecure, not for production)
curl -k ...

# Or add CA certificate
curl --cacert /path/to/ca.crt ...
```

## Security Considerations

### Production Checklist

- [ ] HTTPS enabled with valid certificate
- [ ] Strong admin password set
- [ ] Realm-specific admin users (not master realm)
- [ ] Token lifespan configured appropriately (5-15 minutes for access tokens)
- [ ] Refresh token rotation enabled
- [ ] Rate limiting configured
- [ ] Audit logging enabled
- [ ] Regular security updates applied

### Token Lifespan Recommendations

- **Access Token**: 5-15 minutes (short-lived)
- **Refresh Token**: 30 minutes to 24 hours (based on security requirements)
- **Device Code**: 10 minutes (default)

### Client Configuration Best Practices

- Use public client only for device flow (no client secret)
- Disable unused authentication flows
- Configure appropriate redirect URIs (if adding web flows later)
- Enable PKCE for additional security (when supported)

## Next Steps

After completing this setup:

1. Configure kubectl-oidc-login with your Keycloak settings
2. Test authentication: `kubectl oidc-login login`
3. Configure Kubernetes API server for OIDC (if using OIDC mode)
4. Set up RBAC policies based on Keycloak groups/roles

## Additional Resources

- [Keycloak Documentation](https://www.keycloak.org/docs/26.0/)
- [OAuth 2.0 Device Flow (RFC 8628)](https://datatracker.ietf.org/doc/html/rfc8628)
- [Kubernetes OIDC Authentication](https://kubernetes.io/docs/reference/access-authn-authz/authentication/#openid-connect-tokens)
- [Device Flow Details](DEVICE_FLOW.md)
