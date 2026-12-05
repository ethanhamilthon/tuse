package agent

import (
	"context"
	"io/fs"
	"path/filepath"
	"strings"
)

const listLimit = 200

type listArgs struct{ Path *string }

func (p listArgs) root() string {
	if p.Path == nil || *p.Path == "" {
		return "."
	}
	return filepath.Clean(*p.Path)
}

var List = newTool("list", "Discover project files recursively before reading them. Returns up to 200 paths, skipping hidden directories; use a subdirectory to narrow the listing.", map[string]any{"path": prop([]string{"string", "null"}, "Directory to list; null for current directory.")}, listFiles, listArgs.root)

func listFiles(ctx context.Context, p listArgs) (string, error) {
	root := p.root()
	var out strings.Builder
	count := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if count == listLimit {
			out.WriteString("... more files, list a subdirectory\n")
			return filepath.SkipAll
		}
		count++
		out.WriteString(path)
		out.WriteByte('\n')
		return nil
	})
	if err == nil && count == 0 {
		return "no files", nil
	}
	return out.String(), err
}
