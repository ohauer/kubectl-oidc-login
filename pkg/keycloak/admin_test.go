package keycloak

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClient(t *testing.T) {
	client := NewClient("https://keycloak.example.com")

	if client == nil {
		t.Fatal("NewClient returned nil")
	}

	if client.baseURL != "https://keycloak.example.com" {
		t.Errorf("expected baseURL https://keycloak.example.com, got %s", client.baseURL)
	}
}

func TestAuthenticate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/realms/master/protocol/openid-connect/token" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"access_token": "test-token-12345",
		})
	}))
	defer server.Close()

	client := NewClient(server.URL)
	err := client.Authenticate("master", "admin", "admin")

	if err != nil {
		t.Fatalf("Authenticate failed: %v", err)
	}

	if client.token != "test-token-12345" {
		t.Errorf("expected token test-token-12345, got %s", client.token)
	}
}

func TestAuthenticate_Failure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"invalid_grant"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL)
	err := client.Authenticate("master", "admin", "wrong-password")

	if err == nil {
		t.Error("expected error for invalid credentials, got nil")
	}
}

func TestCreateRealm(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/admin/realms" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}

		authHeader := r.Header.Get("Authorization")
		if authHeader != "Bearer test-token" {
			t.Errorf("expected Authorization header 'Bearer test-token', got '%s'", authHeader)
		}

		var realm map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&realm); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}

		if realm["realm"] != "kubernetes" {
			t.Errorf("expected realm 'kubernetes', got '%v'", realm["realm"])
		}

		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.token = "test-token"

	err := client.CreateRealm("kubernetes", "Kubernetes Authentication")
	if err != nil {
		t.Fatalf("CreateRealm failed: %v", err)
	}
}

func TestCreateClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/admin/realms/kubernetes/clients" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		var client map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&client); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}

		if client["clientId"] != "kubectl-oidc" {
			t.Errorf("expected clientId 'kubectl-oidc', got '%v'", client["clientId"])
		}

		if client["publicClient"] != true {
			t.Error("expected publicClient to be true")
		}

		attrs, ok := client["attributes"].(map[string]interface{})
		if !ok {
			t.Fatal("attributes not found or wrong type")
		}

		if attrs["oauth2.device.authorization.grant.enabled"] != "true" {
			t.Error("device flow not enabled")
		}

		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.token = "test-token"

	err := client.CreateClient("kubernetes", "kubectl-oidc", "kubectl OIDC Login")
	if err != nil {
		t.Fatalf("CreateClient failed: %v", err)
	}
}

func TestCreateUser(t *testing.T) {
	var serverURL string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/admin/realms/kubernetes/users" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		var user map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}

		if user["username"] != "testuser" {
			t.Errorf("expected username 'testuser', got '%v'", user["username"])
		}

		w.Header().Set("Location", serverURL+"/admin/realms/kubernetes/users/12345678-1234-1234-1234-123456789abc")
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()
	serverURL = server.URL

	client := NewClient(server.URL)
	client.token = "test-token"

	userID, err := client.CreateUser("kubernetes", "testuser", "test@example.com", "Test", "User")
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	if userID != "12345678-1234-1234-1234-123456789abc" {
		t.Errorf("expected userID '12345678-1234-1234-1234-123456789abc', got '%s'", userID)
	}
}

func TestSetUserPassword(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expectedPath := "/admin/realms/kubernetes/users/user-123/reset-password"
		if r.URL.Path != expectedPath {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		if r.Method != "PUT" {
			t.Errorf("expected PUT, got %s", r.Method)
		}

		var credential map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&credential); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}

		if credential["value"] != "testpassword" {
			t.Errorf("expected password 'testpassword', got '%v'", credential["value"])
		}

		if credential["temporary"] != false {
			t.Error("expected temporary to be false")
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.token = "test-token"

	err := client.SetUserPassword("kubernetes", "user-123", "testpassword", false)
	if err != nil {
		t.Fatalf("SetUserPassword failed: %v", err)
	}
}
