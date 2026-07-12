// Package launcher wires the core subsystems into the behaviors the UI
// drives: config, session, entitlement status, update planning, patching,
// repair, and launch (spec §8, §10, §11, §12, §18).
package launcher

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"rf-launcher/internal/auth"
	"rf-launcher/internal/backend"
	"rf-launcher/internal/channels"
	"rf-launcher/internal/config"
	"rf-launcher/internal/download"
	"rf-launcher/internal/integrity"
	"rf-launcher/internal/manifest"
	"rf-launcher/internal/metrics"
	"rf-launcher/internal/store"

	"github.com/uber-go/tally/v4"
)

// Storage keys (spec §18).
const (
	keyInstallPath      = "install_path"
	keyInstalledVersion = "installed_version"
	keyChannel          = "channel"
	keySession          = "session"
	keyManifest         = "manifest"
)

// Event names emitted to the frontend.
const (
	EventProgress = "download:progress"
	EventLog      = "launcher:log"
)

// FileState is the per-file compare result in an update plan.
type FileState string

const (
	StateMissing FileState = "missing"
	StateStale   FileState = "stale" // present but hash differs
	StateFresh   FileState = "fresh" // matches manifest
)

// PlanFile is one entry in an update/repair plan.
type PlanFile struct {
	Path  string    `json:"path"`
	Size  int64     `json:"size"`
	State FileState `json:"state"`
}

// Plan is the result of comparing the installed build against a manifest.
type Plan struct {
	Version string     `json:"version"`
	Channel string     `json:"channel"`
	Total   int64      `json:"total_bytes"`
	Files   []PlanFile `json:"files"`
}

// Service orchestrates launcher behavior.
type Service struct {
	cfgPath  string
	cfg      config.Config
	store    *store.Store
	backend  *backend.Client
	verifier *auth.Verifier

	installPath string
	channel     channels.Channel
	session     auth.Session
	emit        func(name string, data any)

	pubKey ed25519.PublicKey // optional; enables §21 manifest verification

	metricsScope tally.Scope
	reporter     *metrics.MemReporter
}

// Options configures a Service.
type Options struct {
	ConfigPath     string
	StorePath      string
	BackendURL     string
	VerifierURL    string
	ManifestPubKey string // path to Ed25519 public key file (§21)
	Emit           func(name string, data any)
}

// New builds a Service and loads persisted state.
func New(o Options) (*Service, error) {
	cfg, err := config.Load(o.ConfigPath)
	if err != nil {
		return nil, err
	}
	st, err := store.Open(o.StorePath)
	if err != nil {
		return nil, err
	}
	s := &Service{
		cfgPath:  o.ConfigPath,
		cfg:      cfg,
		store:    st,
		backend:  backend.New(backend.Options{BaseURL: o.BackendURL}),
		verifier: auth.NewVerifier(o.VerifierURL),
		emit:     o.Emit,
	}
	if s.emit == nil {
		s.emit = func(string, any) {}
	}

	scope, reporter := metrics.New()
	s.metricsScope = scope
	s.reporter = reporter

	if o.ManifestPubKey != "" {
		if b, rerr := os.ReadFile(o.ManifestPubKey); rerr == nil {
			if pk, derr := manifest.DecodePublicKey(strings.TrimSpace(string(b))); derr == nil {
				s.pubKey = pk
			}
		}
	}

	// restore persisted install metadata (§8, §18)
	if ok, _ := st.GetJSON(st.Install(), keyInstallPath, &s.installPath); !ok {
		s.installPath = "."
	}
	ch := channels.Stable.String()
	if ok, _ := st.GetJSON(st.Install(), keyChannel, &ch); ok {
		s.channel, _ = channels.Parse(ch)
	}
	if ok, _ := st.GetJSON(st.Session(), keySession, &s.session); !ok {
		s.session = auth.Session{}
	}
	return s, nil
}

// Close releases the store.
func (s *Service) Close() error { return s.store.Close() }

// Config returns the active configuration.
func (s *Service) Config() config.Config { return s.cfg }

