package init

import (
	"io"

	"tvm/internal/config"
	"tvm/internal/core"
	"tvm/internal/output"
)

// Init inicjalizuje nową konfigurację projektu w bieżącym katalogu.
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
func Init(ctx core.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) != 0 {
		output.Usage(stderr, "tvm init")
		return 1
	}
	path := config.LocalPath(ctx.CWD)
	if config.Exists(path) {
		output.Errorf(stderr, "%s already exists", path)
		return 1
	}
	cfg, err := initDefaultConfig(ctx)
	if err != nil {
		output.Error(stderr, err)
		return 1
	}
	if err := config.Save(path, cfg); err != nil {
		output.Error(stderr, err)
		return 1
	}
	output.Linef(stdout, "created %s", path)
	return 0
}

func initDefaultConfig(ctx core.Context) (config.Config, error) {
	defaultPath := config.DefaultPath(ctx.Home)
	if !config.Exists(defaultPath) {
		return config.New(), nil
	}
	cfg, err := config.Load(defaultPath)
	if err != nil {
		return config.Config{}, err
	}
	if err := config.ValidateConfig(ctx.Registry, defaultPath, cfg); err != nil {
		return config.Config{}, err
	}
	return config.Config{
		Tools: cfg.Tools,
	}, nil
}
