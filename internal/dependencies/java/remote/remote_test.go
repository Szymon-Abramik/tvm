package remote

import (
	"strings"
	"testing"
)

func TestReleaseRequestSeparatesFeatureExactAndBuildVersions(t *testing.T) {
	feature, err := ReleaseRequest("21", "linux", "amd64")
	if err != nil {
		t.Fatalf("ReleaseRequest(feature) error = %v", err)
	}
	if !strings.Contains(feature.URL, "/assets/latest/21/hotspot") {
		t.Fatalf("feature URL = %q", feature.URL)
	}

	exact, err := ReleaseRequest("11.0.28", "linux", "amd64")
	if err != nil {
		t.Fatalf("ReleaseRequest(exact) error = %v", err)
	}
	if !strings.Contains(exact.URL, "/assets/feature_releases/11/ga") || exact.VersionPrefix != "11.0.28" {
		t.Fatalf("exact request = %#v", exact)
	}

	build, err := ReleaseRequest("11.0.28+6", "linux", "amd64")
	if err != nil {
		t.Fatalf("ReleaseRequest(build) error = %v", err)
	}
	if !strings.Contains(build.URL, "/assets/version/11.0.28+6") {
		t.Fatalf("build URL = %q", build.URL)
	}
}

func TestResolveVersionUsesLatestLTSAndCanonicalReleaseVersion(t *testing.T) {
	restoreAvailable := stubAvailable(APIAvailableReleases{MostRecentFeatureRelease: 26, MostRecentLTS: 21})
	defer restoreAvailable()
	restoreRelease := stubRelease(Release{Version: VersionData{Semver: "21.0.11+10"}, Binary: Binary{Package: Package{Link: "url", Checksum: "sum"}}})
	defer restoreRelease()

	got, err := ResolveVersion("lts", "linux", "amd64")
	if err != nil {
		t.Fatalf("ResolveVersion(lts) error = %v", err)
	}
	if got != "21.0.11" {
		t.Fatalf("ResolveVersion(lts) = %q, want 21.0.11", got)
	}
}

func TestResolveVersionKeepsBuildForFeatureOnlyJavaRelease(t *testing.T) {
	restoreRelease := stubRelease(Release{Version: VersionData{Semver: "25+36"}, Binary: Binary{Package: Package{Link: "url", Checksum: "sum"}}})
	defer restoreRelease()

	got, err := ResolveVersion("25", "linux", "amd64")
	if err != nil {
		t.Fatalf("ResolveVersion(25) error = %v", err)
	}
	if got != "25+36" {
		t.Fatalf("ResolveVersion(25) = %q, want 25+36", got)
	}
}

func TestResolveVersionUsesCurrentAdoptiumVersionField(t *testing.T) {
	restoreRelease := stubRelease(Release{
		Version: VersionData{OpenJDKVersion: "25.0.3+9-LTS", Semver: "25.0.3+9.0.LTS"},
		Binary:  Binary{Package: Package{Link: "url", Checksum: "sum"}},
	})
	defer restoreRelease()

	got, err := ResolveVersion("25", "linux", "amd64")
	if err != nil {
		t.Fatalf("ResolveVersion(25) error = %v", err)
	}
	if got != "25.0.3" {
		t.Fatalf("ResolveVersion(25) = %q, want 25.0.3", got)
	}
}

func TestResolveVersionUsesFeatureReleasesVersionDataField(t *testing.T) {
	restoreRelease := stubRelease(Release{
		VersionData: VersionData{OpenJDKVersion: "21.0.11+10-LTS", Semver: "21.0.11+10.0.LTS"},
		Binary:      Binary{Package: Package{Link: "url", Checksum: "sum"}},
	})
	defer restoreRelease()

	got, err := ResolveVersion("21", "linux", "amd64")
	if err != nil {
		t.Fatalf("ResolveVersion(21) error = %v", err)
	}
	if got != "21.0.11" {
		t.Fatalf("ResolveVersion(21) = %q, want 21.0.11", got)
	}
}

func TestResolveVersionRejectsNonConcreteJavaRelease(t *testing.T) {
	restoreRelease := stubRelease(Release{Version: VersionData{Semver: "25"}, Binary: Binary{Package: Package{Link: "url", Checksum: "sum"}}})
	defer restoreRelease()

	_, err := ResolveVersion("25", "linux", "amd64")
	if err == nil {
		t.Fatal("ResolveVersion(25) returned nil error, want non-concrete version error")
	}
	if !strings.Contains(err.Error(), "non-concrete version") {
		t.Fatalf("error = %v, want non-concrete version", err)
	}
}

func TestValidateRequestRejectsUnsafeVersionStrings(t *testing.T) {
	for _, request := range []string{
		"8/../../evil",
		`8\..\evil`,
		"8;echo hacked",
		"8 abc",
		".",
		"..",
		"8.",
		"8..1",
	} {
		if err := ValidateRequest(request); err == nil {
			t.Fatalf("ValidateRequest(%q) returned nil, want error", request)
		}
	}
}

func TestListFiltersLTSAndMarksLatest(t *testing.T) {
	got := List(AvailableReleases{
		Available:         []int{8, 11, 17, 21, 26},
		AvailableLTS:      []int{8, 11, 17, 21},
		MostRecentFeature: 26,
		MostRecentLTS:     21,
	}, "lts")
	if len(got) != 4 || got[0].Version != "21" || got[0].Note != "lts" {
		t.Fatalf("List(lts) = %#v", got)
	}
}

func TestReleasePackageUsesBinaryOrBinariesField(t *testing.T) {
	primary := Release{Binary: Binary{Package: Package{Link: "primary"}}}
	if ReleasePackage(primary).Link != "primary" {
		t.Fatalf("ReleasePackage(primary) = %#v", ReleasePackage(primary))
	}
	binariesField := Release{Binaries: []Binary{{Package: Package{Link: "binaries-field"}}}}
	if ReleasePackage(binariesField).Link != "binaries-field" {
		t.Fatalf("ReleasePackage(binariesField) = %#v", ReleasePackage(binariesField))
	}
}

func TestCanonicalVersionKeepsBuildOnlyWhenBaseIsFeatureOnly(t *testing.T) {
	tests := map[string]string{
		"21.0.11+10-LTS": "21.0.11",
		"25+36-LTS":      "25+36",
	}
	for input, want := range tests {
		got := CanonicalVersion(Release{Version: VersionData{OpenJDKVersion: input}})
		if got != want {
			t.Fatalf("CanonicalVersion(%q) = %q, want %q", input, got, want)
		}
	}
}

func stubAvailable(releases APIAvailableReleases) func() {
	previous := FetchAvailableReleases
	FetchAvailableReleases = func(string) (APIAvailableReleases, error) { return releases, nil }
	return func() { FetchAvailableReleases = previous }
}

func stubRelease(release Release) func() {
	previous := FetchRelease
	FetchRelease = func(string, string, string) (Release, error) { return release, nil }
	return func() { FetchRelease = previous }
}
