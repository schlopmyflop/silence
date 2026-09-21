package comment

import (
	"strings"
	"testing"
	"testing/fstest"
)

func file(content string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(content)}
}

func texts(files []File) []string {
	var out []string
	for _, item := range files {
		for _, found := range item.Comments {
			out = append(out, found.Text)
		}
	}

	return out
}

func only(t *testing.T, files []File) File {
	t.Helper()

	if len(files) != 1 {
		t.Fatalf("got %d files, want 1", len(files))
	}

	return files[0]
}

func TestInFindsGoLineComments(t *testing.T) {
	fsys := fstest.MapFS{
		"a.go": file("package a\n\n//inv:covers INV-a3f9\nfunc F() {}\n"),
	}

	got, err := In(fsys)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	found := only(t, got).Comments
	if len(found) != 1 {
		t.Fatalf("got %d comments, want 1", len(found))
	}
	if found[0].Text != "//inv:covers INV-a3f9" {
		t.Errorf("got %q, want the directive text", found[0].Text)
	}
	if found[0].Line != 3 {
		t.Errorf("got line %d, want 3", found[0].Line)
	}
}

func TestInFindsGoBlockComments(t *testing.T) {
	fsys := fstest.MapFS{
		"a.go": file("package a\n\n/* inv:covers INV-a3f9 */\nfunc F() {}\n"),
	}

	got, err := In(fsys)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	if strings.Join(texts(got), "|") != "/* inv:covers INV-a3f9 */" {
		t.Errorf("got %v, want the block comment", texts(got))
	}
}

//inv:covers INV-9w7v
func TestInIgnoresSlashesInsideGoStringLiterals(t *testing.T) {
	fsys := fstest.MapFS{
		"a.go": file("package a\n\nconst u = \"https://example.com\"\nconst f = \"//inv:covers INV-aaaa\\nfunc F() {}\"\n"),
	}

	got, err := In(fsys)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	if len(texts(got)) != 0 {
		t.Errorf("got %v, want no comments from string literals", texts(got))
	}
}

//inv:covers INV-9w7v
func TestInIgnoresSlashesInsideGoRawStrings(t *testing.T) {
	fsys := fstest.MapFS{
		"a.go": file("package a\n\nconst fixture = `\n//inv:covers INV-aaaa\nfunc F() {}\n`\n"),
	}

	got, err := In(fsys)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	if len(texts(got)) != 0 {
		t.Errorf("got %v, want no comments from a raw string", texts(got))
	}
}

func TestInReadsGoFragmentsThatWouldNotParse(t *testing.T) {
	fsys := fstest.MapFS{
		"a.go": file("//inv:covers INV-a3f9\nfunc TestNoPackageClause(t *testing.T) {}\n"),
	}

	got, err := In(fsys)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	if strings.Join(texts(got), "|") != "//inv:covers INV-a3f9" {
		t.Errorf("got %v, want the directive from an unparseable fragment", texts(got))
	}
}

func TestInFindsGoBuildDirectives(t *testing.T) {
	fsys := fstest.MapFS{
		"a.go": file("//go:build integration\n\npackage a\n"),
	}

	got, err := In(fsys)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	if strings.Join(texts(got), "|") != "//go:build integration" {
		t.Errorf("got %v, want the build directive", texts(got))
	}
}

func TestInFindsTypeScriptCommentsThatStartALine(t *testing.T) {
	fsys := fstest.MapFS{
		"a.ts": file("// inv:covers INV-a3f9\nit(\"works\", () => {});\n"),
	}

	got, err := In(fsys)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	if strings.Join(texts(got), "|") != "// inv:covers INV-a3f9" {
		t.Errorf("got %v, want the directive", texts(got))
	}
}

//inv:covers INV-9w7v
func TestInIgnoresTypeScriptCommentsMidLine(t *testing.T) {
	fsys := fstest.MapFS{
		"a.ts": file("const fixture = \"// inv:covers INV-aaaa\";\n"),
	}

	got, err := In(fsys)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	if len(texts(got)) != 0 {
		t.Errorf("got %v, want nothing from a mid-line occurrence", texts(got))
	}
}

