package tui

import (
	"context"
	"fmt"
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"strings"
	"sync"
	"time"
	"tusev3/internal/agent"
	"tusev3/internal/entities"
)

const (
	chatPadding  = 2
	minInputRows = 1
	maxInputRows = 20
	frameTime    = 120 * time.Millisecond
)

var (
	panelBG = color.GetColor("#121212")
	panel   = tcell.StyleDefault.Background(panelBG)
	dim     = tcell.StyleDefault.Foreground(color.Gray)
	spinner = []string{"·", "✢", "✳", "✶", "✻", "✽", "✻", "✶", "✳", "✢"}
)

type app struct {
	lines       transcriptCache
	redraw      chan struct{}
	s           tcell.Screen
	ctx         context.Context
	agent       *agent.Agent
	cwd, status string
	accent      tcell.Style
	mu          sync.Mutex
	toolRows    map[string]int
	out         []block
	editor
	selected            int
	choices             []sessionChoice
	busy                bool
	completes           map[string]entities.Complete
	pending             string
	start               time.Time
	contextTokens       int64
	session             entities.Usage
	scroll, total, rows int
}

func Run(params entities.ApiRequestParams, ui entities.UIParams) error {
	sessions, err := openSessions()
	if err != nil {
		return err
	}
	defer sessions.db.Close()
	s, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err := s.Init(); err != nil {
		return err
	}
	defer s.Fini()
	s.SetCursorStyle(tcell.CursorStyleSteadyBar)
	s.EnableMouse(tcell.MouseButtonEvents)
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	defer wg.Wait()
	defer cancel()
	a := &app{completes: ui.Completes, redraw: make(chan struct{}, 1), s: s, ctx: ctx, cwd: cwd(), status: params.Model + "/" + params.Effort, accent: tcell.StyleDefault.Foreground(color.GetColor(ui.Accent))}
	a.agent = agent.New(params, a, agent.Tools...)
	for {
		a.draw()
		switch ev := a.nextEvent().(type) {
		case *tcell.EventResize:
			s.Sync()
		case *tcell.EventMouse:
			switch ev.Buttons() {
			case tcell.WheelUp:
				a.scroll += 3
			case tcell.WheelDown:
				a.scroll -= 3
			}
		case *tcell.EventInterrupt:
			switch d := ev.Data().(type) {
			case entities.Usage:
				a.contextTokens = d.In + d.Out
				a.session.Add(d)
			case turnBoundary:
				d <- a.takePending()
			case done:
				a.busy = false
				if d.err != nil {
					a.pending = ""
					a.add(block{kind: "error", text: "error: " + d.err.Error()})
				} else {
					if err := sessions.save(a.snapshot()); err != nil {
						a.add(block{kind: "error", text: "Save failed: " + err.Error()})
					}
					a.add(block{kind: "status", text: fmt.Sprintf("Done in %ds · in %s · out %s", int(time.Since(a.start).Seconds()), kilo(d.usage.In), kilo(d.usage.Out))})
				}
				if prompt := a.takePending(); prompt != "" {
					a.run(&wg, prompt)
				}
			}
		case *tcell.EventKey:
			if a.sessionKey(ev.Key(), sessions) {
				break
			}
			if a.pending != "" && ev.Key() != tcell.KeyCtrlC && ev.Key() != tcell.KeyEsc && ev.Key() != tcell.KeyPgUp && ev.Key() != tcell.KeyPgDn {
				break
			}
			items := a.commands()
			if a.selected >= len(items) {
				a.selected = 0
			}
			switch ev.Key() {
			case tcell.KeyCtrlC:
				return nil
			case tcell.KeyEsc:
				if start := a.hashStart(); start >= 0 && len(items) > 0 {
					a.erase(start)
					a.selected = 0
					break
				}
				if len(items) == 0 {
					return nil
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
				w, _ := s.Size()
				a.vertical(w-4, delta)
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
					if strings.HasPrefix(items[a.selected], "#") {
						a.complete(items[a.selected])
						a.selected = 0
						break
					}
					if a.busy {
						break
					}
					if items[a.selected] == "quit" {
						return nil
					}
					a.editor = editor{}
					if items[a.selected] == "resume" {
						a.selected = 0
						a.pickSession(sessions)
						break
					}
					sessions.id = 0
					a.agent = agent.New(params, a, agent.Tools...)
					a.out = nil
					a.toolRows = nil
					a.session = entities.Usage{}
					a.contextTokens, a.scroll, a.total, a.selected = 0, 0, 0, 0
					break
				}
				a.submit(&wg)
			case tcell.KeyRune:
				a.insert(ev.Str())
				a.selected = 0
			}
		}
	}
}
