package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
)

// SyntaxStyle maps token scopes to styles — OpenTUI's
// SyntaxStyle.fromStyles({keyword, string, comment, …}) equivalent.
type SyntaxStyle map[string]lipgloss.Style

// DefaultSyntax is GIF's syntax theme (scopes follow Tree-sitter names).
var DefaultSyntax = SyntaxStyle{
	"keyword":  lipgloss.NewStyle().Foreground(lipgloss.Color("#C678DD")),
	"string":   lipgloss.NewStyle().Foreground(lipgloss.Color("#98C379")),
	"comment":  lipgloss.NewStyle().Foreground(lipgloss.Color("#5C6370")).Italic(true),
	"number":   lipgloss.NewStyle().Foreground(lipgloss.Color("#D19A66")),
	"function": lipgloss.NewStyle().Foreground(lipgloss.Color("#61AFEF")),
	"type":     lipgloss.NewStyle().Foreground(lipgloss.Color("#E5C07B")),
	"default":  lipgloss.NewStyle().Foreground(theme.Text),
}

type langSpec struct {
	keywords     map[string]bool
	types        map[string]bool
	lineComment  []string
	blockOpen    string
	blockClose   string
	quotes       string // string delimiters
	rawMultiline string // delimiter that may span lines (Go/JS backtick)
}

func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

var langs = map[string]langSpec{
	"go": {
		keywords:    words("break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var nil true false iota"),
		types:       words("bool byte complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr any comparable"),
		lineComment: []string{"//"},
		blockOpen:   "/*", blockClose: "*/", quotes: `"'`, rawMultiline: "`",
	},
	"typescript": {
		keywords:    words("abstract as async await break case catch class const continue debugger default delete do else enum export extends false finally for from function if implements import in instanceof interface let new null of private protected public readonly return static super switch this throw true try type typeof undefined var void while yield"),
		types:       words("string number boolean any unknown never void object Promise Array Record"),
		lineComment: []string{"//"},
		blockOpen:   "/*", blockClose: "*/", quotes: `"'`, rawMultiline: "`",
	},
	"python": {
		keywords:    words("and as assert async await break class continue def del elif else except False finally for from global if import in is lambda None nonlocal not or pass raise return True try while with yield self"),
		types:       words("int float str bool list dict set tuple bytes object"),
		lineComment: []string{"#"},
		quotes:      `"'`,
	},
	"rust": {
		keywords:    words("as async await break const continue crate dyn else enum extern false fn for if impl in let loop match mod move mut pub ref return self Self static struct super trait true type unsafe use where while"),
		types:       words("i8 i16 i32 i64 i128 isize u8 u16 u32 u64 u128 usize f32 f64 bool char str String Vec Option Result Box"),
		lineComment: []string{"//"},
		blockOpen:   "/*", blockClose: "*/", quotes: `"`,
	},
	"zig": {
		keywords:    words("const var fn pub return if else while for switch break continue defer errdefer try catch struct enum union error comptime inline null undefined true false test usingnamespace orelse and or"),
		types:       words("u8 u16 u32 u64 usize i8 i16 i32 i64 isize f32 f64 bool void anytype type"),
		lineComment: []string{"//"},
		quotes:      `"'`,
	},
	"bash": {
		keywords:    words("if then else elif fi for while do done case esac in function return export local echo exit set"),
		lineComment: []string{"#"},
		quotes:      `"'`,
	},
}

var langAlias = map[string]string{
	"golang": "go", "ts": "typescript", "tsx": "typescript", "js": "typescript", "jsx": "typescript",
	"javascript": "typescript", "py": "python", "rs": "rust", "sh": "bash", "shell": "bash",
	"powershell": "bash", "ps1": "bash", "zsh": "bash",
}

// FiletypeFromPath maps a file extension to a filetype ("" if unknown).
func FiletypeFromPath(p string) string {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(p)), ".")
	if ext == "" {
		return ""
	}
	if _, ok := langs[ext]; ok {
		return ext
	}
	if a, ok := langAlias[ext]; ok {
		return a
	}
	return ""
}

func lookupLang(ft string) (langSpec, bool) {
	ft = strings.ToLower(ft)
	if a, ok := langAlias[ft]; ok {
		ft = a
	}
	l, ok := langs[ft]
	return l, ok
}

