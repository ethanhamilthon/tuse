package tui

import (
	"regexp"
	"strings"

	"github.com/gdamore/tcell/v3"
)

type span struct {
	text  string
	style tcell.Style
}

type mdState struct {
	src         string
	done, fence int
	rows        []line
}

type md struct {
	width                     int
	base, strong, code, quote tcell.Style
}

var inlineMarkup = regexp.MustCompile("`([^`]+)`|\\*\\*([^*]+)\\*\\*|\\*([^*]+)\\*")

func markdown(text string, width int, base, code, quote tcell.Style) []line {
	rows, _ := md{max(1, width), base, base, code, quote}.render(text, mdState{})
	return rows
}

func (m md) render(text string, st mdState) ([]line, mdState) {
	if !strings.HasPrefix(text, st.src[:st.done]) {
		st = mdState{}
	}
	st.src = text
	src := strings.Split(text[st.done:], "\n")
	complete := src[:len(src)-1]
	cut := commit(complete, st.fence)
	st.rows = append(st.rows, m.lines(complete[:cut], &st.fence)...)
	for _, l := range complete[:cut] {
		st.done += len(l) + 1
	}
	fence := st.fence
	return append(st.rows, m.lines(src[cut:], &fence)...), st
}

func commit(complete []string, fence int) int {
	run := -1
	for i, raw := range complete {
		if fence == 0 && strings.Contains(raw, "|") {
			if run < 0 {
				run = i
			}
			continue
		}
		run = -1
		fence, _ = toggle(raw, fence)
	}
	if run >= 0 {
		return run
	}
	return len(complete)
}

func toggle(raw string, fence int) (int, bool) {
	trimmed := strings.TrimLeft(raw, " ")
	ticks := len(trimmed) - len(strings.TrimLeft(trimmed, "`"))
	if len(raw)-len(trimmed) > 3 || ticks < 3 {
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

func (m md) lines(src []string, fence *int) []line {
	var rows []line
	for i := 0; i < len(src); i++ {
		raw := strings.ReplaceAll(src[i], "\t", "    ")
		if f, ok := toggle(raw, *fence); ok {
			*fence = f
			continue
		}
		if *fence != 0 {
			rows = append(rows, wrapRuns([]span{{raw, m.code}}, m.width)...)
			continue
		}
		if n := tableLen(src[i:]); n > 0 {
			rows = append(rows, m.table(src[i:i+n])...)
			i += n - 1
			continue
		}
		rows = append(rows, wrapRuns(m.styled(raw), m.width)...)
	}
	return rows
}

func (m md) styled(raw string) []span {
	style := m.base
	trimmed := strings.TrimLeft(raw, " ")
	hashes := len(raw) - len(strings.TrimLeft(raw, "#"))
	switch {
	case hashes >= 1 && hashes <= 6 && strings.HasPrefix(raw[hashes:], " "):
		raw = strings.TrimSpace(raw[hashes:])
		style = m.strong.Bold(true)
	case strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "+ "):
		raw = raw[:len(raw)-len(trimmed)] + "• " + trimmed[2:]
	case strings.HasPrefix(raw, "> "):
		raw = "│ " + raw[2:]
		style = m.quote
	}
	return m.inline(raw, style)
}

func (m md) inline(raw string, style tcell.Style) []span {
	var runs []span
	pos := 0
	for _, match := range inlineMarkup.FindAllStringSubmatchIndex(raw, -1) {
		runs = append(runs, span{raw[pos:match[0]], style})
		for i := 2; i < len(match); i += 2 {
			if match[i] < 0 {
				continue
			}
			s := style
			switch i {
			case 2:
				s = m.code
			case 4:
				s = m.strong.Bold(true)
			case 6:
				s = s.Italic(true)
			}
			runs = append(runs, span{raw[match[i]:match[i+1]], s})
			break
		}
		pos = match[1]
	}
	return append(runs, span{raw[pos:], style})
}

func wrapRuns(runs []span, width int) []line {
	var text strings.Builder
	for _, r := range runs {
		text.WriteString(r.text)
	}
	var rows []line
	pos, idx, off := 0, 0, 0
	for _, part := range wrapRanges(text.String(), width) {
		var row line
		for pos < part.end {
			r := runs[idx]
			n := min(part.end-pos, len(r.text)-off)
			if n > 0 {
				skip := min(n, max(0, part.start-pos))
				if skip < n {
					row.spans = append(row.spans, span{r.text[off+skip : off+n], r.style})
				}
				pos += n
				off += n
			}
			if off == len(r.text) {
				idx++
				off = 0
			}
		}
		if len(row.spans) == 1 {
			row.text, row.style = row.spans[0].text, row.spans[0].style
			row.spans = nil
		}
		rows = append(rows, row)
	}
	return rows
}
