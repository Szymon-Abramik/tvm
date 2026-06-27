package java

import (
	"fmt"
	"path/filepath"

	"tvm/internal/dependencies"
	javadownload "tvm/internal/dependencies/java/download"
	javaremote "tvm/internal/dependencies/java/remote"
	javasetup "tvm/internal/dependencies/java/setup"
	"tvm/internal/download"
)

// Provider implementuje interfejs dependencies.Provider dla Eclipse Temurin JDK.
type Provider struct{}

// Name zwraca nazwę dostawcy "java".
func (Provider) Name() string { return "java" }

// BinDirs zwraca katalog bin w katalogu instalacji Javy.
func (Provider) BinDirs(installDir string) []string {
	return []string{filepath.Join(installDir, "bin")}
}

// Env zwraca zmienną środowiskową JAVA_HOME.
func (Provider) Env(installDir string) map[string]string {
	return map[string]string{"JAVA_HOME": installDir}
}

// Plan zwraca opis kroków instalacji Javy.
func (p Provider) Plan(ctx dependencies.InstallContext) []string {
	source := javaremote.PlanSource(ctx.Version, ctx.OS, ctx.Arch)
	spec := p.downloadSpec(ctx, javaremote.Release{
		Binary: javaremote.Binary{
			Package: javaremote.Package{
				Link:         source,
				ChecksumLink: "resolved from Adoptium API",
			},
		},
	})
	return []string{
		fmt.Sprintf("tool: %s", ctx.ToolName),
		fmt.Sprintf("version: %s", ctx.Version),
		fmt.Sprintf("target: %s", ctx.InstallDir),
		fmt.Sprintf("cache: %s", ctx.CacheDir),
		fmt.Sprintf("source: %s", spec.ArchiveURL),
		fmt.Sprintf("checksum: %s", spec.ChecksumURL),
		"install: resolve Temurin JDK archive, download once, verify checksum, strip top-level directory, extract into target",
	}
}

// Install instaluje Javę: pobiera wydanie z API Adoptium, weryfikuje sumę kontrolną, rozpakowuje i weryfikuje instalację.
//
// Zwraca:
//   - błąd gdy instalacja się nie powiodła
func (p Provider) Install(ctx dependencies.InstallContext) error {
	release, err := javaremote.FetchRelease(ctx.Version, ctx.OS, ctx.Arch)
	if err != nil {
		return err
	}
	if err := javadownload.Install(ctx, downloadRelease(release)); err != nil {
		return err
	}
	return javasetup.Verify(ctx.InstallDir, ctx.OS)
}

// ResolveVersion rozwiązuje żądaną wersję Javy do konkretnej wersji.
//
// Zwraca:
//   - konkretna wersja
//   - błąd gdy wersja nie została znaleziona
func (p Provider) ResolveVersion(ctx dependencies.InstallContext) (string, error) {
	return javaremote.ResolveVersion(ctx.Version, ctx.OS, ctx.Arch)
}

// ResolveInstalledVersion dopasowuje żądaną wersję Javy do zainstalowanych.
//
// Zwraca:
//   - znaleziona wersja
//   - true jeśli znaleziono
func (p Provider) ResolveInstalledVersion(requestedVersion string, installedVersions []string) (string, bool) {
	return javaremote.ResolveInstalledVersion(requestedVersion, installedVersions)
}

// ValidateVersionRequest waliduje format selektora Javy.
func (p Provider) ValidateVersionRequest(requestedVersion string) error {
	return javaremote.ValidateRequest(requestedVersion)
}

// RemoteVersions pobiera zdalną listę wersji Javy z API Adoptium.
//
// Zwraca:
//   - lista dostępnych wersji
//   - błąd gdy nie można pobrać danych
func (p Provider) RemoteVersions(ctx dependencies.InstallContext, selector string) ([]dependencies.RemoteVersion, error) {
	return javaremote.RemoteVersions(selector)
}

func (p Provider) downloadSpec(ctx dependencies.InstallContext, release javaremote.Release) download.DownloadSpec {
	return javadownload.Spec(ctx.OS, downloadRelease(release))
}

func downloadRelease(release javaremote.Release) javadownload.Release {
	pkg := javaremote.ReleasePackage(release)
	return javadownload.Release{
		Link:         pkg.Link,
		Checksum:     pkg.Checksum,
		ChecksumLink: pkg.ChecksumLink,
	}
}
