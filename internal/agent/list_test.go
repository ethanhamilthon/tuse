package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestList(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, dir := range []string{"sub", ".git"} {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{"README", "sub/file", ".git/index"} {
		if err := os.WriteFile(path, nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	if got := List.Run(t.Context(), `{"path":null}`, nil).Text; got != "README\n"+filepath.Join("sub", "file")+"\n" {
		t.Fatal(got)
	}
	for i := range listLimit {
		if err := os.WriteFile(fmt.Sprintf("sub/%03d", i), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	got := List.Run(t.Context(), `{"path":"sub"}`, nil).Text
	if strings.Count(got, "\n") != listLimit+1 || !strings.HasSuffix(got, "... more files, list a subdirectory\n") {
		t.Fatal(got)
	}
}
