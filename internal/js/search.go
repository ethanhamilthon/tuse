package js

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

func walkFiles(ctx context.Context, root string, visit func(path string) error) error {
	if root == "" {
		root = "."
	}
	root = filepath.Clean(root)
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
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
		return visit(path)
	})
}

func listFiles(ctx context.Context, root string) ([]string, error) {
	files := []string{}
	err := walkFiles(ctx, root, func(path string) error {
		files = append(files, path)
		return nil
	})
	return files, err
}

func grepFiles(ctx context.Context, pattern, root string) ([]string, error) {
	match := func(line string) bool { return strings.Contains(line, pattern) }
	if re, err := regexp.Compile(pattern); err == nil {
		match = re.MatchString
	}
	matches := []string{}
	err := walkFiles(ctx, root, func(path string) error {
		b, err := os.ReadFile(path)
		if err != nil || bytes.IndexByte(b, 0) >= 0 {
			return nil
		}
		for i, line := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
			if match(line) {
				matches = append(matches, fmt.Sprintf("%s:%d: %s", path, i+1, line))
			}
		}
		return nil
	})
	return matches, err
}
