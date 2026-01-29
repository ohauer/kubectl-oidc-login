/*
Package kubeconfig - Direct token mode implementation

Purpose: Provides direct bearer token injection into kubeconfig for clusters
         that don't have OIDC configured on the API server.
*/

package kubeconfig

import (
	"fmt"
	"os"
	"path/filepath"

	"k8s.io/client-go/tools/clientcmd/api"
)

// InjectBearerToken adds or updates user with direct bearer token
func InjectBearerToken(kubeconfigPath, userName, token string) error {
	if kubeconfigPath == "" {
		kubeconfigPath = filepath.Join(os.Getenv("HOME"), ".kube", "config")
	}

	kubeConfig, err := loadKubeconfig(kubeconfigPath)
	if err != nil {
		return fmt.Errorf("failed to load kubeconfig: %w", err)
	}

	// Create or update auth info with bearer token
	authInfo := &api.AuthInfo{
		Token: token,
	}

	kubeConfig.AuthInfos[userName] = authInfo

	if err := saveKubeconfig(kubeconfigPath, kubeConfig); err != nil {
		return fmt.Errorf("failed to save kubeconfig: %w", err)
	}

	return nil
}

// GetUserToken retrieves the bearer token for a user
func GetUserToken(kubeconfigPath, userName string) (string, error) {
	if kubeconfigPath == "" {
		kubeconfigPath = filepath.Join(os.Getenv("HOME"), ".kube", "config")
	}

	kubeConfig, err := loadKubeconfig(kubeconfigPath)
	if err != nil {
		return "", fmt.Errorf("failed to load kubeconfig: %w", err)
	}

	authInfo, exists := kubeConfig.AuthInfos[userName]
	if !exists {
		return "", fmt.Errorf("user %s not found in kubeconfig", userName)
	}

	return authInfo.Token, nil
}

// RemoveUser removes a user from kubeconfig
func RemoveUser(kubeconfigPath, userName string) error {
	if kubeconfigPath == "" {
		kubeconfigPath = filepath.Join(os.Getenv("HOME"), ".kube", "config")
	}

	kubeConfig, err := loadKubeconfig(kubeconfigPath)
	if err != nil {
		return fmt.Errorf("failed to load kubeconfig: %w", err)
	}

	delete(kubeConfig.AuthInfos, userName)

	if err := saveKubeconfig(kubeconfigPath, kubeConfig); err != nil {
		return fmt.Errorf("failed to save kubeconfig: %w", err)
	}

	return nil
}
