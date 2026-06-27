package environment

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tvm/internal/config"
	"tvm/internal/dependencies"
	"tvm/internal/registry"
	"tvm/internal/spec"
	"tvm/internal/store"
)

func writeTestInstallMetadata(t *testing.T, installDir string, toolName string, version string, channel string, note string) {
	t.Helper()
	if err := dependencies.WriteInstallMetadata(installDir, dependencies.InstallMetadata{
		ToolName:         toolName,
		RequestedVersion: version,
		ResolvedVersion:  version,
		Channel:          channel,
		RemoteNote:       note,
	}); err != nil {
		t.Fatalf("WriteInstallMetadata() returned error: %v", err)
	}
}

func TestCleanActivationPathEntriesDeduplicatesAndCleans(t *testing.T) {
	got := cleanActivationPathEntries([]string{"/a/b", "/a/./b", "/a/b/../c", ""})
	want := []string{"/a/b", "/a/c"}
	if len(got) != len(want) {
		t.Fatalf("cleanActivationPathEntries() = %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("cleanActivationPathEntries() = %#v, want %#v", got, want)
		}
	}
}

func TestBuildActivationSetsToolEnvTechnicalEnvAndActiveTools(t *testing.T) {
	t.Setenv("TVM_HOME", "")
	home := t.TempDir()
	st := store.New(home, "")
	cfg := config.New()
	cfg.Env["APP_ENV"] = "local"

	for _, tool := range []struct {
		name    string
		version string
	}{
		{"java", "21"},
		{"node", "20"},
	} {
		dir := st.InstallDir(tool.name, tool.version)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		writeTestInstallMetadata(t, dir, tool.name, tool.version, "manual", "")
	}

	activation, err := BuildActivation(cfg, "cli", "/project", st, []spec.ToolSpec{
		{Name: "java", Version: "21"},
		{Name: "node", Version: "20"},
	}, registry.DefaultRegistry())
	if err != nil {
		t.Fatalf("BuildActivation() returned error: %v", err)
	}

	if activation.Env["JAVA_HOME"] != st.InstallDir("java", "21") {
		t.Fatalf("JAVA_HOME = %q, want java 21 install dir", activation.Env["JAVA_HOME"])
	}
	if activation.Env["APP_ENV"] != "local" {
		t.Fatalf("APP_ENV = %q, want local", activation.Env["APP_ENV"])
	}
	if activation.Env[ActiveToolsEnv] != "java@21;node@20" {
		t.Fatalf("%s = %q, want java@21;node@20", ActiveToolsEnv, activation.Env[ActiveToolsEnv])
	}
	if activation.Env["TVM_HOME"] != st.Root || activation.Env["TVM_PROJECT"] != "/project" || activation.Env["TVM_SOURCE"] != "cli" {
		t.Fatalf("technical env = %#v, want TVM_HOME/PROJECT/SOURCE", activation.Env)
	}
}

func TestBuildActivationErrorsForMissingInstalls(t *testing.T) {
	t.Setenv("TVM_HOME", "")
	home := t.TempDir()
	st := store.New(home, "")
	_, err := BuildActivation(config.New(), "cli", "/project", st, []spec.ToolSpec{
		{Name: "java", Version: "21"},
	}, registry.DefaultRegistry())
	if err == nil {
		t.Fatalf("BuildActivation() expected error for missing install")
	}
	if !strings.Contains(err.Error(), "java@21 is not installed") {
		t.Fatalf("BuildActivation() error = %v, want 'is not installed'", err)
	}
}

