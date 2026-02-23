package auth

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const tokensFile = ".tokens.json" //nolint:gosec // not a credential, just a filename

// ErrNoTokens is returned when no saved token file exists on disk.
var ErrNoTokens = errors.New("no saved tokens")

// Tokens holds the OAuth access and refresh token pair.
type Tokens struct {
	AccessToken  string `json:"access_token"`  //nolint:gosec // token storage struct
	RefreshToken string `json:"refresh_token"` //nolint:gosec // token storage struct
}

// LoadTokens reads saved tokens from disk. Returns ErrNoTokens if the file does not exist.
func LoadTokens() (*Tokens, error) {
	data, err := os.ReadFile(tokensFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNoTokens
		}
		return nil, fmt.Errorf("read tokens: %w", err)
	}
	var t Tokens
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, fmt.Errorf("parse tokens: %w", err)
	}
	return &t, nil
}

// SaveTokens writes the token pair to disk with restrictive permissions (0o600).
func SaveTokens(t *Tokens) error {
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal tokens: %w", err)
	}
	if err := os.WriteFile(tokensFile, data, 0o600); err != nil {
		return fmt.Errorf("write tokens: %w", err)
	}
	return nil
}

// DeleteTokens removes the stored token file. No error if it doesn't exist.
func DeleteTokens() error {
	err := os.Remove(tokensFile)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("delete tokens: %w", err)
	}
	return nil
}

// RandomState generates a 32-char hex string for OAuth CSRF protection.
func RandomState() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand failed: " + err.Error())
	}
	return hex.EncodeToString(b)
}
