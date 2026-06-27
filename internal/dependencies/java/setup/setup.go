package setup

import (
	"fmt"
	"path/filepath"

	"tvm/internal/dependencies"
)

// Verify sprawdza, czy instalacja Javy jest kompletna poprzez weryfikację obecności javac i java.
//
// Parametry:
//   - installDir: katalog instalacji
//   - osName: nazwa systemu operacyjnego
//
// Zwraca:
//   - błąd gdy brak wymaganych plików
func Verify(installDir string, osName string) error {
	for _, command := range commands(osName) {
		path := filepath.Join(installDir, "bin", command)
		if osName == "windows" {
			path = filepath.Join(installDir, "bin", command+".exe")
		}
		if !dependencies.ExecutableExists(path, osName) {
			return fmt.Errorf("java install at %s is incomplete: missing %s", installDir, command)
		}
	}
	return nil
}

func commands(string) []string {
	return []string{"java", "javac"}
}
