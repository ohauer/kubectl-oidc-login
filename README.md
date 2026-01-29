# kubectl-oidc-login

A kubectl plugin for authenticating to Kubernetes clusters using Keycloak via OAuth 2.0 Device Authorization Grant flow.

## Features

- **Device Flow Authentication** - Authenticate on headless systems by entering a code in a browser on another device
- **Dual Authentication Modes** - Support both OIDC and direct token injection
- **Automatic Token Refresh** - Seamlessly refresh expired tokens
- **Keycloak Setup Automation** - Tools and scripts to configure Keycloak programmatically

## Quick Start

### Installation

```bash
# Download the latest release
curl -LO https://github.com/ohauer/kubectl-oidc-login/releases/latest/kubectl-oidc-login

# Make it executable
chmod +x kubectl-oidc-login

# Move to PATH
sudo mv kubectl-oidc-login /usr/local/bin/
```

### Configuration

Create `~/.kube/oidc-login-config.yaml`:

```yaml
keycloak:
  issuer_url: https://keycloak.example.com/realms/kubernetes
  client_id: kubectl-oidc
auth:
  mode: oidc
  auto_refresh: true
```

### Usage

```bash
# Authenticate
kubectl oidc-login login

# Check status
kubectl oidc-login status

# Refresh tokens
kubectl oidc-login refresh

# Logout
kubectl oidc-login logout
```

## Documentation

- [Architecture](ARCHITECTURE.md)
- [Project Plan](PROJECT_PLAN.md)
- [Device Flow Details](docs/DEVICE_FLOW.md)
- [Keycloak Setup Guide](docs/KEYCLOAK_SETUP.md) (coming soon)

## Building from Source

```bash
# Clone the repository
git clone https://github.com/ohauer/kubectl-oidc-login.git
cd kubectl-oidc-login

# Build
make build

# Run tests
make test

# Install locally
make install
```

## Requirements

- Go 1.25.6 or higher
- Keycloak 26.x
- Kubernetes cluster with OIDC support (for OIDC mode)

## License

Apache License 2.0

## Contributing

Contributions are welcome! Please read the contributing guidelines before submitting pull requests.
