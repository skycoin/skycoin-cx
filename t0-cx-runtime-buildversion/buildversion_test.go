package buildversion

import (
	"runtime/debug"
	"testing"
)

func TestVersionOfBuildRecord(t *testing.T) {
	cases := []struct {
		name        string
		buildRecord debug.BuildInfo
		wantVersion VersionText
	}{
		{"main module at a tag", debug.BuildInfo{Main: debug.Module{Path: ModulePath, Version: "v0.9.0"}}, "v0.9.0"},
		{"main module in a checkout", debug.BuildInfo{Main: debug.Module{Path: ModulePath, Version: "v0.9.0-alpha2.0.20261202172759-4a4c118ae81c+dirty"}}, "v0.9.0-alpha2.0.20261202172759-4a4c118ae81c+dirty"},
		{"dependency of skywire", debug.BuildInfo{Main: debug.Module{Path: "github.com/skycoin/skywire", Version: "v1.3.115"}, Deps: []*debug.Module{{Path: "github.com/spf13/cobra", Version: "v1.10.2"}, {Path: ModulePath, Version: "v0.9.1"}}}, "v0.9.1"},
		{"replaced dependency", debug.BuildInfo{Main: debug.Module{Path: "github.com/skycoin/skywire"}, Deps: []*debug.Module{{Path: ModulePath, Version: "v0.9.1", Replace: &debug.Module{Path: "github.com/0magnet/skycoin-cx", Version: "v0.9.2"}}}}, "v0.9.2"},
		{"dependency replaced by a directory", debug.BuildInfo{Main: debug.Module{Path: "github.com/skycoin/skywire"}, Deps: []*debug.Module{{Path: ModulePath, Version: "v0.9.1", Replace: &debug.Module{Path: "../skycoin-cx"}}}}, "(devel)"},
		{"devel with a commit", debug.BuildInfo{Main: debug.Module{Path: ModulePath, Version: "(devel)"}, Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "4a4c118a"}, {Key: "vcs.modified", Value: "true"}}}, "(devel) 4a4c118a+dirty"},
		{"devel without vcs", debug.BuildInfo{Main: debug.Module{Path: ModulePath, Version: "(devel)"}}, "(devel)"},
		{"another program without cx", debug.BuildInfo{Main: debug.Module{Path: "example.com/other", Version: "v1.0.0"}}, "(devel)"},
	}
	for _, c := range cases {
		if got := VersionOfBuildRecord(&c.buildRecord); got != c.wantVersion {
			t.Errorf("%s: %q, want %q", c.name, got, c.wantVersion)
		}
	}
}
