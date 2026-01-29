# kubectl-oidc-login: Keycloak Device Flow Authentication Plugin

## Problem Statement

Kubernetes administrators and users working on headless workstations need a secure way to authenticate to Kubernetes clusters using Keycloak as an identity provider. The solution must support the OAuth 2.0 Device Authorization Grant flow (RFC 8628), allowing users to complete authentication in a browser on a different device while the CLI displays a verification URL and code.

## Requirements

1. **kubectl plugin** named `kubectl-oidc-login` written in Go (1.25.6+)
2. **Device Authorization Grant flow** implementation for headless authentication
3. **Dual authentication modes:**
   - OIDC authentication (Kubernetes API server validates tokens with Keycloak)
   - Direct token injection (plugin manages tokens, works without cluster OIDC config)
4. **Token management:**
   - Separate credential cache (~/.kube/keycloak-tokens or configurable)
   - Optional automatic token refresh using refresh tokens
5. **Keycloak setup automation:**
   - Comprehensive documentation for manual setup
   - Go CLI tool for programmatic configuration via Admin REST API
   - POSIX-compliant shell scripts for learning/documentation
6. **Target Keycloak version:** 26.x (latest stable)
7. **Two-phase delivery:**
   - Phase 1: Minimal working implementation with both auth modes
   - Phase 2: Production hardening (security, multi-env, HA)

## Background

### Device Authorization Grant Flow (RFC 8628)

The flow works as follows (content rephrased for compliance with licensing restrictions):

1. CLI requests device code from Keycloak's device authorization endpoint
2. Keycloak returns: device_code, user_code, verification_uri, and polling interval
3. CLI displays verification URL and user code to the user
4. User opens URL in browser (on any device), enters code, and authenticates
5. CLI polls token endpoint until user completes authentication
6. Upon success, CLI receives access_token, refresh_token, and id_token

### Keycloak Support

- Keycloak 26.x has native support for Device Authorization Grant
- Configuration requires enabling the flow on the client
- Admin REST API allows programmatic realm and client setup

### Kubernetes OIDC Integration

- Kubernetes API server can validate OIDC tokens directly (requires --oidc-issuer-url flag)
- Alternatively, tokens can be injected into kubeconfig for immediate use
- kubectl supports exec credential plugins that provide tokens on-demand

### Relevant Go Libraries

- `golang.org/x/oauth2/deviceauth` - Official OAuth2 device flow implementation
- `k8s.io/client-go` - Kubernetes client library
- `k8s.io/client-go/tools/clientcmd` - kubeconfig manipulation

## Proposed Solution

### Architecture Overview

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

### Component Design

#### 1. CLI Structure

- `cmd/kubectl-oidc-login/main.go` - Entry point
- `cmd/setup-keycloak/main.go` - Keycloak configuration tool
- `pkg/deviceflow/` - Device authorization grant implementation
- `pkg/token/` - Token cache and refresh logic
- `pkg/kubeconfig/` - Kubeconfig manipulation
- `pkg/keycloak/` - Keycloak Admin API client
- `scripts/` - POSIX shell scripts for Keycloak setup

