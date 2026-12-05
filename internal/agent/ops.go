package agent

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/dop251/goja"

	"tusev3/internal/entities"
)

type opFunc func(string)

func bindOps(vm *goja.Runtime, ctx context.Context, cfg entities.CodeParams, bg Background, op opFunc, images *[]string) {
	vm.Set("read", func(path string) (string, error) {
		text, url, err := readFile(path)
		if url != "" {
			*images = append(*images, url)
			text = "[image will be attached to the next user message]"
		}
		op.report("read", path+" "+lineRange(text, url), err)
		return text, err
	})
	vm.Set("write", func(path, content string) error {
		old, _ := os.ReadFile(path)
		err := writeFile(path, content)
		op.report("write", path+diffText(diffLines(1, string(old), content)), err)
		return err
	})
	vm.Set("edits", func(path string, edits []map[string]string) error {
		d, err := editFile(path, edits)
		op.report("edits", path+diffText(d), err)
		return err
	})
	vm.Set("append", func(path, content string) error {
		old, _ := os.ReadFile(path)
		err := appendFile(path, content)
		op.report("append", path+diffText(diffLines(1, string(old), string(old)+content)), err)
		return err
	})
	vm.Set("remove", func(path string) error {
		err := removeFile(path)
		op.report("remove", path, err)
		return err
	})
	vm.Set("list", func(dir string) ([]string, error) {
		files, err := listFiles(ctx, dir)
		op.report("list", dir, err)
		return files, err
	})
	vm.Set("grep", func(pattern, dir string) ([]string, error) {
		matches, err := grepFiles(ctx, pattern, dir)
		op.report("grep", strings.TrimSpace(pattern+" "+dir), err)
		return matches, err
	})
	vm.Set("sh", func(command string, opts map[string]any) any {
		cwd, _ := opts["cwd"].(string)
		if s, _ := opts["spawn"].(bool); s {
			op.report("spawn", oneLine(command), nil)
			go spawn(bg, command, cwd, cfg.MaxOutput)
			return spawned
		}
		if cwd != "" {
			op.report("bash", oneLine(command)+" · "+cwd, nil)
		} else {
			op.report("bash", oneLine(command), nil)
		}
		return Sh(ctx, command, cwd)
	})
}

func (op opFunc) report(name, text string, err error) {
	head, rest, _ := strings.Cut(text, "\n")
	if err != nil {
		head, _, _ = strings.Cut(head, " +")
		head, rest = head+" · "+oneLine(err.Error()), ""
	}
	op(strings.TrimRight("["+name+"] "+head+"\n"+rest, "\n"))
}

func lineRange(text, url string) string {
	if url != "" {
		return "image"
	}
	return fmt.Sprintf("1-%d", len(lines(text)))
}

func oneLine(s string) string {
	s = strings.TrimSpace(s)
	if first, _, ok := strings.Cut(s, "\n"); ok {
		return first + " ..."
	}
	return s
}
