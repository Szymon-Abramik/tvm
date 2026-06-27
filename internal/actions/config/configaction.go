package configaction

import (
	"io"
	"strings"

	"tvm/internal/config"
	"tvm/internal/core"
	"tvm/internal/help"
	"tvm/internal/output"
	"tvm/internal/stringx"
)

// Config wyświetla informacje o konfiguracji TVM.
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
func Config(ctx core.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) != 0 {
		output.Errorf(stderr, "command %q does not accept arguments: %v", "config", args)
		output.EmptyLine(stderr)
		help.Command("config", stderr)
		return 1
	}
	local := config.LocalPath(ctx.CWD)
	defaultPath := config.DefaultPath(ctx.Home)
	output.Printf(stdout, "local config:  %s", local)
	if config.Exists(local) {
		output.Line(stdout, " (exists)")
	} else {
		output.Line(stdout, " (missing)")
	}
	output.Printf(stdout, "default config: %s", defaultPath)
	if config.Exists(defaultPath) {
		output.Line(stdout, " (exists)")
	} else {
		output.Line(stdout, " (missing)")
	}
	output.Linef(stdout, "install store:  %s", ctx.Store.Root)
	output.Linef(stdout, "supported tools: %s", strings.Join(stringx.Sorted(ctx.Registry.Names()), ", "))
	return 0
}
