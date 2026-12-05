package tui

import (
	"context"
	"maps"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"tusev3/internal/agent"
	"tusev3/internal/entities"
)

const (
	chatPadding  = 2
	minInputRows = 1
	maxInputRows = 20
	frameTime    = 120 * time.Millisecond
	minFrame     = 16 * time.Millisecond
)

var (
	panelBG = color.GetColor("#121212")
	panel   = tcell.StyleDefault.Background(panelBG)
	dim     = tcell.StyleDefault.Foreground(color.GetColor("#7C7C7C"))
	border  = tcell.StyleDefault.Foreground(color.GetColor("#3A3A3A"))
	spinner = []string{"·", "✢", "✳", "✶", "✻", "✽", "✻", "✶", "✳", "✢"}
)

type app struct {
	lines       transcriptCache
	redraw      chan struct{}
	s           tcell.Screen
	ctx         context.Context
	wg          sync.WaitGroup
	agent       *agent.Agent
	params      entities.ApiRequestParams
	providers   []entities.Provider
	models      map[string][]string
	picker      string
	system      string
	hooks       []entities.Hook
	code        entities.CodeParams
	cancel      context.CancelFunc
	tasks       []string
	store       *sessions
	cwd, status string
	accent      tcell.Style
	mu          sync.Mutex
	toolRows    map[string]int
	out         []block
	editor
	selected               int
	choices                []choice
	filter                 string
	busy, pasting, resized bool
	completes              map[string]entities.Complete
	names                  []string
	pending                entities.Message
	clip                   strings.Builder
	start, drawn           time.Time
	contextTokens          int64
	session                entities.Usage
	scroll, total, rows    int
}

func Run(cfg entities.Config, db string) error {
	ui := cfg.UI
	store, err := openSessions(db)
	if err != nil {
		return err
	}
	defer store.db.Close()
	models, err := store.models()
	if err != nil {
		return err
	}
	s, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err := s.Init(); err != nil {
		return err
	}
	defer s.Fini()
	restore, err := redirectOutput()
	if err != nil {
		return err
	}
	defer restore()
	signal.Notify(make(chan os.Signal, 1), syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	s.SetCursorStyle(tcell.CursorStyleSteadyBar)
	s.EnableMouse(tcell.MouseButtonEvents)
	s.EnablePaste()
	ctx, cancel := context.WithCancel(context.Background())
	a := &app{
		providers: cfg.Providers, models: models, system: cfg.System, code: cfg.Code, hooks: cfg.Hooks, store: store, completes: ui.Completes, names: slices.Sorted(maps.Keys(ui.Completes)),
		redraw: make(chan struct{}, 1), s: s, ctx: ctx, cwd: cwd(),
		accent: tcell.StyleDefault.Foreground(color.GetColor(ui.Accent)),
	}
	a.lines.diff = ui.DiffLines
	defer a.wg.Wait()
	defer cancel()
	a.useParams(store.lastParams())
	a.newAgent()
	a.hook("start", "run")
	for {
		a.draw()
		if a.handle(a.nextEvent()) || a.drain() {
			return nil
		}
	}
}

func (a *app) drain() bool {
	for {
		select {
		case ev := <-a.s.EventQ():
			if a.handle(ev) {
				return true
			}
		case <-a.redraw:
		default:
			return false
		}
	}
}

func (a *app) handle(ev tcell.Event) bool {
	switch ev := ev.(type) {
	case *tcell.EventResize:
		a.resized = true
	case *tcell.EventPaste:
		a.pasting = ev.Start()
		if ev.End() {
			a.pasted()
		}
	case *tcell.EventMouse:
		switch ev.Buttons() {
		case tcell.WheelUp:
			a.scroll += 3
		case tcell.WheelDown:
			a.scroll -= 3
		}
	case *tcell.EventInterrupt:
		a.interrupt(ev.Data())
	case *tcell.EventKey:
		return a.key(ev)
	}
	return false
}

func (a *app) interrupt(data any) {
	switch d := data.(type) {
	case entities.Usage:
		a.mu.Lock()
		a.contextTokens = d.In + d.Out
		a.session.Add(d)
		a.mu.Unlock()
	case block:
		a.add(d)
	case fetchedModels:
		a.modelsFetched(d)
	case agent.Task:
		a.taskDone(d)
	case turnBoundary:
		d <- a.nextPrompt()
	case done:
		a.busy = false
		a.cancel()
		a.save()
		if d.stopped {
			a.pending, a.tasks = entities.Message{}, nil
			a.add(block{kind: "status", text: "Stopped."})
		} else if d.err != nil {
			a.pending = entities.Message{}
			a.add(block{kind: "error", text: "error: " + d.err.Error()})
		} else {
			a.markAnswer()
			a.hook("agent", "", "TUSE_AGENT_MESSAGE="+lastAnswer(a.agent.History()))
		}
		if prompt := a.nextPrompt(); prompt.Text != "" {
			a.run(prompt)
		}
	}
}
