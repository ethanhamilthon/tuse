# Using Tuse

## Flags
- `tuse -v`, `tuse --version`, `tuse version`: print the embedded release version and exit.
- `tuse`: start in the current directory.
- `-c`, `--continue`: continue the last session of the current directory.
- `-p prompt`: run one prompt without the TUI, print the answer to stdout and operations to stderr, then exit. `-p -` reads the prompt from stdin. `ask` is unavailable.
- `--export path`: with `-p`, write the session as markdown when done.
- `--config path`: config file (default `./tuse.toml`, then `~/.config/tuse.toml`).
- `--db path`: SQLite database for sessions and the models cache (default `~/.tuse/tuse.db`).

## Session commands
- `tuse send --id <session-id> "text"` queues a message in SQLite. An open TUI checks every 200 ms while idle; a running agent checks at turn boundaries. If the session is closed, the message waits until it is resumed.
  It accepts `--db path` before the text and does not start another agent.

## Commands
Every command takes its argument inline; suggestions appear as you type. `Tab` completes, `Enter` picks the highlighted suggestion or runs the command.
A slash at the start of a word in a draft also suggests commands. Pick a command to run it without sending the surrounding draft; Esc cancels inline command arguments. Slashes within words stay literal.

- `/models provider/model`: switch the model. The cached list shows instantly and refreshes in the background.
- `/efforts low|medium|high`: switch the reasoning effort.
- `/resume session name`: continue a session of the current directory, newest first.
- `/new`: start a fresh session; the old one stays saved.
- The selected model names a new session from the first prompt in a separate request without tools. If naming fails, the first prompt remains the title.
- `/rename name`: override the session title.
- `/reload`: reload the config and reset the JavaScript VM.
- `/export [path]`: write the session as markdown (default `./tuse-<id>.md`): system prompt, tools, messages, reasoning, tool code and output.
- `/copy`: copy the last answer as markdown.
- `/stop` or `Esc`: stop the running agent.
- `/quit`: exit. `Ctrl+C` does nothing.

Model and effort are stored per session. On start Tuse uses the model of the last session in the current directory, then the last session anywhere, then the first cached model with medium effort.

## Input
- `Enter` sends, `Shift+Enter` or `Ctrl+J` inserts a newline, arrows move the cursor, `PgUp`/`PgDn` and the mouse wheel scroll.
- `↑`/`↓` on an empty input cycle through the prompts of the session.
- Messages typed while the agent runs are sent to it at the next turn boundary.
- `@` suggests files and directories: `Tab` completes, `Enter` inserts. Relative, `~/` and absolute paths work, .gitignore is not applied. Supported images are attached; other binary files are referenced by absolute path without their contents. Text files are sent as `<file path="/abs/path">content</file>`, directories as a listing.
- `#NAME` inserts the `[completes.NAME]` snippet.
- `Ctrl+V` pastes a clipboard image as an `Image 01` token (osascript on macOS, wl-paste or xclip on Linux).
- `Ctrl+O` expands or collapses reasoning and diffs.
- When the agent asks a question, its options are suggested; type your own answer if it allows one.

## Transcript
Scripts are shown as operations: `[docs] config` (reading `docs.config`, likewise for `main` and `cli`), `[read] file · 1-200`, `[grep] pattern dir`, `[bash] cmd · cwd`, `[spawn] cmd`, `[edits] file +1/-1` with a numbered diff, `[ask] question · answer`.
