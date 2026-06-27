package util

import (
	"fmt"
	"runtime"
	"strings"

	"tvm/internal/config"
	"tvm/internal/core"
	"tvm/internal/dependencies"
	"tvm/internal/spec"
)

// ResolveToolVersion rozwiązuje wersję narzędzia na konkretną wersję.
//
// Parametry:
//   - ctx: kontekst wykonania
//   - toolName: nazwa narzędzia
//   - version: żądana wersja
//
// Zwraca:
//   - rozwiązana wersja
//   - błąd gdy narzędzie nie jest obsługiwane lub nie wspiera rozwiązywania wersji
func ResolveToolVersion(ctx core.Context, toolName, version string) (string, error) {
	provider, ok := ctx.Registry.Get(toolName)
	if !ok {
		return "", fmt.Errorf("unsupported tool %q", toolName)
	}
	resolver, ok := provider.(dependencies.VersionResolver)
	if !ok {
		return "", fmt.Errorf("tool %q does not support version resolution", toolName)
	}
	resolved, err := resolver.ResolveVersion(dependencies.InstallContext{
		ToolName: toolName,
		Version:  version,
		OS:       runtime.GOOS,
		Arch:     runtime.GOARCH,
	})
	if err != nil {
		return "", fmt.Errorf("resolve %s@%s: %w", toolName, version, err)
	}
	return resolved, nil
}

// ConfigUpdate zawiera wynik aktualizacji konfiguracji.
type ConfigUpdate struct {
	// Cfg - zaktualizowana konfiguracja
	Cfg config.Config
	// SetSpecs - lista ustawionych specyfikacji
	SetSpecs []spec.ToolSpec
	// RemovedTools - lista usuniętych narzędzi
	RemovedTools []string
}

// UpdateConfig aktualizuje konfigurację narzędzi w podanej ścieżce.
//
// Parametry:
//   - ctx: kontekst wykonania
//   - args: lista specyfikacji narzędzi
//   - path: ścieżka do pliku konfiguracyjnego
//
// Zwraca:
//   - ConfigUpdate z wynikiem aktualizacji
//   - błąd gdy parsowanie lub zapis konfiguracji nie powiedzie się
func UpdateConfig(ctx core.Context, args []string, path string) (ConfigUpdate, error) {
	cfg := config.New()
	if config.Exists(path) {
		var err error
		cfg, err = config.Load(path)
		if err != nil {
			return ConfigUpdate{}, err
		}
		if err := config.ValidateConfig(ctx.Registry, path, cfg); err != nil {
			return ConfigUpdate{}, err
		}
	}
	parsed, err := spec.ParseManyUnique(args)
	if err != nil {
		return ConfigUpdate{}, err
	}

	setSpecs := []spec.ToolSpec{}
	removedTools := []string{}
	for _, s := range parsed {
		if strings.EqualFold(strings.TrimSpace(s.Version), "none") {
			if _, existed := cfg.Tools[s.Name]; existed {
				removedTools = append(removedTools, s.Name)
				delete(cfg.Tools, s.Name)
			}
		} else {
			resolved, err := ResolveToolVersion(ctx, s.Name, s.Version)
			if err != nil {
				return ConfigUpdate{}, err
			}
			setSpecs = append(setSpecs, spec.ToolSpec{Name: s.Name, Version: resolved})
		}
	}
	cfg = config.MergeTools(cfg, spec.SpecsToMap(setSpecs))
	if err := config.ValidateConfig(ctx.Registry, path, cfg); err != nil {
		return ConfigUpdate{}, err
	}
	if err := config.Save(path, cfg); err != nil {
		return ConfigUpdate{}, err
	}
	return ConfigUpdate{Cfg: cfg, SetSpecs: setSpecs, RemovedTools: removedTools}, nil
}

// ParseActivationArgs parsuje argumenty aktywacji na ActivationRequest.
//
// Parametry:
//   - args: lista argumentów wiersza poleceń
//
// Zwraca:
//   - ActivationRequest ze sparsowanymi opcjami i specyfikacjami
//   - błąd gdy argumenty są nieprawidłowe
func ParseActivationArgs(args []string) (config.ActivationRequest, error) {
	req := config.ActivationRequest{}
	rawSpecs := []string{}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--default-only":
			req.DefaultOnly = true
		case arg == "--config" || arg == "-c":
			if i+1 >= len(args) {
				return config.ActivationRequest{}, fmt.Errorf("%s requires a path", arg)
			}
			req.ConfigPath = args[i+1]
			i++
		case strings.HasPrefix(arg, "--config="):
			req.ConfigPath = strings.TrimPrefix(arg, "--config=")
		case strings.HasPrefix(arg, "-c="):
			req.ConfigPath = strings.TrimPrefix(arg, "-c=")
		case strings.HasPrefix(arg, "-"):
			return config.ActivationRequest{}, fmt.Errorf("unknown option %s", arg)
		default:
			rawSpecs = append(rawSpecs, arg)
		}
	}
	if req.ConfigPath != "" && len(rawSpecs) > 0 {
		return config.ActivationRequest{}, fmt.Errorf("cannot combine --config with inline tool specs")
	}
	if req.ConfigPath != "" && req.DefaultOnly {
		return config.ActivationRequest{}, fmt.Errorf("cannot combine --config with --default-only")
	}
	if len(rawSpecs) > 0 {
		if len(rawSpecs) == 1 && strings.EqualFold(strings.TrimSpace(rawSpecs[0]), "none") {
			req.EmptySelection = true
			return req, nil
		}
		specs, err := spec.ParseManyUnique(rawSpecs)
		if err != nil {
			return config.ActivationRequest{}, err
		}
		req.Specs = specs
	}
	return req, nil
}

// ParseRemoteSpec parsuje specyfikację zdalną w formacie "tool[@selector]".
//
// Parametry:
//   - raw: surowy tekst specyfikacji
//
// Zwraca:
//   - nazwa narzędzia
//   - selektor wersji (może być pusty)
//   - błąd gdy format jest nieprawidłowy
func ParseRemoteSpec(raw string) (string, string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", fmt.Errorf("empty remote spec %q", raw)
	}
	parts := strings.Split(raw, "@")
	if len(parts) > 2 || parts[0] == "" {
		return "", "", fmt.Errorf("invalid remote spec %q, expected tool[@selector]", raw)
	}
	selector := ""
	if len(parts) == 2 {
		if parts[1] == "" {
			return "", "", fmt.Errorf("invalid remote spec %q, expected tool[@selector]", raw)
		}
		selector = parts[1]
	}
	return strings.ToLower(parts[0]), selector, nil
}
