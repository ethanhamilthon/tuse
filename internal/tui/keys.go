package tui

import (
	"strings"

	"github.com/gdamore/tcell/v3"
	"tusev3/internal/entities"
)

func (a *app) key(ev *tcell.EventKey) bool {
	if a.pasting {
		a.paste(ev)
		return false
	}
	if a.pickerKey(ev) {
		return false
	}
	if a.pending.Text != "" && ev.Key() != tcell.KeyEsc && ev.Key() != tcell.KeyPgUp && ev.Key() != tcell.KeyPgDn {
		return false
	}
	items := a.commands()
	if a.selected >= len(items) {
		a.selected = 0
	}
	if isPaste(ev) {
		a.pasteImage()
		return false
	}
	switch ev.Key() {
	case tcell.KeyEsc:
		if start := a.markStart(); start >= 0 && len(items) > 0 {
			a.erase(start)
			a.selected = 0
			break
		}
		if len(items) == 0 {
			a.stop()
			break
		}
		a.editor = editor{}
		a.selected = 0
	case tcell.KeyPgUp:
		a.scroll += a.rows - 1
	case tcell.KeyPgDn:
		a.scroll -= a.rows - 1
	case tcell.KeyBackspace:
		a.backspace()
		a.selected = 0
	case tcell.KeyLeft:
		a.selected = 0
		a.pos = a.step(-1)
	case tcell.KeyRight:
		a.selected = 0
		a.pos = a.step(1)
	case tcell.KeyUp, tcell.KeyDown:
		delta := 1
		if ev.Key() == tcell.KeyUp {
			delta = -1
		}
		if len(items) > 0 {
			a.selected = (a.selected + delta + len(items)) % len(items)
			break
		}
		w, _ := a.s.Size()
		a.vertical(w-4, delta)
	case tcell.KeyTab:
		if start := a.markStart(); start >= 0 && len(items) > 0 {
			a.erase(start)
			a.insert(items[a.selected])
			a.selected = 0
		}
	case tcell.KeyCtrlJ:
		a.insert("\n")
		a.selected = 0
	case tcell.KeyEnter:
		if ev.Modifiers()&tcell.ModShift != 0 {
			a.insert("\n")
			a.selected = 0
			break
		}
		if len(items) > 0 {
			return a.command(items[a.selected])
		}
		a.submit()
	case tcell.KeyRune:
		a.insert(ev.Str())
		a.selected = 0
	}
	return false
}

func (a *app) paste(ev *tcell.EventKey) {
	switch ev.Key() {
	case tcell.KeyRune:
		a.clip.WriteString(ev.Str())
	case tcell.KeyEnter, tcell.KeyCtrlJ:
		a.clip.WriteByte('\n')
	case tcell.KeyTab:
		a.clip.WriteString("    ")
	}
}

func (a *app) pasted() {
	if a.clip.Len() == 0 {
		a.pasteImage()
	} else if len(a.choices) == 0 && a.pending.Text == "" {
		a.insert(a.clip.String())
		a.selected = 0
	}
	a.clip.Reset()
}

func (a *app) command(item string) bool {
	if strings.HasPrefix(item, "#") || strings.HasPrefix(item, "@") {
		a.complete(item)
		a.selected = 0
		return false
	}
	if item == "quit" {
		a.hook("end", "quit")
		return true
	}
	a.editor = editor{}
	a.selected = 0
	if item == "stop" {
		a.stop()
		return false
	}
	if a.busy {
		return false
	}
	switch item {
	case "resume":
		a.pickSession()
		return false
	case "models":
		a.pickModel()
		return false
	case "efforts":
		a.pickEffort()
		return false
	}
	a.hook("end", "new")
	a.store.id = 0
	a.newAgent()
	a.out, a.toolRows, a.session = nil, nil, entities.Usage{}
	a.contextTokens, a.scroll, a.total = 0, 0, 0
	a.hook("start", "new")
	return false
}
