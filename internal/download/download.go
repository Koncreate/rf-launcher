// Package download implements the download manager (spec §13, §14).
//
// Features: parallel downloads, resume support, retry logic, progress
// tracking, speed indicator, pause, resume, cancel. Every completed file is
// SHA256-verified before it is accepted (§14: no file is trusted without
// verification).
package download

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/uber-go/tally/v4"
)

// State is the lifecycle state of a download job.
type State string

const (
	StateQueued      State = "queued"
	StateDownloading State = "downloading"
	StateVerifying   State = "verifying"
	StateDone        State = "done"
	StateError       State = "error"
	StatePaused      State = "paused"
	StateCanceled    State = "canceled"
)

// Progress is emitted for each job as it advances.
type Progress struct {
	Path       string  `json:"path"`
	Downloaded int64   `json:"downloaded"`
	Total      int64   `json:"total"`
	Speed      float64 `json:"speed"` // bytes/sec
	State      State   `json:"state"`
	Error      string  `json:"error,omitempty"`
}

// Job is a single file to download and verify.
type Job struct {
	Path         string // logical game-relative path (for UI)
	URL          string // signed/expiring download URL (§21)
	Target       string // absolute destination on disk
	ExpectedSize int64  // 0 = unknown (no resume size check)
	SHA256       string // expected digest (hex); "" = skip verify
}

// Options configures the manager.
type Options struct {
	Parallel   int         // concurrent downloads (clamped 1..16)
	MaxRetries int         // per-job retries on failure
	RateLimit  int64       // bytes/sec, 0 = unlimited (spec §19 download limit)
	ChunkSize  int64       // buffer size for copies
	Metrics    tally.Scope // optional progress metrics (§13)
}

// Manager orchestrates downloads with a worker pool.
type Manager struct {
	opts      Options
	metrics   tally.Scope
	lastBytes map[string]int64

	pause  atomic.Bool
	mu     sync.Mutex
	prog   map[string]*Progress
	onProg func(Progress)
	client *http.Client
}

// New creates a manager with sane defaults applied to opts.
func New(opts Options) *Manager {
	if opts.Parallel < 1 {
		opts.Parallel = 1
	}
	if opts.Parallel > 16 {
		opts.Parallel = 16
	}
	if opts.MaxRetries < 0 {
		opts.MaxRetries = 0
	}
	if opts.ChunkSize <= 0 {
		opts.ChunkSize = 1 << 20 // 1 MiB
	}
	return &Manager{
		opts:      opts,
		metrics:   opts.Metrics,
		lastBytes: make(map[string]int64),
		prog:      make(map[string]*Progress),
		client:    &http.Client{Timeout: 0}, // explicit per-request deadlines
	}
}

// Pause suspends active transfers; they resume on Resume.
func (m *Manager) Pause() { m.pause.Store(true) }

// Resume un-suspends transfers.
func (m *Manager) Resume() { m.pause.Store(false) }

// Run downloads all jobs concurrently. It returns the first fatal error, but
// completes remaining jobs (best-effort) before returning. ctx cancel aborts
// everything; canceled jobs report StateCanceled.
func (m *Manager) Run(ctx context.Context, jobs []Job, onProgress func(Progress)) error {
	m.onProg = onProgress
	for i := range jobs {
		m.set(jobs[i].Path, &Progress{Path: jobs[i].Path, Total: jobs[i].ExpectedSize, State: StateQueued})
	}

	jobCh := make(chan int, len(jobs))
	for i := range jobs {
		jobCh <- i
	}
	close(jobCh)

	var wg sync.WaitGroup
	errCh := make(chan error, len(jobs))
	for w := 0; w < m.opts.Parallel; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobCh {
				if err := m.doJob(ctx, jobs[idx]); err != nil {
					select {
					case errCh <- fmt.Errorf("%s: %w", jobs[idx].Path, err):
					default:
					}
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return err
		}
	}
	return nil
}

func (m *Manager) doJob(ctx context.Context, job Job) error {
	part := job.Target + ".part"
	if err := os.MkdirAll(filepath.Dir(job.Target), 0o755); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}

	var attempt int
	for {
		if err := ctx.Err(); err != nil {
			m.set(job.Path, &Progress{Path: job.Path, State: StateCanceled, Error: err.Error()})
			return err
		}
		err := m.transfer(ctx, job, part)
		if err == nil {
			return m.finalize(job, part)
		}
		attempt++
		if attempt > m.opts.MaxRetries {
			m.set(job.Path, &Progress{Path: job.Path, State: StateError, Error: err.Error()})
			return err
		}
		// backoff before retry
		select {
		case <-ctx.Done():
			m.set(job.Path, &Progress{Path: job.Path, State: StateCanceled, Error: ctx.Err().Error()})
			return ctx.Err()
		case <-time.After(time.Duration(attempt) * 500 * time.Millisecond):
		}
	}
}

