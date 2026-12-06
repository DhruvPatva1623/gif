package tui

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var (
	mdInlineCode = regexp.MustCompile("`([^`]+)`")
	mdBold       = regexp.MustCompile(`\*\*([^*]+)\*\*|__([^_]+)__`)
	mdItalic     = regexp.MustCompile(`(^|[^*\w])\*([^*\s][^*]*)\*|(^|[^_\w])_([^_\s][^_]*)_`)
	mdStrike     = regexp.MustCompile(`~~([^~]+)~~`)
	mdLink       = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	mdOrdered    = regexp.MustCompile(`^(\s*)(\d+)[.)]\s+(.*)$`)
	mdBullet     = regexp.MustCompile(`^(\s*)[-*+]\s+(.*)$`)
	mdTask       = regexp.MustCompile(`^\[( |x|X)\]\s+(.*)$`)
	mdTableSep   = regexp.MustCompile(`^\|?\s*:?-{2,}:?\s*(\|\s*:?-{2,}:?\s*)*\|?$`)
)

// MarkdownInline styles inline spans with markers concealed (OpenTUI
// MarkdownRenderable conceal:true): `code`, **bold**, *italic*, ~~strike~~,
// [text](url).
func MarkdownInline(s string) string {
	code := lipgloss.NewStyle().Foreground(theme.Accent).Background(lipgloss.Color("#2A2F3A"))
	// Protect inline code from the other rules.
	var spans []string
	s = mdInlineCode.ReplaceAllStringFunc(s, func(m string) string {
		spans = append(spans, code.Render(" "+m[1:len(m)-1]+" "))
		return "\x00" + string(rune('0'+len(spans)-1)) + "\x00"
	})
	s = mdLink.ReplaceAllStringFunc(s, func(m string) string {
		p := mdLink.FindStringSubmatch(m)
		return lipgloss.NewStyle().Foreground(theme.Accent2).Underline(true).Render(p[1]) + fg(theme.Faint).Render(" ("+p[2]+")")
	})
	s = mdBold.ReplaceAllStringFunc(s, func(m string) string {
		p := mdBold.FindStringSubmatch(m)
		return lipgloss.NewStyle().Bold(true).Render(p[1] + p[2])
	})
	s = mdStrike.ReplaceAllStringFunc(s, func(m string) string {
		return lipgloss.NewStyle().Strikethrough(true).Render(m[2 : len(m)-2])
	})
	s = mdItalic.ReplaceAllStringFunc(s, func(m string) string {
		p := mdItalic.FindStringSubmatch(m)
		if p[2] != "" {
			return p[1] + lipgloss.NewStyle().Italic(true).Render(p[2])
		}
		return p[3] + lipgloss.NewStyle().Italic(true).Render(p[4])
	})
	for i, sp := range spans {
		s = strings.Replace(s, "\x00"+string(rune('0'+i))+"\x00", sp, 1)
	}
	return s
}

