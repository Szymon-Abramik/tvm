package gradle

import (
	"fmt"
	"path/filepath"

	"tvm/internal/dependencies"
	"tvm/internal/download"
	gradledownload "tvm/internal/dependencies/gradle/download"
	gradleremote "tvm/internal/dependencies/gradle/remote"
	gradlesetup "tvm/internal/dependencies/gradle/setup"
)

// Provider implementuje interfejs dependencies.Provider dla Gradle.
type Provider struct{}

// Name zwraca nazwę dostawcy "gradle".
func (Provider) Name() string { return "gradle" }

// BinDirs zwraca katalog bin w katalogu instalacji Gradle.
func (Provider) BinDirs(installDir string) []string {
	return []string{filepath.Join(installDir, "bin")}
}

// Env zwraca zmienne środowiskowe GRADLE_HOME i GRADLE_USER_HOME.
func (Provider) Env(installDir string) map[string]string {
	return map[string]string{
		"GRADLE_HOME":      installDir,
		"GRADLE_USER_HOME": filepath.Join(installDir, "user-home"),
	}
}

// Plan zwraca opis kroków instalacji Gradle.
func (p Provider) Plan(ctx dependencies.InstallContext) []string {
	spec := p.downloadSpec(ctx)
	return []string{
		fmt.Sprintf("tool: %s", ctx.ToolName),
		fmt.Sprintf("version: %s", ctx.Version),
		fmt.Sprintf("target: %s", ctx.InstallDir),
		fmt.Sprintf("cache: %s", ctx.CacheDir),
		fmt.Sprintf("source: %s", spec.ArchiveURL),
		fmt.Sprintf("checksum: %s", spec.ChecksumURL),
		"install: download once, verify sha256 checksum, strip top-level directory, extract into target",
	}
}

// Install instaluje Gradle: pobiera archiwum, weryfikuje sumę kontrolną, rozpakowuje i weryfikuje instalację.
//
// Zwraca:
//   - błąd gdy instalacja się nie powiodła
func (p Provider) Install(ctx dependencies.InstallContext) error {
	if err := gradledownload.Install(ctx); err != nil {
		return err
	}
	return gradlesetup.Verify(ctx.InstallDir, ctx.OS)
}

// ResolveVersion rozwiązuje żądaną wersję Gradle do konkretnej wersji.
//
// Zwraca:
//   - konkretna wersja
//   - błąd gdy wersja nie została znaleziona
func (p Provider) ResolveVersion(ctx dependencies.InstallContext) (string, error) {
	return gradleremote.ResolveVersion(ctx.Version)
}

// ResolveInstalledVersion dopasowuje żądaną wersję Gradle do zainstalowanych.
//
// Zwraca:
//   - znaleziona wersja
//   - true jeśli znaleziono
func (p Provider) ResolveInstalledVersion(requestedVersion string, installedVersions []string) (string, bool) {
	return gradleremote.ResolveInstalledVersion(requestedVersion, installedVersions)
}

// ValidateVersionRequest waliduje format żądanej wersji Gradle.
//
// Zwraca:
//   - błąd gdy format jest nieobsługiwany
func (p Provider) ValidateVersionRequest(requestedVersion string) error {
	return gradleremote.ValidateRequest(requestedVersion)
}

// RemoteVersions pobiera zdalną listę wersji Gradle.
//
// Zwraca:
//   - lista dostępnych wersji
//   - błąd gdy nie można pobrać danych
func (p Provider) RemoteVersions(ctx dependencies.InstallContext, selector string) ([]dependencies.RemoteVersion, error) {
	return gradleremote.RemoteVersions(selector)
}

func (p Provider) downloadSpec(ctx dependencies.InstallContext) download.DownloadSpec {
	return gradledownload.Spec(ctx.Version)
}
