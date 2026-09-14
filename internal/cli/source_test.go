package cli

import (
	"os"
	"path/filepath"
	"testing"
)

//inv:covers INV-6dmi
func TestThisRepositoryHoldsOnlyTheCommentsItsConfigurationAllows(t *testing.T) {
	got, err := run(os.DirFS(filepath.Join("..", "..")), "check")
	if err != nil {
		t.Fatalf("got %v, want no comment reported in this repository:\n%s", err, got)
	}
}
