# Using Tuse

## Flags
- `tuse`: start in the current directory.
- `--config path`: config file (default `./tuse.toml`, then `~/.config/tuse.toml`).
- `--db path`: SQLite database for sessions and the models cache (default `~/.tuse/main.db`).

## Commands
- `/models`: pick `provider/model`. The cached list shows instantly and refreshes in the background.
- `/efforts`: pick low, medium or high.
- `/resume`: continue a session of the current directory, newest first.
- `/new`: start a fresh session; the old one stays saved.
- `/stop` or `Esc`: stop the running agent.
- `/quit`: exit. `Ctrl+C` does nothing.

Model and effort are stored per session. On start Tuse uses the model of the last session in the current directory, then the last session anywhere, then the first cached model with medium effort.

## Input
- `Enter` sends, `Shift+Enter` or `Ctrl+J` inserts a newline, arrows move the cursor, `PgUp`/`PgDn` and the mouse wheel scroll.
- Messages typed while the agent runs are sent to it at the next turn boundary.
- In pickers type to filter (case-insensitive substring), `Backspace` edits the filter, `Enter` picks, `Esc` cancels.
- `@` picks a file or directory: `Tab` completes, `Enter` inserts. Relative, `~/` and absolute paths work, .gitignore is not applied. Files are sent as `<file path="/abs/path">content</file>`, directories as a listing.
- `#NAME` inserts the `[completes.NAME]` snippet.
- `Ctrl+V` pastes a clipboard image as an `Image 01` token (osascript on macOS, wl-paste or xclip on Linux).

## Transcript
Scripts are shown as operations: `[read] file 1-200`, `[grep] pattern dir`, `[bash] cmd · cwd`, `[spawn] cmd`, `[edits] file +1/-1` with a numbered diff.
