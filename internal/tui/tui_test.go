package tui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

func TestEditor(t *testing.T) {
	var e editor
	e.insert("абв\n1234")
	e.vertical(8, -1)
	e.insert("!")
	e.backspace()
	e.pos--
	e.insert("X")
	if string(e.input) != "абXв\n1234" {
		t.Fatal(string(e.input))
	}
	e.vertical(8, 1)
	if e.pos != 8 {
		t.Fatal(e.pos)
	}
	e.pos = 4
	_, row, col := e.layout(4)
	if row != 1 || col != 0 {
		t.Fatal(row, col)
	}
}

func TestMarkdownTranscript(t *testing.T) {
	codeStyle := tcell.StyleDefault.Foreground(color.Red)
	rows := transcript([]block{{kind: "agent", text: "# Title\n- **界** `x`\n```go\n**raw**\n```\n*open"}}, 7, codeStyle)
	if len(rows) != 4 {
		t.Fatalf("unexpected rows: %#v", rows)
	}
	if rows[0].text != "Title" || rows[0].style != tcell.StyleDefault.Bold(true) || rows[2].text != "**raw**" || rows[2].style != codeStyle || rows[3].text != "*open" {
		t.Fatal(rows)
	}
	s := rows[1].spans
	if len(s) != 4 || s[0].text != "• " || s[1].text != "界" || s[1].style != tcell.StyleDefault.Bold(true) || s[3].style != codeStyle {
		t.Fatal(s)
	}
	rows = markdown("**界界**", 2, tcell.StyleDefault, codeStyle, dim)
	if len(rows) != 2 || rows[0].text != "界" || rows[1].text != "界" {
		t.Fatal(rows)
	}
}

func TestWordWrapAcrossViews(t *testing.T) {
	const text = "раз слово"
	var e editor
	e.insert(text)
	rows, row, col := e.layout(7)
	if len(rows) != 2 || row != 1 || col != 5 || string(e.input[rows[1].start:]) != "слово" {
		t.Fatal(rows, row, col)
	}
	user := transcript([]block{{kind: "user", text: text}}, 7, dim)
	if len(user) != 2 || user[1].label != "" || user[1].style != tcell.StyleDefault.Foreground(panelBG).Background(dim.GetForeground()) || user[1].text != "слово" {
		t.Fatal(user)
	}
	agent := markdown("раз сл**ово**", 7, tcell.StyleDefault, dim, dim)
	if len(agent) != 2 || agent[0].text != "раз " || len(agent[1].spans) != 2 || agent[1].spans[1].style != tcell.StyleDefault.Bold(true) {
		t.Fatal(agent)
	}
}

func TestInputHeight(t *testing.T) {
	for _, tc := range []struct{ lines, screen, want int }{{1, 50, 1}, {8, 50, 8}, {24, 50, 20}, {24, 6, 3}} {
		if got := inputRows(tc.lines, tc.screen); got != tc.want {
			t.Fatal(tc, got)
		}
	}
}

func TestStatusAfterAgent(t *testing.T) {
	rows := transcript([]block{{kind: "agent", text: "Ответ"}, {kind: "status", text: "Done"}}, 40, dim)
	if len(rows) != 3 || rows[0].text != "Ответ" || rows[1].label+rows[1].text != "" || len(rows[1].spans) != 0 || rows[2].text != "Done" {
		t.Fatal(rows)
	}
}

func TestCodeBlock(t *testing.T) {
	blocks := []block{{kind: "user", text: "hi"}, {kind: "tool", name: "code", text: "const x = sh(\"ls\")\nconsole.log(x)", output: 12}, {kind: "tool", name: "code", text: "1", output: -1}, {kind: "agent", text: "\nok"}}
	var text []string
	ls := transcript(blocks, 40, dim)
	for _, l := range ls {
		row := l.label + l.text
		for _, s := range l.spans {
			row += s.text
		}
		text = append(text, row)
	}
	if got := strings.Join(text, "\n"); got != "hi\n\n[code] 12 B output\nconst x = sh(\"ls\")\nconsole.log(x)\n\n[code] running\n1\n\nok" {
		t.Fatal(got)
	}
	if ls[3].spans[0].style != codeKeyword || ls[3].spans[4].style != codeCall {
		t.Fatal(ls[3].spans)
	}
}
