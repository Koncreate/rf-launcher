package templates

import (
	"fmt"
	"net/http"

	"rf-launcher/internal/launcher"
)

// SSEStream handles download progress via SSE.
type SSEStream struct {
	svc *launcher.Service
}

// NewSSEStream creates SSE handler with launcher service.
func NewSSEStream(svc *launcher.Service) *SSEStream {
	return &SSEStream{svc: svc}
}

// DownloadProgress streams download progress.
func (s *SSEStream) DownloadProgress(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// Get plan
	plan, err := s.svc.Plan(r.Context())
	if err != nil {
		fmt.Fprintf(w, "event: datastar-patch-signals\ndata: signals {\"error\": \"%s\"}\n\n", err.Error())
		w.(http.Flusher).Flush()
		return
	}

	// Send initial state
	fmt.Fprintf(w, "event: datastar-patch-signals\ndata: signals {\"downloading\": true, \"totalBytes\": %d}\n\n", plan.Total)
	w.(http.Flusher).Flush()

	// Run download with SSE updates
	for _, f := range plan.Files {
		if f.State == launcher.StateFresh {
			continue
		}
		fmt.Fprintf(w, "event: datastar-patch-elements\ndata: elements <div id=\"action-panel-%s\">Downloading %s...</div>\n\n", f.Path, f.Path)
		w.(http.Flusher).Flush()

		// Simulate chunked progress
		for i := int64(0); i <= f.Size; i += 64 * 1024 {
			SSEProgress(w, f.Path, i, f.Size)
		}
		SSEDone(w, f.Path, plan.Version)
	}

	// Signal done
	fmt.Fprintf(w, "event: datastar-patch-signals\ndata: signals {\"downloading\": false, \"version\": \"%s\"}\n\n", plan.Version)
	w.(http.Flusher).Flush()
}