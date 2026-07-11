package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"rf-launcher/internal/auth"
	"rf-launcher/internal/channels"
	"rf-launcher/internal/config"
	"rf-launcher/internal/launcher"
)

// App is the Wails application struct. Its exported methods become the
// JS-callable API surface (§5 responsibilities).
type App struct {
	ctx context.Context
	svc *launcher.Service
	log *slog.Logger
}

// NewApp creates a new App application struct.
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. It builds the core service and
// restores the previous session (§8 steps 1-3).
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.log = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	exe, err := os.Executable()
	if err != nil {
		exe = "."
	}
	base := filepath.Dir(exe)
	cfgPath := filepath.Join(base, "config.json")
	dbPath := filepath.Join(base, "launcher.db")

	svc, err := launcher.New(launcher.Options{
		ConfigPath:     cfgPath,
		StorePath:      dbPath,
		BackendURL:     os.Getenv("RF_BACKEND_URL"),
		VerifierURL:    os.Getenv("RF_VERIFIER_URL"),
		ManifestPubKey: os.Getenv("RF_MANIFEST_PUBKEY"),
		Emit: func(name string, data any) {
			// bridge Go events to the Wails frontend event bus
			runtime.EventsEmit(ctx, name, data)
		},
	})
	if err != nil {
		a.log.Error("init service", "error", err)
		return
	}
	a.svc = svc

	if !svc.Session().Expired() {
		if err := svc.RefreshSession(ctx); err != nil {
			a.log.Warn("session refresh failed; re-login required", "error", err)
		}
	}
}

// shutdown releases resources.
func (a *App) shutdown(_ context.Context) {
	if a.svc != nil {
		_ = a.svc.Close()
	}
}

// GetConfig returns the active configuration (§19).
func (a *App) GetConfig() (config.Config, error) {
	if a.svc == nil {
		return config.Config{}, errUninit()
	}
	return a.svc.Config(), nil
}

// SaveConfig persists configuration (§19).
func (a *App) SaveConfig(c config.Config) error {
	if a.svc == nil {
		return errUninit()
	}
	return a.svc.SaveConfig(c)
}

// AuthStatus summarizes the current authentication state for the UI (§6).
type AuthStatus struct {
	Authenticated bool   `json:"authenticated"`
	Provider      string `json:"provider"`
	UserID        string `json:"user_id"`
}

// AuthStatus returns whether a valid session exists.
func (a *App) AuthStatus() (AuthStatus, error) {
	if a.svc == nil {
		return AuthStatus{}, errUninit()
	}
	s := a.svc.Session()
	return AuthStatus{
		Authenticated: !s.Expired(),
		Provider:      string(s.Provider),
		UserID:        s.UserID,
	}, nil
}

// SetSession persists a Clerk JWT obtained from the webview login (§6).
func (a *App) SetSession(token string, expiresIn int64, provider string) error {
	if a.svc == nil {
		return errUninit()
	}
	p, err := parseProvider(provider)
	if err != nil {
		return err
	}
	return a.svc.SetSession(token, expiresIn, p)
}

// Logout clears the local session (§5).
func (a *App) Logout() error {
	if a.svc == nil {
		return errUninit()
	}
	return a.svc.Logout()
}

// GetChannels returns supported release channels (§17).
func (a *App) GetChannels() []string {
	out := make([]string, 0, len(channels.All()))
	for _, c := range channels.All() {
		out = append(out, c.String())
	}
	return out
}

// SetChannel switches the active release channel (§17).
func (a *App) SetChannel(ch string) error {
	if a.svc == nil {
		return errUninit()
	}
	c, err := channels.Parse(ch)
	if err != nil {
		return err
	}
	return a.svc.SetChannel(c)
}

// StatusView is the combined status shown on the home screen.
type StatusView struct {
	Authenticated    bool     `json:"authenticated"`
	OwnedProducts    []string `json:"owned_products"`
	Subscription     string   `json:"subscription"`
	LatestVersion    string   `json:"latest_version"`
	Channel          string   `json:"release_channel"`
	InstalledVersion string   `json:"installed_version"`
}

// GetStatus fetches backend + local status (§23, §8).
func (a *App) GetStatus() (StatusView, error) {
	if a.svc == nil {
		return StatusView{}, errUninit()
	}
	st, err := a.svc.Status(a.ctx)
	if err != nil {
		return StatusView{}, err
	}
	return StatusView{
		Authenticated:    st.Authenticated,
		OwnedProducts:    st.OwnedProducts,
		Subscription:     st.Subscription,
		LatestVersion:    st.LatestVersion,
		Channel:          st.Channel,
		InstalledVersion: a.installedVersion(),
	}, nil
}

// Plan computes the update/repair plan for the active channel (§10, §11).
func (a *App) Plan() (launcher.Plan, error) {
	if a.svc == nil {
		return launcher.Plan{}, errUninit()
	}
	return a.svc.Plan(a.ctx)
}

// ApplyUpdate downloads missing/stale files per the latest plan (§10).
func (a *App) ApplyUpdate() error {
	if a.svc == nil {
		return errUninit()
	}
	plan, err := a.svc.Plan(a.ctx)
	if err != nil {
		return err
	}
	return a.svc.Apply(a.ctx, plan)
}

// Repair re-verifies and redownloads corrupted files (§11).
func (a *App) Repair() error {
	if a.svc == nil {
		return errUninit()
	}
	_, err := a.svc.Repair(a.ctx)
	return err
}

// Launch runs the game executable (§5, §8, §15).
func (a *App) Launch() (string, error) {
	if a.svc == nil {
		return "", errUninit()
	}
	return a.svc.Launch()
}

// SetInstallPath records the game installation directory (§15).
func (a *App) SetInstallPath(p string) error {
	if a.svc == nil {
		return errUninit()
	}
	return a.svc.SetInstallPath(p)
}

func (a *App) installedVersion() string {
	if a.svc == nil {
		return ""
	}
	return a.svc.InstalledVersion()
}

// GetMetrics returns the latest download progress metrics recorded by tally
// (§13). Counters/gauges are keyed by name (tagged metrics include tags).
func (a *App) GetMetrics() (map[string]any, error) {
	if a.svc == nil {
		return nil, errUninit()
	}
	c, g := a.svc.SnapshotMetrics()
	return map[string]any{"counters": c, "gauges": g}, nil
}

func parseProvider(s string) (auth.Provider, error) {
	switch auth.Provider(s) {
	case auth.ProviderEmail, auth.ProviderGoogle, auth.ProviderDiscord,
		auth.ProviderSteam, auth.ProviderPasskey:
		return auth.Provider(s), nil
	default:
		return "", fmt.Errorf("unknown provider %q", s)
	}
}

func errUninit() error {
	return fmt.Errorf("launcher not initialized")
}
