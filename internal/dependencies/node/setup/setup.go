package setup

import (
	"fmt"
	"os"
	"path/filepath"

	"tvm/internal/dependencies"
)

// Run finalizuje instalację Node.js: tworzy katalogi izolacji npm/Corepack/pnpm i weryfikuje instalację.
//
// Parametry:
//   - installDir: katalog instalacji
//   - osName: nazwa systemu operacyjnego
//
// Zwraca:
//   - błąd gdy katalogi lub weryfikacja instalacji zawiodą
func Run(installDir string, osName string) error {
	if err := EnsurePackageManagerDirs(installDir); err != nil {
		return err
	}
	return Verify(installDir, osName)
}

// BinDir zwraca katalog binarny Node.js (installDir na Windows, installDir/bin na innych systemach).
//
// Parametry:
//   - installDir: katalog instalacji
//   - osName: nazwa systemu operacyjnego
//
// Zwraca:
//   - ścieżka do katalogu bin
func BinDir(installDir string, osName string) string {
	if osName == "windows" {
		return installDir
	}
	return filepath.Join(installDir, "bin")
}

// Verify sprawdza, czy instalacja Node.js jest kompletna: weryfikuje obecność node, npm i npx.
//
// Parametry:
//   - installDir: katalog instalacji
//   - osName: nazwa systemu operacyjnego
//
// Zwraca:
//   - błąd gdy brak wymaganych plików
func Verify(installDir string, osName string) error {
	for _, command := range requiredNodeCommands(osName) {
		path := commandPath(installDir, osName, command)
		if !dependencies.ExecutableExists(path, osName) {
			return fmt.Errorf("node install at %s is incomplete: missing bundled %s", installDir, command)
		}
	}
	// corepack is optional and package manager shims are user-managed.
	// tvm must not require pnpm/yarn shims during Node verification.
	return nil
}

// EnsurePackageManagerDirs tworzy katalogi izolacji używane przez npm, pnpm i Corepack dla tej instalacji Node.js.
//
// Parametry:
//   - installDir: katalog instalacji
//
// Zwraca:
//   - błąd gdy katalogów nie można utworzyć
func EnsurePackageManagerDirs(installDir string) error {
	for _, dir := range []string{
		filepath.Join(installDir, "corepack"),
		filepath.Join(installDir, "pnpm-home"),
		filepath.Join(installDir, "lib", "node_modules"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func requiredNodeCommands(osName string) []string {
	if osName == "windows" {
		return []string{"node.exe", "npm.cmd", "npx.cmd"}
	}
	return []string{"node", "npm", "npx"}
}

func commandPath(installDir string, osName string, command string) string {
	return filepath.Join(BinDir(installDir, osName), command)
}
