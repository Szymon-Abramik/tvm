package remote

import "testing"

func TestResolveVersionUsesCurrentForLatestAndMajorPrefix(t *testing.T) {
	restore := stubVersions([]Release{
		{Version: "9.6.0", Current: true, Final: true},
		{Version: "9.7.0-rc-1", Final: false},
		{Version: "8.14.5", Final: true},
		{Version: "8.8", Final: true},
	})
	defer restore()

	tests := map[string]string{"latest": "9.6.0", "8": "8.14.5", "8.8": "8.8"}
	for request, want := range tests {
		got, err := ResolveVersion(request)
		if err != nil {
			t.Fatalf("ResolveVersion(%q) error = %v", request, err)
		}
		if got != want {
			t.Fatalf("ResolveVersion(%q) = %q, want %q", request, got, want)
		}
	}
}

func TestResolveVersionRejectsUnsupportedSelectors(t *testing.T) {
	for _, request := range []string{"lts", "lts/*", "stable"} {
		if _, err := ResolveVersion(request); err == nil {
			t.Fatalf("ResolveVersion(%q) returned nil error, want unsupported selector", request)
		}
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

func TestListFiltersFinalNonBrokenVersions(t *testing.T) {
	got := List([]Release{
		{Version: "9.6.0", Current: true, Final: true},
		{Version: "8.14.5", Final: true},
		{Version: "8.7", Final: true, Broken: true},
	}, "8")
	if len(got) != 1 || got[0].Version != "8.14.5" {
		t.Fatalf("List() = %#v", got)
	}
}

func stubVersions(releases []Release) func() {
	previous := FetchVersions
	FetchVersions = func(string) ([]Release, error) { return releases, nil }
	return func() { FetchVersions = previous }
}
