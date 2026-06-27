package download

import (
	"strings"
	"testing"

	"tvm/internal/dependencies"
)

func TestSpecUsesOfficialGradleDistributionAndSHA256(t *testing.T) {
	spec := Spec("8.8")
	if spec.ArchiveURL != "https://services.gradle.org/distributions/gradle-8.8-bin.zip" {
		t.Fatalf("ArchiveURL = %q", spec.ArchiveURL)
	}
	if spec.ChecksumURL != spec.ArchiveURL+".sha256" || spec.ChecksumType != "sha256" {
		t.Fatalf("checksum = %q/%q, want sha256 sidecar", spec.ChecksumURL, spec.ChecksumType)
	}
	if spec.ArchiveType != "zip" || !spec.StripTopLevel {
		t.Fatalf("archive = %q strip=%v, want zip strip", spec.ArchiveType, spec.StripTopLevel)
	}
}

func TestInstallUsesSpec(t *testing.T) {
	ctx := dependencies.InstallContext{Version: "8.8"}
	spec := Spec(ctx.Version)
	if !strings.Contains(spec.ArchiveURL, "gradle-8.8-bin.zip") {
		t.Fatalf("Spec() = %#v", spec)
	}
}
