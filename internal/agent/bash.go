package agent

import (
	"bytes"
	"context"

	"os/exec"
)

var Bash = newTool("bash",
	"Run shell commands such as git, builds, and tests; returns combined stdout and stderr. Prefer list for project discovery, read for file contents, and grep for content searches. Never use bash to change files when patch (targeted edits), write (create or replace), append (add at EOF), or delete (remove a file) can do it. This includes shell redirection, sed -i, rm, and scripts that edit files.",
	map[string]any{
		"command": prop("string", "Command to run."),
	},
	func(ctx context.Context, p struct{ Command string }) (string, error) {
		var out bytes.Buffer
		cmd := exec.CommandContext(ctx, "bash", "-c", p.Command)
		cmd.Stdout = &out
		cmd.Stderr = cmd.Stdout
		err := cmd.Run()
		if err != nil {
			return out.String() + "\n", err
		}
		return out.String(), nil
	},
	func(p struct{ Command string }) string { return p.Command },
)
