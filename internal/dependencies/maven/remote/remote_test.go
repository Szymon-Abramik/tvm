package remote

import "testing"

func TestResolveVersionUsesStableLatestAndPrefixes(t *testing.T) {
	restore := stubVersions([]string{"4.0.0-rc-5", "3.9.16", "3.9.6", "3.8.8"})
	defer restore()

	tests := map[string]string{"latest": "3.9.16", "3": "3.9.16", "3.9": "3.9.16", "3.8.8": "3.8.8"}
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

func TestListMarksPreReleases(t *testing.T) {
	got := List([]string{"4.0.0-rc-5", "3.9.16"}, "4")
	if len(got) != 1 || got[0].Version != "4.0.0-rc-5" || got[0].Note != "pre-release" {
		t.Fatalf("List() = %#v", got)
	}
}

func stubVersions(versions []string) func() {
	previous := FetchVersions
	FetchVersions = func(string) ([]string, error) { return versions, nil }
	return func() { FetchVersions = previous }
}
