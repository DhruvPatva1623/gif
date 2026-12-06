package tui

import "github.com/charmbracelet/lipgloss"

// Theme tokens. OpenTUI has no global theme object — every renderable takes
// its own colors — so GIF centralises the values here and passes them to each
// component. Diff and Select colors use OpenTUI's documented defaults.
var theme = struct {
	Text, Muted, Faint           lipgloss.Color
	Border, BorderFocus          lipgloss.Color
	Accent, Accent2              lipgloss.Color
	Success, Warn, Error, Info   lipgloss.Color
	SelBg, SelFg                 lipgloss.Color
	BarBg, BarFg                 lipgloss.Color
	AddBg, DelBg                 lipgloss.Color
	AddSign, DelSign, Hunk, Gutr lipgloss.Color
}{
	Text:        "#E6E6E6",
	Muted:       "#8A8F98",
	Faint:       "#5A5F68",
	Border:      "#4C566A",
	BorderFocus: "#FAB283",
	Accent:      "#FAB283",
	Accent2:     "#5C9CF5",
	Success:     "#22C55E",
	Warn:        "#F5A742",
	Error:       "#EF4444",
	Info:        "#56B6C2",
	SelBg:       "#334455", // SelectRenderable selectedBackgroundColor default
	SelFg:       "#FAB283",
	BarBg:       "#1E222A",
	BarFg:       "#C8CCD4",
	AddBg:       "#1A4D1A", // DiffRenderable addedBg default
	DelBg:       "#4D1A1A", // DiffRenderable removedBg default
	AddSign:     "#22C55E", // addedSignColor default
	DelSign:     "#EF4444", // removedSignColor default
	Hunk:        "#5C9CF5",
	Gutr:        "#888888", // LineNumberRenderable fg default
}

func fg(c lipgloss.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(c) }

var (
	headerStyle    = lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
	footerStyle    = fg(theme.Muted)
	doneStyle      = lipgloss.NewStyle().Bold(true).Foreground(theme.Success)
	errStyle       = lipgloss.NewStyle().Bold(true).Foreground(theme.Error)
	statusBarStyle = lipgloss.NewStyle().Background(theme.BarBg).Foreground(theme.BarFg)
	keyStyle       = lipgloss.NewStyle().Background(theme.BarBg).Foreground(theme.Accent).Bold(true)
	sideHead       = lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
)
