package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// BoxOpts mirrors OpenTUI's BoxRenderable border options: borderStyle,
// borderColor, title/titleAlignment, bottomTitle/bottomTitleAlignment.
// Focused swaps the border to the focus color (OpenTUI apps do this by
// changing borderColor on focus/blur).
type BoxOpts struct {
	Title       string
	TitleAlign  lipgloss.Position // lipgloss.Left (default) | Center | Right
	BottomTitle string
	BottomAlign lipgloss.Position
	BorderStyle string // "single" (default) | "rounded" | "double" | "heavy"
	BorderColor lipgloss.Color
	Focused     bool
	PadX        int
}

func borderFor(style string) lipgloss.Border {
	switch style {
	case "rounded":
		return lipgloss.RoundedBorder()
	case "double":
		return lipgloss.DoubleBorder()
	case "heavy":
		return lipgloss.ThickBorder()
	default:
		return lipgloss.NormalBorder()
	}
}

// Box renders content inside a border occupying exactly w×h cells.
// Content lines are truncated (not wrapped) to the inner width and the
// block is padded/clipped to the inner height — callers wrap beforehand.
func Box(content string, w, h int, o BoxOpts) string {
	if w < 4 {
		w = 4
	}
	if h < 2 {
		h = 2
	}
	b := borderFor(o.BorderStyle)
	col := theme.Border
	if o.BorderColor != "" {
		col = o.BorderColor
	}
	if o.Focused {
		col = theme.BorderFocus
	}
	bs := fg(col)
	ts := lipgloss.NewStyle().Foreground(col).Bold(true)
	innerW := w - 2
	padX := o.PadX
	if innerW-2*padX < 1 {
		padX = 0
	}
	textW := innerW - 2*padX

	out := make([]string, 0, h)
	out = append(out, borderLine(b.TopLeft, b.Top, b.TopRight, innerW, o.Title, o.TitleAlign, bs, ts))
	pad := strings.Repeat(" ", padX)
	for _, ln := range fitLines(content, textW, h-2) {
		out = append(out, bs.Render(b.Left)+pad+ln+pad+bs.Render(b.Right))
	}
	out = append(out, borderLine(b.BottomLeft, b.Bottom, b.BottomRight, innerW, o.BottomTitle, o.BottomAlign, bs, ts))
	return strings.Join(out, "\n")
}

// borderLine draws one horizontal border with an optional inset title.
func borderLine(l, fill, r string, n int, title string, align lipgloss.Position, bs, ts lipgloss.Style) string {
	if title == "" || n < 5 {
		return bs.Render(l + strings.Repeat(fill, max(0, n)) + r)
	}
	t := " " + ansi.Truncate(title, n-4, "…") + " "
	tw := ansi.StringWidth(t)
	rest := n - tw
	var left int
	switch align {
	case lipgloss.Center:
		left = rest / 2
	case lipgloss.Right:
		left = rest - 1
	default:
		left = 1
	}
	left = max(0, min(left, rest))
	return bs.Render(l+strings.Repeat(fill, left)) + ts.Render(t) + bs.Render(strings.Repeat(fill, rest-left)+r)
}

// fitLines truncates/pads every line to exactly w cells and the block to
// exactly h lines (keeping the top).
func fitLines(content string, w, h int) []string {
	if h <= 0 {
		return nil
	}
	src := strings.Split(content, "\n")
	out := make([]string, h)
	for i := 0; i < h; i++ {
		ln := ""
		if i < len(src) {
			ln = src[i]
		}
		out[i] = padRight(ansi.Truncate(ln, w, "…"), w)
	}
	return out
}

// padRight pads a (possibly styled) string with spaces to w cells.
func padRight(s string, w int) string {
	if d := w - ansi.StringWidth(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

// Overlay composites top over base with its top-left corner at (x, y),
// like an OpenTUI position:"absolute" child with a higher zIndex.
func Overlay(base, top string, x, y int) string {
	bl := strings.Split(base, "\n")
	for i, tl := range strings.Split(top, "\n") {
		row := y + i
		if row < 0 || row >= len(bl) {
			continue
		}
		line := bl[row]
		lw := ansi.StringWidth(line)
		tw := ansi.StringWidth(tl)
		left := padRight(ansi.Truncate(line, x, ""), x)
		right := ""
		if x+tw < lw {
			right = ansi.Cut(line, x+tw, lw)
		}
		bl[row] = left + "\x1b[0m" + tl + "\x1b[0m" + right
	}
	return strings.Join(bl, "\n")
}
