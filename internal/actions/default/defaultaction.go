package defaultaction

import (
	"io"
	"strings"

	"tvm/internal/actions/util"
	"tvm/internal/config"
	"tvm/internal/core"
	"tvm/internal/output"
)

// Default ustawia domyślne narzędzia w globalnej konfiguracji.
//
// Parametry:
//   - ctx: kontekst wykonania
//   - args: lista specyfikacji narzędzi (np. node@20, java@21, java@none, none)
//   - stdout: wyjście standardowe
//   - stderr: wyjście błędów
//
// Zwraca:
//   - 0 gdy sukces
//   - 1 gdy błąd
func Default(ctx core.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 {
		output.Usage(stderr, "tvm default node@20 java@21 | tvm default java@none | tvm default none")
		return 1
	}
	path := config.DefaultPath(ctx.Home)
	if len(args) == 1 && strings.EqualFold(strings.TrimSpace(args[0]), "none") {
		cfg := config.New()
		if err := config.Save(path, cfg); err != nil {
			output.Error(stderr, err)
			return 1
		}
		output.Linef(stdout, "updated default config %s", path)
		output.Line(stdout, "  no default tools selected")
		return 0
	}
	upd, err := util.UpdateConfig(ctx, args, path)
	if err != nil {
		output.Error(stderr, err)
		return 1
	}
	output.Linef(stdout, "updated default config %s", path)
	for _, toolName := range upd.RemovedTools {
		if _, ok := upd.Cfg.Tools[toolName]; !ok {
			output.Linef(stdout, "  %s = none", toolName)
		}
	}
	for _, s := range upd.SetSpecs {
		output.Linef(stdout, "  %s = %q", s.Name, s.Version)
	}
	if len(upd.Cfg.Tools) == 0 {
		output.Line(stdout, "  no default tools selected")
	}
	return 0
}
