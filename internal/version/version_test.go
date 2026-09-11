package version

import (
	"runtime/debug"
	"strings"
	"testing"
)

const revision = "abc1234def5678"

func built(settings ...debug.BuildSetting) *debug.BuildInfo {
	return &debug.BuildInfo{
		Main:     debug.Module{Path: "github.com/schlopmyflop/shopkeep", Version: "(devel)"},
		Settings: settings,
	}
}

func vcs(modified string) []debug.BuildSetting {
	return []debug.BuildSetting{
		{Key: "vcs", Value: "git"},
		{Key: "vcs.revision", Value: revision},
		{Key: "vcs.modified", Value: modified},
	}
}

//inv:covers INV-2v4l
func TestResolveReportsTheStampedReleaseVersion(t *testing.T) {
	if got := Resolve("0.3.0", built(vcs("false")...)); got != "0.3.0" {
		t.Errorf("got %q, want 0.3.0, since the release build stamped it", got)
	}
}

//inv:covers INV-2v4l
func TestResolveReportsAnUnstampedBuildAsDevelopment(t *testing.T) {
	tests := []struct {
		name string
		info *debug.BuildInfo
		want string
	}{
		{name: "clean tree", info: built(vcs("false")...), want: "dev+abc1234"},
		{name: "modified tree", info: built(vcs("true")...), want: "dev+abc1234.modified"},
		{name: "no vcs information", info: built(), want: "dev"},
		{name: "no build information", info: nil, want: "dev"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Resolve("", tt.info); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

//inv:covers INV-2v4l
func TestResolveNeverTakesAModuleVersionForARelease(t *testing.T) {
	info := built(vcs("false")...)
	info.Main.Version = "v0.3.0"

	if got := Resolve("", info); !strings.HasPrefix(got, "dev") {
		t.Errorf("got %q, want a development build, since a module version is not the release build", got)
	}
}
