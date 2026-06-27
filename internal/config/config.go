package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"tvm/internal/dependencies"
	"tvm/internal/spec"
)

// LocalFileName to nazwa lokalnego pliku konfiguracyjnego projektu (tvm.toml).
const LocalFileName = "tvm.toml"

// DefaultFileName to nazwa domyślnego pliku konfiguracyjnego użytkownika w katalogu ~/.tvm.
const DefaultFileName = "config.toml"

// Config przechowuje konfigurację narzędzi, ustawień (np. store_dir) i zmiennych środowiskowych.
type Config struct {
	// Settings zawiera opcje konfiguracyjne (np. store_dir).
	Settings map[string]string
	// Tools to mapa narzędzi w formacie nazwa → wersja.
	Tools map[string]string
	// Env to dodatkowe zmienne środowiskowe do ustawienia podczas aktywacji.
	Env map[string]string
}

// ActivationRequest zawiera parametry żądania aktywacji środowiska.
type ActivationRequest struct {
	// Specs to lista narzędzi podana w linii poleceń.
	Specs []spec.ToolSpec
	// EmptySelection oznacza, że użytkownik jawnie wybrał "none".
	EmptySelection bool
	// DefaultOnly oznacza, że należy użyć tylko domyślnego configu, bez lokalnego tvm.toml.
	DefaultOnly bool
	// ConfigPath to jawna ścieżka do pliku konfiguracyjnego podana przez --config.
	ConfigPath string
}

// New tworzy nową, pustą konfigurację Config z zainicjowanymi mapami Settings, Tools i Env.
//
// Zwraca:
//   - Config z pustymi mapami
func New() Config {
	return Config{
		Settings: map[string]string{},
		Tools:    map[string]string{},
		Env:      map[string]string{},
	}
}

// Load wczytuje plik w formacie TOML ze ścieżki path i zwraca sparsowaną konfigurację Config.
//
// Parametry:
//   - path: ścieżka do pliku konfiguracyjnego
//
// Zwraca:
//   - sparsowana konfiguracja Config
//   - błąd gdy plik nie istnieje lub parsowanie się nie powiodło
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	return ParseConfig(string(data))
}

// Save zapisuje konfigurację Config do pliku w formacie TOML, tworząc katalogi nadrzędne, jeśli nie istnieją.
//
// Parametry:
//   - path: ścieżka docelowa
//   - cfg: konfiguracja do zapisania
//
// Zwraca:
//   - błąd gdy zapis się nie powiódł
func Save(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(FormatConfig(cfg)), 0o644)
}

// MergeTools scala podaną mapę wersji narzędzi z istniejącą konfiguracją.
// Inicjalizuje puste mapy w cfg, jeśli nie były zainicjowane. Nazwy narzędzi są konwertowane na małe litery.
//
// Parametry:
//   - dst: docelowa konfiguracja
//   - toolVersions: mapa nazwa→wersja do scalenia
//
// Zwraca:
//   - zmodyfikowana konfiguracja dst
func MergeTools(dst Config, toolVersions map[string]string) Config {
	if dst.Settings == nil {
		dst.Settings = map[string]string{}
	}
	if dst.Tools == nil {
		dst.Tools = map[string]string{}
	}
	if dst.Env == nil {
		dst.Env = map[string]string{}
	}
	for name, version := range toolVersions {
		dst.Tools[strings.ToLower(name)] = version
	}
	return dst
}

