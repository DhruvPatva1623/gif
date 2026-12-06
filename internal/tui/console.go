package tui

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// LogLevel matches OpenTUI console levels (debug/info/warn/error).
type LogLevel int

const (
	LevelDebug LogLevel = iota
	LevelInfo
	LevelWarn
	LevelError
)

func (l LogLevel) String() string {
	return [...]string{"DEBUG", "INFO ", "WARN ", "ERROR"}[l]
}

func (l LogLevel) color() lipgloss.Color {
	return [...]lipgloss.Color{theme.Muted, theme.Info, theme.Warn, theme.Error}[l]
}

type logEntry struct {
	at  time.Time
	lvl LogLevel
	msg string
}

// consoleStore is the process-wide capture buffer (OpenTUI: one console
// surface per renderer, maxStoredLogs 2000).
var consoleStore = struct {
	sync.Mutex
	entries []logEntry
}{}

const maxStoredLogs = 2000

// Logf records a line in the debug console.
func Logf(lvl LogLevel, format string, args ...any) {
	msg := strings.TrimRight(fmt.Sprintf(format, args...), "\n")
	consoleStore.Lock()
	defer consoleStore.Unlock()
	for _, ln := range strings.Split(msg, "\n") {
		consoleStore.entries = append(consoleStore.entries, logEntry{time.Now(), lvl, ln})
	}
	if n := len(consoleStore.entries); n > maxStoredLogs {
		consoleStore.entries = consoleStore.entries[n-maxStoredLogs:]
	}
}

func consoleEntries() []logEntry {
	consoleStore.Lock()
	defer consoleStore.Unlock()
	return append([]logEntry(nil), consoleStore.entries...)
}

// ClearConsole empties the capture buffer.
func ClearConsole() {
	consoleStore.Lock()
	consoleStore.entries = nil
	consoleStore.Unlock()
}

type consoleWriter struct{}

func (consoleWriter) Write(p []byte) (int, error) {
	s := string(p)
	lvl := LevelInfo
	switch ls := strings.ToLower(s); {
	case strings.Contains(ls, "error") || strings.Contains(ls, "fail"):
		lvl = LevelError
	case strings.Contains(ls, "warn"):
		lvl = LevelWarn
	}
	Logf(lvl, "%s", s)
	return len(p), nil
}

var captureOnce sync.Once

// captureStdLog routes the standard library logger into the console while
// the TUI owns the screen — stray log writes would otherwise corrupt the
// alternate screen. Set OTUI_USE_CONSOLE=false to opt out (OpenTUI's env).
func captureStdLog() {
	captureOnce.Do(func() {
		if os.Getenv("OTUI_USE_CONSOLE") == "false" {
			return
		}
		log.SetOutput(io.Writer(consoleWriter{}))
		log.SetFlags(0)
	})
}

// Console is OpenTUI's console overlay (consoleMode "console-overlay",
// position BOTTOM, sizePercent 30). toggle() cycles
// hidden → visible+focused → visible (blurred) → hidden.
// Focused keys: up/down scroll, shift+up/down first/last line, +/- resize
// by 5% (10–100), ctrl+s saves _console_<timestamp>.log, ctrl+l clears,
// esc blurs (does not hide).
type Console struct {
	Visible     bool
	Focused     bool
	SizePercent int
	scrollUp    int // rows scrolled up from the newest entry
	lastSaved   string
}

func NewConsole() Console {
	c := Console{SizePercent: 30}
	if os.Getenv("SHOW_CONSOLE") == "true" {
		c.Visible = true
	}
	return c
}

func (c *Console) Toggle() {
	switch {
	case !c.Visible:
		c.Visible, c.Focused = true, true
	case c.Focused:
		c.Focused = false
	default:
		c.Visible = false
	}
}

// IsToggleKey: backtick (OpenTUI docs' example binding) or F12.
func IsToggleKey(k string) bool { return k == "`" || k == "f12" }

// HandleKey consumes keys while focused.
func (c *Console) HandleKey(k string) bool {
	if !c.Visible || !c.Focused {
		return false
	}
	n := len(consoleEntries())
	switch k {
	case "up":
		c.scrollUp = min(c.scrollUp+1, max(0, n-1))
	case "down":
		c.scrollUp = max(0, c.scrollUp-1)
	case "shift+up", "home":
		c.scrollUp = max(0, n-1)
	case "shift+down", "end":
		c.scrollUp = 0
	case "+", "=":
		c.SizePercent = min(100, c.SizePercent+5)
	case "-", "_":
		c.SizePercent = max(10, c.SizePercent-5)
	case "ctrl+l":
		ClearConsole()
		c.scrollUp = 0
	case "ctrl+s":
		c.lastSaved = c.save()
	case "esc":
		c.Focused = false
	default:
		// Any other key (typing, enter, tab…) blurs the console and passes
		// through, so an open console never traps the user's input.
		c.Focused = false
		return false
	}
	return true
}

func (c *Console) save() string {
	name := fmt.Sprintf("_console_%d.log", time.Now().Unix())
	var b strings.Builder
	for _, e := range consoleEntries() {
		fmt.Fprintf(&b, "%s %s %s\n", e.at.Format(time.RFC3339), e.lvl, e.msg)
	}
	if err := os.WriteFile(name, []byte(b.String()), 0o644); err != nil {
		Logf(LevelError, "console save: %v", err)
		return ""
	}
	Logf(LevelInfo, "console saved to %s", name)
	return name
}

// Height returns the overlay height for a screen of totalH rows.
func (c *Console) Height(totalH int) int {
	return max(4, min(totalH, totalH*c.SizePercent/100))
}

// View renders the overlay box (w × Height(totalH)).
func (c *Console) View(w, totalH int) string {
	h := c.Height(totalH)
	inner := h - 2
	es := consoleEntries()
	end := max(0, len(es)-c.scrollUp)
	start := max(0, end-inner)
	var lines []string
	for _, e := range es[start:end] {
		lines = append(lines, fg(theme.Faint).Render(e.at.Format("15:04:05"))+" "+
			lipgloss.NewStyle().Foreground(e.lvl.color()).Bold(true).Render(e.lvl.String())+" "+
			fg(e.lvl.color()).Render(e.msg))
	}
	if len(lines) == 0 {
		lines = []string{fg(theme.Muted).Render("console empty — events and logs appear here")}
	}
	for len(lines) < inner {
		lines = append([]string{""}, lines...)
	}
	title := fmt.Sprintf("Console · %d", len(es))
	hint := "` toggle"
	if c.Focused {
		hint = "↑↓ scroll · +/- size · ctrl+s save · ctrl+l clear · esc blur"
	}
	return Box(strings.Join(lines, "\n"), w, h, BoxOpts{
		Title: title, BottomTitle: hint, BottomAlign: lipgloss.Right,
		BorderStyle: "rounded", BorderColor: theme.Accent2, Focused: c.Focused, PadX: 1,
	})
}

// overlayConsole draws the console over the bottom of a full-screen view.
func overlayConsole(view string, c *Console, w, h int) string {
	if !c.Visible {
		return view
	}
	return Overlay(view, c.View(w, h), 0, h-c.Height(h))
}
