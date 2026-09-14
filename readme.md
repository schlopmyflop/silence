# silence

`silence` reports comments in source code. Prose describing code drifts from it without
anything noticing, so a repository that bans comments keeps only what tooling reads:
build directives, lint suppressions, and the prefixes it chooses to allow.

## Installing silence

`silence` is installed once per machine from the binaries a release publishes. The
repository is private, so installing needs the [GitHub CLI](https://cli.github.com) logged
in, with `gh auth login`, as an account that can read it.

Linux and macOS:

```sh
gh api repos/schlopmyflop/silence/contents/install.sh -H "Accept: application/vnd.github.raw" | sh
```

Windows, in PowerShell:

```powershell
gh api repos/schlopmyflop/silence/contents/install.ps1 -H "Accept: application/vnd.github.raw" | Out-String | Invoke-Expression
```

The script picks the binary for the machine, checks it against the release's
`checksums.txt`, and installs it as `~/.local/bin/silence`, or `$HOME\bin\silence.exe` on
Windows. It changes no PATH or shell profile, and says so when that folder is not on the
PATH. Running it again replaces the installed binary. `silence version` reports the
version installed.

Two environment variables adjust it. `SILENCE_VERSION` pins a release, such as `v0.1.0`,
in place of the latest, and `SILENCE_INSTALL_DIR` sets the folder:

```sh
gh api repos/schlopmyflop/silence/contents/install.sh -H "Accept: application/vnd.github.raw" | SILENCE_VERSION=v0.1.0 sh
```

### Installing by hand

Each release publishes one binary per platform, named `silence_<version>_<os>_<arch>` with
`.exe` on Windows, where `<os>` is `linux`, `darwin` or `windows` and `<arch>` is `amd64` or
`arm64`, beside `checksums.txt`. Download yours, check its SHA-256 against the manifest,
and put it on the PATH as `silence`, or `silence.exe` on Windows.

## Using silence

```
silence help             list the commands
silence help <command>   arguments, output, exit status and an example
```

The help is the manual, and this file does not restate it. `design.md` holds the decisions
and their reasoning, and `status.md` says which parts of it are built.
