# OAuth 2.0 Device Authorization Grant Flow

## Overview

The OAuth 2.0 Device Authorization Grant (RFC 8628) is designed for devices with limited input capabilities or no browser. It enables authentication by displaying a URL and code that users enter on a separate device.

## Flow Diagram

```
+----------+                                +----------------+
|          |>---(1) Device Authorization ->|                |
|          |        Request                 |                |
|          |                                |                |
|  Device  |<---(2) Device Authorization --|                |
|  Client  |        Response                |                |
|          |        (device_code,           | Authorization  |
|          |         user_code,             |     Server     |
|          |         verification_uri)      |   (Keycloak)   |
|          |                                |                |
|          |  [polling]                     |                |
|          |>---(3) Access Token Request ->|                |
|          |        (device_code)           |                |
|          |                                |                |
|          |<---(4) Access Token Response -|                |
|          |        or Pending/Slow Down    |                |
+----------+                                +----------------+
      v                                            ^
      |                                            |
      (5) Display user_code                        |
          & verification_uri                       |
                                                   |
                                          +--------+--------+
                                          |                 |
                                          |      User       |
                                          |   (Browser)     |
                                          |                 |
                                          +-----------------+
```

## Detailed Steps

### Step 1: Device Authorization Request

The client initiates the flow by requesting a device code from Keycloak.

**Request:**
```http
POST /realms/{realm}/protocol/openid-connect/auth/device HTTP/1.1
Host: keycloak.example.com
Content-Type: application/x-www-form-urlencoded

client_id=kubectl-oidc
scope=openid profile email
```

**Parameters:**
- `client_id` - The client identifier (e.g., kubectl-oidc)
- `scope` - Requested scopes (openid, profile, email, groups)

### Step 2: Device Authorization Response

Keycloak returns the device code, user code, and verification URI.

**Response:**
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

**Response Fields:**
- `device_code` - Unique device verification code (used for polling)
- `user_code` - Short code for user to enter (e.g., WDJB-MJHT)
- `verification_uri` - URL where user enters the code
- `verification_uri_complete` - URL with code pre-filled (optional, for QR codes)
- `expires_in` - Lifetime of device_code in seconds (typically 600 = 10 minutes)
- `interval` - Minimum polling interval in seconds (typically 5)

### Step 3: Display Instructions to User

The client displays the verification URL and user code.

**CLI Output:**
```
Authentication Required
=======================

Please visit the following URL in your browser:

    https://keycloak.example.com/realms/kubernetes/device

And enter this code:

    WDJB-MJHT

Waiting for authentication... (expires in 10 minutes)
```

**Alternative (with QR code):**
```
Authentication Required
=======================

Scan this QR code or visit:
https://keycloak.example.com/realms/kubernetes/device?user_code=WDJB-MJHT

[QR CODE IMAGE]

Or manually enter code: WDJB-MJHT

Waiting for authentication...
```

### Step 4: User Authentication

The user opens the verification URL in a browser (on any device) and:

1. Sees the user code displayed (or enters it manually)
2. Authenticates with Keycloak (username/password, MFA, etc.)
3. Reviews the requested permissions
4. Approves or denies the authorization request

**Keycloak Device Page:**
```
Device Login
============

Code: WDJB-MJHT

Application: kubectl-oidc
Requested Permissions:
  - View your profile
  - View your email
  - View your groups

[Approve] [Deny]
```

### Step 5: Token Polling

While the user authenticates, the client polls the token endpoint.

**Polling Request:**
```http
POST /realms/{realm}/protocol/openid-connect/token HTTP/1.1
Host: keycloak.example.com
Content-Type: application/x-www-form-urlencoded

grant_type=urn:ietf:params:oauth:grant-type:device_code
&device_code=GmRhmhcxhwAzkoEqiMEg_DnyEysNkuNhszIySk9eS
&client_id=kubectl-oidc
```

**Polling Responses:**

#### Pending (User hasn't completed authentication yet)
```json
{
  "error": "authorization_pending",
  "error_description": "The authorization request is still pending"
}
```
**Action:** Continue polling after `interval` seconds

#### Slow Down (Polling too fast)
```json
{
  "error": "slow_down",
  "error_description": "You are polling too quickly"
}
```
**Action:** Increase polling interval by 5 seconds

#### Expired (Device code expired)
```json
{
  "error": "expired_token",
  "error_description": "The device code has expired"
}
```
**Action:** Restart flow from Step 1

#### Denied (User denied authorization)
```json
{
  "error": "access_denied",
  "error_description": "The user denied the authorization request"
}
```
**Action:** Inform user and exit

#### Success (User completed authentication)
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
**Action:** Save tokens and update kubeconfig

### Step 6: Token Storage and Usage

