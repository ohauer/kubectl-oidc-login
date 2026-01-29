/*
Package kubeconfig provides integration with kubectl configuration files.

Purpose: Manages kubeconfig updates for both OIDC and direct token authentication modes.
*/

package kubeconfig

import (
	"fmt"
	"os"
	"path/filepath"

	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

// OIDCConfig contains OIDC authentication configuration
type OIDCConfig struct {
	IssuerURL    string
	ClientID     string
	IDToken      string
	RefreshToken string
}

// ConfigureOIDCUser adds or updates OIDC user configuration in kubeconfig
func ConfigureOIDCUser(kubeconfigPath, userName string, config *OIDCConfig) error {
	if kubeconfigPath == "" {
		kubeconfigPath = filepath.Join(os.Getenv("HOME"), ".kube", "config")
	}

	kubeConfig, err := loadKubeconfig(kubeconfigPath)
	if err != nil {
		return fmt.Errorf("failed to load kubeconfig: %w", err)
	}

	// Create or update auth info with OIDC configuration
	authInfo := &api.AuthInfo{
		AuthProvider: &api.AuthProviderConfig{
			Name: "oidc",
			Config: map[string]string{
				"idp-issuer-url": config.IssuerURL,
				"client-id":      config.ClientID,
				"id-token":       config.IDToken,
				"refresh-token":  config.RefreshToken,
			},
		},
	}

	kubeConfig.AuthInfos[userName] = authInfo

	if err := saveKubeconfig(kubeconfigPath, kubeConfig); err != nil {
		return fmt.Errorf("failed to save kubeconfig: %w", err)
	}

	return nil
}

// GetCurrentContext returns the current context name from kubeconfig
func GetCurrentContext(kubeconfigPath string) (string, error) {
	if kubeconfigPath == "" {
		kubeconfigPath = filepath.Join(os.Getenv("HOME"), ".kube", "config")
	}

	kubeConfig, err := loadKubeconfig(kubeconfigPath)
	if err != nil {
		return "", fmt.Errorf("failed to load kubeconfig: %w", err)
	}

	return kubeConfig.CurrentContext, nil
}

// SetContextUser updates the user for a specific context
func SetContextUser(kubeconfigPath, contextName, userName string) error {
	if kubeconfigPath == "" {
		kubeconfigPath = filepath.Join(os.Getenv("HOME"), ".kube", "config")
	}

	kubeConfig, err := loadKubeconfig(kubeconfigPath)
	if err != nil {
		return fmt.Errorf("failed to load kubeconfig: %w", err)
	}

	context, exists := kubeConfig.Contexts[contextName]
	if !exists {
		return fmt.Errorf("context %s not found in kubeconfig", contextName)
	}

	context.AuthInfo = userName
	kubeConfig.Contexts[contextName] = context

	if err := saveKubeconfig(kubeconfigPath, kubeConfig); err != nil {
		return fmt.Errorf("failed to save kubeconfig: %w", err)
	}

	return nil
}

// loadKubeconfig loads kubeconfig from file
func loadKubeconfig(path string) (*api.Config, error) {
	config, err := clientcmd.LoadFromFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return api.NewConfig(), nil
		}
		return nil, err
	}
	return config, nil
}

// saveKubeconfig saves kubeconfig to file with secure permissions
func saveKubeconfig(path string, config *api.Config) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create kubeconfig directory: %w", err)
	}

	if err := clientcmd.WriteToFile(*config, path); err != nil {
		return err
	}

	// Ensure secure permissions
	if err := os.Chmod(path, 0600); err != nil {
		return fmt.Errorf("failed to set kubeconfig permissions: %w", err)
	}

	return nil
}
