package cli

import (
	"bytes"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func file(content string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(content)}
}

func run(files fs.FS, args ...string) (string, error) {
	out := &bytes.Buffer{}
	err := Run(Deps{Files: files, Version: "0.1.0"}, args, out)

	return out.String(), err
}

//inv:covers INV-1y0s
func TestCheckReportsEachCommentByFileAndLine(t *testing.T) {
	got, err := run(fstest.MapFS{
		"a.go":       file("package a\n\n// prose\nfunc F() {}\n"),
		"pkg/run.sh": file("echo hi\n# prose\n"),
	}, "check")
	if err == nil {
		t.Fatal("got no error, want the check to fail on comments")
	}

	for _, want := range []string{"a.go:3", "pkg/run.sh:2"} {
		if !strings.Contains(got, want) {
			t.Errorf("got %q, want a finding at %s", got, want)
		}
	}
}

//inv:covers INV-7f9o
func TestCheckAllowsPrefixesFromConfiguration(t *testing.T) {
	got, err := run(fstest.MapFS{
		".silence/config.json": file(`{"allow": ["inv:covers", "go:"]}`),
		"a_test.go":            file("//go:build integration\n\npackage a\n\n//inv:covers INV-a3f9\nfunc TestF(t *testing.T) {}\n"),
	}, "check")
	if err != nil {
		t.Fatalf("got error %v, want the allowed comments to pass: %s", err, got)
	}
}

//inv:covers INV-7f9o
func TestCheckReportsEveryCommentWithoutConfiguration(t *testing.T) {
	got, err := run(fstest.MapFS{
		"a_test.go": file("//go:build integration\n\npackage a\n\n//inv:covers INV-a3f9\nfunc TestF(t *testing.T) {}\n"),
	}, "check")
	if err == nil {
		t.Fatal("got no error, want every comment reported without a configuration")
	}

	for _, want := range []string{"a_test.go:1", "a_test.go:5"} {
		if !strings.Contains(got, want) {
			t.Errorf("got %q, want a finding at %s", got, want)
		}
	}
}

//inv:covers INV-pkl9
func TestCheckStopsOnABadConfigurationBeforeScanning(t *testing.T) {
	for name, content := range map[string]string{
		"unparseable":  `{"allow": [`,
		"unknown key":  `{"allow": [], "deny": []}`,
		"empty prefix": `{"allow": [""]}`,
	} {
		t.Run(name, func(t *testing.T) {
			got, err := run(fstest.MapFS{
				".silence/config.json": file(content),
				"a.go":                 file("package a\n\n// prose\n"),
			}, "check")
			if err == nil {
				t.Fatal("got no error, want the configuration refused")
			}
			if !strings.Contains(err.Error(), ".silence/config.json") {
				t.Errorf("got %q, want it to name .silence/config.json", err)
			}
			if strings.Contains(got, "a.go") {
				t.Errorf("got %q, want no source scanned", got)
			}
		})
	}
}

func TestCheckPrintsNothingForACleanTree(t *testing.T) {
	got, err := run(fstest.MapFS{"a.go": file("package a\n\nfunc F() {}\n")}, "check")
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}
	if got != "" {
		t.Errorf("got %q, want no output", got)
	}
}

func TestVersionPrintsTheVersionAlone(t *testing.T) {
	got, err := run(fstest.MapFS{}, "version")
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}
	if got != "0.1.0\n" {
		t.Errorf("got %q, want the version alone on one line", got)
	}
}

func TestHelpListsTheCommands(t *testing.T) {
	got, err := run(fstest.MapFS{}, "help")
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	for _, want := range []string{"check", "version"} {
		if !strings.Contains(got, want) {
			t.Errorf("got %q, want it to list %s", got, want)
		}
	}
}

func TestUnknownCommandFails(t *testing.T) {
	if _, err := run(fstest.MapFS{}, "ignore"); err == nil {
		t.Error("got no error, want an unknown command refused")
	}
}
