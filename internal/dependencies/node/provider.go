package node

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"tvm/internal/dependencies"
	nodedownload "tvm/internal/dependencies/node/download"
	noderemote "tvm/internal/dependencies/node/remote"
	nodesetup "tvm/internal/dependencies/node/setup"
	"tvm/internal/download"
)

// Provider implementuje interfejs dependencies.Provider dla Node.js.
type Provider struct{}

// Name zwraca nazwę dostawcy "node".
func (Provider) Name() string { return "node" }

// BinDirs zwraca katalogi binarne Node.js (bin, pnpm-home/bin, pnpm-home).
func (Provider) BinDirs(installDir string) []string {
	if runtime.GOOS == "windows" {
		return []string{installDir, filepath.Join(installDir, "pnpm-home", "bin"), filepath.Join(installDir, "pnpm-home")}
	}
	return []string{filepath.Join(installDir, "bin"), filepath.Join(installDir, "pnpm-home", "bin"), filepath.Join(installDir, "pnpm-home")}
}

// Env zwraca zmienne środowiskowe Node.js (NODE_HOME, TVM_NODE_BIN, TVM_NODE_INC, COREPACK_HOME, NPM_CONFIG_PREFIX, PNPM_HOME).
func (Provider) Env(installDir string) map[string]string {
	return map[string]string{
		"NODE_HOME":         installDir,
		"TVM_NODE_BIN":      nodesetup.BinDir(installDir, runtime.GOOS),
		"TVM_NODE_INC":      filepath.Join(installDir, "include", "node"),
		"COREPACK_HOME":     filepath.Join(installDir, "corepack"),
		"NPM_CONFIG_PREFIX": installDir,
		"PNPM_HOME":         filepath.Join(installDir, "pnpm-home"),
	}
}

// Plan zwraca opis kroków instalacji Node.js.
func (p Provider) Plan(ctx dependencies.InstallContext) []string {
	spec := p.downloadSpec(ctx, ctx.Version)
	return []string{
		fmt.Sprintf("tool: %s", ctx.ToolName),
		fmt.Sprintf("version: %s", ctx.Version),
		fmt.Sprintf("target: %s", ctx.InstallDir),
		fmt.Sprintf("cache: %s", ctx.CacheDir),
		fmt.Sprintf("source: %s", spec.ArchiveURL),
		fmt.Sprintf("checksum: %s", spec.ChecksumURL),
		"install: download Node.js, verify SHASUMS256.txt, strip top-level directory, extract into target",
		"post-install: create isolated package-manager directories only",
		"post-install: do not run corepack enable or corepack prepare automatically",
	}
}

// Install instaluje Node.js: pobiera archiwum, weryfikuje sumę kontrolną,
// rozpakowuje, tworzy katalogi izolacji npm/Corepack/pnpm i weryfikuje instalację.
// Nie uruchamia automatycznie corepack enable ani corepack prepare.
//
// Zwraca:
//   - błąd gdy instalacja się nie powiodła
func (p Provider) Install(ctx dependencies.InstallContext) error {
	if err := nodedownload.Install(ctx, ctx.Version); err != nil {
		return err
	}
	return nodesetup.Run(ctx.InstallDir, ctx.OS)
}

// ResolveVersion rozwiązuje żądaną wersję Node.js do konkretnej wersji.
//
// Zwraca:
//   - konkretna wersja
//   - błąd gdy wersja nie została znaleziona
func (p Provider) ResolveVersion(ctx dependencies.InstallContext) (string, error) {
	return noderemote.ResolveVersion(ctx.Version, ctx.OS, ctx.Arch)
}

// ResolveInstalledVersion dopasowuje żądaną wersję Node.js do zainstalowanych.
//
// Zwraca:
//   - znaleziona wersja
//   - true jeśli znaleziono
func (p Provider) ResolveInstalledVersion(requestedVersion string, installedVersions []string) (string, bool) {
	return noderemote.ResolveInstalledVersion(requestedVersion, installedVersions)
}

// ResolveInstalledVersionWithMetadata dopasowuje lokalną wersję Node.js z użyciem metadanych LTS.
func (p Provider) ResolveInstalledVersionWithMetadata(requestedVersion string, installed []dependencies.InstalledVersion) (string, bool) {
	return noderemote.ResolveInstalledVersionWithMetadata(requestedVersion, installed)
}

// InstallMetadata zwraca dodatkowe metadane Node.js, np. kanał selektora i notatkę LTS z upstream.
func (p Provider) InstallMetadata(ctx dependencies.InstallContext, requestedVersion string) (dependencies.InstallMetadata, error) {
	channel := "manual"
	switch strings.TrimSpace(strings.ToLower(requestedVersion)) {
	case "latest":
		channel = "latest"
	case "lts":
		channel = "lts"
	case "":
		channel = "latest"
	}
	note, err := noderemote.RemoteNoteForVersion(ctx.Version, ctx.OS, ctx.Arch)
	if err != nil {
		note = fmt.Sprintf("(note unavailable: %v)", err)
	}
	return dependencies.InstallMetadata{Channel: channel, RemoteNote: note}, nil
}

// ValidateVersionRequest waliduje format żądanej wersji Node.js.
//
// Zwraca:
//   - błąd gdy format jest nieobsługiwany
func (p Provider) ValidateVersionRequest(requestedVersion string) error {
	return noderemote.ValidateRequest(requestedVersion)
}

// RemoteVersions pobiera zdalną listę wersji Node.js.
//
// Zwraca:
//   - lista dostępnych wersji
//   - błąd gdy nie można pobrać danych
func (p Provider) RemoteVersions(ctx dependencies.InstallContext, selector string) ([]dependencies.RemoteVersion, error) {
	return noderemote.RemoteVersions(selector, ctx.OS, ctx.Arch)
}

func (p Provider) downloadSpec(ctx dependencies.InstallContext, version string) download.DownloadSpec {
	return nodedownload.Spec(ctx.OS, ctx.Arch, version)
}
