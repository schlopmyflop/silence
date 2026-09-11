package checks

import (
	"regexp"
	"strings"

	"github.com/schlopmyflop/shopkeep/internal/comment"
)

const NoCommentsName = "no-comments"

const (
	shebang  = "#!"
	requires = "#requires "
)

var generatedPattern = regexp.MustCompile(`^Code generated .* DO NOT EDIT\.$`)

var allowed = []string{
	"go:",
	"+build",
	"nolint",
	"@ts-",
	"eslint-",
	"prettier-ignore",
	comment.CoversDirective,
}

type Violation struct {
	File string
	Line int
	Text string
}

func NoComments(files []comment.File) []Violation {
	var out []Violation

	for _, item := range files {
		if generated(item) {
			continue
		}

		for _, found := range item.Comments {
			if permitted(found.Text) || scriptDirective(found) {
				continue
			}

			out = append(out, Violation{
				File: item.Path,
				Line: found.Line,
				Text: found.Text,
			})
		}
	}

	return out
}

func generated(item comment.File) bool {
	for _, found := range item.Comments {
		if generatedPattern.MatchString(body(found.Text)) {
			return true
		}
	}

	return false
}

func permitted(text string) bool {
	trimmed := body(text)

	for _, prefix := range allowed {
		if strings.HasPrefix(trimmed, prefix) {
			return true
		}
	}

	return false
}

func body(text string) string {
	trimmed := strings.TrimSpace(text)
	trimmed = strings.TrimPrefix(trimmed, "//")
	trimmed = strings.TrimPrefix(trimmed, "/*")
	trimmed = strings.TrimSuffix(trimmed, "*/")

	return strings.TrimSpace(trimmed)
}

func scriptDirective(found comment.Comment) bool {
	if found.Line == 1 && strings.HasPrefix(found.Text, shebang) {
		return true
	}

	return strings.HasPrefix(strings.ToLower(found.Text), requires)
}
