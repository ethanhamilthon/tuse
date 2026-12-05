package app

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"tusev3/internal/config"
	"tusev3/internal/entities"
	"tusev3/internal/tui/term"
	"tusev3/internal/tui/widget"
)

type argKind int

const (
	argNone argKind = iota
	argOptional
	argRequired
)

const (
	exportName   = "tuse-%s.md"
	newSession   = "new"
	renamedText  = "Session renamed to "
	timeLayout   = "2006-01-02 15:04"
	emptyTitle   = "(empty)"
	quoteChars   = "\"'"
	modelText    = "Model: "
	resumedText  = "Session resumed."
	reloadedText = "Config reloaded; the JavaScript VM was reset."
	exportedText = "Exported to "
	copiedText   = "Copied the last answer."
)

var (
	errBusy      = errors.New("the agent is running; press Esc to stop it first")
	errNoAnswer  = errors.New("no answer to copy yet")
	errNoSession = errors.New("no saved session with that name")
)

type command struct {
	name, desc string
	arg        argKind
	idle       bool
	complete   func(*App) []widget.Item
	run        func(*App, string) error
}

var commands []command

func init() {
	commands = []command{
		{name: "models", desc: "switch provider/model", arg: argRequired, complete: (*App).modelItems, run: (*App).setModel},
		{name: "efforts", desc: "switch reasoning effort", arg: argRequired, complete: (*App).effortItems, run: (*App).setEffort},
		{name: "resume", desc: "continue a session of this directory", arg: argRequired, idle: true, complete: (*App).sessionItems, run: (*App).resume},
		{name: "new", desc: "start a fresh session", idle: true, run: (*App).fresh},
		{name: "rename", desc: "rename the session", arg: argRequired, run: (*App).rename},
		{name: "reload", desc: "reload tuse.toml and reset the VM", idle: true, run: (*App).reload},
		{name: "export", desc: "write the session as markdown", arg: argOptional, run: (*App).export},
		{name: "copy", desc: "copy the last answer", run: (*App).copyAnswer},
		{name: "stop", desc: "stop the agent", run: func(a *App, _ string) error { a.Agent.Stop(); return nil }},
		{name: "quit", desc: "exit", run: func(a *App, _ string) error { a.quit = true; return nil }},
	}
}

func findCommand(name string) *command {
	for i := range commands {
		if commands[i].name == name {
			return &commands[i]
		}
	}
	return nil
}

func (a *App) command(text string) {
	name, arg, _ := splitCommand(text)
	if tokens := a.editor.Tokens(); len(tokens) > 0 {
		arg = tokens[0].Payload
	}
	c := findCommand(name)
	if c == nil {
		a.transcript.Error(fmt.Errorf("unknown command /%s", name))
		return
	}
	a.clear()
	a.run(c, arg)
}

func (a *App) run(c *command, arg string) {
	arg = strings.Trim(strings.TrimSpace(arg), quoteChars)
	var err error
	switch {
	case c.idle && a.busy:
		err = errBusy
	case c.arg == argRequired && arg == "":
		err = fmt.Errorf("usage: /%s <%s>", c.name, c.desc)
	default:
		err = c.run(a, arg)
	}
	if err != nil {
		a.transcript.Error(err)
	}
}

func (a *App) setModel(arg string) error {
	ref, ok := entities.ParseModelRef(arg)
	if _, known := a.Agent.Config().Provider(ref.Provider); !ok || !known {
		return fmt.Errorf("unknown model %q, use provider/model", arg)
	}
	a.Agent.SetModel(ref, a.Agent.Brief().Effort)
	a.transcript.Info(modelText + ref.String())
	return nil
}

func (a *App) setEffort(arg string) error {
	effort, ok := entities.ParseEffort(arg)
	if !ok {
		return fmt.Errorf("unknown effort %q", arg)
	}
	a.Agent.SetModel(a.Agent.Brief().Model, effort)
	return nil
}

func (a *App) resume(arg string) error {
	id, err := strconv.ParseInt(arg, 10, 64)
	if err != nil {
		id, err = a.sessionByName(arg)
		if err != nil {
			return err
		}
	}
	s, ok, err := a.Store.Load(id)
	if err != nil || !ok {
		return errors.Join(err, errNoSession)
	}
	if current := a.Agent.Brief(); s.Model.IsZero() {
		s.Model, s.Effort = current.Model, current.Effort
	}
	a.Agent.Close(entities.ReasonResume)
	a.open(s, entities.ReasonResume)
	a.transcript.Info(resumedText)
	return nil
}

func (a *App) sessionByName(name string) (int64, error) {
	sessions, err := a.Store.Sessions(a.cwd)
	for _, s := range sessions {
		if s.Title() == name {
			return s.ID, err
		}
	}
	return 0, errors.Join(err, errNoSession)
}

func (a *App) fresh(string) error {
	s := a.Agent.Brief().Fresh()
	a.Agent.Close(entities.ReasonNew)
	a.open(s, entities.ReasonNew)
	return nil
}

func (a *App) rename(name string) error {
	a.Agent.Rename(name)
	return nil
}

func (a *App) reload(string) error {
	cfg, err := config.Load(a.ConfigPath, config.TUI)
	if err != nil {
		return err
	}
	if err := a.Agent.Reload(cfg); err != nil {
		return err
	}
	a.theme = term.NewTheme(cfg.UI.Accent)
	a.transcript.Prices(cfg.Models, a.Agent.Brief().Model.Name)
	a.transcript.DiffLines = cfg.UI.DiffLines
	a.transcript.Info(reloadedText)
	return nil
}

func (a *App) export(path string) error {
	if path == "" {
		path = fmt.Sprintf(exportName, cmp.Or(a.Agent.Brief().IDString(), newSession))
	}
	if err := os.WriteFile(home(path), []byte(a.Agent.Export()), 0o644); err != nil {
		return err
	}
	a.transcript.Info(exportedText + path)
	return nil
}

func (a *App) copyAnswer(string) error {
	answer := a.Agent.Session().History.LastAnswer()
	if answer == "" {
		return errNoAnswer
	}
	if err := copyText(answer); err != nil {
		return err
	}
	a.transcript.Info(copiedText)
	return nil
}

func (a *App) effortItems() []widget.Item {
	current := a.Agent.Brief().Effort
	items := make([]widget.Item, len(entities.Efforts))
	for i, e := range entities.Efforts {
		items[i] = widget.Item{Label: string(e), Current: e == current}
	}
	return items
}

func (a *App) sessionItems() []widget.Item {
	sessions, err := a.Store.Sessions(a.cwd)
	if err != nil {
		return nil
	}
	items := make([]widget.Item, len(sessions))
	for i, s := range sessions {
		items[i] = widget.Item{Label: cmp.Or(s.Title(), emptyTitle), Hint: s.Updated.Format(timeLayout), Payload: s.IDString()}
	}
	return items
}
