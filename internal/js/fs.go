package js

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"tusev3/internal/entities"
)

func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func editFile(path string, edits []map[string]string) ([]entities.DiffLine, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	diff := []entities.DiffLine{}
	text := string(b)
	for i, e := range edits {
		old := e["old"]
		switch n := strings.Count(text, old); {
		case old == "":
			return nil, fmt.Errorf("edit %d: old is empty", i)
		case n == 0:
			return nil, fmt.Errorf("edit %d: old not found in %s", i, path)
		case n > 1:
			return nil, fmt.Errorf("edit %d: old found %d times in %s, add more context", i, n, path)
		}
		before, after, _ := strings.Cut(text, old)
		diff = append(diff, entities.Diff(strings.Count(before, "\n")+1, old, e["new"])...)
		text = before + e["new"] + after
	}
	return diff, os.WriteFile(path, []byte(text), 0o644)
}

func appendFile(path, content string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("not a regular file")
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return err
	}
	_, writeErr := f.WriteString(content)
	return errors.Join(writeErr, f.Close())
}

func removeFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return errors.New("refusing to remove a directory")
	}
	return os.Remove(path)
}
