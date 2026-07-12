package templates

import (
	"fmt"
	"net/http"
)

// Handler returns the HTTP handler for Datastar-rendered templates.
// Must be used with Wails AssetOptions to preserve runtime routes.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", homeHandler)
	mux.HandleFunc("GET /status", statusHandler)
	mux.HandleFunc("GET /update", updateHandler)
	mux.HandleFunc("POST /launch", launchHandler)
	mux.HandleFunc("GET /download-progress", downloadProgressHandler)
	mux.HandleFunc("GET /games", gamesHandler)
	return mux
}

// homeHandler renders the main launcher page.
func homeHandler(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8"/><meta content="width=device-width, initial-scale=1.0" name="viewport"/>
    <title>Rhodesian Front Launcher</title>
    <script type="module" src="https://cdn.jsdelivr.net/gh/starfederation/datastar@v1.0.0-RC.7/bundles/datastar.js"></script>
    <script type="module" src="https://cdn.jsdelivr.net/npm/swiper@11/swiper-bundle.esm.browser.min.js"></script>
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swiper@11/swiper-bundle.css">
    <style>
        body { background:#121212; font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","Roboto",sans-serif; color:#d4d4d4; }
        .swiper { width:100%; height:18rem; }
        .swiper-slide { background:#18181b; border:1px solid #1f2937; border-radius:.5rem; padding:1rem; display:flex; flex-direction:column; }
        .swiper-button-prev,.swiper-button-next { color:#6366f1; }
        .titlebar { -webkit-app-region: drag; }
        .titlebar button { -webkit-app-region: no-drag; }
    </style>
</head>
<body>
    <div id="root" class="flex flex-col h-screen bg-zinc-900 text-zinc-100" data-signals="{authenticated:false,version:'0.1.0',downloading:false}">
        <div class="titlebar flex items-center justify-between h-10 bg-zinc-950 border-b border-zinc-800 select-none">
            <div class="flex-1 px-4 text-sm font-medium text-zinc-400">Rhodesian Front Launcher</div>
            <div class="flex items-center">
                <button class="w-10 h-10 flex items-center justify-center hover:bg-zinc-800" data-on:click="$app.MinimizeWindow()" title="Minimize">
                    <svg class="w-4 h-4 text-zinc-400" viewBox="0 0 24 24"><path fill="currentColor" d="M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6z"/></svg>
                </button>
                <button class="w-10 h-10 flex items-center justify-center hover:bg-red-600" data-on:click="$app.ExitWindow()" title="Exit">
                    <svg class="w-4 h-4 text-zinc-400" viewBox="0 0 24 24"><path fill="currentColor" d="M6 19L19 6l.71-.71L19 5l-13 13-1 7z"/></svg>
                </button>
            </div>
        </div>
        <div class="p-4 border-b border-zinc-800"><h1 class="text-2xl font-bold text-white">Rhodesian Front Launcher</h1></div>
        <div id="content" class="p-4" data-on:load="@get('/games')" data-loader="Loading games..."><p>Loading launcher...</p></div>
    </div>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

// statusHandler renders status view.
func statusHandler(w http.ResponseWriter, r *http.Request) {
	auth := r.URL.Query().Get("authenticated") == "true"
	ver := r.URL.Query().Get("version")
	if ver == "" {
		ver = "0.1.0"
	}
	html := fmt.Sprintf(`<div id="content" class="p-4"><p>%s</p><p>Latest version: %s</p></div>`,
		map[bool]string{true: "Authenticated", false: "Not authenticated"}[auth], escapeAttr(ver))
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

// updateHandler initiates SSE update stream.
func updateHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "event: datastar-patch-signals\ndata: signals {\"downloading\":true}\n\n")
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

// launchHandler handles game launch.
func launchHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "event: datastar-patch-signals\ndata: signals {\"authenticated\":false}\n\n")
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

// gamesHandler renders the game carousel via SSE.
func gamesHandler(w http.ResponseWriter, r *http.Request) {
	games := []Game{
		{ID: "game1", Title: "Game One", Status: "Ready", CardImage: "https://placehold.co/300x200/18181b/6366f1?text=Game+1"},
		{ID: "game2", Title: "Game Two", Status: "Update Available", CardImage: "https://placehold.co/300x200/18181b/6366f1?text=Game+2"},
		{ID: "game3", Title: "Game Three", Status: "Not Installed", CardImage: "https://placehold.co/300x200/18181b/6366f1?text=Game+3"},
	}
	html, _ := GameCarousel(games)
	fmt.Fprintf(w, "event: datastar-patch-elements\ndata: elements %s\n\n", html)
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

// downloadProgressHandler streams download progress via SSE.
func downloadProgressHandler(w http.ResponseWriter, r *http.Request) {
	// Handled by SSEStream - placeholder for middleware chain
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
}