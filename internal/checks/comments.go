package checks

import (
	"strings"

	"github.com/schlopmyflop/silence/internal/comment"
)

type marker struct {
	open  string
	close string
}

var markers = []marker{
	{open: "//"},
	{open: "/*", close: "*/"},
	{open: "<!--", close: "-->"},
	{open: "<#", close: "#>"},
	{open: "#"},
}

type Violation struct {
	File string
	Line int
	Text string
}

func NoComments(files []comment.File, allowed []string) []Violation {
	var out []Violation

	for _, item := range files {
		for _, found := range item.Comments {
			if permitted(found.Text, allowed) {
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

func permitted(text string, prefixes []string) bool {
	trimmed := body(text)

	for _, prefix := range prefixes {
		if strings.HasPrefix(trimmed, prefix) {
			return true
		}
	}

	return false
}

func body(text string) string {
	trimmed := strings.TrimSpace(text)

	for _, found := range markers {
		if strings.HasPrefix(trimmed, found.open) {
			trimmed = strings.TrimPrefix(trimmed, found.open)
			trimmed = strings.TrimSuffix(trimmed, found.close)

			break
		}
	}

	return strings.TrimSpace(trimmed)
}