// RenderMarkdown is OpenTUI's MarkdownRenderable for the terminal: headings,
// paragraphs, bullet/ordered lists with task markers, blockquotes, rules,
// tables (tableOptions style "columns") and fenced code blocks rendered via
// Code + LineNumber. w sizes rules and tables (w <= 0 → 60).
func RenderMarkdown(md string, w int) string {
	if w <= 0 {
		w = 60
	}
	h1 := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
	h2 := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent2)
	h3 := lipgloss.NewStyle().Bold(true).Foreground(theme.Text)
	quote := lipgloss.NewStyle().Foreground(theme.Muted).Italic(true)
	bullet := fg(theme.Accent)
	bar := fg(theme.Faint).Render("│ ")

	src := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	var out []string
	for i := 0; i < len(src); i++ {
		ln := src[i]
		t := strings.TrimSpace(ln)
		switch {
		case strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~"):
			fence := t[:3]
			lang := strings.TrimSpace(t[3:])
			var body []string
			for i++; i < len(src) && !strings.HasPrefix(strings.TrimSpace(src[i]), fence); i++ {
				body = append(body, src[i])
			}
			label := lang
			if label == "" {
				label = "code"
			}
			out = append(out, fg(theme.Faint).Render("╭─ ")+fg(theme.Muted).Render(label))
			for _, cl := range strings.Split(RenderCode(strings.Join(body, "\n"), lang, true, 0), "\n") {
				out = append(out, bar+cl)
			}
			out = append(out, fg(theme.Faint).Render("╰─"))
		case strings.HasPrefix(t, "#"):
			level := len(t) - len(strings.TrimLeft(t, "#"))
			text := MarkdownInline(strings.TrimSpace(t[level:]))
			switch level {
			case 1:
				out = append(out, h1.Render("█ ")+h1.Render(text))
			case 2:
				out = append(out, h2.Render("▌ ")+h2.Render(text))
			default:
				out = append(out, h3.Render(text))
			}
		case t == "---" || t == "***" || t == "___":
			out = append(out, fg(theme.Faint).Render(strings.Repeat("─", w)))
		case strings.HasPrefix(t, ">"):
			out = append(out, fg(theme.Accent2).Render("▎ ")+quote.Render(MarkdownInline(strings.TrimSpace(strings.TrimPrefix(t, ">")))))
		case strings.HasPrefix(t, "|") && i+1 < len(src) && mdTableSep.MatchString(strings.TrimSpace(src[i+1])):
			var rows [][]string
			rows = append(rows, splitRow(t))
			for i += 2; i < len(src) && strings.HasPrefix(strings.TrimSpace(src[i]), "|"); i++ {
				rows = append(rows, splitRow(strings.TrimSpace(src[i])))
			}
			i--
			out = append(out, renderTable(rows, w)...)
		case mdBullet.MatchString(ln):
			m := mdBullet.FindStringSubmatch(ln)
			indent, text := m[1], m[2]
			mark := bullet.Render("•")
			if tm := mdTask.FindStringSubmatch(text); tm != nil {
				text = tm[2]
				mark = fg(theme.Muted).Render("☐")
				if tm[1] != " " {
					mark = fg(theme.Success).Render("☑")
				}
			}
			out = append(out, indent+mark+" "+MarkdownInline(text))
		case mdOrdered.MatchString(ln):
			m := mdOrdered.FindStringSubmatch(ln)
			out = append(out, m[1]+bullet.Render(m[2]+".")+" "+MarkdownInline(m[3]))
		default:
			out = append(out, MarkdownInline(ln))
		}
	}
	// collapse runs of blank lines
	var res []string
	for _, l := range out {
		if strings.TrimSpace(ansi.Strip(l)) == "" && len(res) > 0 && strings.TrimSpace(ansi.Strip(res[len(res)-1])) == "" {
			continue
		}
		res = append(res, l)
	}
	return strings.TrimRight(strings.Join(res, "\n"), "\n")
}

func splitRow(r string) []string {
	r = strings.TrimSuffix(strings.TrimPrefix(r, "|"), "|")
	cells := strings.Split(r, "|")
	for i := range cells {
		cells[i] = MarkdownInline(strings.TrimSpace(cells[i]))
	}
	return cells
}

func renderTable(rows [][]string, w int) []string {
	cols := 0
	for _, r := range rows {
		cols = max(cols, len(r))
	}
	widths := make([]int, cols)
	for _, r := range rows {
		for c, cell := range r {
			widths[c] = max(widths[c], ansi.StringWidth(cell))
		}
	}
	// shrink widest columns until the table fits
	total := func() int {
		s := 0
		for _, x := range widths {
			s += x + 3
		}
		return s
	}
	for total() > w {
		wi := 0
		for c := range widths {
			if widths[c] > widths[wi] {
				wi = c
			}
		}
		if widths[wi] <= 4 {
			break
		}
		widths[wi]--
	}
	sep := fg(theme.Faint)
	head := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent)
	var out []string
	for ri, r := range rows {
		var b strings.Builder
		for c := 0; c < cols; c++ {
			cell := ""
			if c < len(r) {
				cell = r[c]
			}
			cell = padRight(ansi.Truncate(cell, widths[c], "…"), widths[c])
			if ri == 0 {
				cell = head.Render(ansi.Strip(cell))
			}
			if c > 0 {
				b.WriteString(sep.Render(" │ "))
			} else {
				b.WriteString(" ")
			}
			b.WriteString(cell)
		}
		out = append(out, b.String())
		if ri == 0 {
			var s strings.Builder
			s.WriteString("─")
			for c := 0; c < cols; c++ {
				if c > 0 {
					s.WriteString("─┼─")
				}
				s.WriteString(strings.Repeat("─", widths[c]))
			}
			out = append(out, sep.Render(s.String()))
		}
	}
	return out
}