// SaveConfig persists configuration and refreshes derived download options.
func (s *Service) SaveConfig(c config.Config) error {
	if err := config.Save(s.cfgPath, c); err != nil {
		return err
	}
	s.cfg = c
	return nil
}

// SetSession persists a session obtained from the Clerk webview (§6).
func (s *Service) SetSession(token string, expiresIn int64, provider auth.Provider) error {
	s.session = auth.Session{
		Token:     token,
		ExpiresAt: timeNow().Add(expiryDur(expiresIn)),
		Provider:  provider,
	}
	return s.store.PutJSON(s.store.Session(), keySession, s.session)
}

// Logout clears the local session (§5).
func (s *Service) Logout() error {
	s.session = auth.Session{}
	return s.store.Delete(s.store.Session(), keySession)
}

// Session returns the current session (token redacted for safety).
func (s *Service) Session() auth.Session { return s.session }

// RefreshSession refreshes the Clerk JWT if expiring (§8 step 3).
func (s *Service) RefreshSession(ctx context.Context) error {
	if s.session.Expired() {
		return fmt.Errorf("session expired; re-login required")
	}
	ns, err := s.verifier.Refresh(ctx, s.session)
	if err != nil {
		return err
	}
	s.session = ns
	return s.store.PutJSON(s.store.Session(), keySession, s.session)
}

// Status fetches backend status for the current session (§23).
func (s *Service) Status(ctx context.Context) (backend.StatusResponse, error) {
	if s.session.Expired() {
		return backend.StatusResponse{}, fmt.Errorf("not authenticated")
	}
	return s.backend.Status(ctx, s.session.Token)
}

// SetChannel changes the active release channel (§17) and persists it.
func (s *Service) SetChannel(ch channels.Channel) error {
	s.channel = ch
	return s.store.PutJSON(s.store.Install(), keyChannel, ch.String())
}

// Channel returns the active channel.
func (s *Service) Channel() channels.Channel { return s.channel }

// InstalledVersion returns the last successfully installed version (§8, §18).
func (s *Service) InstalledVersion() string {
	var v string
	_, _ = s.store.GetJSON(s.store.Install(), keyInstalledVersion, &v)
	return v
}

// SnapshotMetrics returns the latest download progress metrics (§13) as
// recorded by tally.
func (s *Service) SnapshotMetrics() (counters map[string]int64, gauges map[string]float64) {
	if s.reporter == nil {
		return map[string]int64{}, map[string]float64{}
	}
	return s.reporter.Counters(), s.reporter.Gauges()
}

// verifyManifest checks the detached Ed25519 signature over raw (§21).
// When no public key is configured it is a no-op (dev mode without signing).
func (s *Service) verifyManifest(raw []byte, sigB64 string) error {
	if len(s.pubKey) == 0 {
		return nil
	}
	if sigB64 == "" {
		return fmt.Errorf("manifest missing signature")
	}
	sig, err := base64.StdEncoding.DecodeString(sigB64)
	if err != nil {
		return fmt.Errorf("decode manifest signature: %w", err)
	}
	m, err := manifest.LoadJSON(bytesReader(raw))
	if err != nil {
		return err
	}
	if !manifest.Verify(s.pubKey, m, sig) {
		return fmt.Errorf("manifest signature invalid")
	}
	return nil
}

// SetInstallPath records where the game is installed (§15).
func (s *Service) SetInstallPath(p string) error {
	s.installPath = p
	return s.store.PutJSON(s.store.Install(), keyInstallPath, p)
}