The client saves the tokens securely and configures kubectl.

**Token Cache (~/.kube/keycloak-tokens):**
```json
{
  "access_token": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "id_token": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_at": "2026-01-30T00:05:00Z",
  "refresh_expires_at": "2026-01-30T00:30:00Z",
  "token_type": "Bearer"
}
```

**Kubeconfig Update (OIDC mode):**
```yaml
users:
- name: keycloak-user
  user:
    auth-provider:
      name: oidc
      config:
        idp-issuer-url: https://keycloak.example.com/realms/kubernetes
        client-id: kubectl-oidc
        id-token: eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...
        refresh-token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

## Token Refresh Flow

When the access token expires, use the refresh token to obtain a new one.

**Refresh Request:**
```http
POST /realms/{realm}/protocol/openid-connect/token HTTP/1.1
Host: keycloak.example.com
Content-Type: application/x-www-form-urlencoded

grant_type=refresh_token
&refresh_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
&client_id=kubectl-oidc
```

**Refresh Response:**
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

## Error Handling

### Network Errors
- **Timeout:** Retry with exponential backoff
- **Connection refused:** Check Keycloak URL and network connectivity
- **TLS errors:** Verify certificate trust

### Authorization Errors
- **Invalid client:** Check client_id configuration
- **Invalid scope:** Verify requested scopes are configured in Keycloak
- **Unauthorized client:** Ensure device flow is enabled for the client

### User Errors
- **Expired code:** User took too long; restart flow
- **Access denied:** User rejected authorization; inform and exit
- **Invalid code:** User entered wrong code; display correct code again

## Implementation Considerations

### Polling Strategy

**Basic Polling:**
```go
interval := response.Interval // typically 5 seconds
for {
    time.Sleep(time.Duration(interval) * time.Second)
    
    token, err := pollTokenEndpoint(deviceCode)
    if err == nil {
        return token // Success
    }
    
    if err == ErrSlowDown {
        interval += 5 // Increase interval
        continue
    }
    
    if err == ErrPending {
        continue // Keep polling
    }
    
    return err // Expired, denied, or other error
}
```

**Exponential Backoff (recommended):**
```go
interval := response.Interval
maxInterval := 30 * time.Second
backoff := 1.0

for {
    time.Sleep(time.Duration(float64(interval) * backoff))
    
    token, err := pollTokenEndpoint(deviceCode)
    if err == nil {
        return token
    }
    
    if err == ErrSlowDown {
        backoff = min(backoff * 1.5, float64(maxInterval) / float64(interval))
        continue
    }
    
    if err == ErrPending {
        continue
    }
    
    return err
}
```

### User Experience

**Progress Indicators:**
```
Waiting for authentication... [10:00 remaining]
Waiting for authentication... [09:55 remaining]
Waiting for authentication... [09:50 remaining]
```

**Success Message:**
```
✓ Authentication successful!

Tokens saved to: ~/.kube/keycloak-tokens
Kubeconfig updated: ~/.kube/config

You can now use kubectl with your Keycloak identity.
```

**Timeout Message:**
```
✗ Authentication timed out

The device code has expired. Please run 'kubectl oidc-login login' again.
```

### Security Best Practices

1. **Always use HTTPS** - Never send device codes over HTTP
2. **Validate TLS certificates** - Prevent man-in-the-middle attacks
3. **Respect polling intervals** - Don't overwhelm the server
4. **Secure token storage** - Use 0600 file permissions
5. **Clear tokens on logout** - Implement proper cleanup
6. **Handle refresh tokens** - Minimize re-authentication

## Testing the Flow

### Manual Test with curl

**1. Request device code:**
```bash
curl -X POST https://keycloak.example.com/realms/kubernetes/protocol/openid-connect/auth/device \
  -d "client_id=kubectl-oidc" \
  -d "scope=openid profile email"
```

**2. Display the response and visit verification URL**

**3. Poll for token:**
```bash
curl -X POST https://keycloak.example.com/realms/kubernetes/protocol/openid-connect/token \
  -d "grant_type=urn:ietf:params:oauth:grant-type:device_code" \
  -d "device_code=<DEVICE_CODE>" \
  -d "client_id=kubectl-oidc"
```

**4. Refresh token:**
```bash
curl -X POST https://keycloak.example.com/realms/kubernetes/protocol/openid-connect/token \
  -d "grant_type=refresh_token" \
  -d "refresh_token=<REFRESH_TOKEN>" \
  -d "client_id=kubectl-oidc"
```

## References

Content was rephrased for compliance with licensing restrictions.

- RFC 8628: OAuth 2.0 Device Authorization Grant
- Keycloak Device Flow Documentation
- OAuth 2.0 Specification (RFC 6749)
