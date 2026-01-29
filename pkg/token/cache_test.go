package token

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestNewCache(t *testing.T) {
	cachePath := "/tmp/test-token-cache"
	config := &oauth2.Config{ClientID: "test"}

	cache := NewCache(cachePath, config)

	if cache == nil {
		t.Fatal("NewCache returned nil")
	}

	if cache.path != cachePath {
		t.Errorf("expected path %s, got %s", cachePath, cache.path)
	}
}

func TestSaveAndLoad(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "token-cache.json")
	cache := NewCache(cachePath, nil)

	token := &CachedToken{
		AccessToken:  "test-access-token",
		RefreshToken: "test-refresh-token",
		IDToken:      "test-id-token",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(1 * time.Hour),
	}

	// Test Save
	if err := cache.Save(token); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Verify file permissions
	info, err := os.Stat(cachePath)
	if err != nil {
		t.Fatalf("failed to stat cache file: %v", err)
	}

	perm := info.Mode().Perm()
	if perm != 0600 {
		t.Errorf("expected file permissions 0600, got %o", perm)
	}

	// Test Load
	loaded, err := cache.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if loaded.AccessToken != token.AccessToken {
		t.Errorf("expected AccessToken %s, got %s", token.AccessToken, loaded.AccessToken)
	}

	if loaded.RefreshToken != token.RefreshToken {
		t.Errorf("expected RefreshToken %s, got %s", token.RefreshToken, loaded.RefreshToken)
	}

	if loaded.IDToken != token.IDToken {
		t.Errorf("expected IDToken %s, got %s", token.IDToken, loaded.IDToken)
	}
}

func TestLoadNonExistent(t *testing.T) {
	cache := NewCache("/tmp/non-existent-cache.json", nil)

	_, err := cache.Load()
	if err == nil {
		t.Error("expected error for non-existent cache, got nil")
	}
}

func TestIsValid(t *testing.T) {
	cache := NewCache("/tmp/test-cache", nil)

	tests := []struct {
		name     string
		token    *CachedToken
		expected bool
	}{
		{
			name:     "nil token",
			token:    nil,
			expected: false,
		},
		{
			name: "expired token",
			token: &CachedToken{
				ExpiresAt: time.Now().Add(-1 * time.Hour),
			},
			expected: false,
		},
		{
			name: "token expiring soon (4 minutes)",
			token: &CachedToken{
				ExpiresAt: time.Now().Add(4 * time.Minute),
			},
			expected: false,
		},
		{
			name: "valid token (10 minutes)",
			token: &CachedToken{
				ExpiresAt: time.Now().Add(10 * time.Minute),
			},
			expected: true,
		},
		{
			name: "valid token (1 hour)",
			token: &CachedToken{
				ExpiresAt: time.Now().Add(1 * time.Hour),
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cache.IsValid(tt.token)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestClear(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "token-cache.json")
	cache := NewCache(cachePath, nil)

	token := &CachedToken{
		AccessToken: "test-token",
		ExpiresAt:   time.Now().Add(1 * time.Hour),
	}

	// Save token
	if err := cache.Save(token); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(cachePath); os.IsNotExist(err) {
		t.Fatal("cache file should exist")
	}

	// Clear cache
	if err := cache.Clear(); err != nil {
		t.Fatalf("Clear failed: %v", err)
	}

	// Verify file is removed
	if _, err := os.Stat(cachePath); !os.IsNotExist(err) {
		t.Error("cache file should be removed")
	}

	// Clear non-existent cache should not error
	if err := cache.Clear(); err != nil {
		t.Errorf("Clear on non-existent file should not error: %v", err)
	}
}

func TestRefresh_NoConfig(t *testing.T) {
	cache := NewCache("/tmp/test-cache", nil)
	ctx := context.Background()

	_, err := cache.Refresh(ctx, "test-refresh-token")
	if err == nil {
		t.Error("expected error when config is nil, got nil")
	}
}

func TestGetOrRefresh_NoCache(t *testing.T) {
	cache := NewCache("/tmp/non-existent-cache.json", nil)
	ctx := context.Background()

	_, err := cache.GetOrRefresh(ctx, true)
	if err == nil {
		t.Error("expected error for non-existent cache, got nil")
	}
}

func TestGetOrRefresh_ValidToken(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "token-cache.json")
	cache := NewCache(cachePath, nil)

	token := &CachedToken{
		AccessToken:  "test-access-token",
		RefreshToken: "test-refresh-token",
		ExpiresAt:    time.Now().Add(1 * time.Hour),
	}

	if err := cache.Save(token); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	ctx := context.Background()
	loaded, err := cache.GetOrRefresh(ctx, false)
	if err != nil {
		t.Fatalf("GetOrRefresh failed: %v", err)
	}

	if loaded.AccessToken != token.AccessToken {
		t.Errorf("expected AccessToken %s, got %s", token.AccessToken, loaded.AccessToken)
	}
}

func TestGetOrRefresh_ExpiredNoAutoRefresh(t *testing.T) {
	tmpDir := t.TempDir()
	cachePath := filepath.Join(tmpDir, "token-cache.json")
	cache := NewCache(cachePath, nil)

	token := &CachedToken{
		AccessToken:  "test-access-token",
		RefreshToken: "test-refresh-token",
		ExpiresAt:    time.Now().Add(-1 * time.Hour),
	}

	if err := cache.Save(token); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	ctx := context.Background()
	_, err := cache.GetOrRefresh(ctx, false)
	if err == nil {
		t.Error("expected error for expired token with auto-refresh disabled, got nil")
	}
}
