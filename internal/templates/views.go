package templates

import (
	"fmt"
	"strings"
)

// Game represents a game in the carousel.
type Game struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Status    string `json:"status"`
	CardImage string `json:"card_image"`
}

// GameCarousel renders SwiperJS carousel HTML.
func GameCarousel(games []Game) (string, error) {
	var html string
	html += `<div id="game-carousel" class="w-full h-64 rounded-xl overflow-hidden relative">
<div class="swiper"><div class="swiper-wrapper">`

	for _, g := range games {
		cardImage := escapeAttr(g.CardImage)
		title := escapeAttr(g.Title)
		status := escapeAttr(g.Status)
		id := escapeAttr(g.ID)
		html += fmt.Sprintf(`<div class="swiper-slide bg-zinc-900 border border-zinc-800 rounded-lg p-4 flex flex-col justify-between">
<img src="%s" class="w-full h-40 object-cover rounded" alt="%s"/>
<div class="mt-2"><h3 class="text-white text-md font-semibold">%s</h3>
<p class="text-zinc-400 text-xs mt-1">%s</p></div>
<button data-on:click="@post('/games/launch/%s')" class="w-full bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-medium py-2 rounded transition-colors mt-3">Launch Game</button>
</div>`, cardImage, title, title, status, id)
	}

	html += `</div>
<div class="swiper-button-prev text-indigo-500"></div>
<div class="swiper-button-next text-indigo-500"></div>
</div></div>`
	return html, nil
}

// escapeAttr escapes a string for HTML attribute embedding.
func escapeAttr(s string) string {
	var b strings.Builder
	for _, c := range s {
		switch c {
		case '"':
			b.WriteString("&#34;")
		case '\'':
			b.WriteString("&#39;")
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteRune(c)
		}
	}
	return b.String()
}