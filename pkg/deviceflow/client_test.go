package deviceflow

import (
	"context"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	issuerURL := "https://keycloak.example.com/realms/kubernetes"
	clientID := "kubectl-oidc"

	client := NewClient(issuerURL, clientID)

	if client == nil {
		t.Fatal("NewClient returned nil")
	}

	if client.config.ClientID != clientID {
		t.Errorf("expected ClientID %s, got %s", clientID, client.config.ClientID)
	}

	expectedDeviceAuthURL := issuerURL + "/protocol/openid-connect/auth/device"
	if client.config.Endpoint.DeviceAuthURL != expectedDeviceAuthURL {
		t.Errorf("expected DeviceAuthURL %s, got %s", expectedDeviceAuthURL, client.config.Endpoint.DeviceAuthURL)
	}
}

func TestDisplayUserInstructions(t *testing.T) {
	resp := &DeviceAuthResponse{
		DeviceCode:      "test-device-code",
		UserCode:        "ABCD-EFGH",
		VerificationURI: "https://keycloak.example.com/realms/kubernetes/device",
		ExpiresIn:       600,
		Interval:        5,
	}

	instructions := DisplayUserInstructions(resp)

	if instructions == "" {
		t.Fatal("DisplayUserInstructions returned empty string")
	}

	// Check that instructions contain key elements
	if !contains(instructions, resp.VerificationURI) {
		t.Errorf("instructions missing verification URI")
	}

	if !contains(instructions, resp.UserCode) {
		t.Errorf("instructions missing user code")
	}

	if !contains(instructions, "10 minutes") {
		t.Errorf("instructions missing expiration time")
	}
}

func TestRequestDeviceCode_InvalidURL(t *testing.T) {
	client := NewClient("http://invalid-url", "test-client")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := client.RequestDeviceCode(ctx)
	if err == nil {
		t.Error("expected error for invalid URL, got nil")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
