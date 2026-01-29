package kubeconfig

import (
	"os"
	"path/filepath"
	"testing"

	"k8s.io/client-go/tools/clientcmd/api"
)

func TestConfigureOIDCUser(t *testing.T) {
	tmpDir := t.TempDir()
	kubeconfigPath := filepath.Join(tmpDir, "config")

	config := &OIDCConfig{
		IssuerURL:    "https://keycloak.example.com/realms/kubernetes",
		ClientID:     "kubectl-oidc",
		IDToken:      "test-id-token",
		RefreshToken: "test-refresh-token",
	}

	err := ConfigureOIDCUser(kubeconfigPath, "test-user", config)
	if err != nil {
		t.Fatalf("ConfigureOIDCUser failed: %v", err)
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

	authInfo, exists := kubeConfig.AuthInfos["test-user"]
	if !exists {
		t.Fatal("test-user not found in kubeconfig")
	}

	if authInfo.AuthProvider == nil {
		t.Fatal("AuthProvider is nil")
	}

	if authInfo.AuthProvider.Name != "oidc" {
		t.Errorf("expected AuthProvider name 'oidc', got '%s'", authInfo.AuthProvider.Name)
	}

	if authInfo.AuthProvider.Config["idp-issuer-url"] != config.IssuerURL {
		t.Errorf("expected issuer URL %s, got %s", config.IssuerURL, authInfo.AuthProvider.Config["idp-issuer-url"])
	}

	if authInfo.AuthProvider.Config["client-id"] != config.ClientID {
		t.Errorf("expected client ID %s, got %s", config.ClientID, authInfo.AuthProvider.Config["client-id"])
	}

	if authInfo.AuthProvider.Config["id-token"] != config.IDToken {
		t.Errorf("expected ID token %s, got %s", config.IDToken, authInfo.AuthProvider.Config["id-token"])
	}

	if authInfo.AuthProvider.Config["refresh-token"] != config.RefreshToken {
		t.Errorf("expected refresh token %s, got %s", config.RefreshToken, authInfo.AuthProvider.Config["refresh-token"])
	}
}

func TestConfigureOIDCUser_UpdateExisting(t *testing.T) {
	tmpDir := t.TempDir()
	kubeconfigPath := filepath.Join(tmpDir, "config")

	// Create initial config
	config1 := &OIDCConfig{
		IssuerURL:    "https://keycloak.example.com/realms/kubernetes",
		ClientID:     "kubectl-oidc",
		IDToken:      "old-id-token",
		RefreshToken: "old-refresh-token",
	}

	if err := ConfigureOIDCUser(kubeconfigPath, "test-user", config1); err != nil {
		t.Fatalf("initial ConfigureOIDCUser failed: %v", err)
	}

	// Update with new tokens
	config2 := &OIDCConfig{
		IssuerURL:    "https://keycloak.example.com/realms/kubernetes",
		ClientID:     "kubectl-oidc",
		IDToken:      "new-id-token",
		RefreshToken: "new-refresh-token",
	}

	if err := ConfigureOIDCUser(kubeconfigPath, "test-user", config2); err != nil {
		t.Fatalf("update ConfigureOIDCUser failed: %v", err)
	}

	// Verify tokens were updated
	kubeConfig, err := loadKubeconfig(kubeconfigPath)
	if err != nil {
		t.Fatalf("failed to load kubeconfig: %v", err)
	}

	authInfo := kubeConfig.AuthInfos["test-user"]
	if authInfo.AuthProvider.Config["id-token"] != config2.IDToken {
		t.Errorf("expected updated ID token %s, got %s", config2.IDToken, authInfo.AuthProvider.Config["id-token"])
	}
}

func TestGetCurrentContext(t *testing.T) {
	tmpDir := t.TempDir()
	kubeconfigPath := filepath.Join(tmpDir, "config")

	// Create a kubeconfig with a current context
	kubeConfig := api.NewConfig()
	kubeConfig.CurrentContext = "test-context"
	kubeConfig.Contexts["test-context"] = &api.Context{
		Cluster:  "test-cluster",
		AuthInfo: "test-user",
	}

	if err := saveKubeconfig(kubeconfigPath, kubeConfig); err != nil {
		t.Fatalf("failed to save kubeconfig: %v", err)
	}

	// Test GetCurrentContext
	contextName, err := GetCurrentContext(kubeconfigPath)
	if err != nil {
		t.Fatalf("GetCurrentContext failed: %v", err)
	}

	if contextName != "test-context" {
		t.Errorf("expected context 'test-context', got '%s'", contextName)
	}
}

func TestSetContextUser(t *testing.T) {
	tmpDir := t.TempDir()
	kubeconfigPath := filepath.Join(tmpDir, "config")

	// Create a kubeconfig with a context
	kubeConfig := api.NewConfig()
	kubeConfig.Contexts["test-context"] = &api.Context{
		Cluster:  "test-cluster",
		AuthInfo: "old-user",
	}

	if err := saveKubeconfig(kubeconfigPath, kubeConfig); err != nil {
		t.Fatalf("failed to save kubeconfig: %v", err)
	}

	// Update context user
	if err := SetContextUser(kubeconfigPath, "test-context", "new-user"); err != nil {
		t.Fatalf("SetContextUser failed: %v", err)
	}

	// Verify user was updated
	updatedConfig, err := loadKubeconfig(kubeconfigPath)
	if err != nil {
		t.Fatalf("failed to load kubeconfig: %v", err)
	}

	context := updatedConfig.Contexts["test-context"]
	if context.AuthInfo != "new-user" {
		t.Errorf("expected user 'new-user', got '%s'", context.AuthInfo)
	}
}

func TestSetContextUser_NonExistentContext(t *testing.T) {
	tmpDir := t.TempDir()
	kubeconfigPath := filepath.Join(tmpDir, "config")

	// Create empty kubeconfig
	kubeConfig := api.NewConfig()
	if err := saveKubeconfig(kubeconfigPath, kubeConfig); err != nil {
		t.Fatalf("failed to save kubeconfig: %v", err)
	}

	// Try to update non-existent context
	err := SetContextUser(kubeconfigPath, "non-existent", "test-user")
	if err == nil {
		t.Error("expected error for non-existent context, got nil")
	}
}

func TestLoadKubeconfig_NonExistent(t *testing.T) {
	config, err := loadKubeconfig("/tmp/non-existent-kubeconfig")
	if err != nil {
		t.Fatalf("loadKubeconfig should return empty config for non-existent file, got error: %v", err)
	}

	if config == nil {
		t.Fatal("expected non-nil config")
	}
}
