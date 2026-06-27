package dependencies

import (
	"path/filepath"
	"testing"
)

type fakeProvider struct {
	name string
}

func (p fakeProvider) Name() string { return p.name }
func (p fakeProvider) BinDirs(installDir string) []string {
	return []string{filepath.Join(installDir, "bin")}
}
func (p fakeProvider) Env(string) map[string]string { return nil }
func (p fakeProvider) Install(InstallContext) error { return nil }
func (p fakeProvider) Plan(InstallContext) []string { return nil }

func TestVersionMatchesPrefixMatchesExact(t *testing.T) {
	if !VersionMatchesPrefix("20.20.1", "20.20.1") {
		t.Fatal("VersionMatchesPrefix(20.20.1, 20.20.1) = false, want true")
	}
}

func TestVersionMatchesPrefixMatchesMajor(t *testing.T) {
	if !VersionMatchesPrefix("20.20.1", "20") {
		t.Fatal("VersionMatchesPrefix(20.20.1, 20) = false, want true")
	}
}

func TestVersionMatchesPrefixRejectsDifferent(t *testing.T) {
	if VersionMatchesPrefix("21.0.11", "20") {
		t.Fatal("VersionMatchesPrefix(21.0.11, 20) = true, want false")
	}
}

func TestMajorVersionExtractsMajor(t *testing.T) {
	if got := MajorVersion("20.20.1"); got != "20" {
		t.Fatalf("MajorVersion(20.20.1) = %q, want 20", got)
	}
}

func TestMajorVersionHandlesSinglePart(t *testing.T) {
	if got := MajorVersion("20"); got != "20" {
		t.Fatalf("MajorVersion(20) = %q, want 20", got)
	}
}

func TestMajorVersionHandlesVPrefix(t *testing.T) {
	if got := MajorVersion("v20.20.1"); got != "20" {
		t.Fatalf("MajorVersion(v20.20.1) = %q, want 20", got)
	}
}

func TestIsNumericVersionPrefixAcceptsNumbers(t *testing.T) {
	for _, v := range []string{"20", "20.20", "20.20.1", "v20"} {
		if !IsNumericVersionPrefix(v) {
			t.Fatalf("IsNumericVersionPrefix(%q) = false, want true", v)
		}
	}
}

func TestIsNumericVersionPrefixRejectsNonNumeric(t *testing.T) {
	for _, v := range []string{"lts", "latest", "abc", ""} {
		if IsNumericVersionPrefix(v) {
			t.Fatalf("IsNumericVersionPrefix(%q) = true, want false", v)
		}
	}
}

func TestIsStableVersion(t *testing.T) {
	if !IsStableVersion("20.20.1") {
		t.Fatal("IsStableVersion(20.20.1) = false, want true")
	}
	if IsStableVersion("20.20.1-rc1") {
		t.Fatal("IsStableVersion(20.20.1-rc1) = true, want false")
	}
	if IsStableVersion("20.20.1-beta") {
		t.Fatal("IsStableVersion(20.20.1-beta) = true, want false")
	}
	if IsStableVersion("20.20.1-nightly") {
		t.Fatal("IsStableVersion(20.20.1-nightly) = true, want false")
	}
}

func TestSortVersionsDescending(t *testing.T) {
	got := SortVersionsDescending([]string{"20.20.1", "21.0.11", "20.20.2"})
	want := []string{"21.0.11", "20.20.2", "20.20.1"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("SortVersionsDescending() = %#v, want %#v", got, want)
		}
	}
}

func TestRegistryIsCaseInsensitive(t *testing.T) {
	registry := NewRegistry()
	registry.Register(fakeProvider{name: "Java"})

	if _, ok := registry.Get("java"); !ok {
		t.Fatal("Get(java) = false, want true")
	}
	if _, ok := registry.Get("JAVA"); !ok {
		t.Fatal("Get(JAVA) = false, want true")
	}
}


