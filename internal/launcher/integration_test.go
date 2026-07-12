//go:build integration

package launcher

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"rf-launcher/internal/auth"
	"rf-launcher/internal/channels"
	"rf-launcher/internal/manifest"
	"rf-launcher/internal/objectstore"
)

// httpMockStore implements ObjectStore with HTTP mock server URLs
type httpMockStore struct {
	bucket  string
	files   map[string][]byte
	fileSrv string
}

func (m *httpMockStore) Bucket() string { return m.bucket }
func (m *httpMockStore) PresignGetURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	return m.fileSrv + "/file/" + key, nil
}
func (m *httpMockStore) PutObject(ctx context.Context, key string, r io.Reader, size int64) error {
	data, _ := io.ReadAll(r)
	m.files[key] = data
	return nil
}

// TestLauncher_MockBackend tests full launcher flow without Docker (pure HTTP mock)
func TestLauncher_MockBackend(t *testing.T) {
	ctx := context.Background()
	tmp, err := os.MkdirTemp("", "rf-launcher-mock")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmp)

	// Create test files
	testFiles := []manifest.FileEntry{
		{Path: "Game.exe", Size: 1024 * 100, SHA256: ""},
		{Path: "README.txt", Size: 12, SHA256: ""},
	}

	testData := make(map[string][]byte)
	for i := range testFiles {
		data := make([]byte, testFiles[i].Size)
		if _, err := io.ReadFull(rand.Reader, data); err != nil {
			t.Fatal(err)
		}
		h := sha256.Sum256(data)
		testFiles[i].SHA256 = hex.EncodeToString(h[:])
		testData[testFiles[i].Path] = data
	}

	// Create manifest
	m := manifest.Manifest{Version: "1.0.0", Channel: "stable", Files: testFiles}
	mData, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	sig, pubKey, err := signManifest(mData)
	if err != nil {
		t.Fatal(err)
	}

	// Store files with object keys
	files := make(map[string][]byte)
	for _, f := range testFiles {
		files[objectstore.ObjectKey("stable", f.Path)] = testData[f.Path]
	}

	// File server handler
	fileSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Path[len("/file/"):]
		data, ok := files[key]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Length", int64ToStr(int64(len(data))))
		w.Write(data)
	}))
	defer fileSrv.Close()

	store := &httpMockStore{bucket: "test-bucket", files: files, fileSrv: fileSrv.URL}
	backendSrv := httptest.NewServer(createBackendHandler(mData, sig, store))
	defer backendSrv.Close()

	// Setup launcher
	installPath := filepath.Join(tmp, "install")
	if err := os.MkdirAll(installPath, 0o755); err != nil {
		t.Fatal(err)
	}

	pubKeyPath := filepath.Join(tmp, "public.key")
	if err := os.WriteFile(pubKeyPath, []byte(manifest.EncodePublicKey(pubKey)), 0o644); err != nil {
		t.Fatal(err)
	}

	svc, err := New(Options{
		ConfigPath:     filepath.Join(tmp, "config.json"),
		StorePath:      filepath.Join(tmp, "launcher.db"),
		BackendURL:     backendSrv.URL,
		ManifestPubKey: pubKeyPath,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()

	if err := svc.SetSession("test-token", 3600, auth.ProviderEmail); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetChannel(channels.Stable); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetInstallPath(installPath); err != nil {
		t.Fatal(err)
	}

	// Test Plan
	t.Run("Plan", func(t *testing.T) {
		plan, err := svc.Plan(ctx)
		if err != nil {
			t.Fatalf("plan failed: %v", err)
		}
		if len(plan.Files) != len(testFiles) {
			t.Fatalf("expected %d files, got %d", len(testFiles), len(plan.Files))
		}
	})

	// Test Apply
	t.Run("Apply", func(t *testing.T) {
		plan, _ := svc.Plan(ctx)
		if err := svc.Apply(ctx, plan); err != nil {
			t.Fatalf("apply failed: %v", err)
		}
	})

	// Test Repair
	t.Run("RepairAfterTamper", func(t *testing.T) {
		corruptPath := filepath.Join(installPath, "README.txt")
		if err := os.WriteFile(corruptPath, []byte("corrupted"), 0o644); err != nil {
			t.Fatal(err)
		}

		_, err := svc.Repair(ctx)
		if err != nil {
			t.Fatalf("repair failed: %v", err)
		}
		got, _ := os.ReadFile(corruptPath)
		if string(got) == "corrupted" {
			t.Error("repair did not fix corrupted file")
		}
	})
}

func int64ToStr(n int64) string {
	if n == 0 {
		return "0"
	}
	var neg bool
	if n < 0 {
		neg = true
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte(n%10) + '0'
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func signManifest(data []byte) ([]byte, ed25519.PublicKey, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	return ed25519.Sign(priv, data), pub, nil
}

func createBackendHandler(mData []byte, sig []byte, store *httpMockStore) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/launcher/status":
			json.NewEncoder(w).Encode(map[string]any{
				"authenticated":   true,
				"owned_products":  []string{"game"},
				"subscription":    "active",
				"latest_version":  "1.0.0",
				"release_channel": "stable",
			})
		case "/launcher/manifest":
			w.Header().Set("X-Manifest-Signature", base64.StdEncoding.EncodeToString(sig))
			w.Header().Set("Content-Type", "application/json")
			w.Write(mData)
		case "/launcher/download-url":
			var body struct{ Path, Channel string }
			json.NewDecoder(r.Body).Decode(&body)
			key := objectstore.ObjectKey(body.Channel, body.Path)
			url, _ := store.PresignGetURL(r.Context(), key, time.Hour)
			json.NewEncoder(w).Encode(map[string]any{"url": url})
		default:
			http.NotFound(w, r)
		}
	})
}