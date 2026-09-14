# Status

What exists today. `design.md` holds the decisions and describes intended parts in the
present tense; this file says which of them are built. Update it in the same commit as
the work it describes.

## Built

- The `silence` CLI: `check`, `version` and `help`.
- The ban: every comment is reported unless the text after its marker begins with a prefix
  that `.silence/config.json` allows.
- Strict loading of `.silence/config.json`, refusing unparseable files, unknown keys and
  empty prefixes.
- Comment recognition: Go through its lexer; JavaScript, TypeScript, shell and PowerShell by
  comments that begin a line.
- This repository's own guards: the pre-commit hook runs `silence check`, a test checks
  this repository's source, and it declares its invariants for `inv`.
- The release configuration and CI, copied from `inv`. Nothing is released yet.

## Next

- Release v0.1.0.

## Not started

- Lexers beyond Go.
- Excluding paths, for generated files.
