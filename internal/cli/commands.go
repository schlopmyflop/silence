package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"strings"
)

const helpFlag = "-h"

type Deps struct {
	Files   fs.FS
	Version string
}

type command struct {
	name    string
	summary string
	usage   string
	about   string
	exit    []string
	example string
	run     func(deps Deps, args []string, out io.Writer) error
}

func commands() []command {
	return []command{
		{
			name:    "check",
			summary: "report every comment that is not allowed",
			usage:   "silence check",
			about:   checkAbout,
			exit:    []string{"0  no comment was reported", "1  comments were reported, or the configuration or a file could not be read"},
			example: "silence check",
			run:     runCheck,
		},
		{
			name:    "version",
			summary: "print the version of this binary",
			usage:   "silence version",
			about:   versionAbout,
			exit:    []string{"0  the version was printed"},
			example: "silence version",
			run:     runVersion,
		},
	}
}

func Run(deps Deps, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(overview())
	}

	switch args[0] {
	case "help", "-h", "-help", "--help":
		if len(args) == 1 {
			fmt.Fprintln(out, overview())

			return nil
		}

		return dispatch(deps, args[1], []string{helpFlag}, out)
	}

	return dispatch(deps, args[0], args[1:], out)
}

func overview() string {
	var b strings.Builder

	b.WriteString("usage: silence <command> [flags]\n\ncommands:\n")
	for _, c := range commands() {
		fmt.Fprintf(&b, "  %-9s %s\n", c.name, c.summary)
	}
	b.WriteString("\nRun silence help <command> for its arguments, output, exit status and an example.")

	return b.String()
}

func lookup(name string) (command, bool) {
	for _, c := range commands() {
		if c.name == name {
			return c, true
		}
	}

	return command{}, false
}

func dispatch(deps Deps, name string, args []string, out io.Writer) error {
	c, ok := lookup(name)
	if !ok {
		return fmt.Errorf("unknown command %q\n\n%s", name, overview())
	}

	if wantsHelp(args) {
		args = []string{helpFlag}
	}

	err := c.run(deps, args, out)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}

	return err
}

func wantsHelp(args []string) bool {
	for _, arg := range args {
		switch arg {
		case "-h", "-help", "--help":
			return true
		}
	}

	return false
}

func usageError(name string) error {
	c, _ := lookup(name)

	return errors.New("usage: " + c.usage)
}

func parse(name string, args []string, out io.Writer) error {
	set := flag.NewFlagSet(name, flag.ContinueOnError)
	set.SetOutput(io.Discard)

	err := set.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		writeHelp(out, name)

		return err
	}

	if err != nil {
		return fmt.Errorf("%w\n\n%v", err, usageError(name))
	}

	if set.NArg() != 0 {
		return usageError(name)
	}

	return nil
}

func writeHelp(out io.Writer, name string) {
	c, _ := lookup(name)

	fmt.Fprintf(out, "usage: %s\n\n%s\n\nexit status:\n", c.usage, strings.TrimSpace(c.about))
	for _, line := range c.exit {
		fmt.Fprintf(out, "  %s\n", line)
	}

	fmt.Fprintf(out, "\nexample:\n  %s\n", c.example)
}
