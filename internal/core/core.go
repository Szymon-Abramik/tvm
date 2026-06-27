package core

import (
	"os"

	"tvm/internal/dependencies"
	"tvm/internal/registry"
	"tvm/internal/store"
)

// Context zawiera podstawowe zależności środowiska wykonawczego TVM: bieżący katalog, katalog domowy, magazyn instalacji i rejestr dostawców.
type Context struct {
	// CWD to bieżący katalog roboczy, używany do lokalizacji pliku tvm.toml.
	CWD string
	// Home to ścieżka do katalogu domowego użytkownika, używana do lokalizacji ~/.tvm/config.toml.
	Home string
	// Store to magazyn instalacji narzędzi.
	Store store.Store
	// Registry to rejestr dostępnych dostawców (node, java, maven, gradle).
	Registry *dependencies.Registry
}

// NewContext tworzy nowy Context na podstawie bieżącego katalogu roboczego i katalogu domowego użytkownika.
//
// Zwraca:
//   - Context
//   - błąd gdy nie można odczytać bieżącego katalogu lub katalogu domowego
func NewContext() (Context, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return Context{}, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return Context{}, err
	}
	return Context{
		CWD:      cwd,
		Home:     home,
		Store:    store.New(home, ""),
		Registry: registry.DefaultRegistry(),
	}, nil
}


