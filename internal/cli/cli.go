package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"tusev3/internal/agent"
	"tusev3/internal/api"
	"tusev3/internal/config"
	"tusev3/internal/entities"
	"tusev3/internal/hooks"
	"tusev3/internal/js"
	"tusev3/internal/store"
	"tusev3/internal/tui/app"
)

const (
	dbDir      = ".tuse"
	dbFile     = "tuse.db"
	stdinValue = "-"
)

type options struct {
	config, db, prompt, export string
	resume                     bool
}

func parse(args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet("tuse", flag.ContinueOnError)
	fs.StringVar(&o.config, "config", "", "config file (default ./tuse.toml, then ~/.config/tuse.toml)")
	fs.StringVar(&o.db, "db", defaultDB(), "SQLite database for sessions and the models cache")
	fs.StringVar(&o.prompt, "p", "", "run one prompt without the TUI and print the answer; - reads stdin")
	fs.StringVar(&o.export, "export", "", "with -p: write the session as markdown to this path")
	fs.BoolVar(&o.resume, "c", false, "continue the last session of the current directory")
	fs.BoolVar(&o.resume, "continue", false, "continue the last session of the current directory")
	err := fs.Parse(args)
	if err == nil && fs.NArg() != 0 {
		return o, fmt.Errorf("unexpected argument: %s", fs.Arg(0))
	}
	if o.prompt == stdinValue {
		b, readErr := io.ReadAll(os.Stdin)
		o.prompt, err = strings.TrimSpace(string(b)), readErr
	}
	return o, err
}

func defaultDB() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, dbDir, dbFile)
}

type sinkVar struct{ out entities.Sink }

func (s *sinkVar) emit(ev entities.Event) { s.out(ev) }

func Run(args []string) error {
	if len(args) > 0 && args[0] == cmdSend {
		return sessionCommand(args)
	}
	o, err := parse(args)
	if err != nil {
		return err
	}
	cfgPath := config.Find(o.config)
	mode := config.TUI
	if o.prompt != "" {
		mode = config.Headless
	}
	cfg, err := config.Load(cfgPath, mode)
	if err != nil {
		return err
	}
	db, err := store.Open(o.db)
	if err != nil {
		return err
	}
	defer db.Close()
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	out := &sinkVar{out: func(entities.Event) {}}
	vm := js.New(ctx, cfg.Code)
	var runner *hooks.Runner
	a := agent.New(cfg, func(p entities.Provider) agent.Client { return api.New(p) }, db, func(ev entities.Event) {
		out.emit(ev)
		runner.Handle(ev)
	}, vm)
	runner = hooks.New(a, out.emit)
	defer runner.Wait()

	session, reason, err := initial(db, cfg, cwd, o.resume)
	if err != nil {
		return err
	}
	if o.prompt != "" {
		vm.Attach(nil, nil)
		return headless(a, out, session, reason, o)
	}
	vm.Attach(a, a.Task)
	return app.Run(app.Deps{Agent: a, Store: db, Output: func(s entities.Sink) { out.out = s }, ConfigPath: cfgPath, Tasks: vm.Tasks, Session: session, Reason: reason})
}

func initial(db *store.Store, cfg entities.Config, cwd string, resume bool) (entities.Session, entities.HookReason, error) {
	if resume {
		s, ok, err := db.LastIn(cwd)
		if err != nil || ok {
			return s, entities.ReasonResume, err
		}
	}
	fresh := entities.Session{Cwd: cwd, Effort: entities.DefaultEffort}
	last, ok, err := db.Last(cwd)
	if err != nil {
		return fresh, entities.ReasonRun, err
	}
	if ok && !last.Model.IsZero() {
		fresh.Model, fresh.Effort = last.Model, last.Effort
		return fresh, entities.ReasonRun, nil
	}
	models, err := db.Models()
	for _, p := range cfg.Providers {
		if ids := models[p.Name]; len(ids) > 0 {
			fresh.Model = entities.ModelRef{Provider: p.Name, Name: ids[0]}
			break
		}
	}
	return fresh, entities.ReasonRun, err
}
