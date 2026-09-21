# silence — Design

Reports comments in source code, so that a repository can ban them.

## Principles

- **Determinism first.** A comment is reported or it is not, by rule, never by judgment.
- **A tool, not a framework.** `silence` provides commands, their output and their exit
  status, and enforces nothing by itself. It installs no hook and knows nothing of what
  runs it. Refusing a commit or failing a build belongs to the consumer.
- **No policy of its own.** `silence` ships no exceptions. Build directives, lint
  suppressions and other tools' directives such as `inv:covers` are conventions of those
  tools, so which of them pass is the repository's decision, written in its configuration.
- **Minimal prose.** Rationale lives in git history.

## Why ban comments

Prose describing code drifts silently: nothing fails when a comment stops being true. A
directive is different, because it is structured data a tool reads and verifies, so a
wrong one surfaces as that tool's finding. The line a repository should hold when allowing
a prefix: **an allowed comment is read and verified by tooling.** A prefix for rationale,
such as a hypothetical `inv:why`, would not qualify.

Tests need comments least: test names, subtest names and assertion messages carry the same
text and appear in failure output. Non-obvious values become named constants. Facts about
external systems belong in the adapter owning that boundary, as named constants.

## What passes

Only comments whose text begins with a prefix the configuration allows. Without a
configuration every comment is reported, including build directives, interpreter lines and
comments in generated files.

A prefix is matched against the text after the comment's marker and any spaces following
it, where the markers are `//`, `/* … */`, `<!-- … -->`, `#` and `<# … #>`. Matching is
case-sensitive and anchored to the start of that text. One prefix therefore covers every
language: `inv:covers` allows `//inv:covers`, `// inv:covers`, `# inv:covers` and
`<!-- inv:covers -->` alike, a shebang is allowed by `!`, and PowerShell's requirement
line by `Requires`.

Two rules the earlier built-in list held are not expressible as prefixes and are gone. An
interpreter line is no longer restricted to a script's first line, since a shebang anywhere
else is rare enough not to need a rule. Generated files are no longer skipped; a
repository that has them needs a way to exclude paths, which is added when one does.

A consumer that sets repositories up writes a starting configuration, so the conventions a
team expects arrive with the setup rather than with the binary.

## Configuration

`.silence/config.json`, at the root the check runs from:

```json
{"allow": ["go:", "nolint", "inv:covers"]}
```

- **A file, not a flag.** A flag applies only where the consumer passes it, so the same
  repository would report a directive from a terminal or an editor that a hook allowed. A
  committed file gives every run the same answer, and a change to what passes is a
  reviewed change.
- **Optional.** Without the file nothing passes.
- **Strict.** A file that does not parse, holds data after the configuration, holds a key
  `silence` does not know, or allows an empty prefix stops the check before any source is
  read, naming the file. A misspelt key must never be silently ignored, and an empty prefix
  would allow every comment, switching the ban off without saying so.
- **In a directory of its own**, so a later setting has somewhere to go without a second
  top-level file.

## Reading comments

The language is chosen per file by extension: Go, JavaScript and TypeScript (`.js`, `.jsx`,
`.mjs`, `.cjs`, `.ts`, `.tsx`), Vue (`.vue`), shell (`.sh`) and PowerShell (`.ps1`). Other
files are not read, and neither are `.git`, hidden directories, `node_modules` or `vendor`.

**Go uses its own lexer.** `go/scanner` with `ScanComments` handles interpreted and raw
string literals exactly and still works on fragments with no package clause, which is what
test fixtures look like. A parser would fail on precisely the inputs it most needs to read.

**Other languages have no lexer here**, so only comments that begin a line are recognised.
The accepted costs: a comment after code on the same line is missed, and a line inside a
multi-line string that begins with a comment marker is reported. A lexer per language
removes both, and is the first thing worth adding when either bites.

**Vue is a container, not a language.** A single-file component holds HTML in
`<template>`, JavaScript or TypeScript in `<script>` and CSS in `<style>`, so its markers
are the union of those blocks': `//`, `/*` and `<!--`. Splitting the file and applying each
block's markers alone would be exact, and `.svelte` and `.astro` would want the same
splitter, but it is not worth its risk yet. The imprecision it removes is a line of CSS or
template text beginning with `//`, which nobody writes. What it risks is worse:
`<template>` nests inside itself for named slots and `</script>` appears inside strings, so
a splitter that loses its place misses comments, and a missed comment is the failure this
tool exists to prevent.

**The reader is duplicated in `inv`**, which recognises comments to find its directives.
Sharing it would mean one tool depending on the other, or a library of its own; about a
hundred and forty duplicated lines are cheaper than either for now.

## Output

- `silence check` prints one line per reported comment, `file:line  comment not allowed:
  text`, in file and line order, and nothing when there is none.
- Exit 0 when nothing is reported, 1 when anything is or when the configuration or a file
  cannot be read.
- `silence version` prints a release build's version alone on one line, as in `0.1.0`. A
  development build prints `dev`, followed by `+`, the short commit and `.modified` when
  known, so it never reads as a release. A consumer compares this output with the versions
  it accepts.

## Distribution

The same as `inv`, so that every tool a consumer runs is installed and upgraded the same
way.

- **One static Go binary**, installed once per machine on the PATH from the binaries a
  release publishes. Nothing is vendored into a repository and nothing is downloaded when
  it runs.
- **Install scripts**, `install.sh` and `install.ps1`, are a convenience for that one step,
  fetched and run by hand as `inv`'s are. They pick the platform's binary, verify it
  against the checksums manifest and copy it to a folder in the user's home, changing no
  PATH or shell profile, so downloading a binary directly stays equally supported.
  `install.sh` has no interpreter line: it is always run through `sh`, and a shebang would
  be a comment this repository's own check reports.
- **Releases** are GitHub releases built by GoReleaser from a tag in this repository's
  release workflow, with plain binaries named `silence_<version>_<os>_<arch>`, `.exe` on
  Windows, beside `checksums.txt`.
- **Versions** come from the tag, stamped at build time. A patch adds or fixes without
  making a passing repository fail, and a new command is a patch; a minor may make a
  passing repository fail, through a new language or stricter matching; a major changes
  the configuration so that repositories must edit it. A consumer that accepts a minor
  line, such as `0.1.x`, therefore receives every patch without editing anything. The line
  stays at 0.x until the configuration settles.
- **CI** runs the tests and `silence check` on this repository on every push to a branch,
  and installs a pinned and the latest release with each install script on its platforms.

## Open questions

- **Lexers beyond Go** — which languages first, and whether a pure-Go lexer for
  TypeScript is worth its maintenance.
- **Splitting Vue into blocks**, so that each block's markers apply alone, once a lexer or
  another container format such as `.svelte` makes the splitter worth its risk.
- **Excluding paths** — for generated files, once a repository has them.
