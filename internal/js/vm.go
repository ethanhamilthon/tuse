package js

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/dop251/goja"

	"tusev3/internal/entities"
)

//go:embed code.md
var codeDesc string

const (
	maxCallStack = 10000
	jsonTag      = "json"
	errorPrefix  = "error: "
)

type Asker interface {
	Ask(ctx context.Context, text string, options []string, allowOwn bool) (string, error)
}

type VM struct {
	mu     sync.Mutex
	rt     *goja.Runtime
	cfg    entities.CodeParams
	bg     context.Context
	onTask func(entities.Task)
	report func(entities.Op)
	asker  Asker
	tasks  atomic.Int32
}

func New(bg context.Context, cfg entities.CodeParams) *VM { return &VM{bg: bg, cfg: cfg} }

func (v *VM) Attach(asker Asker, onTask func(entities.Task)) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.asker, v.onTask = asker, onTask
}

func (v *VM) Tasks() int { return int(v.tasks.Load()) }

func (v *VM) Configure(cfg entities.CodeParams) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.cfg = cfg
}

func (v *VM) Reset() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.rt = nil
}

func (v *VM) Spec() entities.ToolSpec {
	v.mu.Lock()
	cfg := v.cfg
	v.mu.Unlock()
	desc := strings.NewReplacer("{timeout}", fmt.Sprint(cfg.Timeout), "{max_output}", fmt.Sprint(cfg.MaxOutput)).Replace(codeDesc)
	return entities.ToolSpec{
		Name:        entities.CodeTool,
		Description: strings.TrimSpace(desc),
		Parameters: map[string]any{
			"type":                 "object",
			"properties":           map[string]any{entities.CodeArg: map[string]any{"type": "string", "description": "JavaScript source."}},
			"required":             []string{entities.CodeArg},
			"additionalProperties": false,
		},
	}
}

func (v *VM) Call(ctx context.Context, args string, report func(entities.Op)) entities.ToolOutput {
	var p map[string]string
	if err := json.Unmarshal([]byte(args), &p); err != nil {
		return entities.ToolOutput{Text: errorPrefix + err.Error()}
	}
	return v.run(ctx, p[entities.CodeArg], report)
}

func (v *VM) newRuntime() *goja.Runtime {
	rt := goja.New()
	rt.SetMaxCallStackSize(maxCallStack)
	rt.SetFieldNameMapper(goja.TagFieldNameMapper(jsonTag, true))
	v.bindDocs(rt)
	return rt
}

func (v *VM) run(ctx context.Context, code string, report func(entities.Op)) entities.ToolOutput {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.rt == nil {
		v.rt = v.newRuntime()
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	timeout := fmt.Errorf("script timed out after %ds", v.cfg.Timeout)
	c := &call{ctx: ctx, vm: v, rt: v.rt, report: report}
	c.dog = newWatchdog(v.cfg.TimeoutDuration(), func() { cancel(timeout) })
	defer c.dog.stop()
	c.rt.ClearInterrupt()
	stop := context.AfterFunc(ctx, func() { c.rt.Interrupt(context.Cause(ctx)) })
	defer stop()
	v.report = report
	defer func() { v.report = nil }()
	c.bind()
	if _, err := c.rt.RunString("{" + code + "\n}"); err != nil {
		fmt.Fprintf(&c.out, "%s%v\n", errorPrefix, err)
		report(entities.Op{Kind: entities.OpError, Target: err.Error()})
	}
	return entities.ToolOutput{Text: entities.Truncate(c.out.String(), v.cfg.MaxOutput), Attachments: c.attachments}
}
