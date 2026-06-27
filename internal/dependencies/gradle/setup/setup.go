package setup

import (
	"fmt"
	"path/filepath"

	"tvm/internal/dependencies"
)

// Verify sprawdza, czy instalacja Gradle jest kompletna poprzez weryfikację obecności pliku wykonywalnego.
//
// Parametry:
//   - installDir: katalog instalacji
//   - osName: nazwa systemu operacyjnego
//
// Zwraca:
//   - błąd gdy plik binarny nie istnieje
func Verify(installDir string, osName string) error {
	command := "gradle"
	if osName == "windows" {
		command = "gradle.bat"
	}
	path := filepath.Join(installDir, "bin", command)
	if !dependencies.ExecutableExists(path, osName) {
		return fmt.Errorf("gradle install at %s is incomplete: missing %s", installDir, command)
	}
	return nil
}