func TestInCarriesFileContentForConsumers(t *testing.T) {
	fsys := fstest.MapFS{
		"a.go": file("package a\n"),
	}

	got, err := In(fsys)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	item := only(t, got)
	if item.Path != "a.go" {
		t.Errorf("got path %q, want a.go", item.Path)
	}
	if item.Content != "package a\n" {
		t.Errorf("got content %q, want the file content", item.Content)
	}
}

func TestInSkipsUnsupportedFilesAndExcludedDirectories(t *testing.T) {
	fsys := fstest.MapFS{
		"notes.md":                    file("// inv:covers INV-aaaa\n"),
		"a.txt":                       file("// inv:covers INV-bbbb\n"),
		"node_modules/dep/skipped.go": file("//inv:covers INV-cccc\n"),
		"keep.go":                     file("//inv:covers INV-dddd\n"),
	}

	got, err := In(fsys)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	item := only(t, got)
	if item.Path != "keep.go" {
		t.Errorf("got path %q, want keep.go", item.Path)
	}
}

//inv:covers INV-9w7v
func TestInFindsShellCommentsThatStartALine(t *testing.T) {
	fsys := fstest.MapFS{
		"inv.sh": file("#!/bin/sh\n  # explains\necho \"# not a comment\" # nor this\n"),
	}

	got, err := In(fsys)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	if strings.Join(texts(got), "|") != "#!/bin/sh|# explains" {
		t.Errorf("got %v, want only the comments that begin a line", texts(got))
	}
}

//inv:covers INV-9w7v
func TestInFindsPowerShellCommentsThatStartALine(t *testing.T) {
	fsys := fstest.MapFS{
		"inv.ps1": file("#Requires -Version 5.1\n$x = 'a # b'\n# explains\n"),
	}

	got, err := In(fsys)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	if strings.Join(texts(got), "|") != "#Requires -Version 5.1|# explains" {
		t.Errorf("got %v, want only the comments that begin a line", texts(got))
	}
}

func TestInFindsVueCommentsInEveryBlock(t *testing.T) {
	fsys := fstest.MapFS{
		"App.vue": file("<template>\n  <!-- explains the markup -->\n  <p>{{ title }}</p>\n</template>\n\n<script setup lang=\"ts\">\n// inv:covers INV-a3f9\nconst title = \"x\";\n</script>\n\n<style scoped>\n/* explains the rule */\np { color: red; }\n</style>\n"),
	}

	got, err := In(fsys)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	want := "<!-- explains the markup -->|// inv:covers INV-a3f9|/* explains the rule */"
	if strings.Join(texts(got), "|") != want {
		t.Errorf("got %v, want a comment from the template, the script and the style", texts(got))
	}
}

//inv:covers INV-9w7v
func TestInIgnoresVueCommentsMidLine(t *testing.T) {
	fsys := fstest.MapFS{
		"App.vue": file("<template>\n  <p>text</p> <!-- inv:covers INV-aaaa -->\n</template>\n\n<script setup>\nconst fixture = \"// inv:covers INV-bbbb\";\n</script>\n"),
	}

	got, err := In(fsys)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	if len(texts(got)) != 0 {
		t.Errorf("got %v, want nothing from a mid-line occurrence", texts(got))
	}
}

func TestInReportsTheLineOfAVueComment(t *testing.T) {
	fsys := fstest.MapFS{
		"App.vue": file("<template>\n  <p>a</p>\n</template>\n\n<script>\n// explains\n</script>\n"),
	}

	got, err := In(fsys)
	if err != nil {
		t.Fatalf("got error %v, want none", err)
	}

	found := only(t, got).Comments
	if len(found) != 1 {
		t.Fatalf("got %d comments, want 1", len(found))
	}
	if found[0].Line != 6 {
		t.Errorf("got line %d, want 6", found[0].Line)
	}
}
