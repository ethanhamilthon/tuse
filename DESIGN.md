# Tuse v4 design

A rewrite of Tuse from scratch. Config and database formats may break.

## Rules
- Each package owns one thing; dependencies only point down the graph below.
- OOP style with idiomatic Go 1.27: structs with methods, small interfaces declared by the consumer, `iter.Seq`, `wg.Go`, generics for shared helpers.
- No duplicated code: shared behaviour lives in one helper, widget or interface.
- No literal values in code: names, defaults, colors, keys, limits, messages and env names are constants or tables.
- Files stay under 300 lines; aim for 150.
- No comments, English everywhere, simplest version first.

## Layout
```
main.go                 calls cli.Run
internal/entities       data and business logic, no I/O
internal/config         tuse.toml -> entities.Config
internal/api            providers <-> entities, streaming, retries
internal/js             goja VM, bindings, code tool, docs
internal/agent          agent loop
internal/store          SQLite: sessions, models cache, input history
internal/hooks          async hook runner
internal/shell          bash runner shared by js and hooks
internal/cli            flags, wiring, headless mode
internal/tui/term       tcell wrapper: Canvas, Rect, Theme, stderr guard
internal/tui/widget     Widget interface and base widgets
internal/tui/transcript transcript blocks and render cache
internal/tui/app        root state, layout, commands, keys, event loop
```

## Dependencies
```
cli -> config, store, hooks, api, js, agent, tui/app
hooks, js -> shell
tui/app -> config (reload, snippets)
tui/app -> tui/transcript -> tui/widget -> tui/term
everything -> entities; entities -> nothing
```
`agent` gets the API client, tools, saver and asker through its own interfaces. `tui/app` gets the agent and store through interfaces too.

## entities
- `Role`, `Proto`, `Effort` (`All()`, `Default`), `HookEvent`, `HookReason`, `OpKind`: typed constants.
- `Message{Role, Text, Thinking, Calls, Result, Attachments, Stats}`. It holds provider-neutral fields only.
- `Thinking{Text, Opaque []byte}`: `Opaque` is owned by `api` (e.g. a thinking signature) and is just stored by everyone else.
- `ToolCall{ID, Name, Args}`, `ToolResult{CallID, Text, Ops}`, `Attachment{Mime, Data}`.
- `Op{Kind, Target, Range, Diff}`: a structured operation such as read, write, edits, grep, bash or spawn. Rendering is a TUI concern.
- `Usage` with `Add`, `Stats{Duration, Usage}`.
- `History []Message`: `Repair()`, `Append()`, `LastAnswer()`, `UserPrompts()`, `Markdown(system, tools)`.
- `ModelRef{Provider, Name}`: `String()`, `ParseModelRef()`.
- `Session{ID, Cwd, Name, Model, Effort, History}`: `DefaultName()` comes from the first user message.
- `Prompt`: the input text with tokens; `Expand()` turns `@file`, `#complete` and image tokens into a `Message`.
- `Event`: a sealed interface, the only channel from the agent to any UI:
  `TextDelta`, `ThinkingDelta`, `ToolStarted{ID, Name}`, `ToolRunning{ID, Args}`, `ToolOp`, `ToolDone`, `TurnDone{Usage}`, `TaskDone`, `Ask`, `Failed`.
- `Ask{Question, Options, AllowOwn, Reply func(string)}`.
- `HookEnv`: a single table `{env name, getter}`, so every `TUSE_*` has one source of truth.
- `Config`, `Provider`, `Hook`, `Complete`, `CodeParams`, `UIParams`.

## config
- `Load(path) (entities.Config, error)`: finds the file (`./tuse.toml`, then `~/.config/tuse.toml`), expands `$VAR`, reads `file` entries, validates, and builds the system prompt from `[systems.*]` in name order plus `AGENTS.md`.
- All defaults live in `defaults.go`.
- `/reload` calls the same `Load`.

## api
```
type Client interface {
    Stream(ctx, Request) iter.Seq2[entities.Event, error]
    Models(ctx) ([]string, error)
}
```
- `Request{System, Model, Effort, Tools, History}`. History is never mutated. The stream ends with `TurnDone`, which carries the assistant `Message`.
- There is one file per protocol (`responses`, `chat`, `messages`), plus shared converters and a registry `map[Proto]func(Provider) Client`.
- `ToolStarted` is emitted when the provider opens a tool call; arguments are not parsed during streaming.
- `retry`: a `Client` decorator that retries 429, 5xx and dropped connections when they happen before the first event. Attempts and backoff are constants.

## js
- `VM`: one per session, with its own mutex and no globals. A fresh VM on a session that already has history queues the `VMResetNotice` user message, which goes out with the next prompt.
- `Bindings` are a table `[]binding{name, fn}` split by topic: `fs.go` (read, write, edits, append, remove), `search.go` (list, grep), `shell.go` (sh, spawn), `ask.go`, `docs.go`.
- Every binding reports `Op`s. `read()` of an image adds an `Attachment` to the call result.
- `Watchdog` enforces the script timeout and can be paused. `ask` pauses it while waiting.
- `ask(question, options, allowOwn)` returns the answer as a string. With no asker (headless mode) it throws `AskUnavailable`. `/stop` throws in the script.
- `spawn` sends results to `Tasks() <-chan Task`.
- `Tool()` returns the `code` tool. Its description and `docs.*` are embedded markdown files.

