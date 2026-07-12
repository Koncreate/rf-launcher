package templates

import (
	"fmt"
	"net/http"
)

// SSEProgress sends download progress update.
func SSEProgress(w http.ResponseWriter, path string, downloaded, total int64) {
	prog := float64(downloaded) / float64(total) * 100
	if total == 0 {
		prog = 0
	}
	html := fmt.Sprintf(`<div id="action-panel-%s" class="w-full bg-zinc-800 p-4 rounded border border-zinc-700">
<div class="flex justify-between text-xs text-zinc-300 mb-1">
<span>Downloading...</span>
<span class="font-mono text-indigo-400">%.1f%%</span>
</div>
<div class="w-full bg-zinc-950 h-2 rounded overflow-hidden">
<div class="bg-indigo-500 h-full transition-all duration-75" style="width: %.1f%%"></div>
</div>
</div>`, escapeAttr(path), prog, prog)
	fmt.Fprintf(w, "event: datastar-patch-elements\ndata: elements %s\n\n", html)
	w.(http.Flusher).Flush()
}

// SSEDone sends completion state.
func SSEDone(w http.ResponseWriter, path, version string) {
	html := fmt.Sprintf(`<div id="action-panel-%s">
<button data-on:click="@post('/games/launch/%s')" class="w-full bg-emerald-600 hover:bg-emerald-500 text-white text-sm py-2 rounded font-semibold">
Launch Ready %s
</button>
</div>`, escapeAttr(path), escapeAttr(path), escapeAttr(version))
	fmt.Fprintf(w, "event: datastar-patch-elements\ndata: elements %s\n\n", html)
	w.(http.Flusher).Flush()
}