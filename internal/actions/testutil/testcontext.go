package testutil

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"tvm/internal/core"
	"tvm/internal/dependencies"
	"tvm/internal/registry"
	"tvm/internal/store"
)

// TestContext tworzy tymczasowy kontekst testowy z izolowanymi katalogami.
//
// Parametry:
//   - t: instancja testing.T
//
// Zwraca:
//   - core.Context gotowy do użycia w testach
func TestContext(t *testing.T) core.Context {
	t.Helper()
	home := t.TempDir()
	cwd := t.TempDir()
	t.Setenv("TVM_HOME", "")
	return core.Context{
		CWD:      cwd,
		Home:     home,
		Store:    store.New(home, ""),
		Registry: registry.DefaultRegistry(),
	}
}

// MkdirAll tworzy katalogi i kończy test błędem w przypadku niepowodzenia.
//
// Parametry:
//   - t: instancja testing.T
//   - paths: ścieżki do utworzenia
func MkdirAll(t *testing.T, paths ...string) {
	t.Helper()
	for _, path := range paths {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatalf("MkdirAll(%q): %v", path, err)
		}
	}
}

func InstallVersion(t *testing.T, ctx core.Context, toolName string, version string) string {
	t.Helper()
	installDir := InstallDir(ctx, toolName, version)
	MkdirAll(t, installDir)
	if err := dependencies.WriteInstallMetadata(installDir, dependencies.InstallMetadata{
		ToolName:         toolName,
		RequestedVersion: version,
		ResolvedVersion:  version,
		InstalledAt:      time.Now(),
		Channel:          "manual",
	}); err != nil {
		t.Fatalf("WriteInstallMetadata(%q): %v", installDir, err)
	}
	return installDir
}

// InstallDir zwraca ścieżkę do katalogu instalacji narzędzia.
//
// Parametry:
//   - ctx: kontekst
//   - toolName: nazwa narzędzia
//   - version: wersja
//
// Zwraca:
//   - pełna ścieżka do katalogu instalacji
func InstallDir(ctx core.Context, toolName, version string) string {
	return filepath.Join(ctx.Store.Root, "installs", toolName, version)
}

// AddDefaultProvider to testowy provider dodający domyślną wersję narzędzia.
type AddDefaultProvider struct {
	// ToolName - nazwa narzędzia
	ToolName string
	// Resolved - rozwiązana wersja
	Resolved string
	// Err - błąd do zwrócenia przez ResolveVersion
	Err error
}

func (p AddDefaultProvider) Name() string { return p.ToolName }

func (AddDefaultProvider) BinDirs(string) []string { return nil }

func (AddDefaultProvider) Env(string) map[string]string { return nil }

func (AddDefaultProvider) Install(dependencies.InstallContext) error { return nil }

func (AddDefaultProvider) Plan(dependencies.InstallContext) []string { return nil }

func (p AddDefaultProvider) ResolveVersion(ctx dependencies.InstallContext) (string, error) {
	if p.Err != nil {
		return "", p.Err
	}
	if p.Resolved != "" {
		return p.Resolved, nil
	}
	return ctx.Version, nil
}

// NonResolving to testowy provider, który nie obsługuje rozwiązywania wersji.
type NonResolving struct {
	// ToolName - nazwa narzędzia
	ToolName string
}

func (p NonResolving) Name() string { return p.ToolName }

func (NonResolving) BinDirs(string) []string { return nil }

func (NonResolving) Env(string) map[string]string { return nil }

func (NonResolving) Install(dependencies.InstallContext) error { return nil }

func (NonResolving) Plan(dependencies.InstallContext) []string { return nil }

// InstallProvider to testowy provider obsługujący instalację.
type InstallProvider struct {
	// ToolName - nazwa narzędzia (domyślnie "fake")
	ToolName string
}

func (p InstallProvider) Name() string {
	if p.ToolName == "" {
		return "fake"
	}
	return p.ToolName
}

func (InstallProvider) BinDirs(installDir string) []string {
	return []string{filepath.Join(installDir, "bin")}
}

func (InstallProvider) Env(string) map[string]string { return nil }

func (InstallProvider) Plan(ctx dependencies.InstallContext) []string {
	return []string{"source: test", "target: " + ctx.InstallDir}
}

func (InstallProvider) Install(ctx dependencies.InstallContext) error {
	if err := os.MkdirAll(ctx.InstallDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(ctx.InstallDir, "installed.txt"), []byte(ctx.ToolName+"@"+ctx.Version), 0o644)
}

// ResolvingInstallProvider to testowy provider obsługujący rozwiązywanie wersji.
type ResolvingInstallProvider struct {
	InstallProvider
}

func (ResolvingInstallProvider) ResolveVersion(dependencies.InstallContext) (string, error) {
	return "20.20.1", nil
}

// FailingResolverProvider to testowy provider, którego rozwiązywanie wersji zawsze kończy się błędem.
type FailingResolverProvider struct {
	InstallProvider
}

func (FailingResolverProvider) ResolveVersion(dependencies.InstallContext) (string, error) {
	return "", errors.New("resolver failed")
}

// FailingInstallProvider to testowy provider, którego instalacja zawsze kończy się błędem.
type FailingInstallProvider struct {
	InstallProvider
}

func (FailingInstallProvider) Install(dependencies.InstallContext) error {
	return errors.New("install failed")
}

// RemoteProvider to testowy provider obsługujący listowanie zdalnych wersji.
type RemoteProvider struct{}

func (RemoteProvider) Name() string { return "fake" }

func (RemoteProvider) BinDirs(string) []string { return nil }

func (RemoteProvider) Env(string) map[string]string { return nil }

func (RemoteProvider) Plan(dependencies.InstallContext) []string { return nil }

func (RemoteProvider) Install(dependencies.InstallContext) error { return nil }

func (RemoteProvider) RemoteVersions(dependencies.InstallContext, string) ([]dependencies.RemoteVersion, error) {
	return []dependencies.RemoteVersion{
		{Version: "1.2.0", Note: "current"},
		{Version: "1.1.0"},
	}, nil
}

// FailingRemoteProvider to testowy provider, którego listowanie zdalne zawsze kończy się błędem.
type FailingRemoteProvider struct {
	RemoteProvider
}

func (FailingRemoteProvider) RemoteVersions(dependencies.InstallContext, string) ([]dependencies.RemoteVersion, error) {
	return nil, errors.New("remote failed")
}
