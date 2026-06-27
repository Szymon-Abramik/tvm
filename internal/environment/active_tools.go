package environment

import (
	"strings"

	"tvm/internal/spec"
)

// ActiveToolsEnv to nazwa zmiennej środowiskowej (TVM_ACTIVE_TOOLS) przechowującej listę aktywnych narzędzi w formacie zakodowanym.
const ActiveToolsEnv = "TVM_ACTIVE_TOOLS"

// EncodeActiveTools koduje listę specyfikacji ToolSpec jako wartość zmiennej środowiskowej TVM_ACTIVE_TOOLS.
// Specyfikacje są łączone średnikiem w formacie "nazwa@wersja;nazwa2@wersja2".
//
// Parametry:
//   - specs: lista specyfikacji narzędzi
//
// Zwraca:
//   - zakodowany łańcuch
func EncodeActiveTools(specs []spec.ToolSpec) string {
	parts := make([]string, 0, len(specs))
	for _, s := range specs {
		parts = append(parts, s.Name+"@"+s.Version)
	}
	return strings.Join(parts, ";")
}

// DecodeActiveTools dekoduje łańcuch z zmiennej środowiskowej TVM_ACTIVE_TOOLS z powrotem do mapy nazwa→wersja.
// Nieprawidłowe wpisy są pomijane.
//
// Parametry:
//   - raw: surowy łańcuch wejściowy
//
// Zwraca:
//   - mapa nazwa narzędzia → wersja
func DecodeActiveTools(raw string) map[string]string {
	active := map[string]string{}
	if strings.TrimSpace(raw) == "" {
		return active
	}
	for _, part := range strings.Split(raw, ";") {
		s, err := spec.Parse(part)
		if err != nil {
			continue
		}
		active[s.Name] = s.Version
	}
	return active
}
