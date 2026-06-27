package node

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// EnvWarnings generuje ostrzeżenia o potencjalnych konfliktach środowiskowych dla Node.js.
// Sprawdza zmienne PREFIX, NPM_CONFIG_PREFIX i pliki .npmrc z ustawieniami prefix/globalconfig.
//
// Parametry:
//   - home: katalog domowy użytkownika
//   - projectDir: katalog projektu
//   - storeRoot: katalog root magazynu
//   - installDir: katalog instalacji
//
// Zwraca:
//   - lista ostrzeżeń
func (Provider) EnvWarnings(home, projectDir, storeRoot, installDir string) []string {
	warnings := []string{}
	if value := os.Getenv("PREFIX"); value != "" && !pathInside(value, storeRoot) {
		warnings = append(warnings, fmt.Sprintf("tvm: PREFIX=%s can make npm globals ignore active node; unset PREFIX", value))
	}
	if key, value, ok := npmConfigPrefixEnv(); ok && value != "" && !pathInside(value, storeRoot) {
		warnings = append(warnings, fmt.Sprintf("tvm: %s=%s can make npm globals ignore active node; tvm will set NPM_CONFIG_PREFIX=%s", key, value, installDir))
	}
	for _, path := range npmrcPaths(home, projectDir, installDir) {
		if npmrcHasPrefixSetting(path) {
			warnings = append(warnings, fmt.Sprintf("tvm: %s contains prefix/globalconfig, which can make npm globals ignore active node", path))
		}
	}
	return warnings
}

func npmConfigPrefixEnv() (string, string, bool) {
	for _, entry := range os.Environ() {
		key, value, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if strings.EqualFold(key, "NPM_CONFIG_PREFIX") {
			return key, value, true
		}
	}
	return "", "", false
}

func npmrcPaths(home string, projectDir string, installDir string) []string {
	return []string{
		filepath.Join(projectDir, ".npmrc"),
		filepath.Join(home, ".npmrc"),
		filepath.Join(installDir, "etc", "npmrc"),
		filepath.Join(installDir, "lib", "node_modules", "npm", "npmrc"),
	}
}

func npmrcHasPrefixSetting(path string) bool {
	content, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		key, _, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(strings.ToLower(key)) {
		case "prefix", "globalconfig":
			return true
		}
	}
	return false
}

func pathInside(path string, root string) bool {
	path = filepath.Clean(path)
	root = filepath.Clean(root)
	if path == root {
		return true
	}
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != "." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) && rel != ".."
}
