# Rhodesian Front Launcher

Lightweight Wails v2 + Go + React desktop launcher (spec v1.0). No Tailwind — UI uses **CSS Modules** + a small global theme (per request).

## Stack

- Wails v2.13 (Go native shell)
- React 19 + Vite 7 + TypeScript
- Go 1.25, chi-free (launcher is client-only)
- bbolt for `launcher.db` (§18)
- net/http download manager (parallel / resume / retry / pause)

## Layout

```
app.go / main.go            Wails app + bindings (§5 responsibilities)
internal/
  config/        Local config (§19) JSON, atomic save
  manifest/      Manifest types + validation (§9)
  integrity/     SHA256 hash + verify (§14)
  download/      Parallel download manager (§13, §14)
  channels/      Release channels (§17)
  backend/       Entitlement backend client (§23)
  auth/          Clerk session stub (§6, §18)
  launcher/      Orchestration: plan / apply / repair / launch
frontend/src/
  services/launcher.ts      Typed bridge to Go bindings
  components/               LoginView, HomeView, SettingsView (CSS Modules)
  styles/global.css         Theme tokens
```

## Local dev backend (no Clerk / S3 needed)

`cmd/mockbackend` implements the §23 API + a static file server (Range
enabled) so the full Plan/Apply/Repair flow runs locally, with **Ed25519
signed manifests** (§21) verified by the launcher.

```bash
# 1) generate sample game + keypair + manifest into dev/
go run ./cmd/mockbackend -gen

# 2) serve on :8080 (terminal A)
go run ./cmd/mockbackend

# 3) point the launcher at it (terminal B)
set RF_BACKEND_URL=http://localhost:8080
set RF_MANIFEST_PUBKEY=%cd%\dev\ed25519.pub
wails dev
```

Then in the UI: paste any non-empty string as the dev Clerk JWT, switch to
`stable`, **Check for updates** → all files show `missing` → **Update now**
→ files download, verify (SHA256), and land in the install dir. Tamper with a
file and hit **Repair** to see it re-fetched.

`TestFullFlow` in `cmd/mockbackend/integration_test.go` exercises this end to
end (Plan → Apply → Plan → Repair → tamper → Repair).

## Build

```bash
wails build      # -> build/bin/Concierge.exe  (~12 MB, < 50 MB target)
```

Backend + R2 are configured via env:

```bash
RF_BACKEND_URL=http://localhost:8080     # §23 endpoints
RF_MANIFEST_PUBKEY=%cd%\dev\ed25519.pub    # Ed25519 manifest verify (§21)
# For real R2 (§16):
RF_R2_ACCOUNT_ID=<account-id>
RF_R2_ACCESS_KEY_ID=<access-key>
RF_R2_ACCESS_KEY_SECRET=<secret-key>
RF_R2_BUCKET=mygame
# RF_R2_ENDPOINT optional (defaults to https://<account>.r2.cloudflarestorage.com)
```

## What works now (functional core)

- Config load/save + Settings UI (§19)
- Auth status + session persistence; dev JWT login (Clerk UI is a webview stub, §6)
- Channel switching (§17)
- Update **planning**: fetch manifest, hash local files, diff (§10, §11)
- Download manager: parallel, resume via Range, retry, rate limit, progress
  events, pause/resume/cancel, SHA256 verify per file (§13, §14) + tally metrics
  (§13)
- Repair flow (§11)
- Launch `Game.exe` with configured args (§8, §15)

## Stubs / not yet implemented

- **Clerk OAuth** is a dev-token field; real hosted UI + `SetSession` handoff
  needed.
- **Wharf patch application**: the download manager pulls whole files via
  signed URLs. Delta-patch *application* (Wharf) is not wired — generation
  stays server-side (§22). Hook point: `internal/launcher.Apply`.
- **Backend entitlement APIs** are client calls only; the chi backend (§23)
  is a separate service.
- **Self-update** (§12) and **crash log upload** (§20) are not implemented.
- **Ed25519 signed manifests** (§21, future) not implemented; files use SHA256.