## agent
- `Agent{client, tools, session, sink, saver, queue}`.
- `Run(ctx, Message)` loops: stream a turn, run the calls concurrently with `wg.Go`, append the results (and an attachments message if any), then drain the queue. It stops when there are no calls and the queue is empty.
- `Steer(Message)` puts a user message on a thread-safe queue. Finished spawn tasks use the same queue.
- `Stop()` cancels the run; `History.Repair()` cleans up dangling calls.
- The agent saves through `Saver` after each step and emits every `Event` to the sink.
- It exposes `SetModel`, `Rename`, `Reset(Session)`, `Reload(Config)`.

## store
- Tables: `sessions(id, cwd, name, model, effort, created, updated, history)` and `models(provider, name, updated)`.
- `Last(cwd)` is one query: `ORDER BY cwd = ? DESC, updated DESC LIMIT 1`. If it finds nothing, the first cached model with the default effort is used.
- `Sessions(cwd)`, `Save`, `Models`, `SetModels`.

## hooks
- `Runner.Fire(event, env)`: every hook is async bash in cwd, with the code timeout. A non-zero exit appears as a `Failed` event; the model never sees hook output.

| event | when | extra env |
|---|---|---|
| start | session begins (reason: run, new, resume) | |
| end | session ends (reason: new, resume, quit) | |
| user | user sent a message | TUSE_USER_MESSAGE |
| agent | final answer | TUSE_AGENT_MESSAGE |
| rename | /rename | TUSE_SESSION_NAME, TUSE_OLD_NAME |
| model_change | /models or /efforts | TUSE_SESSION_MODEL, TUSE_SESSION_EFFORT |
| code | after every code call | TUSE_CODE, TUSE_OUTPUT, TUSE_FILES |
| task | background task finished and starts a turn | TUSE_USER_MESSAGE |

All hooks also get TUSE_EVENT, TUSE_REASON, TUSE_HOOK_NAME, TUSE_SESSION_ID, TUSE_SESSION_NAME, TUSE_SESSION_MODEL and TUSE_SESSION_EFFORT.

## cli
- `--config path`, `--db path`: as before.
- `-c`, `--continue`: resume the last session in cwd.
- `-p prompt` (`-p -` reads stdin): headless mode. Events are printed to stdout and `ask` is unavailable.
- `--export path`: write the session markdown after `-p`.
- `cli` builds every dependency and is the only place where packages are wired together.

## tui
### term
`Canvas` (styled text, display width), `Rect`, `Theme` (every color is a constant, and the accent comes from the config), and the stderr guard.

### widget
```
type Widget  interface { Height(width int) int; Draw(*term.Canvas, term.Rect) }
type Handler interface { Handle(term.Event) bool }
```
- `Text`: wrapping and spans. `Markdown` builds on it: headers, code, bold, lists, and tables (column width is the longest cell; overflowing columns shrink proportionally and their cells wrap).
- `Editor`: multiline input with atomic `Token{Label, Payload}`. One mechanism covers `@file`, images and completed command arguments.
- `Suggest`: an autocomplete list under the editor. It is the only list in the app.
- `Spinner`, `Status` (model, effort, tokens, time).

### transcript
Blocks are widgets with states, and each block caches its render by width:
- `Message`: user, agent or thinking (thinking is collapsible).
- `Tool`: states writing, running, done and error, with ops, a diff limited to `diff_lines`, and collapsible output.
- `Notice`: errors, hook failures, `[task]`, the VM reset notice.
- `Question`: a pending or answered `ask`.

### app
- A single goroutine owns all state. Agent events arrive on a channel and pass through `Update(event)`, then `root.Draw()`, which is frame-throttled. There is no mutex in the UI.
- The layout is `Transcript`, then `Status`, then `Editor` with `Suggest`.
- Commands are a table `[]Command{Name, Desc, Complete(arg) []Item, Run(arg)}`. Every command takes its argument inline, and the pickers are just autocomplete:
  `/models <provider/model>`, `/efforts <effort>`, `/resume <session name>`, `/new`, `/rename <name>`, `/reload`, `/export [path]`, `/copy`, `/stop`, `/quit`.
- Picking a suggestion inserts a token whose payload is the id (for example the session id). If the user types a name without completing it, the newest session with that name is used.
- `Item{Label, Payload}` feeds `/command`, `@path`, `#complete` and `ask` options.
- `/reload` is refused while the agent runs. It reloads the config and resets the VM.
- `/export [path]` defaults to `./tuse-<id>.md` and contains the system prompt, tools with schemas, and every user message, reasoning block, assistant answer, tool code and output. Images become `[image]`.
- `/copy` copies the last answer as markdown. The clipboard is a table of OS commands, shared with image paste.
- With an empty editor, `↑` and `↓` cycle through the user prompts of the session.
- `ask` shows a `Question` block. Options go to `Suggest`. If `allowOwn` is set, free text is accepted; otherwise only an option. Several asks wait in a queue.
- Keys are a binding table of constants.

## Build order
1. entities, config, store
2. api (one protocol first), agent, js, then cli headless mode for end-to-end tests
3. tui term and widget, then transcript, then app
4. hooks, export, copy, rename, reload, ask, input history, image paste
