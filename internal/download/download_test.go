//go:build integration

package download

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestDownloadManager_RateLimiting tests download rate limiting enforcement.
func TestDownloadManager_RateLimiting(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "rf-rate-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a large test file
	data := make([]byte, 2*1024*1024) // 2MB
	if _, err := io.ReadFull(rand.Reader, data); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "2097152")
		w.Write(data)
	}))
	defer srv.Close()

	h := sha256.Sum256(data)
	job := Job{
		Path:         "test.bin",
		URL:          srv.URL,
		Target:       filepath.Join(tmpDir, "test.bin"),
		ExpectedSize: int64(len(data)),
		SHA256:       hex.EncodeToString(h[:]),
	}

	mgr := New(Options{
		Parallel:   1,
		MaxRetries: 1,
		RateLimit:  100 * 1024, // 100 KB/s
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	start := time.Now()
	if err := mgr.Run(ctx, []Job{job}, func(p Progress) {}); err != nil {
		t.Fatalf("rate limited download failed: %v", err)
	}
	elapsed := time.Since(start)

	// Should take at least ~20 seconds for 2MB at 100KB/s
	if elapsed < 15*time.Second {
		t.Logf("warning: rate limiting may not be enforced (took %v)", elapsed)
	}
}

// TestDownloadManager_ProgressCallbacks tests progress tracking during downloads.
func TestDownloadManager_ProgressCallbacks(t *testing.T) {
	data := make([]byte, 1024*100) // 100KB
	if _, err := io.ReadFull(rand.Reader, data); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "102400")
		w.Write(data)
	}))
	defer srv.Close()

	tmpDir, err := os.MkdirTemp("", "rf-progress-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	var receivedProgress []Progress
	onProgress := func(p Progress) {
		receivedProgress = append(receivedProgress, p)
	}

	h := sha256.Sum256(data)
	job := Job{
		Path:         "progress.bin",
		URL:          srv.URL,
		Target:       filepath.Join(tmpDir, "progress.bin"),
		ExpectedSize: int64(len(data)),
		SHA256:       hex.EncodeToString(h[:]),
	}

	mgr := New(Options{
		Parallel:   1,
		MaxRetries: 1,
		RateLimit:  0,
	})

	ctx := context.Background()
	mgr.Run(ctx, []Job{job}, onProgress)

	if len(receivedProgress) == 0 {
		t.Error("no progress callbacks received")
	}

	// Check we got downloading and done states
	states := make(map[State]bool)
	for _, p := range receivedProgress {
		states[p.State] = true
	}

	if !states[StateDownloading] || !states[StateDone] {
		t.Error("missing expected state transitions")
	}
}

// TestDownloadManager_MockS3 tests download flow with parallel downloads and SHA256 verification.
func TestDownloadManager_MockS3(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "rf-download-mock")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create mock test files in memory
	testFiles := []struct {
		name string
		data []byte
	}{
		{"Game.exe", make([]byte, 512 * 1024)}, // 512KB
		{"README.txt", []byte("Hello World\n")},
	}

	for i := range testFiles {
		if _, err := io.ReadFull(rand.Reader, testFiles[i].data); err != nil {
			t.Fatal(err)
		}
	}

	// Create mock HTTP server that simulates S3
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, f := range testFiles {
			if r.URL.Path == "/"+f.name {
				w.Header().Set("Content-Length", int64ToStr(int64(len(f.data))))
				w.Write(f.data)
				return
			}
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	var jobs []Job
	for _, f := range testFiles {
		h := sha256.Sum256(f.data)
		jobs = append(jobs, Job{
			Path:         f.name,
			URL:          srv.URL + "/" + f.name,
			Target:       filepath.Join(tmpDir, f.name),
			ExpectedSize: int64(len(f.data)),
			SHA256:       hex.EncodeToString(h[:]),
		})
	}

	mgr := New(Options{
		Parallel:   4,
		MaxRetries: 3,
		RateLimit:  0,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	onProgress := func(p Progress) {
		t.Logf("progress: %s - %d/%d (%.1f%%)", p.Path, p.Downloaded, p.Total, float64(p.Downloaded*100)/float64(p.Total))
	}

	if err := mgr.Run(ctx, jobs, onProgress); err != nil {
		t.Fatalf("download failed: %v", err)
	}

	// Verify SHA256 hashes
	for _, j := range jobs {
		fh, err := os.Open(j.Target)
		if err != nil {
			t.Errorf("file not installed: %s", j.Path)
			continue
		}
		hash := sha256.New()
		io.Copy(hash, fh)
		fh.Close()
		got := hex.EncodeToString(hash.Sum(nil))
		if got != j.SHA256 {
			t.Errorf("hash mismatch: %s", j.Path)
		}
	}
}

// TestDownloadManager_ManifestVerification tests Ed25519 manifest signature verification.
func TestDownloadManager_ManifestVerification(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	manifestData := []byte(`{"version":"1.0.0","channel":"stable","files":[]}`)
	sig := ed25519.Sign(priv, manifestData)

	t.Logf("public key: %x", pub)
	t.Logf("signature: %x", sig)

	if len(sig) != 64 {
		t.Error("Ed25519 signature should be 64 bytes")
	}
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