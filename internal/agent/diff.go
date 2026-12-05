package agent

import (
	"fmt"
	"strings"
)

type diffLine struct {
	n    int
	sign string
	text string
}

func lines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

func diffLines(start int, old, new string) []diffLine {
	a, b := lines(old), lines(new)
	p := 0
	for p < len(a) && p < len(b) && a[p] == b[p] {
		p++
	}
	s := 0
	for s < len(a)-p && s < len(b)-p && a[len(a)-1-s] == b[len(b)-1-s] {
		s++
	}
	var out []diffLine
	for i, l := range a[p : len(a)-s] {
		out = append(out, diffLine{start + p + i, "-", l})
	}
	for i, l := range b[p : len(b)-s] {
		out = append(out, diffLine{start + p + i, "+", l})
	}
	return out
}

func diffText(d []diffLine) string {
	add, del, width := 0, 0, 1
	for _, l := range d {
		if l.sign == "+" {
			add++
		} else {
			del++
		}
		width = max(width, len(fmt.Sprint(l.n)))
	}
	var b strings.Builder
	fmt.Fprintf(&b, " +%d/-%d", add, del)
	for _, l := range d {
		fmt.Fprintf(&b, "\n%*d %s %s", width, l.n, l.sign, l.text)
	}
	return b.String()
}
