package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tvm/internal/dependencies"
	"tvm/internal/registry"
	"tvm/internal/spec"
)

func defaultTestRegistry() *dependencies.Registry {
	return registry.DefaultRegistry()
}

func TestLoadParsesSupportedSectionsCommentsAndQuotedValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tvm.toml")
	input := `[settings]
store_dir = ".store" # comment

[tools]
Java = "21"
node = '20'

[env]
APP_ENV = "local # not comment"
QUOTE = "say \"hi\""
`
	if err := osWriteFile(path, []byte(input)); err != nil {
		t.Fatalf("write config: %v", err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if cfg.Settings["store_dir"] != ".store" {
		t.Fatalf("store_dir = %q, want .store", cfg.Settings["store_dir"])
	}
	if cfg.Tools["java"] != "21" || cfg.Tools["node"] != "20" {
		t.Fatalf("tools = %#v, want java/node versions", cfg.Tools)
	}
	if cfg.Env["APP_ENV"] != "local # not comment" {
		t.Fatalf("APP_ENV = %q, want quoted hash preserved", cfg.Env["APP_ENV"])
	}
	if cfg.Env["QUOTE"] != `say "hi"` {
		t.Fatalf("QUOTE = %q, want decoded quote", cfg.Env["QUOTE"])
	}
}

func TestSaveWritesStableQuotedConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tvm.toml")
	cfg := New()
	cfg.Settings["store_dir"] = ".store"
	cfg.Tools["node"] = "20"
	cfg.Tools["java"] = "21"
	cfg.Env["QUOTE"] = `say "hi"`

	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save() returned error: %v", err)
	}
	content, err := osReadFile(path)
	if err != nil {
		t.Fatalf("read saved config: %v", err)
	}
	wantParts := []string{
		"[settings]\nstore_dir = \".store\"",
		"[tools]\njava = \"21\"\nnode = \"20\"",
		"[env]\nQUOTE = \"say \\\"hi\\\"\"",
	}
	for _, part := range wantParts {
		if !strings.Contains(string(content), part) {
			t.Fatalf("saved config = %q, missing %q", string(content), part)
		}
	}
}

func TestLoadRejectsUnknownSection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tvm.toml")
	if err := osWriteFile(path, []byte("[unknown]\na = \"b\"\n")); err != nil {
		t.Fatalf("write config: %v", err)
	}
	_, err := Load(path)
	if err == nil {
		t.Fatal("Load() succeeded for unknown section")
	}
	if !strings.Contains(err.Error(), "unknown section") {
		t.Fatalf("error = %q, want unknown section", err.Error())
	}
}

func TestLoadRejectsDuplicateSection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tvm.toml")
	if err := osWriteFile(path, []byte("[tools]\njava = \"21\"\n\n[tools]\nnode = \"24\"\n")); err != nil {
		t.Fatalf("write config: %v", err)
	}
	_, err := Load(path)
	if err == nil {
		t.Fatal("Load() succeeded for duplicate section")
	}
	if !strings.Contains(err.Error(), "duplicate [tools] section") {
		t.Fatalf("error = %q, want duplicate section", err.Error())
	}
}

func TestLoadRejectsDuplicateKeysInSameSection(t *testing.T) {
	tests := map[string]string{
		"settings": "[settings]\nstore_dir = \".a\"\nstore_dir = \".b\"\n",
		"tools":    "[tools]\njava = \"21\"\nJava = \"25\"\n",
		"env":      "[env]\nAPP_ENV = \"local\"\nAPP_ENV = \"prod\"\n",
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "tvm.toml")
			if err := osWriteFile(path, []byte(input)); err != nil {
				t.Fatalf("write config: %v", err)
			}
			_, err := Load(path)
			if err == nil {
				t.Fatal("Load() succeeded for duplicate key")
			}
			if !strings.Contains(err.Error(), "duplicate key") {
				t.Fatalf("error = %q, want duplicate key", err.Error())
			}
		})
	}
}

