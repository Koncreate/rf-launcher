package templates

import (
	"fmt"
	"net/http"
)

// Handler returns the HTTP handler for Datastar-rendered templates.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/status", statusHandler)
	mux.HandleFunc("/update", updateHandler)
	mux.HandleFunc("/launch", launchHandler)
	mux.HandleFunc("/download-progress", downloadProgressHandler)
	return mux
}

// homeHandler renders the main launcher page.
func homeHandler(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8"/>
    <meta content="width=device-width, initial-scale=1.0" name="viewport"/>
    <title>Rhodesian Front Launcher</title>
    <script type="module" src="https://cdn.jsdelivr.net/gh/starfederation/datastar@v1.0.0-RC.7/bundles/datastar.js"></script>
    <script type="module" src="https://cdn.jsdelivr.net/npm/swiper@11/swiper-bundle.esm.browser.min.js"></script>
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swiper@11/swiper-bundle.css">
    <style>
        body { background-color: #121212; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "Roboto", sans-serif; color: #d4d4d4; }
        .swiper { width: 100%; height: 18rem; }
        .swiper-slide { background: #18181b; border: 1px solid #1f2937; border-radius: 0.5rem; padding: 1rem; }
    </style>
</head>
<body>
    <div id="root" class="min-h-screen bg-zinc-900 text-zinc-100" data-signals="{authenticated: false, version: '0.1.0', downloading: false}">
        <div class="p-4 border-b border-zinc-800">
            <h1 class="text-2xl font-bold text-white">Rhodesian Front Launcher</h1>
        </div>
        <div id="content" class="p-4">
            <p>Loading launcher...</p>
        </div>
    </div>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

// statusHandler renders status view.
func statusHandler(w http.ResponseWriter, r *http.Request) {
	authenticated := r.URL.Query().Get("authenticated") == "true"
	version := r.URL.Query().Get("version")
	if version == "" {
		version = "0.1.0"
	}

	html := fmt.Sprintf(`<div id="content" class="p-4">
	<p>%s</p>
	<p>Latest version: %s</p>
</div>`, map[bool]string{true: "Authenticated", false: "Not authenticated"}[authenticated], version)
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

// updateHandler initiates SSE update stream.
func updateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	fmt.Fprintf(w, "event: datastar-patch-signals\ndata: signals {\"downloading\": true}\n\n")
	w.(http.Flusher).Flush()
}

// launchHandler handles game launch.
func launchHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	fmt.Fprintf(w, "event: datastar-patch-signals\ndata: signals {\"authenticated\": false}\n\n")
	w.(http.Flusher).Flush()
}

// downloadProgressHandler streams download progress via SSE.
func downloadProgressHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
}