func TestBuildActivationUsesInstalledVersionSelector(t *testing.T) {
	t.Setenv("TVM_HOME", "")
	home := t.TempDir()
	st := store.New(home, "")
	installDir := st.InstallDir("node", "20.20.1")
	if err := os.MkdirAll(filepath.Join(installDir, "bin"), 0o755); err != nil {
		t.Fatalf("MkdirAll() returned error: %v", err)
	}
	writeTestInstallMetadata(t, installDir, "node", "20.20.1", "manual", "")

	activation, err := BuildActivation(config.New(), "cli", "/project", st, []spec.ToolSpec{
		{Name: "node", Version: "20"},
	}, registry.DefaultRegistry())
	if err != nil {
		t.Fatalf("BuildActivation() returned error: %v", err)
	}

	if got := activation.PathEntries; len(got) != 3 || got[0] != filepath.Join(installDir, "bin") || got[1] != filepath.Join(installDir, "pnpm-home", "bin") || got[2] != filepath.Join(installDir, "pnpm-home") {
		t.Fatalf("PathEntries = %#v, want resolved node bin", got)
	}
	if activation.Env[ActiveToolsEnv] != "node@20.20.1" {
		t.Fatalf("%s = %q, want resolved active tool", ActiveToolsEnv, activation.Env[ActiveToolsEnv])
	}
	if activation.Env["COREPACK_HOME"] != filepath.Join(installDir, "corepack") {
		t.Fatalf("COREPACK_HOME = %q, want node-local corepack home", activation.Env["COREPACK_HOME"])
	}
	if activation.Env["NPM_CONFIG_PREFIX"] != installDir {
		t.Fatalf("NPM_CONFIG_PREFIX = %q, want resolved node install dir", activation.Env["NPM_CONFIG_PREFIX"])
	}
	if activation.Env["PNPM_HOME"] != filepath.Join(installDir, "pnpm-home") {
		t.Fatalf("PNPM_HOME = %q, want node-local pnpm home", activation.Env["PNPM_HOME"])
	}
}

func TestBuildActivationUsesNodeLTSChannelMetadata(t *testing.T) {
	t.Setenv("TVM_HOME", "")
	t.Setenv("PREFIX", "")
	t.Setenv("NPM_CONFIG_PREFIX", "")
	home := t.TempDir()
	st := store.New(home, "")
	ltsInstallDir := st.InstallDir("node", "20.20.1")
	currentInstallDir := st.InstallDir("node", "23.5.0")
	for _, dir := range []string{filepath.Join(ltsInstallDir, "bin"), filepath.Join(currentInstallDir, "bin")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("MkdirAll() returned error: %v", err)
		}
	}
	writeTestInstallMetadata(t, ltsInstallDir, "node", "20.20.1", "lts", "lts/iron")
	writeTestInstallMetadata(t, currentInstallDir, "node", "23.5.0", "manual", "")

	activation, err := BuildActivation(config.New(), "cli", "/project", st, []spec.ToolSpec{
		{Name: "node", Version: "lts"},
	}, registry.DefaultRegistry())
	if err != nil {
		t.Fatalf("BuildActivation() returned error: %v", err)
	}

	if got := activation.PathEntries; len(got) == 0 || got[0] != filepath.Join(ltsInstallDir, "bin") {
		t.Fatalf("PathEntries = %#v, want node LTS bin first", got)
	}
	if activation.Env[ActiveToolsEnv] != "node@20.20.1" {
		t.Fatalf("%s = %q, want resolved LTS active tool", ActiveToolsEnv, activation.Env[ActiveToolsEnv])
	}
	if strings.Join(activation.Warnings, "\n") != "" {
		t.Fatalf("Warnings = %#v, want no missing-install warning for local LTS", activation.Warnings)
	}
}

