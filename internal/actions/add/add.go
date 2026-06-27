package add

import (
	"io"

	"tvm/internal/actions/util"
	"tvm/internal/config"
	"tvm/internal/core"
	"tvm/internal/output"
)

// Add dodaje narzędzia do lokalnej konfiguracji projektu.
//
// Parametry:
//   - ctx: kontekst wykonania
//   - args: lista specyfikacji narzędzi (np. node@20, java@21, java@none)
//   - stdout: wyjście standardowe
//   - stderr: wyjście błędów
//
// Zwraca:
//   - 0 gdy sukces
//   - 1 gdy błąd
func Add(ctx core.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 {
		output.Usage(stderr, "tvm add node@20 java@21 | tvm add java@none")
		return 1
	}
	upd, err := util.UpdateConfig(ctx, args, config.LocalPath(ctx.CWD))
	if err != nil {
		output.Error(stderr, err)
		return 1
	}
	output.Linef(stdout, "updated %s", config.LocalPath(ctx.CWD))
	for _, toolName := range upd.RemovedTools {
		if _, ok := upd.Cfg.Tools[toolName]; !ok {
			output.Linef(stdout, "  %s = none", toolName)
		}
	}
	for _, s := range upd.SetSpecs {
		output.Linef(stdout, "  %s = %q", s.Name, s.Version)
	}
	if len(upd.Cfg.Tools) == 0 {
		output.Line(stdout, "  no project tools selected")
	}
	return 0
}
