package agent

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const grepLimit = 100

var Grep = newTool("grep",
	"Search a file or a whole directory recursively in one call with a Go regexp. Skips hidden directories and binary files. Returns path:line: text.",
	map[string]any{
		"pattern": prop("string", "Regular expression (Go RE2 syntax)."),
		"path":    prop([]string{"string", "null"}, "File or directory to search, default \".\"."),
	},
	func(ctx context.Context, p grepArgs) (string, error) {
		re, err := regexp.Compile(p.Pattern)
		if err != nil {
			return "", err
		}
		root := "."
		if p.Path != nil && *p.Path != "" {
			root = *p.Path
		}
		var sb strings.Builder
		matches := 0
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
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
			b, err := os.ReadFile(path)
			if err != nil || bytes.IndexByte(b, 0) >= 0 {
				return nil // unreadable or binary
			}
			for i, line := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
				if !re.MatchString(line) {
					continue
				}
				if matches++; matches > grepLimit {
					sb.WriteString("... more matches, narrow the search\n")
					return filepath.SkipAll
				}
				fmt.Fprintf(&sb, "%s:%d: %s\n", path, i+1, line)
			}
			return nil
		})
		if matches == 0 && err == nil {
			return "no matches", nil
		}
		return sb.String(), err
	},
	func(p grepArgs) string {
		if p.Path == nil {
			return p.Pattern
		}
		return p.Pattern + " " + *p.Path
	},
)

type grepArgs struct {
	Pattern string
	Path    *string
}
