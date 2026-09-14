package config

import (
	"strings"
	"testing"
	"testing/fstest"
)

func file(content string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(content)}
}

func TestLoadWithoutAFileAllowsNothing(t *testing.T) {
	got, err := Load(fstest.MapFS{})
	if err != nil {
		t.Fatalf("got error %v, want none, since the file is optional", err)
	}

	if len(got.Allow) != 0 {
		t.Errorf("got %v, want no allowed prefixes", got.Allow)
	}
}

func TestLoadReadsAllowedPrefixes(t *testing.T) {
	got, err := Load(fstest.MapFS{Path: file(`{"allow": ["inv:covers", "go:"]}`)})
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	if strings.Join(got.Allow, ",") != "inv:covers,go:" {
		t.Errorf("got %v, want inv:covers and go:", got.Allow)
	}
}

//inv:covers INV-pkl9
func TestLoadRefusesAFileThatDoesNotParse(t *testing.T) {
	for name, content := range map[string]string{
		"truncated":     `{"allow": [`,
		"wrong type":    `{"allow": "inv:covers"}`,
		"trailing data": `{"allow": []} {}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Load(fstest.MapFS{Path: file(content)})
			if err == nil {
				t.Fatal("got no error, want the file refused")
			}
			if !strings.Contains(err.Error(), Path) {
				t.Errorf("got %q, want it to name %s", err, Path)
			}
		})
	}
}

//inv:covers INV-pkl9
func TestLoadRefusesUnknownKeys(t *testing.T) {
	_, err := Load(fstest.MapFS{Path: file(`{"allow": [], "deny": []}`)})
	if err == nil {
		t.Fatal("got no error, want an unknown key refused")
	}

	for _, want := range []string{Path, "deny"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("got %q, want it to name %s", err, want)
		}
	}
}

//inv:covers INV-pkl9
func TestLoadRefusesAnEmptyPrefix(t *testing.T) {
	_, err := Load(fstest.MapFS{Path: file(`{"allow": ["inv:covers", ""]}`)})
	if err == nil {
		t.Fatal("got no error, want an empty prefix refused, since it would allow every comment")
	}
	if !strings.Contains(err.Error(), Path) {
		t.Errorf("got %q, want it to name %s", err, Path)
	}
}
