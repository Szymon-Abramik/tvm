package dependencies

import "testing"

func TestSortVersionsDescendingUsesNumericParts(t *testing.T) {
	got := SortVersionsDescending([]string{"3.9.6", "3.10.0", "3.9.16"})
	want := []string{"3.10.0", "3.9.16", "3.9.6"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("SortVersionsDescending() = %#v, want %#v", got, want)
		}
	}
}

func TestVersionMatchesPrefix(t *testing.T) {
	if !VersionMatchesPrefix("20.20.1", "20") {
		t.Fatal("VersionMatchesPrefix(20.20.1, 20) = false, want true")
	}
	if !VersionMatchesPrefix("3.9.16", "3.9") {
		t.Fatal("VersionMatchesPrefix(3.9.16, 3.9) = false, want true")
	}
	if VersionMatchesPrefix("20.20.1", "2") {
		t.Fatal("VersionMatchesPrefix(20.20.1, 2) = true, want false")
	}
}

func TestVersionValidationRejectsUnsafeNumericPrefixes(t *testing.T) {
	for _, version := range []string{"8/../../evil", `8\..\evil`, "8;echo hacked", "8 abc", ".", "..", "8.", "8..1"} {
		if IsNumericVersionPrefix(version) {
			t.Fatalf("IsNumericVersionPrefix(%q) = true, want false", version)
		}
		if IsPlainExactVersion(version) {
			t.Fatalf("IsPlainExactVersion(%q) = true, want false", version)
		}
	}
}

func TestVersionValidationAcceptsSafeSelectors(t *testing.T) {
	for _, version := range []string{"8", "8.8", "8.14.5", "v20.20.1"} {
		if !IsNumericVersionPrefix(version) {
			t.Fatalf("IsNumericVersionPrefix(%q) = false, want true", version)
		}
	}
	for _, version := range []string{"8.8", "8.14.5", "21.0.11+9", "3.9.0-rc-1"} {
		if !IsPlainExactVersion(version) {
			t.Fatalf("IsPlainExactVersion(%q) = false, want true", version)
		}
	}
}
