# Tuse — Unbloated AI Harness

AI agents tend to come in two flavors. Some, like Hermes, Omp, Claude Code, and OpenCode, come with more than you need. Others, like Pi and DSH, leave you to assemble your own agent. You either work by someone else's rules or maintain a codebase of your own.

Tuse takes a third approach: a lightweight agent you can adapt to your workflow with a single TOML file. There's no built-in system prompt. Add your own instructions when you need them, or keep project-specific guidance in `AGENTS.md`.

## Quickstart

1. Choose a provider. If you want to use an existing Codex, Claude, or Kimi subscription, start EasyCliProxyAPI (desktop) or CLIProxyAPI (CLI). If you already have an API endpoint, use it directly.
2. Install the latest GitHub release on macOS or Linux (arm64 or amd64). No Go toolchain is required:

   ```sh
   repo=ethanhamilthon/tuse
   curl -fsSLo install.sh "https://github.com/$repo/releases/latest/download/install.sh"
   sh install.sh "$repo"
   ```

   To install a specific release, pass its tag as the second argument (for example, `sh install.sh "$repo" v1.0.0`). The installer verifies the binary’s SHA-256 checksum before replacing `~/.local/bin/tuse`. Set `TUSE_INSTALL_DIR` to choose another directory.

3. Create `~/.config/tuse.toml` and add your provider. This example uses a local proxy with the OpenAI Responses API. Adjust the endpoint and protocol for your provider, and set `TUSE_API_KEY` in your environment.

   ```toml
   [providers.main]
   base = "http://127.0.0.1:8317/v1"
   key = "$TUSE_API_KEY"
   proto = "responses"
   ```

4. From your project directory, run `~/.local/bin/tuse` and enter your first prompt. If `~/.local/bin` is on your `PATH`, just run `tuse`.

## Run locally

With Go 1.27 or later installed, configure a provider as above and run this from the repository root:

```sh
CGO_ENABLED=0 go run .
```

Tuse reads `./tuse.toml` first and falls back to `~/.config/tuse.toml`. Use a local config to try changes without editing your global settings.

## Docs

- [Tuse overview](internal/js/docs/main.md)
- [Config reference](internal/js/docs/config.md): settings, providers, hooks, and their `TUSE_*` variables
- [CLI and TUI](internal/js/docs/cli.md): flags, commands, and keyboard shortcuts

The agent can read these same files through its JavaScript tool as `docs.main`, `docs.config`, and `docs.cli`, so you can ask it to help configure Tuse.

## Contributing

For bug reports, include the command you ran, what you expected, and what happened. Remove API keys from any config or logs you share. For a code change, keep the pull request focused and run `task check` from the repository root before submitting it. If your Taskfile runner is named `go-task` or `t`, use that name instead.

## Publishing a release

Update `VERSION`, commit it, then tag and push that commit with `tag="v$(cat VERSION)"; git tag "$tag" && git push origin "$tag"`. GitHub Actions builds all four platform binaries and publishes them with their checksums and `install.sh` in a GitHub release.

## License

This repository does not currently specify a license. Contact the maintainers for permission before reusing or redistributing the code.
