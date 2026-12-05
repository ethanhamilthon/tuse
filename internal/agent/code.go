package agent

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/dop251/goja"

	"tusev3/internal/entities"
)

//go:embed code.md
var codeDesc string

func Code(cfg entities.CodeParams, bg Background) Tool {
	desc := strings.NewReplacer("{timeout}", fmt.Sprint(cfg.Timeout), "{max_output}", fmt.Sprint(cfg.MaxOutput)).Replace(codeDesc)
	return Tool{
		Tool: newTool("code", strings.TrimSpace(desc), map[string]any{
			"code": map[string]any{"type": "string", "description": "JavaScript source."},
		}),
		Run: func(ctx context.Context, args string) toolResult {
			var p struct{ Code string }
			if err := json.Unmarshal([]byte(args), &p); err != nil {
				return toolResult{Text: "error: " + err.Error()}
			}
			return runJS(ctx, p.Code, cfg, bg)
		},
		Show: func(args string) string {
			var p struct{ Code string }
			json.Unmarshal([]byte(args), &p)
			return p.Code
		},
	}
}

var (
	jsMu sync.Mutex
	jsVM *goja.Runtime
)

func runJS(ctx context.Context, code string, cfg entities.CodeParams, bg Background) toolResult {
	jsMu.Lock()
	defer jsMu.Unlock()
	if jsVM == nil {
		jsVM = goja.New()
		jsVM.SetMaxCallStackSize(10000)
		jsVM.SetFieldNameMapper(goja.TagFieldNameMapper("json", true))
	}
	runCtx, cancel := context.WithTimeoutCause(ctx, time.Duration(cfg.Timeout)*time.Second, fmt.Errorf("script timed out after %ds", cfg.Timeout))
	defer cancel()
	vm := jsVM
	vm.ClearInterrupt()
	var out strings.Builder
	var images []string
	log := func(call goja.FunctionCall) goja.Value {
		parts := make([]string, len(call.Arguments))
		for i, v := range call.Arguments {
			parts[i] = format(v)
		}
		out.WriteString(strings.Join(parts, " ") + "\n")
		return goja.Undefined()
	}
	console := vm.NewObject()
	for _, name := range []string{"log", "info", "warn", "error", "debug"} {
		console.Set(name, log)
	}
	vm.Set("console", console)
	vm.Set("read", func(path string) (string, error) {
		text, url, err := readFile(path)
		if url != "" {
			images = append(images, url)
			text = "[image will be attached to the next user message]"
		}
		return text, err
	})
	vm.Set("write", writeFile)
	vm.Set("edits", editFile)
	vm.Set("append", appendFile)
	vm.Set("remove", removeFile)
	vm.Set("list", func(dir string) ([]string, error) { return listFiles(runCtx, dir) })
	vm.Set("grep", func(pattern, dir string) ([]string, error) { return grepFiles(runCtx, pattern, dir) })
	vm.Set("sh", func(command string, opts map[string]any) any {
		cwd, _ := opts["cwd"].(string)
		if s, _ := opts["spawn"].(bool); s {
			go spawn(bg, command, cwd, cfg.MaxOutput)
			return spawned
		}
		return sh(runCtx, command, cwd)
	})
	stop := context.AfterFunc(runCtx, func() { vm.Interrupt(context.Cause(runCtx)) })
	defer stop()
	if _, err := vm.RunString("{" + code + "\n}"); err != nil {
		fmt.Fprintf(&out, "error: %v\n", err)
	}
	return toolResult{Text: truncate(out.String(), cfg.MaxOutput), Images: images}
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
