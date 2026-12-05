package agent

import "testing"

func TestToolPreview(t *testing.T) {
	for _, tc := range []struct {
		tool      Tool
		raw, want string
	}{
		{Bash, `{"comm`, ``}, {Bash, `{"command":`, ``},
		{Bash, `{"command":"echo `, `echo `}, {Bash, `{"command":"echo \`, `echo `},
		{Bash, `{"command":"echo \"x\"\u04`, `echo "x"`},
		{Bash, `{"command":"echo \u0416"}`, `echo Ж`},
		{Write, `{"path":"a","content":"hidden`, `a`},
		{Grep, `{"pattern":"x, y","pa`, `x, y`},
		{Grep, `{"pattern":"x, y","path":nu`, `x, y`},
		{Read, `{"path":"a","offset":2`, `a 2-2001`},
	} {
		if got := tc.tool.Show(previewObject(tc.raw)); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.raw, got, tc.want)
		}
	}
}
