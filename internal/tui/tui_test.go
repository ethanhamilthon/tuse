package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

func TestTranscriptGroups(t *testing.T) {
	blocks := []block{{kind: "user", text: "hi"}, {kind: "tool", name: "bash", text: "pwd\n"}, {kind: "tool", name: "read", text: "path"}, {kind: "agent", text: "\nok"}}
	ls := transcript(blocks, 8, dim)
	var text []string
	for _, l := range ls {
		text = append(text, l.label+l.text)
	}
	if got := strings.Join(text, "\n"); got != "hi\n\n[bash] …\n[read] …\n\nok" {
		t.Fatal(got)
	}
	if ls[2].labelStyle == ls[3].labelStyle || ls[3].style != tcell.StyleDefault.Foreground(color.DimGray) {
		t.Fatal("unexpected tool colors")
	}
}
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

func TestToolPreviewSingleRow(t *testing.T) {
	for _, tc := range []struct {
		width int
		want  string
	}{{20, "[bash] echo 界…"}, {13, "[bash] echo …"}, {3, "[b…"}, {6, "[bash]"}} {
		ls := transcript([]block{{kind: "tool", name: "bash", text: "echo 界\nsecond command"}}, tc.width, dim)
		if len(ls) != 1 || ls[0].label+ls[0].text != tc.want {
			t.Errorf("width %d: %#v", tc.width, ls)
		}
	}
}

func TestToolDiffBelowCall(t *testing.T) {
	for _, name := range []string{"patch", "write", "append"} {
		ls := transcript([]block{{kind: "tool", name: name, text: "a.go", diff: "@@ -1 +1 @@\n-old\n+new\n"}}, 40, dim)
		var rows []string
		for _, l := range ls {
			rows = append(rows, l.label+l.text)
		}
		path := "a.go"
		if name == "append" || name == "patch" {
			path += ":1"
		}
		if got := strings.Join(rows, "\n"); got != "["+name+"] "+path+" +1/-1\n1 - old\n1 + new" {
			t.Fatal(got)
		}
	}
}

func TestWriteDiffLimit(t *testing.T) {
	diff := "--- old\n+++ new\n@@ -1 +1,13 @@\n context\n" + strings.Repeat("+line\n", 12) + "\\ No newline at end of file\n"
	rows := transcript([]block{{kind: "tool", name: "write", text: "a.txt", diff: diff}}, 40, dim)
	if len(rows) != 12 || rows[0].text != " a.txt +12/-0" || rows[11].text != "  … 2 more lines" || rows[11].style != tcell.StyleDefault.Foreground(color.DimGray) {
		t.Fatal(rows)
	}
	for i, row := range rows[1:11] {
		if row.label != fmt.Sprint(i+2) || row.text != " + line" || row.labelStyle != tcell.StyleDefault.Foreground(color.GetColor("#454545")) {
			t.Fatal(row)
		}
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

func TestEditPreviewStartLine(t *testing.T) {
	for _, tc := range []struct {
		diff string
		want int
	}{
		{"@@ -118,3 +118,3 @@\n a\n b\n-hey\n+hello\n@@ -150 +150 @@\n-x\n+y\n", 120},
		{"@@ -119 +119,2 @@\n last\n+appended\n", 120},
		{"@@ -0,0 +1 @@\n+first\n", 1},
	} {
		_, _, _, got := editPreview(tc.diff, 80)
		if got != tc.want {
			t.Errorf("%q: first changed line %d, want %d", tc.diff, got, tc.want)
		}
	}
}
