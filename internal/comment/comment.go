package comment

import (
	"go/scanner"
	"go/token"
	"io/fs"
	"path"
	"strings"

	"github.com/schlopmyflop/silence/internal/walk"
)

type language int

const (
	unsupported language = iota
	golang
	ecma
	shell
	powershell
	vue
)

type Comment struct {
	Line int
	Text string
}

type File struct {
	Path     string
	Content  string
	Comments []Comment
}

func In(fsys fs.FS) ([]File, error) {
	found, err := walk.Files(fsys, Supported)
	if err != nil {
		return nil, err
	}

	out := make([]File, 0, len(found))

	for _, item := range found {
		out = append(out, File{
			Path:     item.Path,
			Content:  item.Content,
			Comments: extract(item.Path, item.Content),
		})
	}

	return out, nil
}

func Supported(name string) bool {
	return languageOf(name) != unsupported
}

func languageOf(name string) language {
	switch strings.ToLower(path.Ext(name)) {
	case ".go":
		return golang
	case ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs":
		return ecma
	case ".vue":
		return vue
	case ".sh":
		return shell
	case ".ps1":
		return powershell
	default:
		return unsupported
	}
}

func extract(name, content string) []Comment {
	switch languageOf(name) {
	case golang:
		return fromGoTokens(name, content)
	case ecma:
		return fromLineStarts(content, "//", "/*")
	case vue:
		return fromLineStarts(content, "//", "/*", "<!--")
	case shell:
		return fromLineStarts(content, "#")
	case powershell:
		return fromLineStarts(content, "#", "<#")
	default:
		return nil
	}
}

func fromGoTokens(name, content string) []Comment {
	source := []byte(content)
	set := token.NewFileSet()
	handle := set.AddFile(name, set.Base(), len(source))

	var lexer scanner.Scanner
	lexer.Init(handle, source, nil, scanner.ScanComments)

	var out []Comment

	for {
		position, found, literal := lexer.Scan()
		if found == token.EOF {
			break
		}

		if found != token.COMMENT {
			continue
		}

		out = append(out, Comment{
			Line: set.Position(position).Line,
			Text: literal,
		})
	}

	return out
}

func fromLineStarts(content string, markers ...string) []Comment {
	var out []Comment

	for number, line := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)

		if !startsWithAny(trimmed, markers) {
			continue
		}

		out = append(out, Comment{Line: number + 1, Text: trimmed})
	}

	return out
}

func startsWithAny(text string, markers []string) bool {
	for _, marker := range markers {
		if strings.HasPrefix(text, marker) {
			return true
		}
	}

	return false
}
