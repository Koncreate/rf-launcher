// Package backend is the launcher's thin HTTP client to the entitlement
// backend (spec §23). The backend only handles authentication and
// entitlement (§25); all large assets come from the CDN/S3.
//
// Every request carries the Clerk JWT (§6, §21). Download URLs are
// short-lived signed URLs (§21).
package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"rf-launcher/internal/channels"
)

// StatusResponse is GET /launcher/status (§23).
type StatusResponse struct {
	Authenticated bool     `json:"authenticated"`
	OwnedProducts []string `json:"owned_products"`
	Subscription  string   `json:"subscription"`
	LatestVersion string   `json:"latest_version"`
	Channel       string   `json:"release_channel"`
}

// DownloadURLResponse is POST /launcher/download-url (§23).
type DownloadURLResponse struct {
	URL    string `json:"url"`
	Expiry int64  `json:"expiry"` // unix seconds
}

// Options configures the backend client.
type Options struct {
	BaseURL string
	Timeout time.Duration
}

// Client talks to the entitlement backend.
type Client struct {
	base string
	http *http.Client
}

// New creates a backend client.
func New(o Options) *Client {
	t := o.Timeout
	if t <= 0 {
		t = 30 * time.Second
	}
	return &Client{base: o.BaseURL, http: &http.Client{Timeout: t}}
}

// Status fetches launcher status using the supplied bearer token (Clerk JWT).
func (c *Client) Status(ctx context.Context, token string) (StatusResponse, error) {
	var out StatusResponse
	err := c.get(ctx, token, "/launcher/status", &out)
	return out, err
}

// Manifest fetches the manifest for a channel (§23 GET /launcher/manifest).
// It also returns a detached Ed25519 signature (base64) from the
// X-Manifest-Signature header, if the backend provides one (§21).
func (c *Client) Manifest(ctx context.Context, token string, ch channels.Channel) (raw []byte, sig string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.base+"/launcher/manifest?channel="+ch.String(), nil)
	if err != nil {
		return nil, "", fmt.Errorf("build request: %w", err)
	}
	c.auth(req, token)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("manifest request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("manifest status %d", resp.StatusCode)
	}
	data, rerr := io.ReadAll(resp.Body)
	if rerr != nil {
		return nil, "", fmt.Errorf("read manifest: %w", rerr)
	}
	return data, resp.Header.Get("X-Manifest-Signature"), nil
}

// DownloadURL requests a temporary signed S3 URL for a file (§23).
func (c *Client) DownloadURL(ctx context.Context, token, path string, ch channels.Channel) (DownloadURLResponse, error) {
	body, _ := json.Marshal(map[string]string{"path": path, "channel": ch.String()})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.base+"/launcher/download-url", bytes.NewReader(body))
	if err != nil {
		return DownloadURLResponse{}, fmt.Errorf("build request: %w", err)
	}
	c.auth(req, token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return DownloadURLResponse{}, fmt.Errorf("download-url request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return DownloadURLResponse{}, fmt.Errorf("download-url status %d", resp.StatusCode)
	}
	var out DownloadURLResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return DownloadURLResponse{}, fmt.Errorf("decode download-url: %w", err)
	}
	return out, nil
}

// Telemetry sends optional telemetry (§23 POST /launcher/telemetry).
func (c *Client) Telemetry(ctx context.Context, token string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal telemetry: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.base+"/launcher/telemetry", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	c.auth(req, token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("telemetry request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("telemetry status %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) get(ctx context.Context, token, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	c.auth(req, token)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("request %s: %w", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s status %d", path, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) auth(req *http.Request, token string) {
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
}
