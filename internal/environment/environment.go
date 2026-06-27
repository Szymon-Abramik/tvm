package environment

import (
	"fmt"
	"os"
	"sort"

	"tvm/internal/config"
	"tvm/internal/dependencies"
	"tvm/internal/download"
	"tvm/internal/spec"
	"tvm/internal/store"
)



// Activation opisuje neutralny względem powłoki zestaw zmian środowiska (zmienne, PATH, ostrzeżenia) do zastosowania podczas aktywacji.
type Activation struct {
	// Source to źródło aktywacji (np. "cli", "local", "default").
	Source string
	// ProjectDir to katalog projektu używany do rozwiązywania względnych ścieżek.
	ProjectDir string
	// PathEntries to wpisy PATH do dodania na początku zmiennej PATH.
	PathEntries []string
	// Env to zmienne środowiskowe do ustawienia.
	Env map[string]string
	// EnvKeys to posortowana lista kluczy Env, używana do generowania skryptów aktywacyjnych.
	EnvKeys []string
	// Warnings to ostrzeżenia dla użytkownika (np. o konflikcie zmiennych).
	Warnings []string
	// ToolVersions to lista narzędzi z rozwiązanymi wersjami.
	ToolVersions []spec.ToolSpec
}

// BuildActivation buduje strukturę Activation na podstawie konfiguracji, listy narzędzi i rejestru dostawców.
// Rozwiązuje wersje, zbiera wpisy PATH, zmienne środowiskowe i ostrzeżenia od każdego dostawcy.
//
// Parametry:
//   - cfg: konfiguracja
//   - source: źródło aktywacji
//   - projectDir: katalog projektu
//   - st: magazyn instalacji
//   - specs: lista specyfikacji
//   - registry: rejestr dostawców
//
// Zwraca:
//   - wypełniona struktura Activation
//   - błąd gdy nie można jednoznacznie odczytać zainstalowanych wersji
func BuildActivation(cfg config.Config, source string, projectDir string, st store.Store, specs []spec.ToolSpec, registry *dependencies.Registry) (Activation, error) {
	envValues := map[string]string{}
	pathEntries := []string{}
	warnings := []string{}
	envKeysSet := map[string]bool{}
	resolvedSpecs := make([]spec.ToolSpec, 0, len(specs))

	for _, s := range specs {
		provider, ok := registry.Get(s.Name)
		if !ok {
			return Activation{}, fmt.Errorf("unsupported tool %q", s.Name)
		}
		if validator, ok := provider.(dependencies.VersionRequestValidator); ok {
			if err := validator.ValidateVersionRequest(s.Version); err != nil {
				return Activation{}, err
			}
		}
		version := s.Version
		installed, err := installedVersions(st, s.Name)
		if err != nil {
			return Activation{}, err
		}
		if resolver, ok := provider.(dependencies.InstalledVersionMetadataResolver); ok {
			if resolved, found := resolver.ResolveInstalledVersionWithMetadata(s.Version, installed); found {
				version = resolved
			}
		} else if resolver, ok := provider.(dependencies.InstalledVersionResolver); ok {
			if resolved, found := resolver.ResolveInstalledVersion(s.Version, installedVersionNames(installed)); found {
				version = resolved
			}
		}
		installDir := st.InstallDir(s.Name, version)
		if !download.Installed(installDir) {
			return Activation{}, fmt.Errorf("%s@%s is not installed\n\trun: tvm install %s@%s", s.Name, version, s.Name, s.Version)
		}
		if w, ok := provider.(dependencies.EnvWarningProvider); ok {
			warnings = append(warnings, w.EnvWarnings(st.Home, projectDir, st.Root, installDir)...)
		}
		pathEntries = append(pathEntries, provider.BinDirs(installDir)...)
		for key, value := range provider.Env(installDir) {
			envValues[key] = value
			envKeysSet[key] = true
		}
		s.Version = version
		resolvedSpecs = append(resolvedSpecs, s)
	}

	for key, value := range cfg.Env {
		envValues[key] = value
		envKeysSet[key] = true
	}

	envValues["TVM_HOME"] = st.Root
	envValues["TVM_PROJECT"] = projectDir
	envValues["TVM_SOURCE"] = source
	envValues["TVM_ACTIVE"] = "1"
	envValues[ActiveToolsEnv] = EncodeActiveTools(resolvedSpecs)
	for _, key := range []string{"TVM_HOME", "TVM_PROJECT", "TVM_SOURCE", "TVM_ACTIVE", ActiveToolsEnv} {
		envKeysSet[key] = true
	}

	envKeys := make([]string, 0, len(envKeysSet))
	for key := range envKeysSet {
		envKeys = append(envKeys, key)
	}
	sort.Strings(envKeys)

	return Activation{
		Source:       source,
		ProjectDir:   projectDir,
		PathEntries:  cleanActivationPathEntries(pathEntries),
		Env:          envValues,
		EnvKeys:      envKeys,
		Warnings:     warnings,
		ToolVersions: resolvedSpecs,
	}, nil
}

func installedVersions(st store.Store, toolName string) ([]dependencies.InstalledVersion, error) {
	root := st.InstallDir(toolName, "")
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	versions := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			versions = append(versions, entry.Name())
		}
	}
	return dependencies.InstalledVersionsFromDirs(root, toolName, versions)
}

func installedVersionNames(installed []dependencies.InstalledVersion) []string {
	versions := make([]string, 0, len(installed))
	for _, item := range installed {
		versions = append(versions, item.Version)
	}
	return versions
}
