/*
Package token provides secure token cache management for OAuth2 tokens.

Purpose: Manages token lifecycle including storage, validation, and refresh
         with secure file permissions (0600) to protect sensitive credentials.
*/

package token

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/oauth2"
)

// Cache manages OAuth2 token storage and refresh
type Cache struct {
	path   string
	config *oauth2.Config
}

// CachedToken represents stored token data
type CachedToken struct {
	AccessToken      string    `json:"access_token"`
	RefreshToken     string    `json:"refresh_token"`
	IDToken          string    `json:"id_token"`
	TokenType        string    `json:"token_type"`
	ExpiresAt        time.Time `json:"expires_at"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at,omitempty"`
}

// NewCache creates a new token cache
func NewCache(cachePath string, config *oauth2.Config) *Cache {
	return &Cache{
		path:   cachePath,
		config: config,
	}
}

// Save writes tokens to cache file with secure permissions (0600)
func (c *Cache) Save(token *CachedToken) error {
	dir := filepath.Dir(c.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create cache directory: %w", err)
	}

	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal token: %w", err)
	}

	if err := os.WriteFile(c.path, data, 0600); err != nil {
		return fmt.Errorf("failed to write token cache: %w", err)
	}

	return nil
}

// Load reads tokens from cache file
func (c *Cache) Load() (*CachedToken, error) {
	data, err := os.ReadFile(c.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("token cache not found: %w", err)
		}
		return nil, fmt.Errorf("failed to read token cache: %w", err)
	}

	var token CachedToken
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, fmt.Errorf("failed to unmarshal token: %w", err)
	}

	return &token, nil
}

// IsValid checks if the cached token is still valid
func (c *Cache) IsValid(token *CachedToken) bool {
	if token == nil {
		return false
	}

	// Consider token invalid if it expires in less than 5 minutes
	return time.Until(token.ExpiresAt) > 5*time.Minute
}

// Refresh obtains new tokens using the refresh token
func (c *Cache) Refresh(ctx context.Context, refreshToken string) (*CachedToken, error) {
	if c.config == nil {
		return nil, fmt.Errorf("oauth2 config not set")
	}

	tokenSource := c.config.TokenSource(ctx, &oauth2.Token{
		RefreshToken: refreshToken,
	})

	newToken, err := tokenSource.Token()
	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}

	idToken, _ := newToken.Extra("id_token").(string)

	cached := &CachedToken{
		AccessToken:  newToken.AccessToken,
		RefreshToken: newToken.RefreshToken,
		IDToken:      idToken,
		TokenType:    newToken.TokenType,
		ExpiresAt:    newToken.Expiry,
	}

	return cached, nil
}

// Clear removes the token cache file
func (c *Cache) Clear() error {
	if err := os.Remove(c.path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to clear token cache: %w", err)
	}
	return nil
}

// GetOrRefresh loads cached token and refreshes if needed
func (c *Cache) GetOrRefresh(ctx context.Context, autoRefresh bool) (*CachedToken, error) {
	token, err := c.Load()
	if err != nil {
		return nil, err
	}

	if c.IsValid(token) {
		return token, nil
	}

	if !autoRefresh {
		return nil, fmt.Errorf("token expired and auto-refresh disabled")
	}

	refreshed, err := c.Refresh(ctx, token.RefreshToken)
	if err != nil {
		return nil, err
	}

	if err := c.Save(refreshed); err != nil {
		return nil, fmt.Errorf("failed to save refreshed token: %w", err)
	}

	return refreshed, nil
}
