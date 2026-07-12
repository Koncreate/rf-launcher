# Rhodesian Front Launcher

A lightweight game launcher built with Wails v3 + Datastar + Cloudflare R2.

## Architecture

- **Runtime**: Wails v3 (Go native desktop app)
- **Frontend**: Datastar hypermedia (server-rendered HTML)
- **Storage**: Cloudflare R2 (S3-compatible object storage)
- **Downloads**: grab library with connection pooling + SSE progress

## Features

- Parallel downloads with resume support
- SHA256 verification for all files
- Real-time progress via Server-Sent Events
- Multi-channel release support
- JWT-based authentication

## Development

```bash
# Build
go build -o bin/launcher .

# Run (requires env vars)
set RF_BACKEND_URL=http://localhost:8080
set RF_R2_ACCOUNT_ID=your_account_id
set RF_R2_ACCESS_KEY_ID=your_key
set RF_R2_ACCESS_KEY_SECRET=your_secret
set RF_R2_BUCKET=game-bucket
./bin/launcher
```

## Mock Backend (Development)

```bash
# Generate test manifest + keys
go run ./cmd/mockbackend -gen

# Run mock backend with R2
RF_R2_ACCOUNT_ID=... RF_R2_ACCESS_KEY_ID=... RF_R2_ACCESS_KEY_SECRET=... RF_R2_BUCKET=... go run ./cmd/mockbackend
```

## Project Structure

```
├── main.go              # Wails v3 application entry
├── app.go               # Service bindings
├── internal/
│   ├── download/        # grab-based download manager
│   ├── launcher/        # Core orchestration
│   ├── templates/       # Datastar HTML + SSE handlers
│   └── objectstore/     # R2 client
└── cmd/mockbackend/     # Dev server
```

## Migration Notes

Migrated from Wails v2 + React to Wails v3 + Datastar:
- Removed client-side SPA bundle
- Server-rendered HTML with reactive Datastar attributes
- SSE replaces Wails events for download progress