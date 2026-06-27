package store

import (
	"os"
	"path/filepath"
	"strings"
)

// Store przechowuje ścieżki do katalogów TVM (instalacji, cache, planów).
type Store struct {
	Home string
	Root string
}

// New tworzy nowy Store. Jeśli explicitRoot jest pusty, używa $TVM_HOME lub ~/.tvm.
//
// Parametry:
//   - home: katalog domowy użytkownika
//   - explicitRoot: jawna ścieżka root (może być pusta)
//
// Zwraca:
//   - Store
func New(home string, explicitRoot string) Store {
	root := explicitRoot
	if root == "" {
		if env := os.Getenv("TVM_HOME"); env != "" {
			root = env
		} else {
			root = filepath.Join(home, ".tvm")
		}
	}
	return Store{Home: home, Root: root}
}

// InstallsDir zwraca ścieżkę do katalogu instalacji narzędzi (Root/installs).
//
// Zwraca:
//   - ścieżka do katalogu instalacji
func (s Store) InstallsDir() string {
	return filepath.Join(s.Root, "installs")
}

// CacheDir zwraca ścieżkę do katalogu cache (Root/cache).
//
// Zwraca:
//   - ścieżka do katalogu cache
func (s Store) CacheDir() string {
	return filepath.Join(s.Root, "cache")
}

// PlansDir zwraca ścieżkę do katalogu planów (CacheDir/plans).
//
// Zwraca:
//   - ścieżka do katalogu planów
func (s Store) PlansDir() string {
	return filepath.Join(s.CacheDir(), "plans")
}

// InstallDir zwraca ścieżkę do katalogu instalacji konkretnego narzędzia i wersji.
//
// Parametry:
//   - toolName: nazwa narzędzia
//   - version: wersja narzędzia
//
// Zwraca:
//   - ścieżka <installs>/<toolName>/<version>
func (s Store) InstallDir(toolName, version string) string {
	return filepath.Join(s.InstallsDir(), toolName, version)
}

// EnsureBaseDirs tworzy katalogi InstallsDir, CacheDir i PlansDir, jeśli nie istnieją.
//
// Zwraca:
//   - błąd gdy nie można utworzyć któregoś z katalogów
func (s Store) EnsureBaseDirs() error {
	for _, dir := range []string{s.InstallsDir(), s.CacheDir(), s.PlansDir()} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}

// EffectiveStore zwraca magazyn instalacji uwzględniający ustawienie store_dir.
// Jeśli store_dir jest względny, rozwijany jest względem baseDir. Jeśli zaczyna się od ~/, rozwijany jest względem katalogu domowego.
//
// Parametry:
//   - home: katalog domowy użytkownika
//   - defaultStore: domyślny magazyn gdy store_dir nie jest skonfigurowany
//   - storeDir: wartość ustawienia store_dir z konfiguracji
//   - baseDir: katalog bazowy dla względnych ścieżek
//
// Zwraca:
//   - skonfigurowany magazyn instalacji
func EffectiveStore(home string, defaultStore Store, storeDir string, baseDir string) Store {
	root := strings.TrimSpace(storeDir)
	if root == "" {
		return defaultStore
	}
	if strings.HasPrefix(root, "~/") || strings.HasPrefix(root, `~\`) {
		root = filepath.Join(home, root[2:])
	}
	if !filepath.IsAbs(root) {
		root = filepath.Join(baseDir, root)
	}
	return New(home, root)
}
