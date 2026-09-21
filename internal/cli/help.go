package cli

const checkAbout = `
Reads every Go, JavaScript, TypeScript, Vue, shell and PowerShell file under the current
directory and prints each comment that is not allowed, as file:line followed by its text.
It writes nothing.

Nothing is allowed without configuration. .silence/config.json lists the prefixes that are,
as {"allow": ["go:", "inv:covers"]}. A prefix is matched, case-sensitively, against the
start of a comment's text after its marker and any spaces, where the markers are //, /*,
<!--, # and <#. One prefix therefore covers every language: a shebang is allowed by ! and
PowerShell's requirement line by Requires. A configuration that does not parse, holds an
unknown key or allows an empty prefix stops the check before any file is read.

Go comments are found with Go's own lexer. In other languages only comments that begin a
line are recognised.
`

const versionAbout = `
Prints the version of this binary alone on one line. A release build prints the version
it was released as, such as 0.1.0. Any other build prints dev, followed by the commit it
was built from and .modified when the tree had uncommitted changes, so a development
build never reads as a release.
`
