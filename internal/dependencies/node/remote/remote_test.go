package remote

import (
	"testing"

	"tvm/internal/dependencies"
)

func TestResolveVersionSupportsLatestLTSMajorAndExact(t *testing.T) {
	restore := stubReleases([]Release{
		{Version: "v22.2.0", Files: []string{"linux-x64"}},
		{Version: "v20.20.1", Files: []string{"linux-x64"}, LTS: "Iron"},
		{Version: "v18.20.8", Files: []string{"linux-x64"}, LTS: "Hydrogen"},
	})
	defer restore()

	tests := map[string]string{
		"latest":   "22.2.0",
		"lts":      "20.20.1",
		"20":       "20.20.1",
		"v20.20.1": "20.20.1",
	}
	for request, want := range tests {
		got, err := ResolveVersion(request, "linux", "amd64")
		if err != nil {
			t.Fatalf("ResolveVersion(%q) error = %v", request, err)
		}
		if got != want {
			t.Fatalf("ResolveVersion(%q) = %q, want %q", request, got, want)
		}
	}
}

func TestListFiltersByPlatformAndSelector(t *testing.T) {
	got := List([]Release{
		{Version: "v20.20.1", Files: []string{"linux-x64"}, LTS: "Iron"},
		{Version: "v20.19.0", Files: []string{"win-x64"}, LTS: "Iron"},
	}, "lts", "linux-x64")
	if len(got) != 1 || got[0].Version != "20.20.1" || got[0].Note != "lts/iron" {
		t.Fatalf("List() = %#v", got)
	}
}

func TestResolveInstalledVersionUsesLocalSelectors(t *testing.T) {
	installed := []string{"18.20.8", "20.19.0", "20.20.1"}
	if got, ok := ResolveInstalledVersion("20", installed); !ok || got != "20.20.1" {
		t.Fatalf("ResolveInstalledVersion(20) = %q, %v", got, ok)
	}
}

func TestResolveInstalledNodeLTSUsesMetadata(t *testing.T) {
	installed := []dependencies.InstalledVersion{
		{Version: "20.20.1", Channel: "lts", Note: "lts/iron"},
		{Version: "23.5.0"},
	}
	got, ok := ResolveInstalledVersionWithMetadata("lts", installed)
	if !ok || got != "20.20.1" {
		t.Fatalf("ResolveInstalledVersionWithMetadata(lts) = %q, %v; want 20.20.1, true", got, ok)
	}
}

func TestResolveInstalledNodeLTSChoosesNewestLTS(t *testing.T) {
	installed := []dependencies.InstalledVersion{
		{Version: "18.20.8", Channel: "lts", Note: "lts/hydrogen"},
		{Version: "20.20.1", Channel: "lts", Note: "lts/iron"},
		{Version: "23.5.0"},
	}
	got, ok := ResolveInstalledVersionWithMetadata("lts", installed)
	if !ok || got != "20.20.1" {
		t.Fatalf("ResolveInstalledVersionWithMetadata(lts) = %q, %v; want 20.20.1, true", got, ok)
	}
}

func TestResolveInstalledNodeLTSReturnsFalseWhenNoInstalledLTS(t *testing.T) {
	installed := []dependencies.InstalledVersion{
		{Version: "23.5.0"},
		{Version: "24.1.0"},
	}
	got, ok := ResolveInstalledVersionWithMetadata("lts", installed)
	if ok || got != "" {
		t.Fatalf("ResolveInstalledVersionWithMetadata(lts) = %q, %v; want empty, false", got, ok)
	}
}

func TestResolveInstalledNodeLTSDoesNotUseLatestNonLTS(t *testing.T) {
	installed := []dependencies.InstalledVersion{
		{Version: "20.20.1", Channel: "lts", Note: "lts/iron"},
		{Version: "23.5.0"},
	}
	got, ok := ResolveInstalledVersionWithMetadata("lts", installed)
	if !ok || got != "20.20.1" {
		t.Fatalf("ResolveInstalledVersionWithMetadata(lts) = %q, %v; want 20.20.1, true", got, ok)
	}
}

func TestResolveInstalledNodeLTSDoesNotUseRemoteNoteAsTruth(t *testing.T) {
	installed := []dependencies.InstalledVersion{
		{Version: "20.20.1", Channel: "manual", Note: "lts/iron"},
		{Version: "23.5.0", Channel: "manual"},
	}
	got, ok := ResolveInstalledVersionWithMetadata("lts", installed)
	if ok || got != "" {
		t.Fatalf("ResolveInstalledVersionWithMetadata(lts) = %q, %v; want empty, false for remote_note-only LTS", got, ok)
	}
}

func TestResolveVersionRejectsUnsupportedSelectors(t *testing.T) {
	for _, request := range []string{"node", "lts/*", "lts/iron", "20-lts", "stable", "8/../../evil", `8\..\evil`, "8;echo hacked", "8 abc", ".", "..", "8.", "8..1"} {
		if _, err := ResolveVersion(request, "linux", "amd64"); err == nil {
			t.Fatalf("ResolveVersion(%q) returned nil error, want unsupported selector", request)
		}
	}
}

func stubReleases(releases []Release) func() {
	previous := FetchReleases
	FetchReleases = func(string) ([]Release, error) { return releases, nil }
	return func() { FetchReleases = previous }
}
