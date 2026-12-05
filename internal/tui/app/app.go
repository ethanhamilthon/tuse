package app

import (
	"context"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gdamore/tcell/v3"

	"tusev3/internal/entities"
	"tusev3/internal/tui/term"
	"tusev3/internal/tui/transcript"
	"tusev3/internal/tui/widget"
)

const frameTime = 120 * time.Millisecond

type Agent interface {
	Send(entities.Message)
	Stop()
	Busy() bool
	PollIdle()
	Session() entities.Session
	Brief() entities.Session
	Config() entities.Config
	Open(entities.Session, entities.HookReason)
	Close(entities.HookReason)
	SetModel(entities.ModelRef, entities.Effort)
	Rename(string)
	Reload(entities.Config) error
	Models(context.Context, entities.Provider) ([]string, error)
	Export() string
}

type Store interface {
	Sessions(cwd string) ([]entities.Session, error)
	Load(id int64) (entities.Session, bool, error)
	Models() (map[string][]string, error)
	SetModels(provider string, ids []string) error
}

type Deps struct {
	Agent      Agent
	Store      Store
	Output     func(entities.Sink)
	ConfigPath string
	ReadImage  func(path string) (entities.Attachment, error)
	Tasks      func() int
	Session    entities.Session
	Reason     entities.HookReason
}

type App struct {
	Deps
	screen     *term.Screen
	theme      term.Theme
	transcript *transcript.Transcript
	editor     widget.Editor
	suggest    widget.Suggest
	dismissed  bool
	models     map[string][]string
	fetched    bool
	questions  []entities.Question
	images     map[string]entities.Attachment
	recall     int
	busy       bool
	started    time.Time
	pasting    bool
	clip       strings.Builder
	quit       bool
	cwd        string
	mu         sync.Mutex
	pending    []func()
	wake       chan struct{}
}

func Run(d Deps) error {
	screen, err := term.Open()
	if err != nil {
		return err
	}
	defer screen.Close()
	models, err := d.Store.Models()
	if err != nil {
		return err
	}
	cfg := d.Agent.Config()
	a := &App{
		Deps: d, screen: screen, models: models, wake: make(chan struct{}, 1), cwd: d.Session.Cwd,
		theme: term.NewTheme(cfg.UI.Accent), transcript: transcript.New(cfg.UI.DiffLines),
	}
	d.Output(a.emit)
	a.open(d.Session, d.Reason)
	a.loop()
	a.Agent.Close(entities.ReasonQuit)
	return nil
}

func (a *App) open(s entities.Session, reason entities.HookReason) {
	a.Agent.Open(s, reason)
	a.transcript.Replay(a.Agent.Session().History)
	a.images, a.questions, a.recall = map[string]entities.Attachment{}, nil, 0
}

func (a *App) emit(ev entities.Event) { a.do(func() { a.apply(ev) }) }

func (a *App) do(f func()) {
	a.mu.Lock()
	a.pending = append(a.pending, f)
	a.mu.Unlock()
	select {
	case a.wake <- struct{}{}:
	default:
	}
}

func (a *App) drain() {
	a.mu.Lock()
	pending := a.pending
	a.pending = nil
	a.mu.Unlock()
	for _, f := range pending {
		f()
	}
}

func (a *App) loop() {
	ticker := time.NewTicker(frameTime)
	defer ticker.Stop()
	inbox := time.NewTicker(200 * time.Millisecond)
	defer inbox.Stop()
	a.draw()
	for !a.quit {
		select {
		case ev := <-a.screen.Events():
			a.handle(ev)
		case <-a.wake:
			a.drain()
		case <-inbox.C:
			a.Agent.PollIdle()
			continue
		case <-ticker.C:
			if !a.busy {
				continue
			}
		}
		a.draw()
	}
}

func (a *App) apply(ev entities.Event) {
	switch e := ev.(type) {
	case entities.Asked:
		a.questions = append(a.questions, e.Question)
		a.refresh()
	case entities.RunFinished:
		for range a.questions {
			a.transcript.Answer()
		}
		a.questions = nil
		a.refresh()
	case entities.Renamed:
		a.transcript.Info(renamedText + a.Agent.Session().Title())
	}
	a.transcript.Apply(ev)
	if busy := a.Agent.Busy(); busy != a.busy {
		a.busy, a.started = busy, time.Now()
	}
}

func (a *App) handle(ev tcell.Event) {
	switch ev := ev.(type) {
	case *tcell.EventResize:
		a.screen.Sync()
	case *tcell.EventPaste:
		a.pasting = ev.Start()
		if ev.End() {
			a.pasted()
		}
	case *tcell.EventMouse:
		switch ev.Buttons() {
		case tcell.WheelUp:
			a.transcript.ScrollLines(wheelLines)
		case tcell.WheelDown:
			a.transcript.ScrollLines(-wheelLines)
		}
	case *tcell.EventKey:
		if a.pasting {
			a.collect(ev)
			return
		}
		a.key(ev)
	}
}

func tilde(path string) string {
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(path, home) {
		return "~" + strings.TrimPrefix(path, home)
	}
	return path
}
