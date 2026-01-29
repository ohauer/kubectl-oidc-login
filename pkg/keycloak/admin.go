/*
Package keycloak provides a client for Keycloak Admin REST API.

Purpose: Automates Keycloak configuration for kubectl-oidc-login including
         realm creation, client setup, user management, and role assignment.
*/

package keycloak

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client represents a Keycloak Admin API client
type Client struct {
	baseURL    string
	httpClient *http.Client
	token      string
}

// NewClient creates a new Keycloak Admin API client
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Authenticate obtains an admin access token
func (c *Client) Authenticate(realm, username, password string) error {
	tokenURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", c.baseURL, realm)

	data := fmt.Sprintf("client_id=admin-cli&username=%s&password=%s&grant_type=password",
		username, password)

	resp, err := c.httpClient.Post(tokenURL, "application/x-www-form-urlencoded",
		bytes.NewBufferString(data))
	if err != nil {
		return fmt.Errorf("authentication request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("authentication failed (status %d): %s", resp.StatusCode, string(body))
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return fmt.Errorf("failed to decode token response: %w", err)
	}

	c.token = tokenResp.AccessToken
	return nil
}

// CreateRealm creates a new realm
func (c *Client) CreateRealm(name, displayName string) error {
	url := fmt.Sprintf("%s/admin/realms", c.baseURL)

	realm := map[string]interface{}{
		"realm":       name,
		"displayName": displayName,
		"enabled":     true,
	}

	return c.doRequest("POST", url, realm, http.StatusCreated)
}

// CreateClient creates and configures a client with device flow
func (c *Client) CreateClient(realm, clientID, name string) error {
	url := fmt.Sprintf("%s/admin/realms/%s/clients", c.baseURL, realm)

	client := map[string]interface{}{
		"clientId":                clientID,
		"name":                    name,
		"enabled":                 true,
		"publicClient":            true,
		"protocol":                "openid-connect",
		"standardFlowEnabled":     false,
		"implicitFlowEnabled":     false,
		"directAccessGrantsEnabled": false,
		"serviceAccountsEnabled":  false,
		"attributes": map[string]string{
			"oauth2.device.authorization.grant.enabled": "true",
		},
	}

	return c.doRequest("POST", url, client, http.StatusCreated)
}

// CreateUser creates a new user
func (c *Client) CreateUser(realm, username, email, firstName, lastName string) (string, error) {
	url := fmt.Sprintf("%s/admin/realms/%s/users", c.baseURL, realm)

	user := map[string]interface{}{
		"username":      username,
		"email":         email,
		"firstName":     firstName,
		"lastName":      lastName,
		"enabled":       true,
		"emailVerified": true,
	}

	resp, err := c.doRequestWithResponse("POST", url, user, http.StatusCreated)
	if err != nil {
		return "", err
	}

	// Extract user ID from Location header
	location := resp.Header.Get("Location")
	if location == "" {
		return "", fmt.Errorf("no Location header in response")
	}

	// Location format: .../users/{user-id}
	userID := location[len(location)-36:] // UUID is 36 characters
	return userID, nil
}

// SetUserPassword sets a user's password
func (c *Client) SetUserPassword(realm, userID, password string, temporary bool) error {
	url := fmt.Sprintf("%s/admin/realms/%s/users/%s/reset-password", c.baseURL, realm, userID)

	credential := map[string]interface{}{
		"type":      "password",
		"value":     password,
		"temporary": temporary,
	}

	return c.doRequest("PUT", url, credential, http.StatusNoContent)
}

// AssignRole assigns a realm role to a user
func (c *Client) AssignRole(realm, userID, roleName string) error {
	// First, get the role
	roleURL := fmt.Sprintf("%s/admin/realms/%s/roles/%s", c.baseURL, realm, roleName)

	req, err := http.NewRequest("GET", roleURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to get role: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to get role (status %d): %s", resp.StatusCode, string(body))
	}

	var role map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&role); err != nil {
		return fmt.Errorf("failed to decode role: %w", err)
	}

	// Assign the role to the user
	assignURL := fmt.Sprintf("%s/admin/realms/%s/users/%s/role-mappings/realm", c.baseURL, realm, userID)
	roles := []map[string]interface{}{role}

	return c.doRequest("POST", assignURL, roles, http.StatusNoContent)
}

// doRequest performs an HTTP request and checks the status code
func (c *Client) doRequest(method, url string, body interface{}, expectedStatus int) error {
	_, err := c.doRequestWithResponse(method, url, body, expectedStatus)
	return err
}

// doRequestWithResponse performs an HTTP request and returns the response
func (c *Client) doRequestWithResponse(method, url string, body interface{}, expectedStatus int) (*http.Response, error) {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode != expectedStatus {
		defer resp.Body.Close()
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d (expected %d): %s",
			resp.StatusCode, expectedStatus, string(bodyBytes))
	}

	return resp, nil
}
