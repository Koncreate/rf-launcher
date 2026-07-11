// Command mockbackend is a local development backend implementing the
// launcher's entitlement API (spec §23). Download URLs are presigned GET URLs
// for Cloudflare R2 (S3-compatible) via aws-sdk-go-v2 (§16, §21).
//
// Usage:
//
//	mockbackend -gen            # create dev/ sample game + keys + manifest
//	mockbackend                 # serve on :8080 (requires RF_R2_* env)
//
// The launcher talks to it via:
//
//	set RF_BACKEND_URL=http://localhost:8080
//	set RF_MANIFEST_PUBKEY=%cd%\dev\ed25519.pub
//	set RF_R2_ACCOUNT_ID=...
//	set RF_R2_ACCESS_KEY_ID=...
//	set RF_R2_ACCESS_KEY_SECRET=...
//	set RF_R2_BUCKET=mygame
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"rf-launcher/internal/manifest"
	"rf-launcher/internal/objectstore"
)

const devDir = "dev"

func main() {
	gen := flag.Bool("gen", false, "generate dev sample data and exit")
	addr := flag.String("addr", ":8080", "listen address")
	flag.Parse()

	if *gen {
		if err := generate(); err != nil {
			log.Fatalf("gen: %v", err)
		}
		fmt.Println("dev sample generated")
		return
	}
	if err := serve(*addr); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

// ---------- sample generation ----------

func generate() error {
	base := filepath.Join(devDir, "builds", "stable")
	files := []struct {
		rel  string
		size int64
	}{
		{"Game.exe", 2 << 20},
		{"Paks/pakchunk0.pak", 8 << 20},
		{"README.txt", 256},
	}
	var entries []manifest.FileEntry
	for _, f := range files {
		p := filepath.Join(base, filepath.FromSlash(f.rel))
		size, sum, err := writeRandom(p, f.size)
		if err != nil {
			return err
		}
		entries = append(entries, manifest.FileEntry{Path: f.rel, Size: size, SHA256: sum})
	}

	m := manifest.Manifest{Version: "0.1.0", Channel: "stable", Files: entries}
	if err := m.Validate(); err != nil {
		return err
	}
	mj, _ := json.MarshalIndent(m, "", "  ")
	if err := os.MkdirAll(filepath.Join(devDir, "manifests"), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(devDir, "manifests", "stable.json"), mj, 0o644); err != nil {
		return err
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(devDir, "ed25519.key"), []byte(base64.StdEncoding.EncodeToString(priv)), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(devDir, "ed25519.pub"), []byte(manifest.EncodePublicKey(pub)), 0o644); err != nil {
		return err
	}
	fmt.Printf("manifest: %s (%d files)\n", m.Version, len(m.Files))
	return nil
}

func writeRandom(path string, size int64) (int64, string, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return 0, "", err
	}
	f, err := os.Create(path)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	h := sha256.New()
	buf := make([]byte, 1<<16)
	var written int64
	for written < size {
		n := size - written
		if n > int64(len(buf)) {
			n = int64(len(buf))
		}
		if _, err := rand.Read(buf[:n]); err != nil {
			return 0, "", err
		}
		if _, err := f.Write(buf[:n]); err != nil {
			return 0, "", err
		}
		h.Write(buf[:n])
		written += n
	}
	return written, hex.EncodeToString(h.Sum(nil)), nil
}

// ---------- server ----------

func serve(addr string) error {
	account := os.Getenv("RF_R2_ACCOUNT_ID")
	ak := os.Getenv("RF_R2_ACCESS_KEY_ID")
	sk := os.Getenv("RF_R2_ACCESS_KEY_SECRET")
	bucket := os.Getenv("RF_R2_BUCKET")
	endpoint := os.Getenv("RF_R2_ENDPOINT")
	if account == "" || ak == "" || sk == "" || bucket == "" {
		return fmt.Errorf("missing R2 env: set RF_R2_ACCOUNT_ID, RF_R2_ACCESS_KEY_ID, RF_R2_ACCESS_KEY_SECRET, RF_R2_BUCKET")
	}
	store, err := objectstore.NewR2(account, ak, sk, bucket, endpoint)
	if err != nil {
		return err
	}

	privB, err := os.ReadFile(filepath.Join(devDir, "ed25519.key"))
	if err != nil {
		return fmt.Errorf("read private key (run `-gen` first): %w", err)
	}
	priv, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(privB)))
	if err != nil {
		return fmt.Errorf("decode private key: %w", err)
	}

	log.Printf("mock backend (R2 bucket %q) listening on %s", store.Bucket(), addr)
	return http.ListenAndServe(addr, handler(ed25519.PrivateKey(priv), store))
}

// handler builds the entitlement + R2-presigning HTTP handler (testable).
func handler(priv ed25519.PrivateKey, store objectstore.ObjectStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/launcher/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		ch := r.URL.Query().Get("channel")
		if ch == "" {
			ch = "stable"
		}
		writeJSON(w, map[string]any{
			"authenticated":   true,
			"owned_products":  []string{"game"},
			"subscription":    "active",
			"latest_version":  "0.1.0",
			"release_channel": ch,
		})
	})

	mux.HandleFunc("/launcher/manifest", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		ch := r.URL.Query().Get("channel")
		if ch == "" {
			ch = "stable"
		}
		data, err := os.ReadFile(filepath.Join(devDir, "manifests", ch+".json"))
		if err != nil {
			http.Error(w, "no manifest", http.StatusNotFound)
			return
		}
		m, merr := manifest.LoadJSON(bytes.NewReader(data))
		if merr != nil {
			http.Error(w, "bad manifest", http.StatusInternalServerError)
			return
		}
		canon, _ := json.Marshal(m)
		sig := ed25519.Sign(ed25519.PrivateKey(priv), canon)
		w.Header().Set("X-Manifest-Signature", base64.StdEncoding.EncodeToString(sig))
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	})

	mux.HandleFunc("/launcher/download-url", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		var body struct {
			Path    string `json:"path"`
			Channel string `json:"channel"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Channel == "" {
			body.Channel = "stable"
		}
		key := objectstore.ObjectKey(body.Channel, body.Path)
		url, err := store.PresignGetURL(r.Context(), key, time.Hour)
		if err != nil {
			http.Error(w, "presign: "+err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{
			"url":    url,
			"expiry": time.Now().Add(time.Hour).Unix(),
		})
	})

	mux.HandleFunc("/launcher/telemetry", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
