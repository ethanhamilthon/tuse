package agent

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type ShResult struct {
	Exit int    `json:"exit"`
	Out  string `json:"out"`
	Err  string `json:"err"`
	Ms   int64  `json:"ms"`
}

type Task struct {
	Cwd, Command string
	Result       ShResult
}

type Background struct {
	Ctx  context.Context
	Done func(Task)
}

const spawned = "[bash command spawned as a background task]"

func Sh(ctx context.Context, command, cwd string, env ...string) ShResult {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "bash", "-c", command)
	cmd.Dir = cwd
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	start := time.Now()
	err := cmd.Run()
	r := ShResult{Exit: -1, Ms: time.Since(start).Milliseconds()}
	if cmd.ProcessState != nil {
		r.Exit = cmd.ProcessState.ExitCode()
	}
	if err != nil && r.Exit < 0 {
		stderr.WriteString(err.Error())
	}
	r.Out, r.Err = stdout.String(), stderr.String()
	return r
}

func spawn(bg Background, command, cwd string, limit int) {
	dir, err := filepath.Abs(cwd)
	if err != nil {
		dir = cwd
	}
	r := Sh(bg.Ctx, command, cwd)
	r.Out, r.Err = truncate(r.Out, limit), truncate(r.Err, limit)
	bg.Done(Task{Cwd: dir, Command: command, Result: r})
}

func (t Task) Message() string {
	return fmt.Sprintf("[task] %s\n$ %s\nexit %d in %dms\n%s%s", t.Cwd, t.Command, t.Result.Exit, t.Result.Ms, t.Result.Out, t.Result.Err)
}

func truncate(s string, limit int) string {
	if limit <= 0 || len(s) <= limit {
		return s
	}
	return strings.ToValidUTF8(s[:limit], "") + fmt.Sprintf("\n[output truncated: %d of %d bytes shown]\n", limit, len(s))
}
