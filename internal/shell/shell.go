package shell

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"syscall"
	"time"

	"tusev3/internal/entities"
)

const (
	binary    = "bash"
	waitDelay = time.Second
)

func Run(ctx context.Context, command, cwd string, env ...string) entities.ShResult {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, binary, "-c", command)
	cmd.Dir = cwd
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = waitDelay
	start := time.Now()
	err := cmd.Run()
	r := entities.ShResult{Exit: -1, Ms: time.Since(start).Milliseconds()}
	if cmd.ProcessState != nil {
		r.Exit = cmd.ProcessState.ExitCode()
	}
	if err != nil && r.Exit < 0 {
		stderr.WriteString(err.Error())
	}
	r.Out, r.Err = stdout.String(), stderr.String()
	return r
}
