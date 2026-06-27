package environment

import (
	"path/filepath"
	"runtime"
	"strings"
)

func cleanActivationPathEntries(entries []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, entry := range entries {
		entry = filepath.Clean(entry)
		if entry == "." || entry == "" {
			continue
		}
		key := entry
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, entry)
	}
	return out
}