func TestLoadAllowsSameKeyNameInDifferentSections(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tvm.toml")
	input := "[tools]\njava = \"21\"\n\n[env]\njava = \"custom\"\n"
	if err := osWriteFile(path, []byte(input)); err != nil {
		t.Fatalf("write config: %v", err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if cfg.Tools["java"] != "21" || cfg.Env["java"] != "custom" {
		t.Fatalf("cfg = %#v, want same key allowed across sections", cfg)
	}
}

func TestLoadRejectsInvalidKeysAndSettings(t *testing.T) {
	tests := map[string]string{
		"empty-key":       "[tools]\n = \"21\"\n",
		"unknown-setting": "[settings]\nglobal_dir = \".old\"\n",
		"invalid-tool":    "[tools]\n\"bad tool\" = \"21\"\n",
		"missing-section": "java = \"21\"\n",
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "tvm.toml")
			if err := osWriteFile(path, []byte(input)); err != nil {
				t.Fatalf("write config: %v", err)
			}
			_, err := Load(path)
			if err == nil {
				t.Fatal("Load() succeeded for invalid config")
			}
		})
	}
}

func TestConfigRejectsInvalidEnvKeys(t *testing.T) {
	tests := []string{
		"[env]\nBAD-NAME = \"x\"\n",
		"[env]\nBAD NAME = \"x\"\n",
		"[env]\nBAD;touch = \"x\"\n",
		"[env]\nBAD$NAME = \"x\"\n",
		"[env]\n1BAD = \"x\"\n",
	}
	for _, input := range tests {
		t.Run(strings.Split(strings.TrimSpace(input), "\n")[1], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "tvm.toml")
			if err := os.WriteFile(path, []byte(input), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(path); err == nil {
				t.Fatalf("Load() accepted invalid env key in:\n%s", input)
			}
		})
	}
}

