package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Option is one Select/TabSelect entry ({name, description, value} in OpenTUI).
type Option struct {
	Name  string
	Desc  string
	Value string
}

// Select is OpenTUI's SelectRenderable: a vertical list with keyboard
// navigation. Keys: up/k, down/j, shift+up/shift+down (FastStep items),
// enter selects (ITEM_SELECTED). Filterable adds type-to-filter (used by
// the Ctrl+P palette); in that mode j/k are typed, not navigation.
type Select struct {
	Options             []Option
	Index               int // index into the visible (filtered) list
	WrapSelection       bool
	FastStep            int
	ShowDescription     bool
	ShowScrollIndicator bool
	Filterable          bool
	Filter              string
}

func NewSelect(opts []Option) Select {
	return Select{Options: opts, FastStep: 5, ShowDescription: true, ShowScrollIndicator: true}
}

// Visible returns the options matching the current filter.
func (s *Select) Visible() []Option {
	if s.Filter == "" {
		return s.Options
	}
	f := strings.ToLower(s.Filter)
	var out []Option
	for _, o := range s.Options {
		if strings.Contains(strings.ToLower(o.Name), f) || strings.Contains(strings.ToLower(o.Desc), f) {
			out = append(out, o)
		}
	}
	return out
}

// SelectValue moves the cursor to the option whose Value (or Name) is v.
func (s *Select) SelectValue(v string) {
	for i, o := range s.Visible() {
		if o.Value == v || o.Name == v {
			s.Index = i
			return
		}
	}
}

func (s *Select) Move(d int) {
	n := len(s.Visible())
	if n == 0 {
		s.Index = 0
		return
	}
	i := s.Index + d
	if s.WrapSelection {
		i = ((i % n) + n) % n
	} else {
		i = max(0, min(i, n-1))
	}
	s.Index = i
}

// Selected returns the highlighted option.
func (s *Select) Selected() (Option, bool) {
	v := s.Visible()
	if s.Index < 0 || s.Index >= len(v) {
		return Option{}, false
	}
	return v[s.Index], true
}

// HandleKey applies a key. handled reports whether the Select consumed it;
// selected is true on enter with a valid item.
func (s *Select) HandleKey(k string, runes []rune) (handled, selected bool) {
	step := max(1, s.FastStep)
	switch k {
	case "up":
		s.Move(-1)
	case "down":
		s.Move(1)
	case "shift+up":
		s.Move(-step)
	case "shift+down":
		s.Move(step)
	case "enter":
		_, ok := s.Selected()
		return true, ok
	case "k", "j":
		if !s.Filterable {
			if k == "k" {
				s.Move(-1)
			} else {
				s.Move(1)
			}
			return true, false
		}
		s.Filter += k
		s.Index = 0
	case "backspace":
		if !s.Filterable || s.Filter == "" {
			return s.Filterable, false
		}
		r := []rune(s.Filter)
		s.Filter = string(r[:len(r)-1])
		s.Index = 0
	default:
		if s.Filterable && len(runes) > 0 {
			s.Filter += string(runes)
			s.Index = 0
			return true, false
		}
		return false, false
	}
	return true, false
}

// View renders the list into exactly w×h cells, keeping the cursor in view.
func (s *Select) View(w, h int) string {
	if h <= 0 || w <= 0 {
		return ""
	}
	vis := s.Visible()
	if len(vis) == 0 {
		return strings.Join(fitLines(fg(theme.Muted).Render("  no matches"), w, h), "\n")
	}
	bodyW := w
	scroll := s.ShowScrollIndicator && len(vis) > h
	if scroll {
		bodyW = w - 1
	}
	start := max(0, min(s.Index-h/2, len(vis)-h))
	nameW := 0
	for _, o := range vis {
		nameW = max(nameW, ansi.StringWidth(o.Name))
	}
	nameW = min(nameW, max(8, bodyW/3))
	sel := lipgloss.NewStyle().Background(theme.SelBg).Foreground(theme.SelFg).Bold(true)
	selDesc := lipgloss.NewStyle().Background(theme.SelBg).Foreground(theme.Text)
	desc := fg(theme.Muted)
	bar := scrollbar(h, len(vis), h, start)
	rows := make([]string, h)
	for r := 0; r < h; r++ {
		i := start + r
		line := ""
		if i < len(vis) {
			o := vis[i]
			ind := "  "
			if i == s.Index {
				ind = "▶ "
			}
			name := padRight(ansi.Truncate(o.Name, nameW, "…"), nameW)
			d := ""
			if s.ShowDescription && o.Desc != "" {
				d = "  " + o.Desc
			}
			plainW := bodyW - ansi.StringWidth(ind+name)
			d = padRight(ansi.Truncate(d, max(0, plainW), "…"), max(0, plainW))
			if i == s.Index {
				line = sel.Render(ind+name) + selDesc.Render(d)
			} else {
				line = fg(theme.Text).Render(ind+name) + desc.Render(d)
			}
		} else {
			line = strings.Repeat(" ", bodyW)
		}
		if scroll {
			line += bar[r]
		}
		rows[r] = line
	}
	return strings.Join(rows, "\n")
}