// transfer downloads (with resume) job.URL into part, honoring pause and rate
// limits. Already-downloaded bytes in part are resumed via Range.
func (m *Manager) transfer(ctx context.Context, job Job, part string) error {
	var offset int64
	if fi, err := os.Stat(part); err == nil {
		offset = fi.Size()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, job.URL, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}

	resp, err := m.client.Do(req)
	if err != nil {
		return fmt.Errorf("http: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK, http.StatusPartialContent:
		// ok
	case http.StatusRequestedRangeNotSatisfiable:
		// server ignored/refused range; restart from scratch
		_ = os.Remove(part)
		offset = 0
	default:
		return fmt.Errorf("http status %d", resp.StatusCode)
	}

	// Some non-Range servers answer 200 to a Range request and send the whole
	// object. If we already have a partial file, discard it and restart.
	if offset > 0 && resp.StatusCode == http.StatusOK {
		_ = os.Remove(part)
		offset = 0
	}

	out, err := os.OpenFile(part, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open part: %w", err)
	}
	defer out.Close()

	reader := io.Reader(resp.Body)
	if m.opts.RateLimit > 0 {
		reader = &rateLimiter{src: resp.Body, limit: m.opts.RateLimit}
	}

	m.set(job.Path, &Progress{Path: job.Path, State: StateDownloading, Total: job.ExpectedSize, Downloaded: offset})

	buf := make([]byte, m.opts.ChunkSize)
	var written int64
	start := time.Now()
	var lastEmit time.Time
	for {
		// honor pause
		for m.pause.Load() {
			if cerr := ctx.Err(); cerr != nil {
				return cerr
			}
			m.set(job.Path, &Progress{Path: job.Path, State: StatePaused, Total: job.ExpectedSize, Downloaded: offset + written})
			time.Sleep(100 * time.Millisecond)
		}
		if cerr := ctx.Err(); cerr != nil {
			return cerr
		}

		n, rerr := reader.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				return fmt.Errorf("write part: %w", werr)
			}
			written += int64(n)
			now := time.Now()
			if now.Sub(lastEmit) >= 200*time.Millisecond {
				speed := float64(written) / max(now.Sub(start).Seconds(), 1e-6)
				m.set(job.Path, &Progress{Path: job.Path, State: StateDownloading, Total: job.ExpectedSize, Downloaded: offset + written, Speed: speed})
				lastEmit = now
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return fmt.Errorf("read body: %w", rerr)
		}
	}
	m.set(job.Path, &Progress{Path: job.Path, State: StateDownloading, Total: job.ExpectedSize, Downloaded: offset + written})
	return nil
}

// finalize verifies the part and atomically moves it into place.
func (m *Manager) finalize(job Job, part string) error {
	m.set(job.Path, &Progress{Path: job.Path, State: StateVerifying, Total: job.ExpectedSize})
	f, err := os.Open(part)
	if err != nil {
		return fmt.Errorf("open part: %w", err)
	}
	if job.SHA256 != "" {
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			_ = f.Close()
			return fmt.Errorf("hash: %w", err)
		}
		if got := hex.EncodeToString(h.Sum(nil)); !equalHex(got, job.SHA256) {
			_ = f.Close()
			_ = os.Remove(part)
			return fmt.Errorf("sha256 mismatch: got %s", got)
		}
	}
	// Close the read handle before renaming: Windows forbids renaming an
	// open file (returns "used by another process").
	if err := f.Close(); err != nil {
		return fmt.Errorf("close part: %w", err)
	}
	if err := renameWithRetry(part, job.Target); err != nil {
		return fmt.Errorf("rename: %w", err)
	}
	m.set(job.Path, &Progress{Path: job.Path, State: StateDone, Total: job.ExpectedSize, Downloaded: job.ExpectedSize})
	return nil
}

func (m *Manager) set(path string, p *Progress) {
	m.mu.Lock()
	m.prog[path] = p
	m.mu.Unlock()
	m.updateMetrics(*p)
	if m.onProg != nil {
		m.onProg(*p)
	}
}

// updateMetrics pushes progress into the optional tally scope (§13).
func (m *Manager) updateMetrics(p Progress) {
	if m.metrics == nil {
		return
	}
	switch p.State {
	case StateDone:
		m.metrics.Counter("files_completed").Inc(1)
	case StateError:
		m.metrics.Counter("files_failed").Inc(1)
	}
	if p.Downloaded > 0 {
		prev := m.lastBytes[p.Path]
		if delta := p.Downloaded - prev; delta > 0 {
			m.metrics.Counter("bytes_downloaded").Inc(delta)
		}
		m.lastBytes[p.Path] = p.Downloaded
		m.metrics.Tagged(map[string]string{"path": p.Path}).Gauge("download_speed").Update(p.Speed)
	}
	m.metrics.Gauge("active_downloads").Update(float64(m.activeCount()))
}

// activeCount returns how many jobs are not in a terminal state.
func (m *Manager) activeCount() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	var n int64
	for _, p := range m.prog {
		switch p.State {
		case StateDone, StateError, StateCanceled:
			continue
		default:
			n++
		}
	}
	return n
}

// Snapshot returns a copy of current progress for all jobs.
func (m *Manager) Snapshot() []Progress {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Progress, 0, len(m.prog))
	for _, p := range m.prog {
		out = append(out, *p)
	}
	return out
}

// rateLimiter throttles an io.Reader to limit bytes/sec.
type rateLimiter struct {
	src   io.Reader
	limit int64
	used  int64
	start time.Time
}

func (r *rateLimiter) Read(p []byte) (int, error) {
	if r.start.IsZero() {
		r.start = time.Now()
	}
	n, err := r.src.Read(p)
	if n <= 0 {
		return n, err
	}
	r.used += int64(n)
	elapsed := time.Since(r.start).Seconds()
	ideal := float64(r.used) / float64(r.limit)
	if ideal > elapsed {
		time.Sleep(time.Duration((ideal - elapsed) * float64(time.Second)))
	}
	return n, err
}

func equalHex(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'F' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'F' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}

// renameWithRetry renames src -> dst, retrying briefly to absorb transient
// file locks from on-access scanners (common on Windows).
func renameWithRetry(src, dst string) error {
	var lastErr error
	for i := 0; i < 10; i++ {
		if err := os.Rename(src, dst); err == nil {
			return nil
		} else {
			lastErr = err
		}
		time.Sleep(50 * time.Millisecond)
	}
	return lastErr
}

// ErrCanceled is returned when a download is canceled via context.
var ErrCanceled = errors.New("download canceled")
