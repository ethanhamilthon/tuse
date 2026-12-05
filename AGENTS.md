# Project Rules (Tuse, ~/projects/tusev3_2)
Read about the project in README.md and the architecture in DESIGN.md

Rules:
- Keep under 300 LOC per file
- Everything in English: docs, UI, config, comments and etc
- Write idiomatic Go
- Implement the most stupidly simple versions first, do not overengineer
- Less tests better, write tests to make sure things work, and delete it
- No comment, the code should explain itself
- Use the already written code, extend them, do not clone them
- Run `task check` before every commit and fix what it reports
- Commit after every change

Taskfile:
- The Taskfile binary may have another name: `t` on this machine, often `go-task` or `task` elsewhere; find the one where `<name> --version` prints "Task"
- `task check`: gofumpt, vet, staticcheck, deadcode, errcheck, modernize, file size, build, tests
- `task fmt`: format the code
- `task audit`: slow, noisy nilaway, gosec and govulncheck; run on request and judge the findings, many are false positives
- Add errcheck exclusions to `.errcheck` only for errors that are safe to ignore
