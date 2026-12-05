package agent

import (
	"testing"

	"tusev3/internal/entities"
)

func TestToolPreview(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{`{"co`, ``}, {`{"code":`, ``},
		{`{"code":"sh(\"ls`, `sh("ls`},
		{`{"code":"x\u0416"}`, `xЖ`},
	} {
		if got := Code(entities.CodeParams{}, Background{}).Show(previewObject(tc.raw)); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.raw, got, tc.want)
		}
	}
}
