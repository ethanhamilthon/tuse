# just enter `tuse` in your terminal

Когда ты выбераешь себе кодинг агента, есть 2 варианта: bloated ones (claude code, omp, hermes) or super configurable ones (pi, dsh, opencode). Второе звучит круто, пока ты твои конфиги не превратиться на еще одну кодовую базу которого надо поддерживать.

Tuse - третий вариант. Single TOML config, no bloat, no plugins, any provider, any model, 0 system prompt.
Написан на Go, супер быстрый и легкий. Имеет все что нужно для кодинга и легко можно настроит под проект.

## Quickstart

0. Если ты хочешь использовать свои подписки (Codex, Claude, Kimi), скачай EasyCliProxyAPI (десктоп) или CliproxyAPI CLI. Скажешь спасибо потом.
1. Установи Tuse через этот скрипт (MacOS/Linux arm64/amd64):

2. Добавь свой провайдер в `~/.config/tuse.toml`
```toml
[providers.main]
base = ""
key = ""
proto = "responses"
```

3. Запускай `tuse` в терминале и начни промптить свои идеи

## Конфиг

Tuse reads `./tuse.toml` by default, falling back to `~/.config/tuse.toml`; use `tuse --config path/to/tuse.toml` to pick another file. Relative `file` paths in `[systems]` and `[completes]` are resolved against the config directory.

`./AGENTS.md` from the working directory is appended to the system prompt. Disable it with:

```toml
[settings]
load_project = false
```

## Models and effort

`/models` lists every `provider/model` fetched from the providers' models endpoints. The cached list shows up instantly and is refreshed in the background on every `/models`. `/efforts` switches between `low`, `medium` and `high`. In any picker (`/models`, `/efforts`, `/resume`) type to filter the list (case-insensitive substring), `Backspace` edits the filter. The choice is stored in the current session only. On start Tuse uses the model of the last session in the current directory, then the last session anywhere, then the first cached model with `medium` effort.

## Database

Sessions and the models cache live in `~/.tuse/main.db` (SQLite). Use `tuse --db path/to/file.db` to pick another file.

## Ввод в TUI

`Enter` отправляет сообщение, `Shift+Enter` вставляет перенос строки. Если терминал не отличает `Shift+Enter` от `Enter`, используй `Ctrl+J`. Стрелки перемещают курсор внутри сообщения, в том числе между строками.

## Files and images

Type `@` to pick a file or directory: `Tab` completes the path, `Enter` inserts it as a token. Relative, `~/` and absolute paths work, `.gitignore` is not applied. The file is sent as `<file path="/abs/path">content</file>`, a directory as its listing.

`Ctrl+V` (also on non-Latin layouts) pastes an image from the clipboard as an `Image 01` token and attaches it to the request. An empty bracketed paste does the same. Uses `osascript` on macOS and `wl-paste` or `xclip` on Linux.

## Sessions

After each successful prompt, Tuse saves the conversation (including tool results) locally in `~/.tuse/sessions/history.db`. Use `/resume` to list sessions for the current working directory, most recently updated first. Use ↑/↓ to select a session, Enter to continue it, or Esc to cancel. `/new` starts a fresh conversation without overwriting the previous one.

SQLite support is built in. You can build Tuse with `CGO_ENABLED=0 go build` without a C compiler.

## Code tool

The agent works through a single JavaScript tool. `sh(command, {cwd, spawn})` returns `{exit, out, err, ms}` and never throws. With `spawn: true` the command runs in the background; when it finishes, its result is sent to the agent as a `[task]` message. Limits are set in `tuse.toml`:

```toml
[code]
max_output = 4096 # bytes of script output returned to the model
timeout = 30      # seconds per script
```

The transcript shows what a script did instead of its source: `[read] file.md 1-200`, `[grep] pattern dir`, `[bash] cmd · cwd`, `[spawn] cmd`, `[edits] file.md +1/-1` with a numbered diff. Up to `diff_lines` diff lines (default 8) are shown per `write` or `edits`:

```toml
[ui]
diff_lines = 8
```

## Stopping and quitting

`Esc` or `/stop` stops the running agent. `Ctrl+C` does nothing; use `/quit` to exit.
