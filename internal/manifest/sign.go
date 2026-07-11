// Package manifest: Ed25519 signed-manifest support (spec §21, future work).
//
// Manifests may be signed with an Ed25519 private key. The launcher verifies
// the signature with the configured public key before trusting any file list.
// SHA256 still verifies individual files (§14); Ed25519 verifies the manifest
// itself.
package manifest

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
)

// Sign returns a detached Ed25519 signature over the manifest's canonical
// JSON encoding.
func Sign(private ed25519.PrivateKey, m Manifest) ([]byte, error) {
	if private == nil {
		return nil, fmt.Errorf("missing private key")
	}
	doc, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("marshal manifest: %w", err)
	}
	return ed25519.Sign(private, doc), nil
}

// Verify checks a detached Ed25519 signature over the manifest.
func Verify(public ed25519.PublicKey, m Manifest, sig []byte) bool {
	if public == nil || len(sig) != ed25519.SignatureSize {
		return false
	}
	doc, err := json.Marshal(m)
	if err != nil {
		return false
	}
	return ed25519.Verify(public, doc, sig)
}

// EncodePublicKey renders a public key as base64 for storage in a .pub file.
func EncodePublicKey(public ed25519.PublicKey) string {
	return base64.StdEncoding.EncodeToString(public)
}

// DecodePublicKey parses a base64-encoded Ed25519 public key.
func DecodePublicKey(s string) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("decode public key: %w", err)
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("bad public key size %d", len(raw))
	}
	return ed25519.PublicKey(raw), nil
}
