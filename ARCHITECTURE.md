# Architecture Documentation

## System Overview

kubectl-oidc-login is a kubectl plugin that enables Kubernetes authentication using Keycloak as an OIDC provider via the OAuth 2.0 Device Authorization Grant flow (RFC 8628).

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                    kubectl-oidc-login CLI                    │
│                                                              │
│  ┌────────────────┐         ┌──────────────────────┐       │
│  │  Auth Command  │────────▶│  Device Flow Handler │       │
│  │  (login/auth)  │         │  - Request device code│       │
│  └────────────────┘         │  - Display URL/code   │       │
│                             │  - Poll for token     │       │
│  ┌────────────────┐         └──────────────────────┘       │
│  │ Token Manager  │                    │                    │
│  │  - Cache tokens│◀───────────────────┘                    │
│  │  - Refresh     │                                         │
│  │  - Validate    │                                         │
│  └────────────────┘                                         │
│         │                                                    │
│         ▼                                                    │
│  ┌────────────────────────────────────────────┐            │
│  │      Kubeconfig Integration                │            │
│  │  - OIDC mode: Set OIDC user config         │            │
│  │  - Direct mode: Inject bearer token        │            │
│  └────────────────────────────────────────────┘            │
└─────────────────────────────────────────────────────────────┘
         │                                    ▲
         │ Device Flow                        │ Token Validation
         ▼                                    │
┌──────────────────────┐            ┌────────────────────┐
│   Keycloak Server    │            │  Kubernetes API    │
│  - Device endpoint   │            │  - OIDC validation │
│  - Token endpoint    │            │  - Bearer auth     │
└──────────────────────┘            └────────────────────┘
```

## Component Architecture

### 1. CLI Layer (cmd/)

#### kubectl-oidc-login
Main entry point for the kubectl plugin.

**Commands:**
- `login` - Initiate device flow authentication
- `logout` - Clear cached tokens
- `status` - Show authentication status
- `refresh` - Manually refresh tokens

**Responsibilities:**
- Parse command-line arguments
- Load configuration
- Coordinate between components
- Display user-friendly output

#### setup-keycloak
Keycloak configuration automation tool.

**Commands:**
- `init` - Create realm and client
- `user` - Create test users
- `validate` - Test configuration

**Responsibilities:**
- Interact with Keycloak Admin API
- Configure realms and clients
- Validate setup

### 2. Device Flow Package (pkg/deviceflow/)

Implements OAuth 2.0 Device Authorization Grant flow.

**Key Functions:**
- `RequestDeviceCode()` - Initiate device authorization
- `PollForToken()` - Poll for user authentication completion
- `DisplayUserInstructions()` - Format verification URL and code

**Flow:**
1. Request device code from Keycloak
2. Display verification URL and user code
3. Poll token endpoint with exponential backoff
4. Return tokens upon successful authentication

**Error Handling:**
- Timeout scenarios
- User denial
- Expired codes
- Network failures

### 3. Token Management Package (pkg/token/)

Manages token lifecycle and caching.

**Key Functions:**
- `Save()` - Persist tokens securely (0600 permissions)
- `Load()` - Read cached tokens
- `IsValid()` - Check token expiration
- `Refresh()` - Obtain new tokens using refresh token

**Token Cache Structure:**
```json
{
  "access_token": "eyJhbGc...",
  "refresh_token": "eyJhbGc...",
  "id_token": "eyJhbGc...",
  "expires_at": "2026-01-30T00:00:00Z",
  "token_type": "Bearer"
}
```

**Security:**
- File permissions: 0600 (owner read/write only)
- Stored in user home directory
- No sensitive data in logs

### 4. Kubeconfig Integration Package (pkg/kubeconfig/)

Integrates authentication with kubectl configuration.

#### OIDC Mode (oidc.go)

**Function:** `ConfigureOIDCUser()`

Configures kubectl to use OIDC authentication:
```yaml
users:
- name: keycloak-user
  user:
    auth-provider:
      name: oidc
      config:
        idp-issuer-url: https://keycloak.example.com/realms/kubernetes
        client-id: kubectl-oidc
        id-token: eyJhbGc...
        refresh-token: eyJhbGc...
```

**Requirements:**
- Kubernetes API server must be configured with OIDC flags
- Cluster must trust Keycloak's certificate

#### Direct Token Mode (direct.go)

**Function:** `InjectBearerToken()`

Injects access token directly into kubeconfig:
```yaml
users:
- name: keycloak-user
  user:
    token: eyJhbGc...
```

**Advantages:**
- Works without cluster OIDC configuration
- Simpler setup for testing

**Disadvantages:**
- Plugin must handle token refresh
- Less secure than OIDC mode

### 5. Keycloak Admin API Package (pkg/keycloak/)

Client library for Keycloak Admin REST API.

**Key Functions:**
- `Authenticate()` - Obtain admin access token
- `CreateRealm()` - Create new realm
- `CreateClient()` - Configure client with device flow
- `CreateUser()` - Create users
- `AssignRole()` - Manage role assignments

**API Endpoints:**
- `/admin/realms` - Realm management
- `/admin/realms/{realm}/clients` - Client management
- `/admin/realms/{realm}/users` - User management
- `/admin/realms/{realm}/roles` - Role management

## Data Flow

### Authentication Flow

```
1. User runs: kubectl-oidc-login login

