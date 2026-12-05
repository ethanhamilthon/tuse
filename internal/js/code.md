Run a synchronous JavaScript (ES2020) script; only what it logs is returned.
Top-level functions, all blocking; failures throw an Error you can catch:
- read(path) -> string: raw file content; images are attached to the next user message
- write(path, content): create or overwrite a file, creating missing directories
- edits(path, [{old, new}, ...]): replace fragments in order, each old must occur exactly once; all or nothing
- append(path, content): append to an existing file
- remove(path): delete a file or symlink, never a directory
- list(dir?) -> string[]: files under dir (default "."), skipping hidden directories
- grep(pattern, dir?) -> string[]: "path:line: text" matches of a Go regexp; invalid regexps are searched as literal text
- sh(command, {cwd?, spawn?}?) -> {exit, out, err, ms}: run bash in cwd (default "."); never throws, check exit
  with spawn: true returns immediately; the result arrives later as a user message starting with "[task]"
- ask(question, options?, allowOwn?) -> string: ask the user and wait for the answer; options are choices, allowOwn lets the user type their own answer (always allowed without options); the timeout is paused while waiting; throws in headless mode
- docs.main, docs.config, docs.cli: read-only strings about Tuse itself, its config and its CLI; read them when asked about Tuse
- console.log(...values): print strings as is, everything else as JSON
Work with files only through read, write, edits, append, remove, list and grep; use sh for files only when these cannot do the job.
It is a REPL: var and globalThis values persist between calls of the session; /new, /resume and /reload reset them and you are told so; const, let and function declarations are local to one call.
No async, modules, require or timers. Scripts time out after {timeout}s; output is cut to {max_output} bytes. Do as much as possible in one script and log only what you need.
