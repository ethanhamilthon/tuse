package term

import (
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

const (
	panelColor   = "#121212"
	dimColor     = "#7C7C7C"
	borderColor  = "#3A3A3A"
	removedColor = "#9A6366"
	addedColor   = "#6E8A6A"
	lineNumColor = "#4A4A4A"
	argsColor    = "#6E6E6E"
	errorColor   = "#C97E7E"
	defaultOp    = "#A0A0A0"
)

var opColors = map[string]string{
	"read":   "#7FA7C9",
	"list":   "#8FB5A3",
	"grep":   "#C9B37E",
	"bash":   "#C99A7E",
	"spawn":  "#B89A8C",
	"task":   "#B89A8C",
	"write":  "#86BDB8",
	"edits":  "#86BDB8",
	"append": "#86BDB8",
	"remove": "#86BDB8",
	"ask":    "#B7A6DB",
	"error":  errorColor,
}

var Spinner = []string{"·", "✢", "✳", "✶", "✻", "✽", "✻", "✶", "✳", "✢"}

type Theme struct {
	Base, Accent, Dim, Border, Panel, User   tcell.Style
	Code, Quote, Added, Removed, LineNum     tcell.Style
	Args, Error, Strong                      tcell.Style
}

func fg(hex string) tcell.Style { return tcell.StyleDefault.Foreground(color.GetColor(hex)) }

func NewTheme(accent string) Theme {
	a := color.GetColor(accent)
	panel := color.GetColor(panelColor)
	return Theme{
		Base:    tcell.StyleDefault,
		Accent:  tcell.StyleDefault.Foreground(a),
		Dim:     fg(dimColor),
		Border:  fg(borderColor),
		Panel:   tcell.StyleDefault.Background(panel),
		User:    tcell.StyleDefault.Background(a).Foreground(panel),
		Code:    tcell.StyleDefault.Foreground(a),
		Quote:   fg(dimColor),
		Added:   fg(addedColor),
		Removed: fg(removedColor),
		LineNum: fg(lineNumColor),
		Args:    fg(argsColor),
		Error:   fg(errorColor),
		Strong:  tcell.StyleDefault.Bold(true),
	}
}

func (t Theme) Op(kind string) tcell.Style {
	if c, ok := opColors[kind]; ok {
		return fg(c)
	}
	return fg(defaultOp)
}
