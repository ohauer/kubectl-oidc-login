/*
kubectl-oidc-login - Kubernetes authentication via Keycloak device flow

Purpose: Main entry point for kubectl plugin that authenticates users to
         Kubernetes clusters using Keycloak as OIDC provider via OAuth 2.0
         Device Authorization Grant flow (RFC 8628).

Usage:
    kubectl oidc-login login    - Authenticate via device flow
    kubectl oidc-login logout   - Clear cached tokens
    kubectl oidc-login status   - Show authentication status
    kubectl oidc-login refresh  - Refresh tokens

License: Apache License 2.0
*/

package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/ohauer/kubectl-oidc-login/pkg/config"
	"github.com/ohauer/kubectl-oidc-login/pkg/deviceflow"
	"github.com/ohauer/kubectl-oidc-login/pkg/kubeconfig"
	"github.com/ohauer/kubectl-oidc-login/pkg/token"
	"github.com/spf13/cobra"
	"golang.org/x/oauth2"
)

var (
	Version   = "dev"
	BuildDate = "unknown"
	GitCommit = "unknown"
)

var (
	configPath     string
	kubeconfigPath string
	userName       string
	debugMode      bool
)

func main() {
	rootCmd := &cobra.Command{
		Use:     "kubectl-oidc-login",
		Short:   "Authenticate to Kubernetes using Keycloak device flow",
		Long:    "kubectl plugin for authenticating to Kubernetes clusters using Keycloak via OAuth 2.0 Device Authorization Grant flow",
		Version: getVersion(),
	}

	rootCmd.PersistentFlags().StringVar(&configPath, "config", "", "Config file path (default: ~/.kube/oidc-login-config.yaml)")
	rootCmd.PersistentFlags().StringVar(&kubeconfigPath, "kubeconfig", "", "Kubeconfig file path (default: ~/.kube/config)")
	rootCmd.PersistentFlags().StringVar(&userName, "user", "keycloak-user", "Username in kubeconfig")
	rootCmd.PersistentFlags().BoolVar(&debugMode, "debug", false, "Enable debug output")

	rootCmd.AddCommand(loginCmd())
	rootCmd.AddCommand(logoutCmd())
	rootCmd.AddCommand(statusCmd())
	rootCmd.AddCommand(refreshCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func getVersion() string {
	if Version == "dev" {
		// Development build: show date and commit
		return fmt.Sprintf("dev (built: %s, commit: %s)", BuildDate, GitCommit)
	}
	// Release build: show version
	return Version
}

func debugLog(format string, args ...interface{}) {
	if debugMode {
		fmt.Fprintf(os.Stderr, "[DEBUG] "+format+"\n", args...)
	}
}

func loginCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Authenticate via device flow",
		RunE: func(cmd *cobra.Command, args []string) error {
			debugLog("Loading configuration from: %s", configPath)
			cfg, err := config.Load(configPath)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			debugLog("Keycloak issuer: %s", cfg.Keycloak.IssuerURL)
			debugLog("Client ID: %s", cfg.Keycloak.ClientID)
			debugLog("Auth mode: %s", cfg.Auth.Mode)

			// Initialize device flow client
			client := deviceflow.NewClient(cfg.Keycloak.IssuerURL, cfg.Keycloak.ClientID)

			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
			defer cancel()

			// Request device code
			fmt.Println("Requesting device code...")
			authResp, err := client.RequestDeviceCode(ctx)
			if err != nil {
				return fmt.Errorf("failed to request device code: %w", err)
			}

			debugLog("Device code received, expires in %d seconds", authResp.ExpiresIn)

			// Display instructions
			fmt.Println(deviceflow.DisplayUserInstructions(authResp))

			// Poll for token
			fmt.Println("Polling for token...")
			tokenResp, err := client.PollForToken(ctx, authResp.DeviceCode)
			if err != nil {
				return fmt.Errorf("failed to get token: %w", err)
			}

			debugLog("Token received, expires in %d seconds", tokenResp.ExpiresIn)
			fmt.Println("✓ Authentication successful!")

			// Save tokens to cache
			tokenCache := token.NewCache(cfg.Auth.CachePath, &oauth2.Config{
				ClientID: cfg.Keycloak.ClientID,
				Endpoint: oauth2.Endpoint{
					TokenURL: cfg.Keycloak.IssuerURL + "/protocol/openid-connect/token",
				},
			})

			cachedToken := &token.CachedToken{
				AccessToken:  tokenResp.AccessToken,
				RefreshToken: tokenResp.RefreshToken,
				IDToken:      tokenResp.IDToken,
				TokenType:    tokenResp.TokenType,
				ExpiresAt:    time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second),
			}

			if err := tokenCache.Save(cachedToken); err != nil {
				return fmt.Errorf("failed to save tokens: %w", err)
			}

			debugLog("Tokens saved to: %s", cfg.Auth.CachePath)
			fmt.Printf("Tokens saved to: %s\n", cfg.Auth.CachePath)

			// Update kubeconfig
			if cfg.Auth.Mode == "oidc" {
				debugLog("Configuring OIDC mode")
				oidcConfig := &kubeconfig.OIDCConfig{
					IssuerURL:    cfg.Keycloak.IssuerURL,
					ClientID:     cfg.Keycloak.ClientID,
					IDToken:      tokenResp.IDToken,
					RefreshToken: tokenResp.RefreshToken,
				}

				if err := kubeconfig.ConfigureOIDCUser(kubeconfigPath, userName, oidcConfig); err != nil {
					return fmt.Errorf("failed to configure OIDC user: %w", err)
				}

				fmt.Println("✓ Kubeconfig updated (OIDC mode)")
			} else {
				debugLog("Configuring direct token mode")
				if err := kubeconfig.InjectBearerToken(kubeconfigPath, userName, tokenResp.AccessToken); err != nil {
					return fmt.Errorf("failed to inject bearer token: %w", err)
				}

				fmt.Println("✓ Kubeconfig updated (direct token mode)")
			}

			fmt.Printf("\nYou can now use kubectl with user: %s\n", userName)
			return nil
		},
	}
}

func logoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Clear cached tokens",
		RunE: func(cmd *cobra.Command, args []string) error {
			debugLog("Loading configuration")
			cfg, err := config.Load(configPath)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			debugLog("Clearing token cache: %s", cfg.Auth.CachePath)
			tokenCache := token.NewCache(cfg.Auth.CachePath, nil)
			if err := tokenCache.Clear(); err != nil {
				return fmt.Errorf("failed to clear token cache: %w", err)
			}

			fmt.Println("✓ Token cache cleared")

			// Optionally remove user from kubeconfig
			debugLog("Removing user from kubeconfig: %s", userName)
			if err := kubeconfig.RemoveUser(kubeconfigPath, userName); err != nil {
				fmt.Printf("Warning: failed to remove user from kubeconfig: %v\n", err)
			} else {
				fmt.Println("✓ User removed from kubeconfig")
			}

			return nil
		},
	}
}

func statusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show authentication status",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(configPath)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			tokenCache := token.NewCache(cfg.Auth.CachePath, nil)
			cachedToken, err := tokenCache.Load()
			if err != nil {
				fmt.Println("Status: Not authenticated")
				fmt.Printf("Error: %v\n", err)
				return nil
			}

			fmt.Println("Authentication Status")
			fmt.Println("====================")
			fmt.Printf("User:         %s\n", userName)
			fmt.Printf("Mode:         %s\n", cfg.Auth.Mode)
			fmt.Printf("Issuer:       %s\n", cfg.Keycloak.IssuerURL)
			fmt.Printf("Client ID:    %s\n", cfg.Keycloak.ClientID)
			fmt.Printf("Token Type:   %s\n", cachedToken.TokenType)
			fmt.Printf("Expires At:   %s\n", cachedToken.ExpiresAt.Format(time.RFC3339))
			fmt.Printf("Valid:        %v\n", tokenCache.IsValid(cachedToken))

			timeUntilExpiry := time.Until(cachedToken.ExpiresAt)
			if timeUntilExpiry > 0 {
				fmt.Printf("Time Left:    %s\n", timeUntilExpiry.Round(time.Second))
			} else {
				fmt.Printf("Time Left:    expired %s ago\n", (-timeUntilExpiry).Round(time.Second))
			}

			return nil
		},
	}
}

func refreshCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "refresh",
		Short: "Refresh tokens",
		RunE: func(cmd *cobra.Command, args []string) error {
			debugLog("Loading configuration")
			cfg, err := config.Load(configPath)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			tokenCache := token.NewCache(cfg.Auth.CachePath, &oauth2.Config{
				ClientID: cfg.Keycloak.ClientID,
				Endpoint: oauth2.Endpoint{
					TokenURL: cfg.Keycloak.IssuerURL + "/protocol/openid-connect/token",
				},
			})

			debugLog("Loading cached tokens from: %s", cfg.Auth.CachePath)
			cachedToken, err := tokenCache.Load()
			if err != nil {
				return fmt.Errorf("no cached tokens found: %w", err)
			}

			fmt.Println("Refreshing tokens...")
			debugLog("Using refresh token to obtain new access token")
			ctx := context.Background()
			newToken, err := tokenCache.Refresh(ctx, cachedToken.RefreshToken)
			if err != nil {
				return fmt.Errorf("failed to refresh token: %w", err)
			}

			if err := tokenCache.Save(newToken); err != nil {
				return fmt.Errorf("failed to save refreshed tokens: %w", err)
			}

			debugLog("Tokens refreshed and saved")
			fmt.Println("✓ Tokens refreshed")

			// Update kubeconfig with new tokens
			debugLog("Updating kubeconfig with new tokens")
			if cfg.Auth.Mode == "oidc" {
				oidcConfig := &kubeconfig.OIDCConfig{
					IssuerURL:    cfg.Keycloak.IssuerURL,
					ClientID:     cfg.Keycloak.ClientID,
					IDToken:      newToken.IDToken,
					RefreshToken: newToken.RefreshToken,
				}

				if err := kubeconfig.ConfigureOIDCUser(kubeconfigPath, userName, oidcConfig); err != nil {
					return fmt.Errorf("failed to update kubeconfig: %w", err)
				}
			} else {
				if err := kubeconfig.InjectBearerToken(kubeconfigPath, userName, newToken.AccessToken); err != nil {
					return fmt.Errorf("failed to update kubeconfig: %w", err)
				}
			}

			fmt.Println("✓ Kubeconfig updated")
			fmt.Printf("New expiry: %s\n", newToken.ExpiresAt.Format(time.RFC3339))

			return nil
		},
	}
}
