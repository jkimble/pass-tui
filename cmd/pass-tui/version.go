package main

import (
	"runtime/debug"
)

// version is set when release binaries are built, with
// -ldflags "-X main.version=1.2.3" (GoReleaser does this from the git tag).
var version = "dev"

// buildVersion works out the version to show for --version.
//
//   - Release binaries: the version stamped in at build time.
//   - `go install github.com/jkimble/pass-tui/cmd/pass-tui@v1.2.3`: Go records
//     the module version in the binary, so it's read from there.
//   - A local `go build`: Go records a version made from the git commit, like
//     v0.0.0-20261220053915-e260d122a19c, ending in +dirty if there were
//     uncommitted changes. Without git information it falls back to "dev".
func buildVersion(stamped string, info *debug.BuildInfo, ok bool) string {
	if stamped != "dev" && stamped != "" {
		return stamped
	}
	if !ok || info == nil {
		return "dev"
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		return v
	}
	var rev, modified string
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			modified = s.Value
		}
	}
	if rev == "" {
		return "dev"
	}
	if len(rev) > 7 {
		rev = rev[:7]
	}
	if modified == "true" {
		rev += "-dirty" // built with uncommitted changes
	}
	return "dev (" + rev + ")"
}

func init() {
	info, ok := debug.ReadBuildInfo()
	rootCmd.Version = buildVersion(version, info, ok)
}
