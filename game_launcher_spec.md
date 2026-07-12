# Game Launcher Specification

## Architecture Migrated

- **Runtime**: Wails v2 → Wails v3 (alpha2.117)
- **Frontend**: React SPA → Datastar server-rendered HTML
- **Download**: Custom HTTP → grab library (connection pooling)
- **Progress**: Events → SSE streaming

## Key Components

### Backend (Go)
- `internal/download/` - Parallel downloads with grab
- `internal/templates/` - Datastar HTML templates
- `internal/launcher/` - Core orchestration

### Frontend (Datastar)
- `frontend/index.html` - Shell template
- Server-rendered via `internal/templates/handlers.go`

## SSE Endpoints
- `/download-progress` - Real-time download updates
- `/update` - Update initiation
- `/launch` - Game launch

## Next Steps
1. Implement authentication UI in templates
2. Wire SSE progress to download manager callbacks
3. Add SwiperJS carousel for game library