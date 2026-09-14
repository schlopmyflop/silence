package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/schlopmyflop/silence/internal/checks"
	"github.com/schlopmyflop/silence/internal/comment"
	"github.com/schlopmyflop/silence/internal/config"
)

func runCheck(deps Deps, args []string, out io.Writer) error {
	if err := parse("check", args, out); err != nil {
		return err
	}

	loaded, err := config.Load(deps.Files)
	if err != nil {
		return err
	}

	sources, err := comment.In(deps.Files)
	if err != nil {
		return err
	}

	violations := checks.NoComments(sources, loaded.Allow)

	for _, violation := range violations {
		fmt.Fprintf(out, "%s:%d  comment not allowed: %s\n", violation.File, violation.Line, violation.Text)
	}

	switch len(violations) {
	case 0:
		return nil
	case 1:
		return errors.New("1 comment reported")
	default:
		return fmt.Errorf("%d comments reported", len(violations))
	}
}

func runVersion(deps Deps, args []string, out io.Writer) error {
	if err := parse("version", args, out); err != nil {
		return err
	}

	fmt.Fprintln(out, deps.Version)

	return nil
}
