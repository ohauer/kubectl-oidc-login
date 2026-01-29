#!/bin/bash
#
# Integration test script for kubectl-oidc-login
#
# Purpose: Validates that all components are working together correctly
#
# Usage: ./test/integration-test.sh

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

echo "kubectl-oidc-login Integration Test"
echo "===================================="
echo ""

# Test 1: Build
echo "[1/5] Building binaries..."
cd "${PROJECT_ROOT}"
make clean > /dev/null 2>&1
make build > /dev/null 2>&1
echo "✓ Build successful"

# Test 2: Version check
echo "[2/5] Checking version information..."
VERSION_OUTPUT=$(./bin/kubectl-oidc-login --version)
if [[ "${VERSION_OUTPUT}" =~ "kubectl-oidc-login version" ]]; then
    echo "✓ Version: ${VERSION_OUTPUT}"
else
    echo "✗ Version check failed"
    exit 1
fi

SETUP_VERSION=$(./bin/setup-keycloak --version)
if [[ "${SETUP_VERSION}" =~ "setup-keycloak version" ]]; then
    echo "✓ Setup tool version: ${SETUP_VERSION}"
else
    echo "✗ Setup tool version check failed"
    exit 1
fi

# Test 3: Help output
echo "[3/5] Checking help output..."
./bin/kubectl-oidc-login --help > /dev/null
echo "✓ kubectl-oidc-login help works"

./bin/setup-keycloak --help > /dev/null
echo "✓ setup-keycloak help works"

# Test 4: Shell script
echo "[4/5] Checking shell script..."
if [ -x "${PROJECT_ROOT}/scripts/setup-keycloak.sh" ]; then
    "${PROJECT_ROOT}/scripts/setup-keycloak.sh" > /dev/null
    echo "✓ Shell script is executable and shows usage"
else
    echo "✗ Shell script not executable"
    exit 1
fi

# Test 5: Run tests
echo "[5/5] Running unit tests..."
make test > /dev/null 2>&1
echo "✓ All unit tests passed"

echo ""
echo "================================"
echo "All integration tests passed! ✓"
echo "================================"
echo ""
echo "Next steps:"
echo "1. Configure Keycloak using setup-keycloak or scripts/setup-keycloak.sh"
echo "2. Create ~/.kube/oidc-login-config.yaml"
echo "3. Run: kubectl-oidc-login login"
