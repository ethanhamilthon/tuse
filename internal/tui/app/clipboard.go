package app

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"tusev3/internal/fileinput"
)

const (
	shellBinary = "sh"
	clipEnv     = "TUSE_CLIP"
	clipPattern = "tuse-*.png"
)

var (
	copyCommands = map[string][]string{
		"darwin": {"pbcopy"},
		"linux":  {"wl-copy", "xclip -selection clipboard"},
	}
	imageCommands = map[string][]string{
		"darwin": {`osascript -e "set f to open for access POSIX file \"$TUSE_CLIP\" with write permission" -e "write (the clipboard as «class PNGf») to f" -e "close access f"`},
		"linux":  {`wl-paste --no-newline --type image/png > "$TUSE_CLIP"`, `xclip -selection clipboard -t image/png -o > "$TUSE_CLIP"`},
	}
	errNoClipboard = errors.New("no clipboard command works on this system")
)

func clipboard(commands []string, stdin string, env ...string) error {
	for _, c := range commands {
		cmd := exec.Command(shellBinary, "-c", c)
		cmd.Stdin = strings.NewReader(stdin)
		cmd.Env = append(os.Environ(), env...)
		if cmd.Run() == nil {
			return nil
		}
	}
	return errNoClipboard
}

func copyText(text string) error { return clipboard(copyCommands[runtime.GOOS], text) }

func (a *App) pasteImage() {
	f, err := os.CreateTemp("", clipPattern)
	if err != nil {
		a.transcript.Error(err)
		return
	}
	f.Close()
	defer os.Remove(f.Name())
	if clipboard(imageCommands[runtime.GOOS], "", clipEnv+"="+f.Name()) != nil {
		return
	}
	img, err := fileinput.ReadImage(f.Name())
	if err != nil {
		return
	}
	a.attach(img)
}
