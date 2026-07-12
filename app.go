package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"rf-launcher/internal/auth"
	"rf-launcher/internal/config"
	"rf-launcher/internal/download"
	"rf-launcher/internal/launcher"
)

// App is the Wails v3 service struct. Methods become HTTP handlers.
type App struct {
	ctx context.Context
	svc *launcher.Service
	log *slog.Logger
}

// NewApp creates a new App service.
func NewApp() *App {
	return &App{}
}

// Wails v3 lifecycle: Startup is called when app starts.
func (a *App) Startup(ctx context.Context) {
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

// Shutdown releases resources.
func (a *App) Shutdown(ctx context.Context) {
	if a.svc != nil {
		_ = a.svc.Close()
	}
}

// HTTPHandlers returns custom HTTP handlers.
func (a *App) HTTPHandlers() map[string]http.HandlerFunc {
	return nil
}

// DownloadProgress initiates download via Apply.
func (a *App) DownloadProgress() error {
	if a.svc == nil {
		return errUninit()
	}
	plan, err := a.svc.Plan(a.ctx)
	if err != nil {
		return err
	}
	return a.svc.Apply(a.ctx, plan, func(p download.Progress) {
		a.log.Info("download progress", "path", p.Path, "state", p.State, "pct", p.Downloaded*100/p.Total)
	})
}

func (a *App) GetConfig() (config.Config, error) {
	if a.svc == nil {
		return config.Config{}, errUninit()
	}
	return a.svc.Config(), nil
}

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

type AuthStatus struct {
	Authenticated bool   `json:"authenticated"`
	Provider      string `json:"provider"`
	UserID        string `json:"user_id"`
}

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

type StatusView struct {
	Authenticated    bool     `json:"authenticated"`
	OwnedProducts    []string `json:"owned_products"`
	Subscription     string   `json:"subscription"`
	LatestVersion    string   `json:"latest_version"`
	Channel          string   `json:"release_channel"`
	InstalledVersion string   `json:"installed_version"`
}

func (a *App) Status() (StatusView, error) {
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

func (a *App) Plan() (launcher.Plan, error) {
	if a.svc == nil {
		return launcher.Plan{}, errUninit()
	}
	return a.svc.Plan(a.ctx)
}

func (a *App) MinimizeWindow() {
	a.log.Info("minimize requested")
}

func (a *App) ExitWindow() {
	a.log.Info("exit requested")
	os.Exit(0)
}

func (a *App) Launch() (string, error) {
	if a.svc == nil {
		return "", errUninit()
	}
	return a.svc.Launch()
}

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

func parseProvider(s string) (auth.Provider, error) {
	switch auth.Provider(s) {
	case auth.ProviderEmail, auth.ProviderGoogle, auth.ProviderDiscord, auth.ProviderSteam, auth.ProviderPasskey:
		return auth.Provider(s), nil
	default:
		return "", fmt.Errorf("unknown provider %q", s)
	}
}

func errUninit() error { return fmt.Errorf("launcher not initialized") }