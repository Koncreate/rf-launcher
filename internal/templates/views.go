// Package templates provides Datastar templates and SSE helpers for the launcher UI.
package templates

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Game represents a game in the carousel.
type Game struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Status    string `json:"status"`
	CardImage string `json:"card_image"`
}

// SSEProgress sends progress update via Datastar SSE.
func SSEProgress(w http.ResponseWriter, path string, downloaded, total int64) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	progress := float64(downloaded) / float64(total) * 100
	if total == 0 {
		progress = 0
	}

	html := fmt.Sprintf(`<div id="action-panel-%s" class="w-full bg-zinc-800 p-4 rounded border border-zinc-700">
<div class="flex justify-between text-xs text-zinc-300 mb-1">
<span>Downloading...</span>
<span class="font-mono text-indigo-400">%.1f%%</span>
</div>
<div class="w-full bg-zinc-950 h-2 rounded overflow-hidden">
<div class="bg-indigo-500 h-full transition-all duration-75" style="width: %.1f%%"></div>
</div>
</div>`, path, progress, progress)

	fmt.Fprintf(w, "event: datastar-patch-elements\ndata: elements %s\n\n", html)
	w.(http.Flusher).Flush()
}

// SSESignals sends signal updates via SSE.
func SSESignals(w http.ResponseWriter, signals map[string]any) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	json, _ := json.Marshal(signals)
	fmt.Fprintf(w, "event: datastar-patch-signals\ndata: signals %s\n\n", json)
	w.(http.Flusher).Flush()
}

// SSEDone sends completion state via SSE.
func SSEDone(w http.ResponseWriter, path string, version string) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	html := fmt.Sprintf(`<div id="action-panel-%s">
<button data-on:click="@post('/games/launch/%s')" class="w-full bg-emerald-600 hover:bg-emerald-500 text-white text-sm py-2 rounded font-semibold">
Launch Ready %s
</button>
</div>`, path, path, version)

	fmt.Fprintf(w, "event: datastar-patch-elements\ndata: elements %s\n\n", html)
	w.(http.Flusher).Flush()
}

// GameCarousel renders SwiperJS carousel HTML.
func GameCarousel(games []Game) (string, error) {
	var html string
	html += `<div class="swiper w-full h-72 rounded-xl overflow-hidden relative">
<div class="swiper-wrapper">`

	for _, g := range games {
		html += fmt.Sprintf(`
<div class="swiper-slide bg-zinc-900 border border-zinc-800 rounded-lg p-4 flex flex-col justify-between">
<img src="%s" class="w-full h-40 object-cover rounded" alt="%s" />
<div class="mt-2">
<h3 class="text-white text-md font-semibold">%s</h3>
<p class="text-zinc-400 text-xs mt-1">%s</p>
</div>
<button data-on:click="@post('/games/launch/%s')" class="w-full bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-medium py-2 rounded transition-colors mt-3">
Launch Game
</button>
</div>`, g.CardImage, g.Title, g.Title, g.Status, g.ID)
	}

	html += `
<div class="swiper-button-prev text-indigo-500"></div>
<div class="swiper-button-next text-indigo-500"></div>
</div></div>`
	return html, nil
}