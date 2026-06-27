package current

import (
	"io"
	"os"
	"sort"

	"tvm/internal/core"
	"tvm/internal/environment"
	"tvm/internal/help"
	"tvm/internal/output"
)

// Current wyświetla bieżące zmienne środowiskowe TVM.
//
// Parametry:
//   - ctx: kontekst wykonania
//   - args: lista argumentów (musi być pusta)
//   - stdout: wyjście standardowe
//   - stderr: wyjście błędów
//
// Zwraca:
//   - 0 gdy sukces
//   - 1 gdy błąd
func Current(ctx core.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) != 0 {
		output.Errorf(stderr, "command %q does not accept arguments: %v", "current", args)
		output.EmptyLine(stderr)
		help.Command("current", stderr)
		return 1
	}
	output.Linef(stdout, "TVM_ACTIVE=%s", os.Getenv("TVM_ACTIVE"))
	output.Linef(stdout, "TVM_SOURCE=%s", os.Getenv("TVM_SOURCE"))
	output.Linef(stdout, "%s=%s", environment.ActiveToolsEnv, os.Getenv(environment.ActiveToolsEnv))
	output.Linef(stdout, "TVM_PROJECT=%s", os.Getenv("TVM_PROJECT"))
	output.Linef(stdout, "TVM_HOME=%s", os.Getenv("TVM_HOME"))
	seen := map[string]bool{}
	var keys []string
	for _, toolName := range ctx.Registry.Names() {
		provider, ok := ctx.Registry.Get(toolName)
		if !ok {
			continue
		}
		for key := range provider.Env("") {
			if seen[key] {
				continue
			}
			seen[key] = true
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		output.Linef(stdout, "%s=%s", key, os.Getenv(key))
	}
	output.Line(stdout, "PATH entries controlled by tvm are prepended to your original PATH.")
	return 0
}
