package js

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dop251/goja"

	"tusev3/internal/entities"
	"tusev3/internal/fileinput"
	"tusev3/internal/shell"
)

const (
	imageNote    = "[image will be attached to the next user message]"
	spawnedNote  = "[bash command spawned as a background task]"
	imageDetail  = "image"
	cwdOption    = "cwd"
	spawnOption  = "spawn"
	consoleName  = "console"
	cwdSeparator = " · "
)

var (
	errNoUser   = errors.New("ask is unavailable: no user in headless mode")
	logNames    = []string{"log", "info", "warn", "error", "debug"}
	bindingList = []struct {
		name string
		bind func(*call) any
	}{
		{"read", (*call).read},
		{"write", (*call).write},
		{"edits", (*call).edits},
		{"append", (*call).append},
		{"remove", (*call).remove},
		{"list", (*call).list},
		{"grep", (*call).grep},
		{"sh", (*call).sh},
		{"ask", (*call).ask},
	}
)

type call struct {
	ctx         context.Context
	vm          *VM
	rt          *goja.Runtime
	out         strings.Builder
	attachments []entities.Attachment
	report      func(entities.Op)
	dog         *watchdog
}

func (c *call) bind() {
	for _, b := range bindingList {
		c.rt.Set(b.name, b.bind(c))
	}
	console := c.rt.NewObject()
	for _, name := range logNames {
		console.Set(name, c.log)
	}
	c.rt.Set(consoleName, console)
}

func (c *call) log(call goja.FunctionCall) goja.Value {
	parts := make([]string, len(call.Arguments))
	for i, v := range call.Arguments {
		parts[i] = format(v)
	}
	c.out.WriteString(strings.Join(parts, " ") + "\n")
	return goja.Undefined()
}

func format(v goja.Value) string {
	o, ok := v.(*goja.Object)
	if !ok || o.ClassName() == "Error" {
		return v.String()
	}
	b, err := json.Marshal(o)
	if err != nil {
		return v.String()
	}
	return string(b)
}

func (c *call) op(kind entities.OpKind, target, detail string, diff []entities.DiffLine, err error) {
	op := entities.Op{Kind: kind, Target: target, Detail: detail, Diff: diff}
	if err != nil {
		op.Err, op.Diff = err.Error(), nil
	}
	c.report(op)
}

func (c *call) read() any {
	return func(path string) (string, error) {
		text, image, err := fileinput.Read(path)
		detail := fmt.Sprintf("1-%d", len(entities.Lines(text)))
		if image != nil {
			c.attachments = append(c.attachments, *image)
			text, detail = imageNote, imageDetail
		}
		c.op(entities.OpRead, path, detail, nil, err)
		return text, err
	}
}

func (c *call) write() any {
	return func(path, content string) error {
		old, _ := os.ReadFile(path)
		err := writeFile(path, content)
		c.op(entities.OpWrite, path, "", entities.Diff(1, string(old), content), err)
		return err
	}
}

func (c *call) edits() any {
	return func(path string, edits []map[string]string) error {
		diff, err := editFile(path, edits)
		c.op(entities.OpEdits, path, "", diff, err)
		return err
	}
}

func (c *call) append() any {
	return func(path, content string) error {
		old, _ := os.ReadFile(path)
		err := appendFile(path, content)
		c.op(entities.OpAppend, path, "", entities.Diff(1, string(old), string(old)+content), err)
		return err
	}
}

func (c *call) remove() any {
	return func(path string) error {
		err := removeFile(path)
		c.op(entities.OpRemove, path, "", nil, err)
		return err
	}
}

func (c *call) list() any {
	return func(dir string) ([]string, error) {
		if dir == "" {
			dir = "."
		}
		files, err := listFiles(c.ctx, dir)
		c.op(entities.OpList, dir, "", nil, err)
		return files, err
	}
}

func (c *call) grep() any {
	return func(pattern, dir string) ([]string, error) {
		matches, err := grepFiles(c.ctx, pattern, dir)
		c.op(entities.OpGrep, strings.TrimSpace(pattern+" "+dir), "", nil, err)
		return matches, err
	}
}

func (c *call) sh() any {
	return func(command string, opts map[string]any) any {
		cwd, _ := opts[cwdOption].(string)
		if spawn, _ := opts[spawnOption].(bool); spawn {
			c.vm.tasks.Add(1)
			c.op(entities.OpSpawn, command, cwd, nil, nil)
			go c.vm.spawn(command, cwd, c.vm.cfg.MaxOutput)
			return spawnedNote
		}
		c.op(entities.OpBash, command, cwd, nil, nil)
		return shell.Run(c.ctx, command, cwd)
	}
}

func (v *VM) spawn(command, cwd string, limit int) {
	dir, err := filepath.Abs(cwd)
	if err != nil {
		dir = cwd
	}
	r := shell.Run(v.bg, command, cwd)
	r.Out, r.Err = entities.Truncate(r.Out, limit), entities.Truncate(r.Err, limit)
	v.tasks.Add(-1)
	if v.onTask != nil {
		v.onTask(entities.Task{Cwd: dir, Command: command, Result: r})
	}
}

func (c *call) ask() any {
	return func(question string, options []string, allowOwn bool) (string, error) {
		if c.vm.asker == nil {
			c.op(entities.OpAsk, question, "", nil, errNoUser)
			return "", errNoUser
		}
		c.dog.pause()
		defer c.dog.resume()
		answer, err := c.vm.asker.Ask(c.ctx, question, options, allowOwn || len(options) == 0)
		c.op(entities.OpAsk, question, answer, nil, err)
		return answer, err
	}
}
