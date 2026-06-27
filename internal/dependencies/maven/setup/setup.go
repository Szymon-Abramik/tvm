package setup

import (
	"fmt"
	"path/filepath"

	"tvm/internal/dependencies"
)

// Install weryfikuje, czy instalacja Mavena jest kompletna poprzez sprawdzenie obecności pliku wykonywalnego.
//
// Parametry:
//   - installDir: katalog instalacji
//   - osName: nazwa systemu operacyjnego
//
// Zwraca:
//   - błąd gdy plik binarny nie istnieje
func Install(installDir string, osName string) error {
	command := "mvn"
	if osName == "windows" {
		command = "mvn.cmd"
	}
	path := filepath.Join(installDir, "bin", command)
	if !dependencies.ExecutableExists(path, osName) {
		return fmt.Errorf("maven install at %s is incomplete: missing %s", installDir, command)
	}
	return nil
}
