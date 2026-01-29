/*
setup-keycloak - Keycloak configuration automation tool

Purpose: CLI tool for programmatic configuration of Keycloak realms and clients
         for kubectl-oidc-login authentication. Configures device flow settings,
         creates test users, and validates setup.

Usage:
    setup-keycloak init -u <url> -r <realm> -P <admin-password-file>
    setup-keycloak user -u <url> -r <realm> -P <admin-password-file> --username <user>
    setup-keycloak validate -u <url> -r <realm> -c <client-id>

License: Apache License 2.0
*/

package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/ohauer/kubectl-oidc-login/pkg/keycloak"
	"github.com/spf13/cobra"
)

var (
	Version   = "dev"
	BuildDate = "unknown"
	GitCommit = "unknown"
)

var (
	keycloakURL      string
	realm            string
	adminUser        string
	adminPassword    string
	adminPasswordFile string
	clientID         string
	username         string
	userPassword     string
	userPasswordFile string
	debugMode        bool
)

func main() {
	rootCmd := &cobra.Command{
		Use:     "setup-keycloak",
		Short:   "Keycloak configuration automation tool",
		Long:    "CLI tool for programmatic configuration of Keycloak for kubectl-oidc-login",
		Version: getVersion(),
	}

	rootCmd.PersistentFlags().StringVarP(&keycloakURL, "url", "u", "", "Keycloak base URL (required)")
	rootCmd.PersistentFlags().StringVarP(&realm, "realm", "r", "kubernetes", "Realm name")
	rootCmd.PersistentFlags().StringVar(&adminUser, "admin-user", "admin", "Admin username")
	rootCmd.PersistentFlags().StringVarP(&adminPassword, "admin-password", "p", "", "Admin password (not recommended, use -P)")
	rootCmd.PersistentFlags().StringVarP(&adminPasswordFile, "admin-password-file", "P", "", "Admin password file")
	rootCmd.PersistentFlags().BoolVar(&debugMode, "debug", false, "Enable debug output")

	rootCmd.AddCommand(initCmd())
	rootCmd.AddCommand(userCmd())
	rootCmd.AddCommand(validateCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func getVersion() string {
	if Version == "dev" {
		return fmt.Sprintf("dev (built: %s, commit: %s)", BuildDate, GitCommit)
	}
	return Version
}

func debugLog(format string, args ...interface{}) {
	if debugMode {
		fmt.Fprintf(os.Stderr, "[DEBUG] "+format+"\n", args...)
	}
}

func getAdminPassword() (string, error) {
	if adminPasswordFile != "" {
		debugLog("Reading admin password from file: %s", adminPasswordFile)
		data, err := os.ReadFile(adminPasswordFile)
		if err != nil {
			return "", fmt.Errorf("failed to read password file: %w", err)
		}
		return strings.TrimSpace(string(data)), nil
	}
	if adminPassword != "" {
		return adminPassword, nil
	}
	return "", fmt.Errorf("admin password required (use -p or -P)")
}

func initCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize Keycloak realm and client",
		RunE: func(cmd *cobra.Command, args []string) error {
			if keycloakURL == "" {
				return fmt.Errorf("--url is required")
			}

			password, err := getAdminPassword()
			if err != nil {
				return err
			}

			debugLog("Connecting to Keycloak: %s", keycloakURL)
			client := keycloak.NewClient(keycloakURL)

			fmt.Println("Authenticating...")
			if err := client.Authenticate("master", adminUser, password); err != nil {
				return fmt.Errorf("authentication failed: %w", err)
			}
			debugLog("Authentication successful")

			fmt.Printf("Creating realm: %s\n", realm)
			if err := client.CreateRealm(realm, "Kubernetes Authentication"); err != nil {
				return fmt.Errorf("failed to create realm: %w", err)
			}
			fmt.Println("✓ Realm created")

			fmt.Printf("Creating client: %s\n", clientID)
			if err := client.CreateClient(realm, clientID, "kubectl OIDC Login"); err != nil {
				return fmt.Errorf("failed to create client: %w", err)
			}
			fmt.Println("✓ Client created with device flow enabled")

			fmt.Println("\nSetup complete!")
			fmt.Printf("Realm: %s\n", realm)
			fmt.Printf("Client ID: %s\n", clientID)
			fmt.Printf("Issuer URL: %s/realms/%s\n", keycloakURL, realm)

			return nil
		},
	}

	cmd.Flags().StringVarP(&clientID, "client-id", "c", "kubectl-oidc", "Client ID")

	return cmd
}

func userCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "user",
		Short: "Create a test user",
		RunE: func(cmd *cobra.Command, args []string) error {
			if keycloakURL == "" {
				return fmt.Errorf("--url is required")
			}
			if username == "" {
				return fmt.Errorf("--username is required")
			}

			adminPass, err := getAdminPassword()
			if err != nil {
				return err
			}

			var userPass string
			if userPasswordFile != "" {
				debugLog("Reading user password from file: %s", userPasswordFile)
				data, err := os.ReadFile(userPasswordFile)
				if err != nil {
					return fmt.Errorf("failed to read user password file: %w", err)
				}
				userPass = strings.TrimSpace(string(data))
			} else if userPassword != "" {
				userPass = userPassword
			} else {
				return fmt.Errorf("user password required (use --password or --password-file)")
			}

			debugLog("Connecting to Keycloak: %s", keycloakURL)
			client := keycloak.NewClient(keycloakURL)

			fmt.Println("Authenticating...")
			if err := client.Authenticate("master", adminUser, adminPass); err != nil {
				return fmt.Errorf("authentication failed: %w", err)
			}

			fmt.Printf("Creating user: %s\n", username)
			userID, err := client.CreateUser(realm, username, username+"@example.com", "Test", "User")
			if err != nil {
				return fmt.Errorf("failed to create user: %w", err)
			}
			debugLog("User ID: %s", userID)

			fmt.Println("Setting password...")
			if err := client.SetUserPassword(realm, userID, userPass, false); err != nil {
				return fmt.Errorf("failed to set password: %w", err)
			}

			fmt.Println("✓ User created successfully")
			fmt.Printf("Username: %s\n", username)
			fmt.Printf("Email: %s@example.com\n", username)

			return nil
		},
	}

	cmd.Flags().StringVar(&username, "username", "", "Username (required)")
	cmd.Flags().StringVar(&userPassword, "password", "", "User password (not recommended, use --password-file)")
	cmd.Flags().StringVar(&userPasswordFile, "password-file", "", "User password file")

	return cmd
}

func validateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate Keycloak configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			if keycloakURL == "" {
				return fmt.Errorf("--url is required")
			}

			fmt.Println("Validation")
			fmt.Println("==========")
			fmt.Printf("Keycloak URL: %s\n", keycloakURL)
			fmt.Printf("Realm: %s\n", realm)
			fmt.Printf("Client ID: %s\n", clientID)
			fmt.Printf("Issuer URL: %s/realms/%s\n", keycloakURL, realm)
			fmt.Printf("Device Auth URL: %s/realms/%s/protocol/openid-connect/auth/device\n", keycloakURL, realm)
			fmt.Printf("Token URL: %s/realms/%s/protocol/openid-connect/token\n", keycloakURL, realm)

			fmt.Println("\nTo test device flow, run:")
			fmt.Printf("  curl -X POST %s/realms/%s/protocol/openid-connect/auth/device \\\n", keycloakURL, realm)
			fmt.Printf("    -d 'client_id=%s' \\\n", clientID)
			fmt.Printf("    -d 'scope=openid profile email'\n")

			return nil
		},
	}

	cmd.Flags().StringVarP(&clientID, "client-id", "c", "kubectl-oidc", "Client ID")

	return cmd
}
