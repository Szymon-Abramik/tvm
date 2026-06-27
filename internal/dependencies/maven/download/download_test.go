package download

import (
	"testing"

	"tvm/internal/dependencies"
)

func TestSpecUsesMavenCentralSHA512AndWeakSHA1Prompt(t *testing.T) {
	spec := Spec(dependencies.InstallContext{Version: "4.0.0"})
	want := "https://repo.maven.apache.org/maven2/org/apache/maven/apache-maven/4.0.0/apache-maven-4.0.0-bin.zip"
	if spec.ArchiveURL != want {
		t.Fatalf("ArchiveURL = %q, want %q", spec.ArchiveURL, want)
	}
	if spec.ChecksumURL != want+".sha512" || spec.ChecksumType != "sha512" {
		t.Fatalf("checksum = %q/%q, want sha512", spec.ChecksumURL, spec.ChecksumType)
	}
	if spec.WeakChecksumURL != want+".sha1" || spec.WeakChecksumType != "sha1" {
		t.Fatalf("weak checksum = %q/%q, want sha1", spec.WeakChecksumURL, spec.WeakChecksumType)
	}
}
