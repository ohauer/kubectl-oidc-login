/*
Device Flow Example

Purpose: Demonstrates device authorization flow with Keycloak.
         This is a standalone test program to verify device flow implementation.

Usage:
    go run test/deviceflow_example.go \
      -issuer https://keycloak.example.com/realms/kubernetes \
      -client-id kubectl-oidc
*/

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ohauer/kubectl-oidc-login/pkg/deviceflow"
)

func main() {
	issuerURL := flag.String("issuer", "", "Keycloak issuer URL (e.g., https://keycloak.example.com/realms/kubernetes)")
	clientID := flag.String("client-id", "kubectl-oidc", "OAuth2 client ID")
	timeout := flag.Duration("timeout", 10*time.Minute, "Authentication timeout")
	flag.Parse()

	if *issuerURL == "" {
		fmt.Println("Error: -issuer is required")
		flag.Usage()
		os.Exit(1)
	}

	fmt.Printf("Device Flow Example\n")
	fmt.Printf("===================\n\n")
	fmt.Printf("Issuer URL: %s\n", *issuerURL)
	fmt.Printf("Client ID:  %s\n\n", *clientID)

	client := deviceflow.NewClient(*issuerURL, *clientID)

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	fmt.Println("Step 1: Requesting device code...")
	authResp, err := client.RequestDeviceCode(ctx)
	if err != nil {
		log.Fatalf("Failed to request device code: %v", err)
	}

	fmt.Println("✓ Device code received")
	fmt.Printf("\nStep 2: User authentication required\n")
	fmt.Println(deviceflow.DisplayUserInstructions(authResp))

	fmt.Println("Step 3: Polling for token...")
	tokenResp, err := client.PollForToken(ctx, authResp.DeviceCode)
	if err != nil {
		log.Fatalf("Failed to get token: %v", err)
	}

	fmt.Println("\n✓ Authentication successful!")
	fmt.Printf("\nToken Response:\n")
	fmt.Printf("  Access Token:  %s...\n", truncate(tokenResp.AccessToken, 50))
	fmt.Printf("  Refresh Token: %s...\n", truncate(tokenResp.RefreshToken, 50))
	fmt.Printf("  ID Token:      %s...\n", truncate(tokenResp.IDToken, 50))
	fmt.Printf("  Token Type:    %s\n", tokenResp.TokenType)
	fmt.Printf("  Expires In:    %d seconds\n", tokenResp.ExpiresIn)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}
