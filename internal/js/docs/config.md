# tuse.toml

Tuse reads `./tuse.toml`, falling back to `~/.config/tuse.toml`; `tuse --config path` picks another file. Relative `file` paths are resolved against the config directory.

Entries in `[systems.NAME]`, `[completes.NAME]` and `[hooks.NAME]` accept a `mode` array. Use `["tui"]`, `["headless"]` or `["tui", "headless"]`. If omitted, hooks run only in the TUI; systems and completes are loaded in both modes.

## [env]
Set variables for config values and hook commands:

```toml
[env]
VAR_NAME = "value"
```

Any string value that is exactly `$NAME` reads that variable. Names use ASCII letters, digits and underscores and cannot start with a digit. Config variables take precedence over inherited ones; a missing variable yields an empty string. Entries can reference each other; `NAME = "$NAME"` imports the inherited value. Longer strings stay literal to the config loader (bash still expands variables in hook commands). Hook event variables take precedence over `[env]`.

## [settings]
- `load_project` (bool, default true): append `./AGENTS.md` from the working directory to the system prompt.

- `scope_models` (optional array of model IDs): only suggest these IDs in the TUI's /models picker. Omit to show all discovered models; an empty array shows none. This does not restrict manual selection.

## [[models]]
Optional metadata keyed by the provider's model ID. The display name is used in the status bar and model picker, not in API requests.

```toml
[[models]]
id = "claude-sonnet-5-5"
display = "Sonnet 5.5"
in = 2
out = 5
cache_read = 0.2
context_size = 1000000
```

Rates are USD per million tokens. Cached input is charged at `cache_read` instead of `in`; without a cache rate it uses the input rate. Missing input/output rates contribute zero. With a rate configured, the answer header shows estimated spend for the run and the status bar accumulates priced conversation requests for the session. Unpriced requests and background title generation are excluded. With a context size the status shows used/limit (e.g. `c10k/1m`).

## [providers.NAME]
At least one is required. Order in the file is kept; `/models` lists models as `NAME/model`.
- `base` (string): API base URL, e.g. `http://127.0.0.1:8317/`.
- `key` (string): API key; `$VAR` reads the environment variable VAR.
- `proto` (string): `responses` (OpenAI Responses), `chat` (OpenAI chat completions) or `messages` (Anthropic).

## [systems.NAME]
System prompt parts, joined in name order, then AGENTS.md.
- `text` (string): inline text.
- `file` (string): path to a file, used instead of text.

## [completes.NAME]
Prompt snippets inserted by typing `#NAME` in the input. Same keys as systems: `text` or `file`.

## [code]
- `max_output` (int, default 4096): bytes of script output returned to the model.
- `timeout` (int, default 30): seconds per script, paused while `ask` waits for the user; also the timeout of every hook.

## [ui]
- `accent` (string): color name or `#rrggbb`.
- `diff_lines` (int, default 8): max diff lines shown per write or edits.

## [hooks.NAME]
Shell commands run in the background with bash in the working directory. A non-zero exit is shown as an error in the transcript; the model never sees hook output. Hooks run in config order and never block the agent.
- `on` (string): event, one of `start`, `end`, `agent`, `user`, `rename`, `model_change`, `code`, `task`.
- `run` (string): bash command.

Events:
- `start`: a session begins. Reason `run` (Tuse launched), `new` (/new) or `resume` (/resume or `tuse -c`).
- `end`: a session ends. Reason `new` (/new), `resume` (/resume switched away) or `quit` (/quit).
- `agent`: the agent gave its final answer to a prompt. Not fired on errors or stops.
- `user`: the user sent a message, including while the agent is running. Not fired for finished background tasks.
- `rename`: the session was named automatically or renamed with /rename.
- `model_change`: the model or effort changed with /models or /efforts.
- `code`: a code tool call finished.
- `task`: a background task finished and its `[task]` message starts a turn, or is queued if the agent is running.

Environment variables:
- `TUSE_EVENT`: the event name.
- `TUSE_REASON`: reason of start and end, empty otherwise.
- `TUSE_HOOK_NAME`: NAME of the hook.
- `TUSE_SESSION_ID`: session id; empty until the first message of a new session is saved.
- `TUSE_SESSION_NAME`: the generated or manually assigned name, otherwise the first user message on one line, up to 120 characters; empty for a new session.
- `TUSE_SESSION_MODEL`: `provider/model`.
- `TUSE_SESSION_EFFORT`: low, medium or high.
- `TUSE_AGENT_MESSAGE`: final answer text, only for agent.
- `TUSE_USER_MESSAGE`: message with @files and #completes expanded, only for user; the `[task]` message for task.
- `TUSE_OLD_NAME`: previous session name, only for rename.
- `TUSE_CODE`: the script, only for code.
- `TUSE_OUTPUT`: the script output returned to the model, only for code.
- `TUSE_FILES`: files written, edited, appended or removed by the script, one per line, only for code.

## Example
```toml
[settings]
load_project = true

[providers.main]
base = "http://127.0.0.1:8317/"
key = "$PROXY_KEY"
proto = "messages"

[systems.main]
file = "system.md"

[completes.review]
text = "Review the diff for bugs"

[code]
max_output = 4096
timeout = 30

[ui]
accent = "#B7A6DB"
diff_lines = 8

[hooks.notify]
on = "agent"
run = 'osascript -e "display notification \"$TUSE_SESSION_NAME\" with title \"Tuse\""'
```
