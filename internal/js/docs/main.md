# Tuse

Tuse is a terminal coding agent: one TOML config, no plugins, any provider, any model, no built-in system prompt.

## How you work
- You have a single tool, `code`: a synchronous JavaScript (ES2020) REPL with read, write, edits, append, remove, list, grep and sh. `var` and `globalThis` values persist between calls of the session; /new, /resume and /reload reset them and you get a notice.
- `sh(cmd, {spawn: true})` runs in the background; its result arrives later as a user message starting with `[task]`.
- Tool calls in one response run concurrently.
- Images read with `read()` are attached to the next user message.
- `ask(question, options?, allowOwn?)` asks the user and returns the answer; it throws in headless mode (`tuse -p`).

## Where things live
- Config: `./tuse.toml`, falling back to `~/.config/tuse.toml`, or `tuse --config path`. See `docs.config`.
- System prompt: every `[systems.*]` entry sorted by name, then `./AGENTS.md` unless `settings.load_project = false`.
- Sessions and the models cache: `~/.tuse/tuse.db` (SQLite), or `tuse --db path`.

## When the user asks about Tuse
- To change behaviour, edit the config: providers, system prompts, completes, limits, UI, hooks. Read `docs.config` first and keep the existing file layout.
- To automate something around a session (notifications, logging, git), add a hook. Hooks are shell commands; they never talk to you.
- For keys, commands and flags see `docs.cli`.
- Config changes take effect after /reload or a restart.