func TestBuildActivationRejectsNodeLTSWhenNoLTSMetadata(t *testing.T) {
	t.Setenv("TVM_HOME", "")
	t.Setenv("PREFIX", "")
	t.Setenv("NPM_CONFIG_PREFIX", "")
	home := t.TempDir()
	st := store.New(home, "")
	for _, version := range []string{"20.20.1", "23.5.0"} {
		installDir := st.InstallDir("node", version)
		if err := os.MkdirAll(filepath.Join(installDir, "bin"), 0o755); err != nil {
			t.Fatalf("MkdirAll() returned error: %v", err)
		}
		note := ""
		if version == "20.20.1" {
			note = "lts/iron"
		}
		writeTestInstallMetadata(t, installDir, "node", version, "manual", note)
	}

	_, err := BuildActivation(config.New(), "cli", "/project", st, []spec.ToolSpec{
		{Name: "node", Version: "lts"},
	}, registry.DefaultRegistry())
	if err == nil {
		t.Fatalf("BuildActivation() expected error for node@lts without LTS metadata")
	}
	if !strings.Contains(err.Error(), "node@lts is not installed") {
		t.Fatalf("BuildActivation() error = %v, want 'node@lts is not installed'", err)
	}
}

func TestBuildActivationWarnsForNPMPrefixConflicts(t *testing.T) {
	t.Setenv("TVM_HOME", "")
	home := t.TempDir()
	project := t.TempDir()
	st := store.New(home, "")
	installDir := st.InstallDir("node", "20.20.1")
	if err := os.MkdirAll(filepath.Join(installDir, "bin"), 0o755); err != nil {
		t.Fatalf("MkdirAll() returned error: %v", err)
	}
	writeTestInstallMetadata(t, installDir, "node", "20.20.1", "manual", "")
	if err := os.WriteFile(filepath.Join(home, ".npmrc"), []byte("prefix=/usr/local\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(.npmrc) returned error: %v", err)
	}
	t.Setenv("NPM_CONFIG_PREFIX", "/usr/local")

	activation, err := BuildActivation(config.New(), "cli", project, st, []spec.ToolSpec{
		{Name: "node", Version: "20"},
	}, registry.DefaultRegistry())
	if err != nil {
		t.Fatalf("BuildActivation() returned error: %v", err)
	}

	joined := strings.Join(activation.Warnings, "\n")
	for _, want := range []string{"NPM_CONFIG_PREFIX=/usr/local", ".npmrc contains prefix/globalconfig"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("Warnings = %#v, want %q", activation.Warnings, want)
		}
	}
}

func TestBuildActivationSkipsNonWarningProvider(t *testing.T) {
	t.Setenv("TVM_HOME", "")
	home := t.TempDir()
	st := store.New(home, "")

	r := dependencies.NewRegistry()
	r.Register(nonWarningProvider{name: "custom"})

	_, err := BuildActivation(config.New(), "cli", "/project", st, []spec.ToolSpec{
		{Name: "custom", Version: "1.0"},
	}, r)
	if err == nil {
		t.Fatalf("BuildActivation() expected error for missing install")
	}
	if !strings.Contains(err.Error(), "custom@1.0 is not installed") {
		t.Fatalf("BuildActivation() error = %v, want 'is not installed'", err)
	}
}

type nonWarningProvider struct {
	name string
}

func (p nonWarningProvider) Name() string { return p.name }

func (nonWarningProvider) BinDirs(string) []string { return nil }

func (nonWarningProvider) Env(string) map[string]string { return nil }

func (nonWarningProvider) Install(dependencies.InstallContext) error { return nil }

func (nonWarningProvider) Plan(dependencies.InstallContext) []string { return nil }

func TestBuildActivationRejectsUnsupportedProviderSelectors(t *testing.T) {
	t.Setenv("TVM_HOME", "")
	home := t.TempDir()
	st := store.New(home, "")

	_, err := BuildActivation(config.New(), "cli", "/project", st, []spec.ToolSpec{
		{Name: "maven", Version: "lts"},
	}, registry.DefaultRegistry())
	if err == nil {
		t.Fatalf("BuildActivation() expected error for unsupported selector")
	}
	if !strings.Contains(err.Error(), "unsupported maven selector") {
		t.Fatalf("BuildActivation() error = %v, want 'unsupported maven selector'", err)
	}
}
