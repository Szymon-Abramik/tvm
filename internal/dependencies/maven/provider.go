package maven

import (
	"fmt"
	"path/filepath"

	"tvm/internal/dependencies"
	"tvm/internal/download"
	mavendownload "tvm/internal/dependencies/maven/download"
	mavenremote "tvm/internal/dependencies/maven/remote"
	mavensetup "tvm/internal/dependencies/maven/setup"
)

// Provider implementuje interfejs dependencies.Provider dla Apache Maven.
type Provider struct{}

// Name zwraca nazwę dostawcy "maven".
func (Provider) Name() string { return "maven" }

// BinDirs zwraca katalog bin w katalogu instalacji Mavena.
func (Provider) BinDirs(installDir string) []string {
	return []string{filepath.Join(installDir, "bin")}
}

// Env zwraca zmienną środowiskową MAVEN_HOME.
func (Provider) Env(installDir string) map[string]string {
	return map[string]string{"MAVEN_HOME": installDir}
}

// Plan zwraca opis kroków instalacji Mavena.
func (p Provider) Plan(ctx dependencies.InstallContext) []string {
	spec := p.downloadSpec(ctx)
	return []string{
		fmt.Sprintf("tool: %s", ctx.ToolName),
		fmt.Sprintf("version: %s", ctx.Version),
		fmt.Sprintf("target: %s", ctx.InstallDir),
		fmt.Sprintf("cache: %s", ctx.CacheDir),
		fmt.Sprintf("source: %s", spec.ArchiveURL),
		fmt.Sprintf("checksum: %s", spec.ChecksumURL),
		fmt.Sprintf("weak checksum if confirmed: %s", spec.WeakChecksumURL),
		fmt.Sprintf("install: download once, verify %s checksum, strip top-level directory, extract into target", spec.ChecksumType),
	}
}

// Install instaluje Mavena: pobiera archiwum, weryfikuje sumę kontrolną, rozpakowuje i weryfikuje instalację.
//
// Zwraca:
//   - błąd gdy instalacja się nie powiodła
func (p Provider) Install(ctx dependencies.InstallContext) error {
	if err := mavendownload.Install(ctx); err != nil {
		return err
	}
	return mavensetup.Install(ctx.InstallDir, ctx.OS)
}

// ResolveVersion rozwiązuje żądaną wersję Mavena do konkretnej wersji.
//
// Zwraca:
//   - konkretna wersja
//   - błąd gdy wersja nie została znaleziona
func (p Provider) ResolveVersion(ctx dependencies.InstallContext) (string, error) {
	return mavenremote.ResolveVersion(ctx.Version)
}

// ResolveInstalledVersion dopasowuje żądaną wersję Mavena do zainstalowanych.
//
// Zwraca:
//   - znaleziona wersja
//   - true jeśli znaleziono
func (p Provider) ResolveInstalledVersion(requestedVersion string, installedVersions []string) (string, bool) {
	return mavenremote.ResolveInstalledVersion(requestedVersion, installedVersions)
}

// ValidateVersionRequest waliduje format żądanej wersji Mavena.
//
// Zwraca:
//   - błąd gdy format jest nieobsługiwany
func (p Provider) ValidateVersionRequest(requestedVersion string) error {
	return mavenremote.ValidateRequest(requestedVersion)
}

// RemoteVersions pobiera zdalną listę wersji Mavena.
//
// Zwraca:
//   - lista dostępnych wersji
//   - błąd gdy nie można pobrać metadanych
func (p Provider) RemoteVersions(ctx dependencies.InstallContext, selector string) ([]dependencies.RemoteVersion, error) {
	return mavenremote.RemoteVersions(selector)
}

func (p Provider) downloadSpec(ctx dependencies.InstallContext) download.DownloadSpec {
	return mavendownload.Spec(ctx)
}
