package app

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/gdamore/tcell/v3"
)

func (a *App) mouse(ev *tcell.EventMouse) {
	x, y := ev.Position()
	a.screen.Point(x, y)
	buttons := ev.Buttons()
	switch buttons {
	case tcell.WheelUp:
		a.transcript.ScrollLines(wheelLines)
	case tcell.WheelDown:
		a.transcript.ScrollLines(-wheelLines)
	}
	down := buttons&tcell.Button1 != 0
	target := a.screen.LinkAt(x, y)
	switch {
	case down && !a.leftDown:
		a.pressedLink = target
	case !down && a.leftDown:
		if buttons == tcell.ButtonNone && target != "" && target == a.pressedLink {
			go a.openLink(target)
		}
		a.pressedLink = ""
	}
	a.leftDown = down
}

func (a *App) openLink(target string) {
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	if err := exec.Command(opener, target).Run(); err != nil {
		a.do(func() { a.transcript.Error(fmt.Errorf("open link: %w", err)) })
	}
}
