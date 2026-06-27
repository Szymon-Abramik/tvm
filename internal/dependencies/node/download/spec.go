package download

import (
	"fmt"
	"strings"

	"tvm/internal/dependencies"
	"tvm/internal/download"
)

// Spec generuje DownloadSpec dla Node.js na podstawie systemu operacyjnego, architektury i wersji.
//
// Parametry:
//   - osName: nazwa systemu operacyjnego
//   - arch: architektura procesora
//   - version: wersja Node.js
//
// Zwraca:
//   - specyfikacja do pobrania i zweryfikowania archiwum
func Spec(osName string, arch string, version string) download.DownloadSpec {
	archiveKind := "tar.gz"
	if osName == "windows" {
		archiveKind = "zip"
	}
	version = strings.TrimPrefix(version, "v")
	archiveName := fmt.Sprintf("node-v%s-%s.%s", version, platformName(osName, arch), archiveKind)
	baseURL := fmt.Sprintf("https://nodejs.org/dist/v%s", version)
	return download.DownloadSpec{
		ArchiveURL:    fmt.Sprintf("%s/%s", baseURL, archiveName),
		ArchiveType:   archiveKind,
		ChecksumURL:   fmt.Sprintf("%s/SHASUMS256.txt", baseURL),
		ChecksumType:  "sha256",
		ChecksumFile:  archiveName,
		StripTopLevel: true,
	}
}

// Install pobiera i rozpakowuje archiwum Node.js.
//
// Zwraca:
//   - błąd gdy instalacja się nie powiodła
func Install(ctx dependencies.InstallContext, version string) error {
	return download.InstallArchive(ctx, Spec(ctx.OS, ctx.Arch, version))
}

// platformName mapuje nazwę systemu i architekturę na nazwę platformy Node.js.
func platformName(osName, arch string) string {
	nodeArch := arch
	switch arch {
	case "amd64":
		nodeArch = "x64"
	case "386":
		nodeArch = "x86"
	}
	if osName == "windows" {
		return "win-" + nodeArch
	}
	if osName == "darwin" {
		return "darwin-" + nodeArch
	}
	return "linux-" + nodeArch
}
