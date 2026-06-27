package download

import (
	"fmt"

	"tvm/internal/dependencies"
	"tvm/internal/download"
)

// Spec generuje DownloadSpec dla Gradle na podstawie wersji.
//
// Parametry:
//   - version: wersja Gradle
//
// Zwraca:
//   - specyfikacja do pobrania i zweryfikowania archiwum
func Spec(version string) download.DownloadSpec {
	archiveName := fmt.Sprintf("gradle-%s-bin.zip", version)
	archiveURL := fmt.Sprintf("https://services.gradle.org/distributions/%s", archiveName)
	return download.DownloadSpec{
		ArchiveURL:    archiveURL,
		ArchiveType:   "zip",
		ChecksumURL:   archiveURL + ".sha256",
		ChecksumType:  "sha256",
		ChecksumFile:  archiveName,
		StripTopLevel: true,
	}
}

// Install pobiera i rozpakowuje archiwum Gradle.
//
// Zwraca:
//   - błąd gdy instalacja się nie powiodła
func Install(ctx dependencies.InstallContext) error {
	return download.InstallArchive(ctx, Spec(ctx.Version))
}
