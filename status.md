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
- Comment recognition: Go through its lexer; JavaScript, TypeScript, Vue, shell and
  PowerShell by comments that begin a line. A Vue file is read whole, with the markers of
  all three of its blocks.
- This repository's own guards: the pre-commit hook runs `silence check`, a test checks
  this repository's source, and it declares its invariants for `inv`.
- The release configuration, copied from `inv`. The release workflow runs it on `v*` tags,
  and v0.1.0, the latest, is published with every platform's binary and the manifest.
- Install scripts: `install.sh` for Linux and macOS and `install.ps1` for Windows, fetched
  through `gh` while the repo is private.
- CI: every push to a branch runs the tests and `silence check` on Linux, and installs a
  pinned and the latest release with each install script on Linux, macOS and Windows.

## Not started

- Lexers beyond Go.
- Splitting Vue into blocks, so that each block's markers apply alone.
- Excluding paths, for generated files.
