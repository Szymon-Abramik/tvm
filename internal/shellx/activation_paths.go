package shellx

import (
	"path/filepath"
	"runtime"
	"strings"
)

func activationPathsForShell(kind ShellKind, values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		out = append(out, activationPathForShell(kind, value))
	}
	return out
}

func activationEnvValueForShell(kind ShellKind, key string, value string) string {
	if !isPathLikeEnvKey(key) {
		return value
	}
	return activationPathForShell(kind, value)
}

func activationPathForShell(kind ShellKind, path string) string {
	switch kind {
	case GitBash:
		return windowsPathToGitBashPath(path)
	case Bash, PowerShell:
		return path
	default:
		return path
	}
}

func isPathLikeEnvKey(key string) bool {
	upper := strings.ToUpper(key)
	return strings.HasSuffix(upper, "_HOME") ||
		strings.HasSuffix(upper, "_DIR") ||
		upper == "TVM_PROJECT" ||
		upper == "TVM_HOME" ||
		upper == "TVM_SOURCE"
}

func windowsPathToGitBashPath(path string) string {
	if runtime.GOOS != "windows" {
		return path
	}
	path = filepath.Clean(path)
	path = strings.ReplaceAll(path, `\`, `/`)
	if len(path) >= 2 && path[1] == ':' {
		drive := strings.ToLower(path[:1])
		return "/" + drive + path[2:]
	}
	return path
}
