package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"tusev3/internal/agent"
	"tusev3/internal/entities"
)

type printer struct {
	stdout, stderr io.Writer
	err            error
}

func (p *printer) handle(ev entities.Event) {
	switch e := ev.(type) {
	case entities.TextDelta:
		fmt.Fprint(p.stdout, e.Text)
	case entities.ToolDone:
		fmt.Fprintln(p.stdout)
	case entities.OpDone:
		fmt.Fprintln(p.stderr, e.Op.String())
	case entities.Failed:
		fmt.Fprintln(p.stderr, "error:", e.Err)
	case entities.RunFinished:
		p.err = e.Err
		fmt.Fprintln(p.stdout)
	}
}

func headless(a *agent.Agent, out *sinkVar, session entities.Session, reason entities.HookReason, o options) error {
	p := &printer{stdout: os.Stdout, stderr: os.Stderr}
	out.out = p.handle
	a.Open(session, reason)
	a.Send(entities.UserMessage(o.prompt))
	a.Wait()
	var exportErr error
	if o.export != "" {
		exportErr = os.WriteFile(o.export, []byte(a.Export()), 0o644)
	}
	a.Close(entities.ReasonQuit)
	return errors.Join(p.err, exportErr)
}
