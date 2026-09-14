# silence

`silence` reports comments in source code. Prose describing code drifts from it without
anything noticing, so a repository that bans comments keeps only what tooling reads:
build directives, lint suppressions, and the prefixes it chooses to allow.

## Installing silence

Download the binary for your platform from a release, check it against that release's
`checksums.txt`, and put it on the PATH as `silence`, or `silence.exe` on Windows.
`silence version` reports the version installed.

## Using silence

```
silence help             list the commands
silence help <command>   arguments, output, exit status and an example
```

The help is the manual, and this file does not restate it. `design.md` holds the decisions
and their reasoning, and `status.md` says which parts of it are built.
