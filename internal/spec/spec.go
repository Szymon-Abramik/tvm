package spec

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// ToolSpec reprezentuje żądanie narzędzia z konkretną wersją, np. node@20.
type ToolSpec struct {
	// Name to kanoniczna nazwa narzędzia (małe litery, np. "node").
	Name string
	// Version to żądana wersja, może być aliasem (np. "lts", "20") lub konkretna (np. "20.20.1").
	Version string
}

var toolNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Parse parsuje argument CLI w formacie "nazwa@wersja" na strukturę ToolSpec.
//
// Parametry:
//   - raw: surowy łańcuch wejściowy
//
// Zwraca:
//   - ToolSpec
//   - błąd gdy format jest nieprawidłowy lub nazwa zawiera niedozwolone znaki
func Parse(raw string) (ToolSpec, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ToolSpec{}, fmt.Errorf("empty tool spec %q", raw)
	}
	parts := strings.Split(raw, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return ToolSpec{}, fmt.Errorf("invalid tool spec %q, expected name@version", raw)
	}
	if !ValidToolName(parts[0]) {
		return ToolSpec{}, fmt.Errorf("invalid tool name %q", parts[0])
	}
	return ToolSpec{Name: strings.ToLower(parts[0]), Version: parts[1]}, nil
}

// ValidToolName sprawdza, czy nazwa narzędzia zawiera wyłącznie dozwolone znaki (A-Z, a-z, 0-9, _, -).
//
// Parametry:
//   - name: nazwa narzędzia do sprawdzenia
//
// Zwraca:
//   - true gdy nazwa jest prawidłowa
func ValidToolName(name string) bool {
	return toolNamePattern.MatchString(name)
}

// ParseManyUnique parsuje wiele argumentów CLI w formacie "nazwa@wersja" i odrzuca duplikaty.
//
// Parametry:
//   - args: lista surowych łańcuchów do sparsowania
//
// Zwraca:
//   - lista ToolSpec
//   - błąd gdy którykolwiek argument jest nieprawidłowy lub wystąpił duplikat
func ParseManyUnique(args []string) ([]ToolSpec, error) {
	specs := make([]ToolSpec, 0, len(args))
	seen := map[string]bool{}
	for _, arg := range args {
		s, err := Parse(arg)
		if err != nil {
			return nil, err
		}
		if seen[s.Name] {
			return nil, fmt.Errorf("duplicate tool %q", s.Name)
		}
		seen[s.Name] = true
		specs = append(specs, s)
	}
	return specs, nil
}

// FromToolsMap konwertuje mapę narzędzi z konfiguracji [tools] na posortowaną listę ToolSpec.
// Pomija wpisy z pustą wersją. Nazwy są konwertowane na małe litery.
//
// Parametry:
//   - tools: mapa nazwa→wersja z konfiguracji
//
// Zwraca:
//   - posortowana alfabetycznie lista ToolSpec
func FromToolsMap(tools map[string]string) []ToolSpec {
	names := make([]string, 0, len(tools))
	for name := range tools {
		names = append(names, name)
	}
	sort.Strings(names)
	specs := make([]ToolSpec, 0, len(tools))
	for _, name := range names {
		version := tools[name]
		if strings.TrimSpace(version) == "" {
			continue
		}
		specs = append(specs, ToolSpec{Name: strings.ToLower(name), Version: version})
	}
	return specs
}

// SpecsToMap konwertuje listę specyfikacji ToolSpec na mapę nazwa→wersja.
//
// Parametry:
//   - specs: lista specyfikacji narzędzi
//
// Zwraca:
//   - mapa nazwa narzędzia → wersja
func SpecsToMap(specs []ToolSpec) map[string]string {
	m := map[string]string{}
	for _, s := range specs {
		m[s.Name] = s.Version
	}
	return m
}
