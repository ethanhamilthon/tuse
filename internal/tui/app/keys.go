package app

import (
	"strings"

	"github.com/gdamore/tcell/v3"
)

const (
	wheelLines = 3
	newline    = "\n"
	pasteTab   = "    "
	pasteRunes = "vVмМ"
)

var keyActions = map[tcell.Key]func(*App, *tcell.EventKey){
	tcell.KeyEsc:       func(a *App, _ *tcell.EventKey) { a.escape() },
	tcell.KeyPgUp:      func(a *App, _ *tcell.EventKey) { a.transcript.Scroll(1) },
	tcell.KeyPgDn:      func(a *App, _ *tcell.EventKey) { a.transcript.Scroll(-1) },
	tcell.KeyBackspace: func(a *App, _ *tcell.EventKey) { a.edit(a.editor.Backspace) },
	tcell.KeyLeft:      func(a *App, _ *tcell.EventKey) { a.edit(func() { a.editor.Move(-1) }) },
	tcell.KeyRight:     func(a *App, _ *tcell.EventKey) { a.edit(func() { a.editor.Move(1) }) },
	tcell.KeyUp:        func(a *App, _ *tcell.EventKey) { a.vertical(-1) },
	tcell.KeyDown:      func(a *App, _ *tcell.EventKey) { a.vertical(1) },
	tcell.KeyTab:       func(a *App, _ *tcell.EventKey) { a.accept(false) },
	tcell.KeyCtrlJ:     func(a *App, _ *tcell.EventKey) { a.edit(func() { a.editor.Insert(newline) }) },
	tcell.KeyCtrlO:     func(a *App, _ *tcell.EventKey) { a.transcript.Expanded = !a.transcript.Expanded },
	tcell.KeyCtrlV:     func(a *App, _ *tcell.EventKey) { a.pasteImage() },
	tcell.KeyEnter:     (*App).enter,
	tcell.KeyRune:      (*App).rune,
}

func (a *App) key(ev *tcell.EventKey) {
	if action, ok := keyActions[ev.Key()]; ok {
		action(a, ev)
	}
}

func (a *App) edit(f func()) {
	f()
	a.recall = 0
	a.dismissed = false
	a.refresh()
}

func (a *App) rune(ev *tcell.EventKey) {
	if ev.Modifiers()&(tcell.ModCtrl|tcell.ModMeta) != 0 && strings.ContainsAny(ev.Str(), pasteRunes) {
		a.pasteImage()
		return
	}
	a.edit(func() { a.editor.Insert(ev.Str()) })
}

func (a *App) enter(ev *tcell.EventKey) {
	if ev.Modifiers()&tcell.ModShift != 0 {
		a.edit(func() { a.editor.Insert(newline) })
		return
	}
	if a.suggest.Visible() {
		a.accept(true)
		return
	}
	a.submit()
}

func (a *App) escape() {
	switch {
	case a.draft != nil:
		a.clear()
	case a.suggest.Visible():
		a.dismissed = true
		a.refresh()
	case a.busy:
		a.Agent.Stop()
	}
}

func (a *App) vertical(delta int) {
	if a.suggest.Visible() {
		a.suggest.Move(delta)
		return
	}
	width := a.screen.Size().W - 2*boxPadX
	if a.recall == 0 && a.editor.Vertical(width, delta) {
		return
	}
	a.recallPrompt(delta)
}

func (a *App) collect(ev *tcell.EventKey) {
	switch ev.Key() {
	case tcell.KeyRune:
		a.clip.WriteString(ev.Str())
	case tcell.KeyEnter, tcell.KeyCtrlJ:
		a.clip.WriteString(newline)
	case tcell.KeyTab:
		a.clip.WriteString(pasteTab)
	}
}

func (a *App) pasted() {
	defer a.clip.Reset()
	if a.clip.Len() == 0 {
		a.pasteImage()
		return
	}
	a.edit(func() { a.editor.Insert(a.clip.String()) })
}
