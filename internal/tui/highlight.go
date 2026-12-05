package tui

import (
	"regexp"
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

var (
	jsToken = regexp.MustCompile(`//.*|/\*.*?\*/|"(?:\\.|[^"\\])*"?|'(?:\\.|[^'\\])*'?|\x60(?:\\.|[^\x60\\])*\x60?|\b\d[\w.]*|\b[A-Za-z_$][\w$]*\b`)
	jsWords = map[string]bool{}
	jsCalls = map[string]bool{}

	codeText    = tcell.StyleDefault.Foreground(color.GetColor("#C8C8C8"))
	codeKeyword = tcell.StyleDefault.Foreground(color.GetColor("#B7A6DB"))
	codeString  = tcell.StyleDefault.Foreground(color.GetColor("#93A88F"))
	codeNumber  = tcell.StyleDefault.Foreground(color.GetColor("#B6A184"))
	codeComment = tcell.StyleDefault.Foreground(color.GetColor("#5C5C5C")).Italic(true)
	codeCall    = tcell.StyleDefault.Foreground(color.GetColor("#8FA4B8"))
)

func init() {
	for _, w := range strings.Fields("const let var function return if else for while do of in new try catch finally throw break continue switch case default class this typeof instanceof true false null undefined") {
		jsWords[w] = true
	}
	for _, w := range strings.Fields("read write edits append remove list grep sh console") {
		jsCalls[w] = true
	}
}

func highlightJS(src string) []span {
	var runs []span
	pos := 0
	for _, m := range jsToken.FindAllStringIndex(src, -1) {
		tok := src[m[0]:m[1]]
		style := codeText
		switch c := tok[0]; {
		case strings.HasPrefix(tok, "//") || strings.HasPrefix(tok, "/*"):
			style = codeComment
		case c == '"' || c == '\'' || c == '`':
			style = codeString
		case c >= '0' && c <= '9':
			style = codeNumber
		case jsWords[tok]:
			style = codeKeyword
		case jsCalls[tok]:
			style = codeCall
		}
		runs = append(runs, span{src[pos:m[0]], codeText}, span{tok, style})
		pos = m[1]
	}
	return append(runs, span{src[pos:], codeText})
}