// ResolveActivationConfig rozpoznaje konfigurację i listę narzędzi do aktywacji na podstawie żądania ActivationRequest.
// Kolejność rozpoznawania: argumenty CLI → wskazana ścieżka → lokalny tvm.toml → domyślny config.
//
// Parametry:
//   - cwd: bieżący katalog roboczy
//   - home: katalog domowy użytkownika
//   - registry: rejestr dostawców
//   - req: parametry żądania aktywacji
//
// Zwraca:
//   - konfiguracja
//   - źródło
//   - katalog projektu
//   - lista specyfikacji
//   - flaga czy cokolwiek do aktywacji
//   - błąd
func ResolveActivationConfig(cwd string, home string, registry *dependencies.Registry, req ActivationRequest) (Config, string, string, []spec.ToolSpec, bool, error) {
	if req.EmptySelection {
		return New(), "cli", cwd, nil, true, nil
	}
	if len(req.Specs) > 0 {
		cfg := New()
		return cfg, "cli", cwd, req.Specs, true, nil
	}

	if req.ConfigPath != "" {
		path, err := ResolveConfigPath(cwd, req.ConfigPath)
		if err != nil {
			return Config{}, "", "", nil, false, err
		}
		if !Exists(path) {
			return Config{}, "", "", nil, false, fmt.Errorf("config not found: %s", path)
		}
		cfg, err := Load(path)
		if err != nil {
			return Config{}, "", "", nil, false, err
		}
		if err := ValidateConfig(registry, path, cfg); err != nil {
			return Config{}, "", "", nil, false, err
		}
		projectDir := filepath.Dir(path)
		if !hasActivationContent(cfg) {
			return cfg, path, projectDir, nil, false, nil
		}
		return cfg, path, projectDir, spec.FromToolsMap(cfg.Tools), true, nil
	}

	if !req.DefaultOnly {
		localPath := LocalPath(cwd)
		if Exists(localPath) {
			cfg, err := Load(localPath)
			if err != nil {
				return Config{}, "", "", nil, false, err
			}
			if err := ValidateConfig(registry, localPath, cfg); err != nil {
				return Config{}, "", "", nil, false, err
			}
			if !hasActivationContent(cfg) {
				return cfg, localPath, cwd, nil, false, nil
			}
			return cfg, localPath, cwd, spec.FromToolsMap(cfg.Tools), true, nil
		}
	}

	defaultPath := DefaultPath(home)
	if Exists(defaultPath) {
		cfg, err := Load(defaultPath)
		if err != nil {
			return Config{}, "", "", nil, false, err
		}
		if err := ValidateConfig(registry, defaultPath, cfg); err != nil {
			return Config{}, "", "", nil, false, err
		}
		if !hasActivationContent(cfg) {
			return cfg, defaultPath, cwd, nil, false, nil
		}
		return cfg, defaultPath, cwd, spec.FromToolsMap(cfg.Tools), true, nil
	}

	return Config{}, "", "", nil, false, nil
}

// ValidateConfig waliduje konfigurację narzędzi pod kątem obsługiwanych nazw i prawidłowych wersji.
// Sprawdza, czy każde narzędzie istnieje w rejestrze i czy jego wersja spełnia wymagania dostawcy.
//
// Parametry:
//   - registry: rejestr dostawców
//   - path: ścieżka pliku konfiguracyjnego (używana w komunikatach błędów)
//   - cfg: konfiguracja do walidacji
//
// Zwraca:
//   - błąd gdy znaleziono nieobsługiwane narzędzie lub nieprawidłową wersję
func ValidateConfig(registry *dependencies.Registry, path string, cfg Config) error {
	if value := cfg.Settings["store_dir"]; value != "" {
		if err := ValidateStoreDir(value); err != nil {
			return fmt.Errorf("tvm: %s: %w", path, err)
		}
	}
	for key := range cfg.Env {
		if err := ValidateEnvKey(key); err != nil {
			return fmt.Errorf("tvm: %s: %w", path, err)
		}
	}
	for toolName, version := range cfg.Tools {
		version = strings.TrimSpace(version)
		if version == "" {
			return fmt.Errorf("tvm: %s: empty version for tool %q", path, toolName)
		}
		if strings.EqualFold(version, "none") {
			return fmt.Errorf("tvm: %s: invalid version \"none\" for tool %q; remove the entry or use tvm add/default %s@none", path, toolName, toolName)
		}
		provider, ok := registry.Get(toolName)
		if !ok {
			return fmt.Errorf("tvm: %s: unsupported tool %q", path, toolName)
		}
		if validator, ok := provider.(dependencies.VersionRequestValidator); ok {
			if err := validator.ValidateVersionRequest(version); err != nil {
				return fmt.Errorf("tvm: %s: %w", path, err)
			}
		}
	}
	return nil
}

func hasActivationContent(cfg Config) bool {
	for _, version := range cfg.Tools {
		if strings.TrimSpace(version) != "" {
			return true
		}
	}
	for _, value := range cfg.Env {
		if strings.TrimSpace(value) != "" {
			return true
		}
	}
	return false
}