func TestConfigAcceptsValidEnvKeys(t *testing.T) {
	input := "[env]\nMY_VAR = \"x\"\n_NODE_OPTIONS = \"y\"\nJAVA_TOOL_OPTIONS = \"z\"\n"
	path := filepath.Join(t.TempDir(), "tvm.toml")
	if err := os.WriteFile(path, []byte(input), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err != nil {
		t.Fatalf("Load() returned error for valid env keys: %v", err)
	}
}

func TestConfigRejectsManagedEnvOverrides(t *testing.T) {
	for _, key := range []string{
		"PATH",
		"TVM_ACTIVE",
		"TVM_ACTIVE_TOOLS",
		"JAVA_HOME",
		"NODE_HOME",
		"MAVEN_HOME",
		"GRADLE_HOME",
		"COREPACK_HOME",
		"NPM_CONFIG_PREFIX",
		"PNPM_HOME",
	} {
		t.Run(key, func(t *testing.T) {
			input := fmt.Sprintf("[env]\n%s = \"x\"\n", key)
			path := filepath.Join(t.TempDir(), "tvm.toml")
			if err := os.WriteFile(path, []byte(input), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(path); err == nil {
				t.Fatalf("Load() accepted managed env override %s", key)
			}
		})
	}
}

func TestValidateConfigRejectsProgrammaticInvalidEnv(t *testing.T) {
	cfg := New()
	cfg.Env["BAD-NAME"] = "x"
	if err := ValidateConfig(defaultTestRegistry(), "generated", cfg); err == nil {
		t.Fatal("ValidateConfig() accepted invalid env key")
	}
}

func TestValidateConfigRejectsUnsafeStoreDir(t *testing.T) {
	registry := dependencies.NewRegistry()
	for _, dir := range []string{"/", "~", "/usr", "/bin", "/sbin", "/etc"} {
		t.Run(dir, func(t *testing.T) {
			cfg := New()
			cfg.Settings["store_dir"] = dir
			if err := ValidateConfig(registry, "test", cfg); err == nil {
				t.Fatalf("ValidateConfig() accepted unsafe store_dir %q", dir)
			}
		})
	}
}

func TestValidateConfigRejectsUnsafeWindowsStoreDir(t *testing.T) {
	registry := dependencies.NewRegistry()
	for _, dir := range []string{`C:\`, `C:\Windows`, `C:\Program Files`} {
		t.Run(dir, func(t *testing.T) {
			cfg := New()
			cfg.Settings["store_dir"] = dir
			if err := ValidateConfig(registry, "test", cfg); err == nil {
				t.Fatalf("ValidateConfig() accepted unsafe Windows store_dir %q", dir)
			}
		})
	}
}

func TestValidateConfigAcceptsSafeStoreDir(t *testing.T) {
	registry := dependencies.NewRegistry()
	for _, dir := range []string{"./.tvm-store", "/home/user/.tvm", "/home/user/project/.tvm-store"} {
		t.Run(dir, func(t *testing.T) {
			cfg := New()
			cfg.Settings["store_dir"] = dir
			if err := ValidateConfig(registry, "test", cfg); err != nil {
				t.Fatalf("ValidateConfig() rejected safe store_dir %q: %v", dir, err)
			}
		})
	}
}

func writeConfig(path string, tools map[string]string) {
	cfg := New()
	for name, version := range tools {
		cfg.Tools[name] = version
	}
	if err := Save(path, cfg); err != nil {
		panic("Save: " + err.Error())
	}
}

func TestResolveActivationConfigUsesInlineSpecsFirst(t *testing.T) {
	home := t.TempDir()
	cwd := t.TempDir()
	registry := defaultTestRegistry()
	writeConfig(LocalPath(cwd), map[string]string{"java": "17"})

	cfg, source, projectDir, specs, ok, err := ResolveActivationConfig(cwd, home, registry, ActivationRequest{
		Specs: []spec.ToolSpec{{Name: "java", Version: "21"}},
	})
	if err != nil {
		t.Fatalf("ResolveActivationConfig() returned error: %v", err)
	}
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if source != "cli" || projectDir != cwd {
		t.Fatalf("source/project = %q/%q, want cli/%q", source, projectDir, cwd)
	}
	if len(cfg.Tools) != 0 {
		t.Fatalf("cfg.Tools = %#v, want empty inline config", cfg.Tools)
	}
	if len(specs) != 1 || specs[0].Version != "21" {
		t.Fatalf("specs = %#v, want java@21", specs)
	}
}

func TestResolveActivationConfigEmptySelectionUsesNoTools(t *testing.T) {
	home := t.TempDir()
	cwd := t.TempDir()
	registry := defaultTestRegistry()
	writeConfig(LocalPath(cwd), map[string]string{"java": "17"})
	writeConfig(DefaultPath(home), map[string]string{"node": "24"})

	cfg, source, projectDir, specs, ok, err := ResolveActivationConfig(cwd, home, registry, ActivationRequest{EmptySelection: true})
	if err != nil {
		t.Fatalf("ResolveActivationConfig() returned error: %v", err)
	}
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if source != "cli" || projectDir != cwd {
		t.Fatalf("source/project = %q/%q, want cli/%q", source, projectDir, cwd)
	}
	if len(cfg.Tools) != 0 || len(specs) != 0 {
		t.Fatalf("cfg/specs = %#v/%#v, want empty selection", cfg, specs)
	}
}

func TestResolveActivationConfigUsesExplicitConfigDirectory(t *testing.T) {
	home := t.TempDir()
	cwd := t.TempDir()
	registry := defaultTestRegistry()
	project := t.TempDir()
	writeConfig(filepath.Join(project, LocalFileName), map[string]string{"node": "20"})

	_, source, projectDir, specs, ok, err := ResolveActivationConfig(cwd, home, registry, ActivationRequest{ConfigPath: project})
	if err != nil {
		t.Fatalf("ResolveActivationConfig() returned error: %v", err)
	}
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if source != filepath.Join(project, LocalFileName) {
		t.Fatalf("source = %q, want explicit config path", source)
	}
	if projectDir != project {
		t.Fatalf("projectDir = %q, want %q", projectDir, project)
	}
	if len(specs) != 1 || specs[0].Name != "node" || specs[0].Version != "20" {
		t.Fatalf("specs = %#v, want node@20", specs)
	}
}

func TestResolveActivationConfigPrefersLocalOverDefault(t *testing.T) {
	home := t.TempDir()
	cwd := t.TempDir()
	registry := defaultTestRegistry()
	writeConfig(LocalPath(cwd), map[string]string{"java": "17"})
	writeConfig(DefaultPath(home), map[string]string{"java": "21"})

	_, source, _, specs, ok, err := ResolveActivationConfig(cwd, home, registry, ActivationRequest{})
	if err != nil {
		t.Fatalf("ResolveActivationConfig() returned error: %v", err)
	}
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if source != LocalPath(cwd) {
		t.Fatalf("source = %q, want local config", source)
	}
	if specs[0].Version != "17" {
		t.Fatalf("specs = %#v, want local java@17", specs)
	}
}

func TestResolveActivationConfigDefaultOnlySkipsLocal(t *testing.T) {
	home := t.TempDir()
	cwd := t.TempDir()
	registry := defaultTestRegistry()
	writeConfig(LocalPath(cwd), map[string]string{"java": "17"})
	writeConfig(DefaultPath(home), map[string]string{"java": "21"})

	_, source, _, specs, ok, err := ResolveActivationConfig(cwd, home, registry, ActivationRequest{DefaultOnly: true})
	if err != nil {
		t.Fatalf("ResolveActivationConfig() returned error: %v", err)
	}
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if source != DefaultPath(home) {
		t.Fatalf("source = %q, want default config", source)
	}
	if specs[0].Version != "21" {
		t.Fatalf("specs = %#v, want default java@21", specs)
	}
}

func TestResolveActivationConfigEmptyDefaultMeansNoSelection(t *testing.T) {
	home := t.TempDir()
	cwd := t.TempDir()
	registry := defaultTestRegistry()
	if err := Save(DefaultPath(home), New()); err != nil {
		t.Fatalf("Save default config: %v", err)
	}

	_, _, _, specs, ok, err := ResolveActivationConfig(cwd, home, registry, ActivationRequest{DefaultOnly: true})
	if err != nil {
		t.Fatalf("ResolveActivationConfig() returned error: %v", err)
	}
	if ok {
		t.Fatalf("ok = true, want false for empty default; specs = %#v", specs)
	}
}

func TestResolveActivationConfigEnvOnlyConfigStillActivates(t *testing.T) {
	home := t.TempDir()
	cwd := t.TempDir()
	registry := defaultTestRegistry()
	cfg := New()
	cfg.Env["APP_ENV"] = "local"
	if err := Save(DefaultPath(home), cfg); err != nil {
		t.Fatalf("Save default config: %v", err)
	}

	got, _, _, specs, ok, err := ResolveActivationConfig(cwd, home, registry, ActivationRequest{DefaultOnly: true})
	if err != nil {
		t.Fatalf("ResolveActivationConfig() returned error: %v", err)
	}
	if !ok {
		t.Fatal("ok = false, want true for env-only config")
	}
	if got.Env["APP_ENV"] != "local" || len(specs) != 0 {
		t.Fatalf("cfg/specs = %#v/%#v, want env-only activation", got, specs)
	}
}

func TestResolveActivationConfigRejectsInvalidToolConfig(t *testing.T) {
	tests := map[string]string{
		"unsupported-tool": "[tools]\npython = \"3.12\"\n",
		"empty-version":    "[tools]\njava = \"\"\n",
		"none-version":     "[tools]\njava = \"none\"\n",
		"bad-selector":     "[tools]\nmaven = \"lts\"\n",
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			cwd := t.TempDir()
			registry := defaultTestRegistry()
			path := LocalPath(cwd)
			if err := os.WriteFile(path, []byte(input), 0o644); err != nil {
				t.Fatalf("WriteFile() returned error: %v", err)
			}
			_, _, _, _, _, err := ResolveActivationConfig(cwd, home, registry, ActivationRequest{})
			if err == nil {
				t.Fatal("ResolveActivationConfig() returned nil error, want invalid config error")
			}
			if !strings.Contains(err.Error(), path) {
				t.Fatalf("error = %v, want config path", err)
			}
		})
	}
}

func TestResolveActivationConfigNoConfig(t *testing.T) {
	home := t.TempDir()
	cwd := t.TempDir()
	registry := defaultTestRegistry()
	_, _, _, _, ok, err := ResolveActivationConfig(cwd, home, registry, ActivationRequest{})
	if err != nil {
		t.Fatalf("ResolveActivationConfig() returned error: %v", err)
	}
	if ok {
		t.Fatal("ok = true, want false")
	}
}

func TestResolveConfigPathExpandsHomeRelativeAndDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cwd := t.TempDir()
	project := filepath.Join(cwd, "project")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	got, err := ResolveConfigPath(cwd, "project")
	if err != nil {
		t.Fatalf("ResolveConfigPath(relative dir): %v", err)
	}
	if got != filepath.Join(project, LocalFileName) {
		t.Fatalf("relative dir path = %q, want project tvm.toml", got)
	}

	got, err = ResolveConfigPath(cwd, "~/cfg.toml")
	if err != nil {
		t.Fatalf("ResolveConfigPath(home): %v", err)
	}
	if got != filepath.Join(home, "cfg.toml") {
		t.Fatalf("home path = %q, want %q", got, filepath.Join(home, "cfg.toml"))
	}
}
