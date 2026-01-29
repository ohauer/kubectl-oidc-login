/*
Package deviceflow implements OAuth 2.0 Device Authorization Grant (RFC 8628)
for Keycloak authentication.

Purpose: Provides device flow authentication for headless systems where users
         complete authentication in a browser on a different device.
*/

package deviceflow

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/oauth2"
)

// Client handles device authorization flow
type Client struct {
	config *oauth2.Config
}

// DeviceAuthResponse contains the response from device authorization request
type DeviceAuthResponse struct {
	DeviceCode              string
	UserCode                string
	VerificationURI         string
	VerificationURIComplete string
	ExpiresIn               int
	Interval                int
}

// TokenResponse contains the tokens received after successful authentication
type TokenResponse struct {
	AccessToken  string
	RefreshToken string
	IDToken      string
	ExpiresIn    int
	TokenType    string
}

// NewClient creates a new device flow client
func NewClient(issuerURL, clientID string) *Client {
	return &Client{
		config: &oauth2.Config{
			ClientID: clientID,
			Endpoint: oauth2.Endpoint{
				AuthURL:       issuerURL + "/protocol/openid-connect/auth",
				TokenURL:      issuerURL + "/protocol/openid-connect/token",
				DeviceAuthURL: issuerURL + "/protocol/openid-connect/auth/device",
			},
			Scopes: []string{"openid", "profile", "email"},
		},
	}
}

// RequestDeviceCode initiates the device authorization flow
func (c *Client) RequestDeviceCode(ctx context.Context) (*DeviceAuthResponse, error) {
	authResp, err := c.config.DeviceAuth(ctx)
	if err != nil {
		return nil, fmt.Errorf("device authorization request failed: %w", err)
	}

	return &DeviceAuthResponse{
		DeviceCode:              authResp.DeviceCode,
		UserCode:                authResp.UserCode,
		VerificationURI:         authResp.VerificationURI,
		VerificationURIComplete: authResp.VerificationURIComplete,
		ExpiresIn:               int(authResp.Expiry.Sub(time.Now()).Seconds()),
		Interval:                int(authResp.Interval),
	}, nil
}

// PollForToken polls the token endpoint until user completes authentication
func (c *Client) PollForToken(ctx context.Context, deviceCode string) (*TokenResponse, error) {
	token, err := c.config.DeviceAccessToken(ctx, &oauth2.DeviceAuthResponse{
		DeviceCode: deviceCode,
	})
	if err != nil {
		return nil, fmt.Errorf("token polling failed: %w", err)
	}

	idToken, _ := token.Extra("id_token").(string)

	return &TokenResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		IDToken:      idToken,
		ExpiresIn:    int(time.Until(token.Expiry).Seconds()),
		TokenType:    token.TokenType,
	}, nil
}

// DisplayUserInstructions formats and returns user instructions for authentication
func DisplayUserInstructions(resp *DeviceAuthResponse) string {
	expiresMin := resp.ExpiresIn / 60
	return fmt.Sprintf(`
Authentication Required
=======================

Please visit the following URL in your browser:

    %s

And enter this code:

    %s

Waiting for authentication... (expires in %d minutes)
`, resp.VerificationURI, resp.UserCode, expiresMin)
}
