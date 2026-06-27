package download

import (
	"strings"
	"testing"
)

func TestSpecUsesTarGzOnLinuxAndZipOnWindows(t *testing.T) {
	linux := Spec("linux", "amd64", "v20.20.1")
	if !strings.Contains(linux.ArchiveURL, "node-v20.20.1-linux-x64.tar.gz") || linux.ArchiveType != "tar.gz" {
		t.Fatalf("linux spec = %#v", linux)
	}
	if linux.ChecksumType != "sha256" || !strings.Contains(linux.ChecksumURL, "SHASUMS256.txt") {
		t.Fatalf("linux checksum = %#v", linux)
	}

	windows := Spec("windows", "amd64", "22.2.0")
	if !strings.Contains(windows.ArchiveURL, "node-v22.2.0-win-x64.zip") || windows.ArchiveType != "zip" {
		t.Fatalf("windows spec = %#v", windows)
	}
}
