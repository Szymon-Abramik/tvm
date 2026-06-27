package download

import (
	"path/filepath"

	"tvm/internal/dependencies"
	"tvm/internal/download"
)

// Release przechowuje informacje o pakiecie do pobrania dla Javy.
type Release struct {
	// Link to URL do pobrania archiwum.
	Link string
	// Checksum to wartość sumy kontrolnej.
	Checksum string
	// ChecksumLink to URL do pliku z sumą kontrolną.
	ChecksumLink string
}

// Spec generuje DownloadSpec dla Javy na podstawie systemu operacyjnego i wydania.
//
// Parametry:
//   - osName: nazwa systemu operacyjnego
//   - release: wydanie Javy
//
// Zwraca:
//   - specyfikacja do pobrania i zweryfikowania archiwum
func Spec(osName string, release Release) download.DownloadSpec {
	archiveType := "tar.gz"
	if osName == "windows" {
		archiveType = "zip"
	}
	return download.DownloadSpec{
		ArchiveURL:    release.Link,
		ArchiveType:   archiveType,
		ChecksumURL:   release.ChecksumLink,
		ChecksumType:  "sha256",
		ChecksumValue: release.Checksum,
		ChecksumFile:  filepath.Base(release.Link),
		StripTopLevel: true,
	}
}

// Install pobiera i rozpakowuje archiwum Javy.
//
// Zwraca:
//   - błąd gdy instalacja się nie powiodła
func Install(ctx dependencies.InstallContext, release Release) error {
	return download.InstallArchive(ctx, Spec(ctx.OS, release))
}
