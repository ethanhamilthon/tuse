package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/pmezard/go-difflib/difflib"
	_ "golang.org/x/image/webp"
)

const readLimit = 2000

const maxImageBytes = 2 << 20
const maxImageSide = 3000

var Read = newResultTool("read",
	"Read a known text file with numbered lines or view a PNG, JPEG, GIF or WebP image (up to 2 MiB and 3000 pixels on the longest side). Offset and limit apply only to text.",
	map[string]any{
		"path":   prop("string", "File path."),
		"offset": prop([]string{"integer", "null"}, "First line to read, default 1."),
		"limit":  prop([]string{"integer", "null"}, "Max lines, default 2000."),
	},
	func(_ context.Context, p readArgs, _ io.Writer) (toolResult, error) {
		f, err := os.Open(p.Path)
		if err != nil {
			return toolResult{}, err
		}
		defer f.Close()
		r := bufio.NewReader(f)
		header, err := r.Peek(512)
		if err != nil && err != io.EOF {
			return toolResult{}, err
		}
		mime := http.DetectContentType(header)
		switch mime {
		case "image/png", "image/jpeg", "image/gif", "image/webp":
			b, err := io.ReadAll(io.LimitReader(r, maxImageBytes+1))
			if err != nil {
				return toolResult{}, err
			}
			if len(b) > maxImageBytes {
				return toolResult{}, errors.New("image exceeds 2 MiB")
			}
			cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
			if err != nil {
				return toolResult{}, fmt.Errorf("cannot read image dimensions: %w", err)
			}
			if max(cfg.Width, cfg.Height) > maxImageSide {
				return toolResult{}, fmt.Errorf("image is %dx%d; longest side must not exceed %d pixels", cfg.Width, cfg.Height, maxImageSide)
			}
			return toolResult{ImageURL: "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b)}, nil
		}
		if strings.HasPrefix(mime, "image/") || mime == "application/octet-stream" {
			return toolResult{}, fmt.Errorf("unsupported binary file (%s)", mime)
		}
		b, err := io.ReadAll(r)
		if err != nil {
			return toolResult{}, err
		}
		lines := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
		start, n := 1, readLimit
		if p.Offset != nil && *p.Offset > 1 {
			start = *p.Offset
		}
		if p.Limit != nil && *p.Limit > 0 {
			n = *p.Limit
		}
		end := min(start-1+n, len(lines))
		var sb strings.Builder
		for i := start - 1; i < end; i++ {
			fmt.Fprintf(&sb, "%d\t%s\n", i+1, lines[i])
		}
		if end < len(lines) {
			fmt.Fprintf(&sb, "... %d more lines, continue with offset=%d\n", len(lines)-end, end+1)
		}
		return toolResult{Text: sb.String()}, nil
	},
	func(p readArgs) string {
		if p.Offset == nil && p.Limit == nil {
			return p.Path
		}
		start, n := 1, readLimit
		if p.Offset != nil && *p.Offset > 1 {
			start = *p.Offset
		}
		if p.Limit != nil && *p.Limit > 0 {
			n = *p.Limit
		}
		return fmt.Sprintf("%s %d-%d", p.Path, start, start+n-1)
	},
)

type readArgs struct {
	Path          string
	Offset, Limit *int
}

var Write = newDiffTool("write",
	"Create or overwrite a file with the given content. Missing directories are created.",
	map[string]any{
		"path":    prop("string", "File path."),
		"content": prop("string", "Full file content."),
	},
	func(_ context.Context, p struct{ Path, Content string }, diff io.Writer) (string, error) {
		var before []byte
		info, readErr := os.Stat(p.Path)
		canDiff := os.IsNotExist(readErr)
		if readErr == nil && info.Mode().IsRegular() {
			before, readErr = os.ReadFile(p.Path)
			canDiff = readErr == nil
		}
		if err := os.MkdirAll(filepath.Dir(p.Path), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(p.Path, []byte(p.Content), 0o644); err != nil {
			return "", err
		}
		if canDiff {
			showDiff(diff, string(before), p.Content)
		}
		return fmt.Sprintf("wrote %d bytes to %s", len(p.Content), p.Path), nil
	},
	func(p struct{ Path, Content string }) string {
		return p.Path
	},
)

var Patch = newDiffTool("patch",
	"Replace an exact text fragment in a file. old must occur exactly once.",
	map[string]any{
		"path": prop("string", "File path."),
		"old":  prop("string", "Exact text to replace, including whitespace."),
		"new":  prop("string", "Replacement text."),
	},
	func(_ context.Context, p struct{ Path, Old, New string }, diff io.Writer) (string, error) {
		b, err := os.ReadFile(p.Path)
		if err != nil {
			return "", err
		}
		switch n := strings.Count(string(b), p.Old); {
		case p.Old == "":
			return "", errors.New("old is empty")
		case n == 0:
			return "", errors.New("old not found")
		case n > 1:
			return "", fmt.Errorf("old found %d times, add more context", n)
		}
		text := strings.Replace(string(b), p.Old, p.New, 1)
		if err := os.WriteFile(p.Path, []byte(text), 0o644); err != nil {
			return "", err
		}
		showDiff(diff, string(b), text)
		return "patched " + p.Path, nil
	},
	func(p struct{ Path, Old, New string }) string {
		return p.Path
	},
)

var Append = newDiffTool("append",
	"Append text verbatim to the end of an existing regular file instead of using bash redirection. No newline is inserted automatically; use write to create a file.",
	map[string]any{
		"path":    prop("string", "Existing file path."),
		"content": prop("string", "Text to append, including any desired newlines."),
	},
	func(_ context.Context, p struct{ Path, Content string }, diff io.Writer) (string, error) {
		info, err := os.Stat(p.Path)
		if err != nil {
			return "", err
		}
		if !info.Mode().IsRegular() {
			return "", errors.New("not a regular file")
		}
		before, readErr := os.ReadFile(p.Path)
		f, err := os.OpenFile(p.Path, os.O_WRONLY|os.O_APPEND, 0)
		if err != nil {
			return "", err
		}
		_, writeErr := f.WriteString(p.Content)
		if err := errors.Join(writeErr, f.Close()); err != nil {
			return "", err
		}
		if readErr == nil {
			showDiff(diff, string(before), string(before)+p.Content)
		}
		return fmt.Sprintf("appended %d bytes to %s", len(p.Content), p.Path), nil
	},
	func(p struct{ Path, Content string }) string { return p.Path },
)

var Delete = newTool("delete",
	"Delete one file or symlink instead of using bash rm. Never deletes directories; deleting a symlink leaves its target intact.",
	map[string]any{"path": prop("string", "File path to remove.")},
	func(_ context.Context, p struct{ Path string }) (string, error) {
		info, err := os.Lstat(p.Path)
		if err != nil {
			return "", err
		}
		if info.IsDir() {
			return "", errors.New("refusing to delete a directory")
		}
		if err := os.Remove(p.Path); err != nil {
			return "", err
		}
		return "deleted " + p.Path, nil
	},
	func(p struct{ Path string }) string { return p.Path },
)

// Compare complete lines, keeping a missing final newline visible in the diff.
func showDiff(w io.Writer, before, after string) {
	if before == after {
		return
	}
	lines := func(text string) []string {
		var out []string
		for l := range strings.Lines(text) {
			if !strings.HasSuffix(l, "\n") {
				l += "\n\\ No newline at end of file\n"
			}
			out = append(out, l)
		}
		return out
	}
	difflib.WriteUnifiedDiff(w, difflib.UnifiedDiff{A: lines(before), B: lines(after), Context: 3})
}
