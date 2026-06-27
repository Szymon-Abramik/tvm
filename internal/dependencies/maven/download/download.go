package download

import (
	"fmt"

	"tvm/internal/dependencies"
	"tvm/internal/download"
)

// Spec generuje DownloadSpec dla Mavena na podstawie kontekstu instalacji.
//
// Parametry:
//   - ctx: kontekst instalacji
//
// Zwraca:
//   - specyfikacja do pobrania i zweryfikowania archiwum
func Spec(ctx dependencies.InstallContext) download.DownloadSpec {
	archiveKind := "zip"
	archiveName := fmt.Sprintf("apache-maven-%s-bin.%s", ctx.Version, archiveKind)
	archiveURL := fmt.Sprintf("https://repo.maven.apache.org/maven2/org/apache/maven/apache-maven/%s/%s", ctx.Version, archiveName)
	return download.DownloadSpec{
		ArchiveURL:       archiveURL,
		ArchiveType:      archiveKind,
		ChecksumURL:      archiveURL + ".sha512",
		ChecksumType:     "sha512",
		ChecksumFile:     archiveName,
		WeakChecksumURL:  archiveURL + ".sha1",
		WeakChecksumType: "sha1",
		StripTopLevel:    true,
	}
}

// Install pobiera i rozpakowuje archiwum Mavena.
//
// Zwraca:
//   - błąd gdy instalacja się nie powiodła
func Install(ctx dependencies.InstallContext) error {
	return download.InstallArchive(ctx, Spec(ctx))
}
