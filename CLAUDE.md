# silence

Builds `silence`, a command-line tool that reports comments in source code. Read
`design.md` for the decisions and their reasoning, and `status.md` for which parts are
built: the design describes intended parts in the present tense.

## Working agreements

- Invariants first: declare it, write the failing test, then implement.
- **Changing any `invariants.md` requires the user's explicit approval**, and the change is
  made with `inv` verbs rather than by editing the file.
- The pre-commit hook runs `silence check` on this repository and refuses a commit with
  findings. Enable it once per clone with `git config core.hooksPath .githooks`.
- No comments in code. `inv:covers` and machine directives only.
- Commit messages carry the reasoning behind the change.

## Commands

```
go test ./...
go run ./cmd/silence check
inv check
```
