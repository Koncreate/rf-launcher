// Package auth manages the local Clerk session (spec §6, §18). The launcher
// does not implement auth itself; Clerk issues a JWT and the launcher stores
// only the token + expiry locally (never passwords, §18).
//
// This is a scaffold: the real OAuth/passkey flows happen in the webview via
// Clerk JS; the native side only persists and refreshes the resulting JWT.
package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Provider enumerates supported login methods (spec §6).
type Provider string

const (
	ProviderEmail   Provider = "email"
	ProviderGoogle  Provider = "google"
	ProviderDiscord Provider = "discord"
	ProviderSteam   Provider = "steam" // future
	ProviderPasskey Provider = "passkey"
)

// Session is the persisted local session metadata.
type Session struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	Provider  Provider  `json:"provider"`
	UserID    string    `json:"user_id,omitempty"`
}

// Expired reports whether the session token is past its expiry (with slack).
func (s Session) Expired() bool {
	if s.Token == "" {
		return true
	}
	return time.Now().After(s.ExpiresAt.Add(-time.Minute))
}

// ClerkVerifyURL is the endpoint used to verify/refresh a JWT. In a real
// deployment this is your backend proxy (§23) or Clerk's JWKS endpoint.
type Verifier struct {
	URL    string
	Client *http.Client
}

// NewVerifier builds a verifier for the given introspection/refresh URL.
func NewVerifier(url string) *Verifier {
	return &Verifier{URL: url, Client: &http.Client{Timeout: 15 * time.Second}}
}

// refreshResp is the expected JSON from the token refresh endpoint.
type refreshResp struct {
	Token     string `json:"token"`
	ExpiresIn int64  `json:"expires_in"` // seconds
	UserID    string `json:"user_id"`
}

// Refresh exchanges the current token for a fresh one. Returns an updated
// Session or an error if the refresh fails (caller should force re-login).
func (v *Verifier) Refresh(ctx context.Context, s Session) (Session, error) {
	if v.URL == "" {
		// No backend verifier configured: cannot refresh, keep as-is.
		return s, fmt.Errorf("no verifier configured")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.URL, nil)
	if err != nil {
		return s, fmt.Errorf("build refresh: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+s.Token)
	resp, err := v.Client.Do(req)
	if err != nil {
		return s, fmt.Errorf("refresh: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return s, fmt.Errorf("refresh status %d", resp.StatusCode)
	}
	var rr refreshResp
	if err := json.NewDecoder(resp.Body).Decode(&rr); err != nil {
		return s, fmt.Errorf("decode refresh: %w", err)
	}
	s.Token = rr.Token
	s.UserID = rr.UserID
	s.ExpiresAt = time.Now().Add(time.Duration(rr.ExpiresIn) * time.Second)
	return s, nil
}
