package agent

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppendAndDelete(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "message")
	run := func(tool Tool, args map[string]string) (string, string) {
		t.Helper()
		data, err := json.Marshal(args)
		if err != nil {
			t.Fatal(err)
		}
		var diff strings.Builder
		result := tool.Run(t.Context(), string(data), &diff)
		return result.Text, diff.String()
	}
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, diff := run(Append, map[string]string{"path": path, "content": "!\n"})
	if b, err := os.ReadFile(path); err != nil || string(b) != "hello!\n" || !strings.Contains(diff, "+hello!") {
		t.Fatalf("append: %s, content %q, diff %q, err %v", result, b, diff, err)
	}
	result, diff = run(Delete, map[string]string{"path": path})
	if _, err := os.Stat(path); !os.IsNotExist(err) || diff != "" {
		t.Fatalf("delete: %s, diff %q, err %v", result, diff, err)
	}
	if result, _ := run(Delete, map[string]string{"path": dir}); !strings.HasPrefix(result, "error:") {
		t.Fatalf("delete directory: %s", result)
	}
}

func TestReadImageAndText(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, tc := range []struct{ data, text, url string }{
		{"GIF89a\x01\x00\x01\x00\x00\x00\x00", "", "data:image/gif;base64,R0lGODlhAQABAAAAAA=="},
		{"first\nsecond\n", "2\tsecond\n", ""},
	} {
		if err := os.WriteFile("sample", []byte(tc.data), 0600); err != nil {
			t.Fatal(err)
		}
		got := Read.Run(t.Context(), `{"path":"sample","offset":2,"limit":1}`, nil)
		if got.Text != tc.text || got.ImageURL != tc.url {
			t.Fatalf("unexpected read output: %+v", got)
		}
	}
}

func TestReadImageLimits(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, tc := range []struct {
		width, height, size int
		wantErr string
	}{
		{3000, 1, 2 << 20, ""}, {3001, 1, 0, "3000 pixels"},
		{1, 3001, 0, "3000 pixels"}, {1, 1, (2 << 20) + 1, "2 MiB"},
	} {
		var buf bytes.Buffer
		if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, tc.width, tc.height))); err != nil {
			t.Fatal(err)
		}
		buf.Write(make([]byte, max(0, tc.size-buf.Len())))
		if err := os.WriteFile("sample", buf.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		got := Read.Run(t.Context(), `{"path":"sample"}`, nil)
		if (got.ImageURL == "") != (tc.wantErr != "") || !strings.Contains(got.Text, tc.wantErr) {
			t.Errorf("%+v: unexpected result %q", tc, got.Text)
		}
	}
}