// HighlightCode is OpenTUI's CodeRenderable without Tree-sitter: a small
// per-language lexer (keywords, types, strings, comments, numbers, calls)
// that keeps block-comment / raw-string state across lines. Unknown
// filetypes render unstyled (drawUnstyledText).
func HighlightCode(src, filetype string, ss SyntaxStyle) []string {
	if ss == nil {
		ss = DefaultSyntax
	}
	lines := strings.Split(strings.TrimRight(src, "\n"), "\n")
	lang, ok := lookupLang(filetype)
	if !ok {
		for i := range lines {
			lines[i] = ss["default"].Render(lines[i])
		}
		return lines
	}
	inBlock, inRaw := false, false
	for i, ln := range lines {
		var b strings.Builder
		rs := []rune(ln)
		n := len(rs)
		emit := func(scope string, s string) { b.WriteString(ss[scope].Render(s)) }
		j := 0
		for j < n {
			rest := string(rs[j:])
			switch {
			case inBlock:
				end := strings.Index(rest, lang.blockClose)
				if end < 0 {
					emit("comment", rest)
					j = n
					continue
				}
				seg := rest[:end+len(lang.blockClose)]
				emit("comment", seg)
				j += len([]rune(seg))
				inBlock = false
				continue
			case inRaw:
				end := strings.Index(rest, lang.rawMultiline)
				if end < 0 {
					emit("string", rest)
					j = n
					continue
				}
				seg := rest[:end+1]
				emit("string", seg)
				j += len([]rune(seg))
				inRaw = false
				continue
			}
			if hasAnyPrefix(rest, lang.lineComment) {
				emit("comment", rest)
				break
			}
			if lang.blockOpen != "" && strings.HasPrefix(rest, lang.blockOpen) {
				inBlock = true
				emit("comment", lang.blockOpen)
				j += len([]rune(lang.blockOpen))
				continue
			}
			c := rs[j]
			if lang.rawMultiline != "" && string(c) == lang.rawMultiline {
				inRaw = true
				emit("string", string(c))
				j++
				continue
			}
			if strings.ContainsRune(lang.quotes, c) {
				k := j + 1
				for k < n && rs[k] != c {
					if rs[k] == '\\' {
						k++
					}
					k++
				}
				k = min(k+1, n)
				emit("string", string(rs[j:k]))
				j = k
				continue
			}
			if unicode.IsDigit(c) {
				k := j
				for k < n && (unicode.IsDigit(rs[k]) || rs[k] == '.' || rs[k] == '_' || rs[k] == 'x' || unicode.Is(unicode.ASCII_Hex_Digit, rs[k])) {
					k++
				}
				emit("number", string(rs[j:k]))
				j = k
				continue
			}
			if unicode.IsLetter(c) || c == '_' {
				k := j
				for k < n && (unicode.IsLetter(rs[k]) || unicode.IsDigit(rs[k]) || rs[k] == '_') {
					k++
				}
				w := string(rs[j:k])
				switch {
				case lang.keywords[w]:
					emit("keyword", w)
				case lang.types[w]:
					emit("type", w)
				case k < n && rs[k] == '(':
					emit("function", w)
				default:
					emit("default", w)
				}
				j = k
				continue
			}
			emit("default", string(c))
			j++
		}
		lines[i] = b.String()
	}
	return lines
}

func hasAnyPrefix(s string, ps []string) bool {
	for _, p := range ps {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// LineNumberOpts mirrors LineNumberRenderable: fg #888888, minWidth 3,
// paddingRight 1, lineNumberOffset, plus per-line signs (setLineSign).
type LineNumberOpts struct {
	Offset   int            // lineNumberOffset (first line = 1+Offset)
	MinWidth int            // default 3
	Signs    map[int]string // 1-based line → sign glyph
}

// WithLineNumbers prefixes each line with a right-aligned number gutter.
func WithLineNumbers(lines []string, o LineNumberOpts) []string {
	mw := o.MinWidth
	if mw <= 0 {
		mw = 3
	}
	last := len(lines) + o.Offset
	wdt := max(mw, len(fmt.Sprint(last)))
	gut := fg(theme.Gutr)
	out := make([]string, len(lines))
	for i, ln := range lines {
		num := i + 1 + o.Offset
		sign := " "
		if s, ok := o.Signs[i+1]; ok {
			sign = s
		}
		out[i] = gut.Render(fmt.Sprintf("%*d", wdt, num)) + sign + " " + ln
	}
	return out
}

// RenderCode = Code + LineNumber: highlighted source with a gutter.
// maxLines > 0 clips long files with a "… N more lines" footer.
func RenderCode(src, filetype string, showLineNumbers bool, maxLines int) string {
	lines := HighlightCode(src, filetype, nil)
	more := 0
	if maxLines > 0 && len(lines) > maxLines {
		more = len(lines) - maxLines
		lines = lines[:maxLines]
	}
	if showLineNumbers {
		lines = WithLineNumbers(lines, LineNumberOpts{})
	}
	if more > 0 {
		lines = append(lines, fg(theme.Muted).Render(fmt.Sprintf("    … %d more lines", more)))
	}
	return strings.Join(lines, "\n")
}

// codeBlock frames RenderCode output for the transcript: a header naming
// the file/filetype and a left rule, like Markdown fenced blocks.
func codeBlock(src, filetype, path string, maxLines int) string {
	label := path
	if filetype != "" {
		label += fg(theme.Faint).Render(" · " + filetype)
	}
	bar := fg(theme.Faint).Render("│ ")
	lines := []string{fg(theme.Faint).Render("╭─ ") + fg(theme.Muted).Render(label)}
	for _, l := range strings.Split(RenderCode(src, filetype, true, maxLines), "\n") {
		lines = append(lines, bar+l)
	}
	lines = append(lines, fg(theme.Faint).Render("╰─"))
	return strings.Join(lines, "\n")
}