#### 2. Configuration File (~/.kube/oidc-login-config.yaml)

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
```

#### 3. Token Cache Format (~/.kube/keycloak-tokens)

```json
{
  "access_token": "...",
  "refresh_token": "...",
  "id_token": "...",
  "expires_at": "2026-01-30T00:00:00Z",
  "token_type": "Bearer"
}
```

## Task Breakdown

### Phase 1: Minimal Implementation

#### Task 1: Project Setup and Core Structure

- [ ] Initialize Go module with go 1.25.6
- [ ] Create directory structure following Go standards
- [ ] Set up Makefile with build, test, lint targets
- [ ] Add .gitignore and basic README
- [ ] Configure golangci-lint for code quality
- **Demo:** Successfully run `make build` and produce binary

#### Task 2: Keycloak Setup Documentation

- [ ] Write comprehensive markdown documentation for manual Keycloak setup:
  - [ ] Realm creation
  - [ ] Client configuration for device flow
  - [ ] Required client settings (public client, device flow enabled)
  - [ ] User creation and role assignment
  - [ ] Testing device flow with curl examples
- [ ] Include screenshots/diagrams where helpful
- **Demo:** Follow documentation to manually configure test Keycloak instance

#### Task 3: Device Flow Implementation

- [ ] Implement device authorization grant flow using `golang.org/x/oauth2/deviceauth`
- [ ] Create `pkg/deviceflow/client.go` with:
  - [ ] `RequestDeviceCode()` - Initiate device flow
  - [ ] `PollForToken()` - Poll token endpoint with exponential backoff
  - [ ] `DisplayUserInstructions()` - Format and display verification URL/code
- [ ] Add error handling for common scenarios (timeout, denied, expired)
- [ ] Write unit tests for device flow logic
- **Demo:** Run standalone device flow test that authenticates to Keycloak

#### Task 4: Token Cache Management

- [ ] Implement `pkg/token/cache.go` with:
  - [ ] `Save()` - Securely write tokens to cache file (0600 permissions)
  - [ ] `Load()` - Read and validate cached tokens
  - [ ] `IsValid()` - Check token expiration
  - [ ] `Refresh()` - Use refresh token to obtain new access token
- [ ] Add optional automatic refresh logic
- [ ] Write unit tests for cache operations
- **Demo:** Authenticate once, verify token persists and can be reloaded

#### Task 5: Kubeconfig Integration - OIDC Mode

- [ ] Implement `pkg/kubeconfig/oidc.go` with:
  - [ ] `ConfigureOIDCUser()` - Add/update OIDC user in kubeconfig
  - [ ] Set id-token, refresh-token, and OIDC provider settings
- [ ] Use `k8s.io/client-go/tools/clientcmd` for kubeconfig manipulation
- [ ] Add validation to ensure cluster supports OIDC
- [ ] Write integration tests
- **Demo:** Authenticate and run `kubectl get pods` using OIDC tokens

#### Task 6: Kubeconfig Integration - Direct Token Mode

- [ ] Implement `pkg/kubeconfig/direct.go` with:
  - [ ] `InjectBearerToken()` - Add access token directly to kubeconfig user
  - [ ] Handle token refresh on expiration
- [ ] Add mode detection and switching logic
- [ ] Write integration tests
- **Demo:** Authenticate and run `kubectl get pods` using direct token injection

#### Task 7: CLI Command Structure

- [ ] Implement main CLI using cobra or similar:
  - [ ] `kubectl-oidc-login login` - Initiate device flow authentication
  - [ ] `kubectl-oidc-login logout` - Clear cached tokens
  - [ ] `kubectl-oidc-login status` - Show current auth status and token expiry
  - [ ] `kubectl-oidc-login refresh` - Manually refresh tokens
- [ ] Add configuration file loading (~/.kube/oidc-login-config.yaml)
- [ ] Implement command-line flags for all config options
- [ ] Add help text and usage examples
- **Demo:** Complete authentication workflow from fresh state to authenticated kubectl access

#### Task 8: Keycloak Admin API Client Library

- [ ] Implement `pkg/keycloak/admin.go` with:
  - [ ] `Authenticate()` - Get admin access token
  - [ ] `CreateRealm()` - Create new realm
  - [ ] `CreateClient()` - Create and configure client with device flow
  - [ ] `CreateUser()` - Create test user
  - [ ] `AssignRole()` - Assign roles to users
- [ ] Use Keycloak Admin REST API endpoints
- [ ] Add error handling and validation
- [ ] Write unit tests with mocked API responses
- **Demo:** Run Go program that configures fresh Keycloak instance

#### Task 9: Keycloak Setup CLI Tool

- [ ] Create `cmd/setup-keycloak/main.go` with commands:
  - [ ] `setup-keycloak init` - Create realm and client for kubectl
  - [ ] `setup-keycloak user` - Create test user
  - [ ] `setup-keycloak validate` - Test configuration
- [ ] Accept Keycloak URL, admin credentials, realm name as parameters
- [ ] Support both direct password (`-p`) and file-based (`-P`) credential input
- [ ] Add comprehensive logging
- **Demo:** Configure Keycloak instance from scratch using CLI tool

#### Task 10: POSIX Shell Scripts for Keycloak Setup

- [ ] Write `scripts/setup-keycloak.sh` with functions:
  - [ ] `create_realm()` - Create realm via API
  - [ ] `create_client()` - Configure device flow client
  - [ ] `create_user()` - Add test user
  - [ ] `validate_setup()` - Test device flow
- [ ] Follow POSIX compliance and security standards from code_standards.md
- [ ] Use file-based credential input to avoid process list exposure
- [ ] Add detailed comments and usage documentation
- [ ] Write test script to validate POSIX compliance
- **Demo:** Run shell script to configure Keycloak, verify with manual inspection

#### Task 11: Integration Testing and Documentation

- [ ] Create end-to-end integration tests:
  - [ ] Full authentication flow with test Keycloak
  - [ ] Token refresh scenarios
  - [ ] Both OIDC and direct modes
  - [ ] Error handling (network failures, invalid credentials)
- [ ] Write comprehensive README with:
  - [ ] Installation instructions
  - [ ] Quick start guide
  - [ ] Configuration reference
  - [ ] Troubleshooting section
- [ ] Add example configurations for common scenarios
- **Demo:** Fresh user follows README to install and authenticate successfully

#### Task 12: Build and Distribution

- [ ] Set up multi-platform builds (Linux, macOS, Windows)
- [ ] Create installation script
- [ ] Add version information to binary
- [ ] Create release documentation
- [ ] Set up basic CI/CD (GitHub Actions or similar)
- **Demo:** Download and install plugin on clean system, verify functionality

---

### Phase 2: Production Hardening (Future Tasks)

#### Task 13: Security Hardening

- [ ] Implement token encryption at rest
- [ ] Add TLS certificate validation options
- [ ] Implement audit logging for authentication events
- [ ] Add support for hardware security modules (HSM) for key storage
- [ ] Security scanning and vulnerability assessment
- **Demo:** Security audit shows no critical vulnerabilities

#### Task 14: Multi-Environment Support

- [ ] Add profile support for multiple Keycloak instances
- [ ] Environment-specific configuration files
- [ ] Context switching between environments
- [ ] Configuration validation and migration tools
- **Demo:** Switch between dev/staging/prod Keycloak instances seamlessly

#### Task 15: High Availability and Resilience

- [ ] Add support for Keycloak cluster endpoints
- [ ] Implement failover logic for multiple Keycloak servers
- [ ] Add circuit breaker pattern for API calls
- [ ] Implement retry logic with exponential backoff
- [ ] Add health check commands
- **Demo:** Plugin continues working when one Keycloak node fails

#### Task 16: Advanced Token Management

- [ ] Implement token revocation on logout
- [ ] Add support for token introspection
- [ ] Implement session management
- [ ] Add support for step-up authentication
- [ ] Token lifecycle monitoring and alerts
- **Demo:** Comprehensive token lifecycle management from creation to revocation

#### Task 17: Monitoring and Observability

- [ ] Add structured logging with levels
- [ ] Implement metrics collection (Prometheus format)
- [ ] Add distributed tracing support
- [ ] Create monitoring dashboard templates
- [ ] Add alerting for authentication failures
- **Demo:** Monitor authentication patterns and troubleshoot issues via dashboards

#### Task 18: Advanced Keycloak Configuration

- [ ] Extend setup tool to support:
  - [ ] Custom client scopes and mappers
  - [ ] Group-based access control
  - [ ] Identity provider federation
  - [ ] Custom authentication flows
  - [ ] Backup and restore procedures
- [ ] Add configuration templates for common scenarios
- **Demo:** Deploy production-ready Keycloak configuration with all security features

## References

Content was rephrased for compliance with licensing restrictions.

- [1] OAuth 2.0 Device Authorization Grant (RFC 8628) - https://github.com/keycloak/keycloak-community/blob/main/design/oauth2-device-authorization-grant.md
- [2] Keycloak Admin REST API - https://www.keycloak.org/docs-api/26.0/rest-api/
- [3] Kubernetes OIDC Authentication - https://kubernetes.io/docs/reference/access-authn-authz/authentication/#openid-connect-tokens
- [4] kubectl Plugin Development - https://kubernetes.io/docs/tasks/extend-kubectl/kubectl-plugins/
- [5] golang.org/x/oauth2/deviceauth - https://pkg.go.dev/golang.org/x/oauth2/deviceauth
- [6] k8s.io/client-go - https://pkg.go.dev/k8s.io/client-go
