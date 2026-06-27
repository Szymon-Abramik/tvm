package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LocalPath zwraca ścieżkę lokalnego pliku konfiguracyjnego tvm.toml w podanym katalogu.
//
// Parametry:
//   - cwd: bieżący katalog roboczy
//
// Zwraca:
//   - pełna ścieżka do pliku
func LocalPath(cwd string) string {
	return filepath.Join(cwd, LocalFileName)
}

// DefaultPath zwraca ścieżkę domyślnego pliku konfiguracyjnego ~/.tvm/config.toml.
//
// Parametry:
//   - home: katalog domowy użytkownika
//
// Zwraca:
//   - pełna ścieżka do pliku
func DefaultPath(home string) string {
	return filepath.Join(home, ".tvm", DefaultFileName)
}

// Exists sprawdza, czy podana ścieżka istnieje i jest zwykłym plikiem (nie katalogiem).
//
// Parametry:
//   - path: ścieżka do sprawdzenia
//
// Zwraca:
//   - true gdy plik istnieje i nie jest katalogiem
func Exists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

// ResolveConfigPath przekształca podaną ścieżkę (względną, bezwzględną lub z ~/) na bezwzględną ścieżkę pliku konfiguracyjnego.
// Jeśli ścieżka wskazuje na katalog, dołączana jest domyślna nazwa pliku (tvm.toml).
//
// Parametry:
//   - cwd: bieżący katalog roboczy
//   - raw: surowa ścieżka wejściowa
//
// Zwraca:
//   - bezwzględna ścieżka pliku
//   - błąd gdy ścieżka jest pusta
func ResolveConfigPath(cwd string, raw string) (string, error) {
	path := strings.TrimSpace(raw)
	if path == "" {
		return "", fmt.Errorf("empty config path after trimming %q", raw)
	}
	if strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, path[2:])
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(cwd, path)
	}
	path = filepath.Clean(path)
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		path = filepath.Join(path, LocalFileName)
	}
	return path, nil
}

func ValidateStoreDir(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	clean := filepath.Clean(value)
	lower := strings.ToLower(clean)
	unsafeUnix := map[string]bool{
		"/":     true,
		"~":     true,
		"/usr":  true,
		"/bin":  true,
		"/sbin": true,
		"/etc":  true,
	}
	if unsafeUnix[clean] {
		return fmt.Errorf("unsafe store_dir %q", value)
	}

	for _, unsafe := range []string{`c:\`, `c:\windows`, `c:\program files`} {
		if lower == unsafe {
			return fmt.Errorf("unsafe store_dir %q", value)
		}
	}
	return nil
}
