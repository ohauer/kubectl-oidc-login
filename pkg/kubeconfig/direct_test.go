package kubeconfig

import (
	"os"
	"path/filepath"
	"testing"

	"k8s.io/client-go/tools/clientcmd/api"
)

func TestInjectBearerToken(t *testing.T) {
	tmpDir := t.TempDir()
	kubeconfigPath := filepath.Join(tmpDir, "config")

	token := "test-bearer-token-12345"
	userName := "test-user"

	err := InjectBearerToken(kubeconfigPath, userName, token)
	if err != nil {
		t.Fatalf("InjectBearerToken failed: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(kubeconfigPath); os.IsNotExist(err) {
		t.Fatal("kubeconfig file was not created")
	}

	// Verify file permissions
	info, err := os.Stat(kubeconfigPath)
	if err != nil {
		t.Fatalf("failed to stat kubeconfig: %v", err)
	}

	perm := info.Mode().Perm()
	if perm != 0600 {
		t.Errorf("expected file permissions 0600, got %o", perm)
	}

	// Load and verify configuration
	kubeConfig, err := loadKubeconfig(kubeconfigPath)
	if err != nil {
		t.Fatalf("failed to load kubeconfig: %v", err)
	}

	authInfo, exists := kubeConfig.AuthInfos[userName]
	if !exists {
		t.Fatal("test-user not found in kubeconfig")
	}

	if authInfo.Token != token {
		t.Errorf("expected token %s, got %s", token, authInfo.Token)
	}

	// Verify no OIDC auth provider
	if authInfo.AuthProvider != nil {
		t.Error("expected no AuthProvider for direct token mode")
	}
}

func TestInjectBearerToken_UpdateExisting(t *testing.T) {
	tmpDir := t.TempDir()
	kubeconfigPath := filepath.Join(tmpDir, "config")

	// Inject initial token
	oldToken := "old-token"
	if err := InjectBearerToken(kubeconfigPath, "test-user", oldToken); err != nil {
		t.Fatalf("initial InjectBearerToken failed: %v", err)
	}

	// Update with new token
	newToken := "new-token"
	if err := InjectBearerToken(kubeconfigPath, "test-user", newToken); err != nil {
		t.Fatalf("update InjectBearerToken failed: %v", err)
	}

	// Verify token was updated
	kubeConfig, err := loadKubeconfig(kubeconfigPath)
	if err != nil {
		t.Fatalf("failed to load kubeconfig: %v", err)
	}

	authInfo := kubeConfig.AuthInfos["test-user"]
	if authInfo.Token != newToken {
		t.Errorf("expected updated token %s, got %s", newToken, authInfo.Token)
	}
}

func TestGetUserToken(t *testing.T) {
	tmpDir := t.TempDir()
	kubeconfigPath := filepath.Join(tmpDir, "config")

	expectedToken := "test-token-xyz"
	userName := "test-user"

	// Create kubeconfig with token
	if err := InjectBearerToken(kubeconfigPath, userName, expectedToken); err != nil {
		t.Fatalf("InjectBearerToken failed: %v", err)
	}

	// Retrieve token
	token, err := GetUserToken(kubeconfigPath, userName)
	if err != nil {
		t.Fatalf("GetUserToken failed: %v", err)
	}

	if token != expectedToken {
		t.Errorf("expected token %s, got %s", expectedToken, token)
	}
}

func TestGetUserToken_NonExistentUser(t *testing.T) {
	tmpDir := t.TempDir()
	kubeconfigPath := filepath.Join(tmpDir, "config")

	// Create empty kubeconfig
	kubeConfig := api.NewConfig()
	if err := saveKubeconfig(kubeconfigPath, kubeConfig); err != nil {
		t.Fatalf("failed to save kubeconfig: %v", err)
	}

	// Try to get token for non-existent user
	_, err := GetUserToken(kubeconfigPath, "non-existent-user")
	if err == nil {
		t.Error("expected error for non-existent user, got nil")
	}
}

func TestRemoveUser(t *testing.T) {
	tmpDir := t.TempDir()
	kubeconfigPath := filepath.Join(tmpDir, "config")

	userName := "test-user"

	// Create kubeconfig with user
	if err := InjectBearerToken(kubeconfigPath, userName, "test-token"); err != nil {
		t.Fatalf("InjectBearerToken failed: %v", err)
	}

	// Verify user exists
	kubeConfig, err := loadKubeconfig(kubeconfigPath)
	if err != nil {
		t.Fatalf("failed to load kubeconfig: %v", err)
	}

	if _, exists := kubeConfig.AuthInfos[userName]; !exists {
		t.Fatal("user should exist before removal")
	}

	// Remove user
	if err := RemoveUser(kubeconfigPath, userName); err != nil {
		t.Fatalf("RemoveUser failed: %v", err)
	}

	// Verify user was removed
	kubeConfig, err = loadKubeconfig(kubeconfigPath)
	if err != nil {
		t.Fatalf("failed to load kubeconfig: %v", err)
	}

	if _, exists := kubeConfig.AuthInfos[userName]; exists {
		t.Error("user should not exist after removal")
	}
}

func TestRemoveUser_NonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	kubeconfigPath := filepath.Join(tmpDir, "config")

	// Create empty kubeconfig
	kubeConfig := api.NewConfig()
	if err := saveKubeconfig(kubeconfigPath, kubeConfig); err != nil {
		t.Fatalf("failed to save kubeconfig: %v", err)
	}

	// Remove non-existent user should not error
	if err := RemoveUser(kubeconfigPath, "non-existent-user"); err != nil {
		t.Errorf("RemoveUser should not error for non-existent user: %v", err)
	}
}

func TestDirectTokenMode_Integration(t *testing.T) {
	tmpDir := t.TempDir()
	kubeconfigPath := filepath.Join(tmpDir, "config")

	// Create kubeconfig with context
	kubeConfig := api.NewConfig()
	kubeConfig.Clusters["test-cluster"] = &api.Cluster{
		Server: "https://kubernetes.example.com",
	}
	kubeConfig.Contexts["test-context"] = &api.Context{
		Cluster:  "test-cluster",
		AuthInfo: "keycloak-user",
	}
	kubeConfig.CurrentContext = "test-context"

	if err := saveKubeconfig(kubeconfigPath, kubeConfig); err != nil {
		t.Fatalf("failed to save initial kubeconfig: %v", err)
	}

	// Inject bearer token
	token := "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9..."
	if err := InjectBearerToken(kubeconfigPath, "keycloak-user", token); err != nil {
		t.Fatalf("InjectBearerToken failed: %v", err)
	}

	// Verify complete configuration
	finalConfig, err := loadKubeconfig(kubeconfigPath)
	if err != nil {
		t.Fatalf("failed to load final kubeconfig: %v", err)
	}

	// Check context
	if finalConfig.CurrentContext != "test-context" {
		t.Errorf("expected current context 'test-context', got '%s'", finalConfig.CurrentContext)
	}

	// Check user token
	authInfo := finalConfig.AuthInfos["keycloak-user"]
	if authInfo.Token != token {
		t.Errorf("expected token %s, got %s", token, authInfo.Token)
	}

	// Check cluster
	cluster := finalConfig.Clusters["test-cluster"]
	if cluster.Server != "https://kubernetes.example.com" {
		t.Errorf("expected server https://kubernetes.example.com, got %s", cluster.Server)
	}
}