// scrollbar returns h single-cell cells: a proportional thumb on a track
// (OpenTUI ScrollBarRenderable equivalent).
func scrollbar(h, total, visible, offset int) []string {
	out := make([]string, h)
	track, thumb := fg(theme.Faint).Render("│"), fg(theme.Accent2).Render("┃")
	if total <= visible || h <= 0 {
		for i := range out {
			out[i] = " "
		}
		return out
	}
	size := max(1, h*visible/total)
	maxOff := total - visible
	pos := 0
	if maxOff > 0 {
		pos = (h - size) * offset / maxOff
	}
	for i := range out {
		if i >= pos && i < pos+size {
			out[i] = thumb
		} else {
			out[i] = track
		}
	}
	return out
}

// TabSelect is OpenTUI's TabSelectRenderable: a horizontal tab strip.
// Keys: left/[ and right/] move, enter selects. The strip scrolls with
// arrows when tabs overflow the width.
type TabSelect struct {
	Options       []Option
	Index         int
	TabWidth      int
	WrapSelection bool
	ShowUnderline bool
}

func NewTabSelect(opts []Option) TabSelect {
	return TabSelect{Options: opts, TabWidth: 14, ShowUnderline: true}
}

func (t *TabSelect) Move(d int) {
	n := len(t.Options)
	if n == 0 {
		return
	}
	i := t.Index + d
	if t.WrapSelection {
		i = ((i % n) + n) % n
	} else {
		i = max(0, min(i, n-1))
	}
	t.Index = i
}

// HandleKey: changed reports a SELECTION_CHANGED; selected an ITEM_SELECTED.
func (t *TabSelect) HandleKey(k string) (changed, selected bool) {
	old := t.Index
	switch k {
	case "left", "[":
		t.Move(-1)
	case "right", "]":
		t.Move(1)
	case "enter":
		return false, true
	default:
		return false, false
	}
	return t.Index != old, false
}

// Height is 2 with an underline row, else 1.
func (t *TabSelect) Height() int {
	if t.ShowUnderline {
		return 2
	}
	return 1
}

func (t *TabSelect) View(w int, focused bool) string {
	tw := max(6, t.TabWidth)
	fit := max(1, (w-2)/tw)
	start := 0
	if t.Index >= fit {
		start = t.Index - fit + 1
	}
	end := min(len(t.Options), start+fit)
	selCol := theme.SelFg
	if !focused {
		selCol = theme.Text
	}
	sel := lipgloss.NewStyle().Background(theme.SelBg).Foreground(selCol).Bold(true)
	norm := fg(theme.Muted)
	var top, under strings.Builder
	arrowL, arrowR := " ", " "
	if start > 0 {
		arrowL = "‹"
	}
	if end < len(t.Options) {
		arrowR = "›"
	}
	top.WriteString(fg(theme.Accent2).Render(arrowL))
	under.WriteString(" ")
	for i := start; i < end; i++ {
		label := lipgloss.PlaceHorizontal(tw, lipgloss.Center, ansi.Truncate(t.Options[i].Name, tw-2, "…"))
		if i == t.Index {
			top.WriteString(sel.Render(label))
			under.WriteString(fg(theme.Accent).Render(strings.Repeat("━", tw)))
		} else {
			top.WriteString(norm.Render(label))
			under.WriteString(fg(theme.Faint).Render(strings.Repeat("─", tw)))
		}
	}
	used := 1 + (end-start)*tw
	top.WriteString(strings.Repeat(" ", max(0, w-used-1)) + fg(theme.Accent2).Render(arrowR))
	under.WriteString(fg(theme.Faint).Render(strings.Repeat("─", max(0, w-used))))
	if !t.ShowUnderline {
		return ansi.Truncate(top.String(), w, "")
	}
	return ansi.Truncate(top.String(), w, "") + "\n" + ansi.Truncate(under.String(), w, "")
}

// IndexAt maps a column on the tab row (as drawn by View with width w) to a
// tab index, or -1 — for mouse clicks.
func (t *TabSelect) IndexAt(x, w int) int {
	tw := max(6, t.TabWidth)
	fit := max(1, (w-2)/tw)
	start := 0
	if t.Index >= fit {
		start = t.Index - fit + 1
	}
	if x < 1 {
		return -1
	}
	i := start + (x-1)/tw
	if i >= len(t.Options) || i >= start+fit {
		return -1
	}
	return i
}
