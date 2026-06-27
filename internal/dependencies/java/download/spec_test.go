package download

import (
	"strings"
	"testing"
)

func TestSpecUsesReleaseMetadataAndPlatformArchiveType(t *testing.T) {
	release := Release{
		Link:         "https://example.test/OpenJDK21U-jdk_x64_linux_hotspot.tar.gz",
		Checksum:     strings.Repeat("a", 64),
		ChecksumLink: "https://example.test/OpenJDK21U-jdk_x64_linux_hotspot.tar.gz.sha256.txt",
	}
	linux := Spec("linux", release)
	if linux.ArchiveURL != release.Link || linux.ChecksumValue != release.Checksum || linux.ArchiveType != "tar.gz" {
		t.Fatalf("linux spec = %#v", linux)
	}
	windows := Spec("windows", release)
	if windows.ArchiveType != "zip" {
		t.Fatalf("windows archive type = %q, want zip", windows.ArchiveType)
	}
}
