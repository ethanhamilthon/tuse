package tui

import (
	"cmp"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/gdamore/tcell/v3"
	"tusev3/internal/agent"
)

func home(p string) string {
	if rest, ok := strings.CutPrefix(p, "~/"); ok {
		dir, _ := os.UserHomeDir()
		return filepath.Join(dir, rest)
	}
	return p
}

func fileItems(query string) []string {
	dir, prefix := path.Split(query)
	entries, _ := os.ReadDir(cmp.Or(home(dir), "."))
	var items []string
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) || strings.HasPrefix(name, ".") && !strings.HasPrefix(prefix, ".") {
			continue
		}
		item := "@" + dir + name
		if info, err := os.Stat(filepath.Join(home(dir), name)); err == nil && info.IsDir() {
			item += "/"
		}
		items = append(items, item)
	}
	return items
}

func readContext(path string) (string, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		data, err := os.ReadFile(path)
		return string(data), err
	}
	var names []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			name += "/"
		}
		names = append(names, name)
	}
	return strings.Join(names, "\n"), nil
}

func isPaste(ev *tcell.EventKey) bool {
	if ev.Key() == tcell.KeyCtrlV {
		return true
	}
	return ev.Key() == tcell.KeyRune && ev.Modifiers()&(tcell.ModCtrl|tcell.ModMeta) != 0 && strings.ContainsAny(ev.Str(), "vVмМ")
}

func (a *app) pasteImage() {
	url, err := clipboardImage()
	if err == nil {
		a.attach(url)
		a.selected = 0
	}
}

func clipboardImage() (string, error) {
	f, err := os.CreateTemp("", "tuse-*.png")
	if err != nil {
		return "", err
	}
	f.Close()
	defer os.Remove(f.Name())
	script := "wl-paste --no-newline --type image/png > \"$0\" || xclip -selection clipboard -t image/png -o > \"$0\""
	cmd := exec.Command("sh", "-c", script, f.Name())
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("osascript",
			"-e", "set f to open for access POSIX file \""+f.Name()+"\" with write permission",
			"-e", "write (the clipboard as «class PNGf») to f",
			"-e", "close access f")
	}
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return agent.ReadImage(f.Name())
}
