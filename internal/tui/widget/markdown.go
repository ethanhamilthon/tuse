package widget

import (
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/gdamore/tcell/v3"

	"tusev3/internal/tui/term"
)

const (
	bullet     = "• "
	quoteBar   = "│ "
	fenceTicks = 3
	maxHeading = 6
	maxIndent  = 3
)

var (
	nextLinkID   atomic.Uint64
	inlineMarkup = regexp.MustCompile("`([^`]+)`|\\*\\*([^*]+)\\*\\*|\\*([^*]+)\\*" + `|\[([^\]]+)\]\(([^()\s]+)\)`)
	webURL       = regexp.MustCompile("(?i)\\bhttps?://[^\\s<>`\x22]+")
	listMarks    = []string{"- ", "* ", "+ "}
)

type markdown struct {
	width int
	theme term.Theme
	base  tcell.Style
}

func Markdown(text string, width int, theme term.Theme, base tcell.Style) []term.Line {
	m := markdown{max(1, width), theme, base}
	src := strings.Split(text, "\n")
	var rows []term.Line
	fence := 0
	for i := 0; i < len(src); i++ {
		raw := term.Detab(src[i])
		if f, ok := toggle(raw, fence); ok {
			fence = f
			continue
		}
		if fence != 0 {
			rows = append(rows, term.WrapSpans([]term.Span{{Text: raw, Style: m.theme.Code}}, m.width)...)
			continue
		}
		if n := tableLen(src[i:]); n > 0 {
			rows = append(rows, m.table(src[i:i+n])...)
			i += n - 1
			continue
		}
		rows = append(rows, term.WrapSpans(m.styled(raw), m.width)...)
	}
	return rows
}

func toggle(raw string, fence int) (int, bool) {
	trimmed := strings.TrimLeft(raw, " ")
	ticks := len(trimmed) - len(strings.TrimLeft(trimmed, "`"))
	if len(raw)-len(trimmed) > maxIndent || ticks < fenceTicks {
		return fence, false
	}
	if fence == 0 {
		return ticks, true
	}
	if ticks >= fence && strings.TrimSpace(trimmed[ticks:]) == "" {
		return 0, true
	}
	return fence, false
}

func (m markdown) styled(raw string) []term.Span {
	style := m.base
	trimmed := strings.TrimLeft(raw, " ")
	hashes := len(raw) - len(strings.TrimLeft(raw, "#"))
	switch {
	case hashes >= 1 && hashes <= maxHeading && strings.HasPrefix(raw[hashes:], " "):
		raw = strings.TrimSpace(raw[hashes:])
		style = style.Bold(true)
	case hasListMark(trimmed):
		raw = raw[:len(raw)-len(trimmed)] + bullet + trimmed[2:]
	case strings.HasPrefix(raw, "> "):
		raw = quoteBar + raw[2:]
		style = m.theme.Quote
	}
	return m.inline(raw, style)
}

func hasListMark(s string) bool {
	for _, mark := range listMarks {
		if strings.HasPrefix(s, mark) {
			return true
		}
	}
	return false
}

func (m markdown) inline(raw string, style tcell.Style) []term.Span {
	var runs []term.Span
	pos := 0
	for _, match := range inlineMarkup.FindAllStringSubmatchIndex(raw, -1) {
		runs = appendWebLinks(runs, raw[pos:match[0]], style)
		for i := 2; i < len(match); i += 2 {
			if match[i] < 0 {
				continue
			}
			s := style
			switch i {
			case 2:
				s = m.theme.Code
			case 4:
				s = s.Bold(true)
			case 6:
				s = s.Italic(true)
			case 8:
				target := linkTarget(raw[match[10]:match[11]])
				if target != "" {
					s = linkStyle(s, target)
				}
			}
			text := raw[match[i]:match[i+1]]
			if i == 4 || i == 6 {
				runs = appendWebLinks(runs, text, s)
			} else {
				runs = append(runs, term.Span{Text: text, Style: s})
			}
			break
		}
		pos = match[1]
	}
	return appendWebLinks(runs, raw[pos:], style)
}

func appendWebLinks(runs []term.Span, text string, style tcell.Style) []term.Span {
	pos := 0
	for _, bounds := range webURL.FindAllStringIndex(text, -1) {
		start := bounds[0]
		label := strings.TrimRight(text[start:bounds[1]], ".,;:!?}'»”")
		for _, pair := range [][2]string{{"(", ")"}, {"[", "]"}} {
			if strings.HasSuffix(label, pair[1]) && strings.Count(label, pair[1]) > strings.Count(label, pair[0]) {
				label = strings.TrimSuffix(label, pair[1])
			}
		}
		target, err := url.Parse(label)
		if err != nil || target.Hostname() == "" {
			continue
		}
		if start > pos {
			runs = append(runs, term.Span{Text: text[pos:start], Style: style})
		}
		runs = append(runs, term.Span{Text: label, Style: linkStyle(style, target.String())})
		pos = start + len(label)
	}
	if pos < len(text) {
		runs = append(runs, term.Span{Text: text[pos:], Style: style})
	}
	return runs
}

func linkStyle(style tcell.Style, target string) tcell.Style {
	return style.Underline(true).Url(target).UrlId(strconv.FormatUint(nextLinkID.Add(1), 10))
}

func linkTarget(target string) string {
	u, err := url.Parse(target)
	if err != nil {
		return ""
	}
	switch u.Scheme {
	case "http", "https", "file", "mailto":
		return u.String()
	case "":
		if u.Host != "" || u.Path == "" {
			return ""
		}
		path, err := filepath.Abs(u.Path)
		if err != nil {
			return ""
		}
		u.Scheme = "file"
		u.Path = filepath.ToSlash(path)
		return u.String()
	default:
		return ""
	}
}
