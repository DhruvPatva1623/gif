package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// blockFont is a 5-row block typeface (OpenTUI ASCIIFontRenderable,
// font:"block"). Only the glyphs GIF's banners use are defined; unknown
// runes fall back to a blank cell.
var blockFont = map[rune][5]string{
	'G': {" █████ ", "██     ", "██  ███", "██   ██", " █████ "},
	'I': {"██████", "  ██  ", "  ██  ", "  ██  ", "██████"},
	'F': {"██████", "██    ", "█████ ", "██    ", "██    "},
	' ': {"   ", "   ", "   ", "   ", "   "},
}

// ASCIIFont renders text in the block font; colors are applied per row as
// bands (OpenTUI's color array). Returns "" if any rune has no glyph.
func ASCIIFont(text string, colors ...lipgloss.Color) string {
	var rows [5]strings.Builder
	for i, r := range strings.ToUpper(text) {
		g, ok := blockFont[r]
		if !ok {
			return ""
		}
		for k := 0; k < 5; k++ {
			if i > 0 {
				rows[k].WriteString(" ")
			}
			rows[k].WriteString(g[k])
		}
	}
	out := make([]string, 5)
	for k := range rows {
		s := rows[k].String()
		if len(colors) > 0 {
			c := colors[k*len(colors)/5]
			s = lipgloss.NewStyle().Foreground(c).Render(s)
		}
		out[k] = s
	}
	return strings.Join(out, "\n")
}