2. CLI → Device Flow Handler
   - Request device code from Keycloak

3. Keycloak → CLI
   - Returns: device_code, user_code, verification_uri, interval

4. CLI → User
   - Display: "Visit https://keycloak.../device and enter code: ABCD-EFGH"

5. User → Browser → Keycloak
   - Opens URL, enters code, authenticates

6. CLI → Keycloak (polling)
   - Poll token endpoint every {interval} seconds

7. Keycloak → CLI
   - Returns: access_token, refresh_token, id_token

8. CLI → Token Manager
   - Save tokens to cache (~/.kube/keycloak-tokens)

9. CLI → Kubeconfig Integration
   - Update ~/.kube/config with tokens (OIDC or direct mode)

10. User runs: kubectl get pods
    - kubectl uses tokens from config
```

### Token Refresh Flow

```
1. Token Manager checks expiration
   - If expires_at < now + 5min, refresh

2. Token Manager → Keycloak
   - POST /token with refresh_token

3. Keycloak → Token Manager
   - Returns new access_token, refresh_token

4. Token Manager → Cache
   - Update cached tokens

5. Token Manager → Kubeconfig
   - Update kubeconfig with new tokens
```

## Configuration

### User Configuration (~/.kube/oidc-login-config.yaml)

```yaml
keycloak:
  issuer_url: https://keycloak.example.com/realms/kubernetes
  client_id: kubectl-oidc
  device_auth_endpoint: /protocol/openid-connect/auth/device
  token_endpoint: /protocol/openid-connect/token

auth:
  mode: oidc  # or "direct"
  auto_refresh: true
  cache_path: ~/.kube/keycloak-tokens

kubeconfig:
  path: ~/.kube/config
  context: my-cluster
  user: keycloak-user
```

### Keycloak Client Configuration

**Required Settings:**
- Client Protocol: openid-connect
- Access Type: public
- Standard Flow: Disabled
- Direct Access Grants: Disabled
- OAuth 2.0 Device Authorization Grant: Enabled
- Valid Redirect URIs: Not required for device flow

**Optional Settings:**
- Client Scopes: openid, profile, email, groups
- Token Lifespan: 5 minutes (access), 30 days (refresh)
- Mappers: Add Kubernetes-specific claims (username, groups)

## Security Considerations

### Token Storage
- Tokens stored with 0600 permissions
- Cache file location: `~/.kube/keycloak-tokens`
- No tokens in command-line arguments
- No tokens in process list
- No tokens in logs

### Network Security
- All communication over HTTPS
- TLS certificate validation
- No plaintext credentials

### Authentication Security
- Device flow prevents phishing (user sees real Keycloak URL)
- Short-lived access tokens (5 minutes default)
- Refresh tokens for long-term access
- Token revocation on logout

### Keycloak Setup Security
- Admin credentials via file input (not CLI args)
- Credentials stored in `${HOME}/` not `/tmp/`
- Cleanup of temporary files
- Sanitize file inputs for CRLF

## Dependencies

### Go Libraries
- `golang.org/x/oauth2/deviceauth` - Device flow implementation
- `k8s.io/client-go` - Kubernetes client
- `k8s.io/client-go/tools/clientcmd` - Kubeconfig manipulation
- `github.com/spf13/cobra` - CLI framework
- `gopkg.in/yaml.v3` - YAML parsing

### External Services
- Keycloak 26.x - Identity provider
- Kubernetes cluster - Target authentication system

## Testing Strategy

### Unit Tests
- Device flow logic
- Token cache operations
- Kubeconfig manipulation
- Keycloak API client

### Integration Tests
- Full authentication flow
- Token refresh scenarios
- Both OIDC and direct modes
- Error handling

### End-to-End Tests
- Fresh installation
- Complete authentication workflow
- kubectl command execution
- Multi-cluster scenarios

## Deployment

### Installation
```bash
# Download binary
curl -LO https://github.com/example/kubectl-oidc-login/releases/latest/kubectl-oidc-login

# Make executable
chmod +x kubectl-oidc-login

# Move to PATH
sudo mv kubectl-oidc-login /usr/local/bin/

# Verify installation
kubectl oidc-login --version
```

### Configuration
```bash
# Create config file
mkdir -p ~/.kube
cat > ~/.kube/oidc-login-config.yaml <<EOF
keycloak:
  issuer_url: https://keycloak.example.com/realms/kubernetes
  client_id: kubectl-oidc
auth:
  mode: oidc
  auto_refresh: true
EOF

# Authenticate
kubectl oidc-login login

# Use kubectl
kubectl get pods
```

## Future Enhancements (Phase 2)

### Security Hardening
- Token encryption at rest
- HSM support for key storage
- Audit logging
- Security scanning

### Multi-Environment Support
- Profile management
- Environment switching
- Configuration templates

### High Availability
- Keycloak cluster support
- Failover logic
- Circuit breaker pattern
- Health checks

### Advanced Features
- Token revocation
- Session management
- Step-up authentication
- Monitoring and metrics