// Plan fetches the active channel manifest and compares it to the installed
// build, producing a list of files that are missing or stale (§10, §11).
func (s *Service) Plan(ctx context.Context) (Plan, error) {
	if s.session.Expired() {
		return Plan{}, fmt.Errorf("not authenticated")
	}
	raw, sig, err := s.backend.Manifest(ctx, s.session.Token, s.channel)
	if err != nil {
		return Plan{}, err
	}
	if err := s.verifyManifest(raw, sig); err != nil {
		return Plan{}, err
	}
	m, err := manifest.LoadJSON(bytesReader(raw))
	if err != nil {
		return Plan{}, err
	}
	if err := m.Validate(); err != nil {
		return Plan{}, err
	}
	// persist manifest for offline use
	_ = s.store.PutJSON(s.store.Install(), keyManifest, m)

	plan := Plan{Version: m.Version, Channel: m.Channel}
	for _, f := range m.Files {
		st := StateFresh
		fp := filepath.Join(s.installPath, filepath.FromSlash(f.Path))
		if _, err := os.Stat(fp); err != nil {
			st = StateMissing
		} else if !integrity.VerifyFile(fp, f.SHA256) {
			st = StateStale
		}
		plan.Files = append(plan.Files, PlanFile{Path: f.Path, Size: f.Size, State: st})
		if st != StateFresh {
			plan.Total += f.Size
		}
	}
	sort.Slice(plan.Files, func(i, j int) bool { return plan.Files[i].Path < plan.Files[j].Path })
	return plan, nil
}

// Apply downloads the files in the plan that are missing/stale using signed
// URLs, resuming and verifying each (§10, §14). Progress is emitted as events.
func (s *Service) Apply(ctx context.Context, plan Plan, onProgress func(download.Progress)) error {
	if s.session.Expired() {
		return fmt.Errorf("not authenticated")
	}
	// Re-fetch the manifest to map paths -> sha256/size.
	mraw, sig, err := s.backend.Manifest(ctx, s.session.Token, s.channel)
	if err != nil {
		return err
	}
	if err := s.verifyManifest(mraw, sig); err != nil {
		return err
	}
	m, err := manifest.LoadJSON(bytesReader(mraw))
	if err != nil {
		return err
	}

	var jobs []download.Job
	for _, pf := range plan.Files {
		if pf.State == StateFresh {
			continue
		}
		entry, ok := m.Entry(pf.Path)
		if !ok {
			continue
		}
		du, err := s.backend.DownloadURL(ctx, s.session.Token, entry.Path, s.channel)
		if err != nil {
			return fmt.Errorf("signed url for %s: %w", entry.Path, err)
		}
		target := filepath.Join(s.installPath, filepath.FromSlash(entry.Path))
		jobs = append(jobs, download.Job{
			Path:         entry.Path,
			URL:          du.URL,
			Target:       target,
			ExpectedSize: entry.Size,
			SHA256:       entry.SHA256,
		})
	}
	if len(jobs) == 0 {
		return nil
	}

	opts := download.Options{
		Parallel:   s.cfg.Downloads.ParallelDownloads,
		MaxRetries: 5,
		RateLimit:  int64(s.cfg.Downloads.DownloadLimit) * 1024,
		Metrics:    s.metricsScope.SubScope("download"),
	}
	mgr := download.New(opts)
	if onProgress != nil {
		if err := mgr.Run(ctx, jobs, onProgress); err != nil {
			return err
		}
	} else {
		if err := mgr.Run(ctx, jobs, func(p download.Progress) { s.emit(EventProgress, p) }); err != nil {
			return err
		}
	}

	// record new installed version
	_ = s.store.PutJSON(s.store.Install(), keyInstalledVersion, m.Version)
	return nil
}

// Repair re-hashes every installed file and redownloads any that fail
// verification (§11).
func (s *Service) Repair(ctx context.Context) (Plan, error) {
	plan, err := s.Plan(ctx)
	if err != nil {
		return Plan{}, err
	}
	if err := s.Apply(ctx, plan, nil); err != nil {
		return plan, err
	}
	return plan, nil
}

// Launch runs the game executable with configured arguments (§5, §8, §15).
// It returns the absolute path it attempted to launch.
func (s *Service) Launch() (string, error) {
	exe := filepath.Join(s.installPath, "Game.exe")
	if _, err := os.Stat(exe); err != nil {
		return exe, fmt.Errorf("game executable not found: %w", err)
	}
	cmd := exec.Command(exe)
	cmd.Dir = s.installPath
	if s.cfg.Game.LaunchArguments != "" {
		cmd.Args = append(cmd.Args, splitArgs(s.cfg.Game.LaunchArguments)...)
	}
	if err := cmd.Start(); err != nil {
		return exe, fmt.Errorf("launch: %w", err)
	}
	return exe, nil
}
