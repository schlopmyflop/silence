package version

import (
	"runtime/debug"
)

const development = "dev"

const shortRevision = 7

func Resolve(stamped string, info *debug.BuildInfo) string {
	if stamped != "" {
		return stamped
	}

	if info == nil {
		return development
	}

	revision, modified := "", false
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			modified = setting.Value == "true"
		}
	}

	if revision == "" {
		return development
	}

	if len(revision) > shortRevision {
		revision = revision[:shortRevision]
	}

	resolved := development + "+" + revision
	if modified {
		resolved += ".modified"
	}

	return resolved
}
