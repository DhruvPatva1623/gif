package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// barStyled lays out left/right segments (already styled) on one row of
// exactly width cells (OpenTUI status-bar pattern: justifyContent
// space-between). On overflow the right segment is clipped first, then the
// left, so the row never wraps and breaks the full-screen layout.
func barStyled(width int, left, right string) string {
	return barFill(width, left, right, lipgloss.NewStyle())
}

// barFill is barStyled with the gap painted in fill (e.g. a bar background).
func barFill(width int, left, right string, fill lipgloss.Style) string {
	lw, rw := ansi.StringWidth(left), ansi.StringWidth(right)
	if lw+rw+1 > width {
		right = ansi.Truncate(right, max(0, width-lw-1), "")
		rw = ansi.StringWidth(right)
		if lw+rw+1 > width {
			left = ansi.Truncate(left, max(0, width-1), "…")
			lw, right, rw = ansi.StringWidth(left), "", 0
		}
	}
	gap := max(0, width-lw-rw)
	return left + fill.Render(strings.Repeat(" ", gap)) + right
}

// bar is barStyled for plain text, wrapped in a single style.
func bar(width int, left, right string, style lipgloss.Style) string {
	return style.Render(barStyled(width, left, right))
}

// padLines pads a block with blank lines to exactly want lines
// (or truncates from the top keeping the last lines).
func padLines(block string, want int) string {
	if want <= 0 {
		return ""
	}
	lines := strings.Split(block, "\n")
	if len(lines) > want {
		lines = lines[len(lines)-want:]
	}
	for len(lines) < want {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}
