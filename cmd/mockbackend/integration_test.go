package main

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"rf-launcher/internal/auth"
	"rf-launcher/internal/channels"
	"rf-launcher/internal/launcher"
	"rf-launcher/internal/objectstore"
	"strings"
	"testing"
	"time"
)

// fakeStore is an in-memory ObjectStore backed by an httptest file server so
// the full download path (presigned URL -> HTTP GET with Range) is exercised
// without a real R2 bucket.
type fakeStore struct {
	srv *httptest.Server
}

func newFakeStore(t *testing.T) *fakeStore {
	t.Helper()
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		full := filepath.Join(devDir, strings.TrimPrefix(r.URL.Path, "/"))
		f, err := os.Open(full)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		fi, err := f.Stat()
		if err != nil {
			http.Error(w, "stat", http.StatusInternalServerError)
			return
		}
		http.ServeContent(w, r, fi.Name(), fi.ModTime(), f)
	})
	return &fakeStore{srv: httptest.NewServer(h)}
}

func (s *fakeStore) Bucket() string { return "mygame" }

func (s *fakeStore) PresignGetURL(_ context.Context, key string, _ time.Duration) (string, error) {
	return s.srv.URL + "/" + key, nil
}

func (s *fakeStore) PutObject(_ context.Context, _ string, _ io.Reader, _ int64) error {
	return nil
}

// ensure fakeStore satisfies the ObjectStore contract
var _ objectstore.ObjectStore = (*fakeStore)(nil)

// TestFullFlow exercises Plan -> Apply -> Plan -> Repair against the mock
// backend with Ed25519 manifest verification enabled (spec §10, §11, §14, §21).
func TestFullFlow(t *testing.T) {
	tmp, err := os.MkdirTemp("", "rf-int")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmp)
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	if err := generate(); err != nil {
		t.Fatalf("generate: %v", err)
	}

	privB, _ := os.ReadFile(filepath.Join(devDir, "ed25519.key"))
	priv, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(string(privB)))

	store := newFakeStore(t)
	defer store.srv.Close()

	srv := httptest.NewServer(handler(ed25519.PrivateKey(priv), store))
	defer srv.Close()

	install := filepath.Join(tmp, "install")
	if err := os.MkdirAll(install, 0o755); err != nil {
		t.Fatal(err)
	}

	svc, err := launcher.New(launcher.Options{
		ConfigPath:     filepath.Join(tmp, "config.json"),
		StorePath:      filepath.Join(tmp, "launcher.db"),
		BackendURL:     srv.URL,
		ManifestPubKey: filepath.Join(devDir, "ed25519.pub"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()

	if err := svc.SetSession("dev-token", 3600, auth.ProviderEmail); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetChannel(channels.Stable); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetInstallPath(install); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	// 1) Plan: nothing installed yet -> all files missing.
	plan, err := svc.Plan(ctx)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(plan.Files) != 3 {
		t.Fatalf("expected 3 files, got %d", len(plan.Files))
	}
	for _, f := range plan.Files {
		if f.State != launcher.StateMissing {
			t.Fatalf("expected %s missing, got %s", f.Path, f.State)
		}
	}

	// 2) Apply: download + verify every file.
	if err := svc.Apply(ctx, plan, nil); err != nil {
		t.Fatalf("apply: %v", err)
	}
	for _, f := range plan.Files {
		p := filepath.Join(install, filepath.FromSlash(f.Path))
		fi, serr := os.Stat(p)
		if serr != nil {
			t.Fatalf("file not installed %s: %v", f.Path, serr)
		}
		if fi.Size() != f.Size {
			t.Fatalf("size mismatch %s: have %d want %d", f.Path, fi.Size(), f.Size)
		}
	}

	// 3) Plan again: everything should now be fresh.
	plan2, err := svc.Plan(ctx)
	if err != nil {
		t.Fatalf("plan2: %v", err)
	}
	for _, f := range plan2.Files {
		if f.State != launcher.StateFresh {
			t.Fatalf("expected %s fresh after apply, got %s", f.Path, f.State)
		}
	}

	// 4) Repair: no-op when all fresh.
	if _, err := svc.Repair(ctx); err != nil {
		t.Fatalf("repair: %v", err)
	}

	// 5) Tamper + repair: corrupt a file, expect it re-downloaded.
	bad := filepath.Join(install, "README.txt")
	if err := os.WriteFile(bad, []byte("pwned"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Repair(ctx); err != nil {
		t.Fatalf("repair after tamper: %v", err)
	}
	got, _ := os.ReadFile(bad)
	if string(got) == "pwned" {
		t.Fatal("repair did not fix tampered file")
	}
}
