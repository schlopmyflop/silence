package walk

import (
	"strings"
	"testing"
	"testing/fstest"
)

func file(content string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(content)}
}

func always(string) bool {
	return true
}

func paths(found []File) []string {
	out := make([]string, 0, len(found))
	for _, item := range found {
		out = append(out, item.Path)
	}

	return out
}

func TestFilesCollectsMatchingContent(t *testing.T) {
	fsys := fstest.MapFS{
		"a.go":      file("package a\n"),
		"b/c.go":    file("package c\n"),
		"notes.txt": file("ignored\n"),
	}

	got, err := Files(fsys, func(name string) bool { return strings.HasSuffix(name, ".go") })
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	if strings.Join(paths(got), ",") != "a.go,b/c.go" {
		t.Errorf("got %v, want [a.go b/c.go]", paths(got))
	}
	if got[1].Content != "package c\n" {
		t.Errorf("got content %q, want %q", got[1].Content, "package c\n")
	}
}

func TestFilesReturnsLexicalOrder(t *testing.T) {
	fsys := fstest.MapFS{
		"z.go":   file(""),
		"a.go":   file(""),
		"m/b.go": file(""),
	}

	got, err := Files(fsys, always)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	if strings.Join(paths(got), ",") != "a.go,m/b.go,z.go" {
		t.Errorf("got %v, want lexical order", paths(got))
	}
}

func TestFilesSkipsExcludedDirectories(t *testing.T) {
	fsys := fstest.MapFS{
		"keep.go":                file(""),
		".git/hidden.go":         file(""),
		".idea/hidden.go":        file(""),
		"node_modules/dep.go":    file(""),
		"vendor/dep.go":          file(""),
		"testdata/fixture.go":    file(""),
		"deep/node_modules/x.go": file(""),
	}

	got, err := Files(fsys, always)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	if strings.Join(paths(got), ",") != "keep.go" {
		t.Errorf("got %v, want [keep.go]", paths(got))
	}
}

func TestSkipRecognisesExcludedNames(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: ".git", want: true},
		{name: ".anything", want: true},
		{name: "node_modules", want: true},
		{name: "vendor", want: true},
		{name: "testdata", want: true},
		{name: "internal", want: false},
		{name: "pkg1", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Skip(tt.name); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
