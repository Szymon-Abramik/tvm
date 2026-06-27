package shell

import (
	"io"
	"strings"

	"tvm/internal/actions/util"
	"tvm/internal/config"
	"tvm/internal/core"
	"tvm/internal/dependencies"
	"tvm/internal/environment"
	"tvm/internal/output"
	"tvm/internal/shellx"
	"tvm/internal/spec"
	"tvm/internal/store"
)

// ShellWithoutHook wyświetla błąd informujący o konieczności użycia hooka powłoki.
//
// Parametry:
//   - args: lista argumentów
//   - stdout: wyjście standardowe
//   - stderr: wyjście błędów
//
// Zwraca:
//   - zawsze 1 (błąd)
func ShellWithoutHook(args []string, stdout io.Writer, stderr io.Writer) int {
	output.Errorf(stderr, "'tvm shell' must run through shell integration so it can modify the current terminal.")
	output.EmptyLine(stderr)
	output.Line(stderr, "Bash:")
	output.Line(stderr, `  eval "$(tvm hook bash)"`)
	output.EmptyLine(stderr)
	output.Line(stderr, "Git Bash on Windows:")
	output.Line(stderr, `  eval "$(tvm hook git-bash)"`)
	output.EmptyLine(stderr)
	output.Line(stderr, "PowerShell:")
	output.Line(stderr, `  Invoke-Expression (& tvm hook powershell | Out-String)`)
	output.EmptyLine(stderr)
	output.Line(stderr, "After adding the hook to your shell startup file, use:")
	if len(args) > 0 {
		output.Linef(stderr, "  tvm shell %s", strings.Join(args, " "))
	} else {
		output.Line(stderr, "  tvm shell")
	}
	_ = stdout
	return 1
}

// Hook generuje kod hooka dla podanej powłoki.
//
// Parametry:
//   - args: lista argumentów (oczekiwany jeden argument: bash|git-bash|powershell)
//   - stdout: wyjście standardowe
//   - stderr: wyjście błędów
//
// Zwraca:
//   - 0 gdy sukces
//   - 1 gdy błąd
func Hook(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) != 1 {
		output.Usage(stderr, "tvm hook bash|git-bash|powershell")
		return 1
	}
	kind, err := shellx.ParseKind(args[0])
	if err != nil {
		output.Error(stderr, err)
		return 1
	}
	output.Print(stdout, shellx.RenderHook(kind))
	return 0
}

// Activate generuje kod aktywacji środowiska dla podanej powłoki.
//
// Parametry:
//   - ctx: kontekst wykonania
//   - args: lista argumentów (pierwszy to typ powłoki, reszta to opcje i specyfikacje)
//   - stdout: wyjście standardowe
//   - stderr: wyjście błędów
//
// Zwraca:
//   - 0 gdy sukces lub brak narzędzi do aktywacji
//   - 1 gdy błąd
func Activate(ctx core.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) < 1 {
		output.Usage(stderr, "tvm _activate bash|git-bash|powershell [--default-only] [--config PATH] [node@20 ...]")
		return 1
	}
	kind, err := shellx.ParseKind(args[0])
	if err != nil {
		output.Error(stderr, err)
		return 1
	}
	req, err := util.ParseActivationArgs(args[1:])
	if err != nil {
		output.Error(stderr, err)
		return 1
	}
	cfg, source, projectDir, specs, ok, err := config.ResolveActivationConfig(ctx.CWD, ctx.Home, ctx.Registry, req)
	if err != nil {
		output.Error(stderr, err)
		return 1
	}
	if !ok {
		return 0
	}
	if err := validateActivationSpecs(ctx, specs); err != nil {
		output.Error(stderr, err)
		return 1
	}
	st := store.EffectiveStore(ctx.Home, ctx.Store, cfg.Settings["store_dir"], projectDir)
	activation, err := environment.BuildActivation(cfg, source, projectDir, st, specs, ctx.Registry)
	if err != nil {
		output.Error(stderr, err)
		return 1
	}
	output.Print(stdout, shellx.RenderActivate(kind, activation))
	return 0
}

func validateActivationSpecs(ctx core.Context, specs []spec.ToolSpec) error {
	for _, s := range specs {
		provider, ok := ctx.Registry.Get(s.Name)
		if !ok {
			continue
		}
		if validator, ok := provider.(dependencies.VersionRequestValidator); ok {
			if err := validator.ValidateVersionRequest(s.Version); err != nil {
				return err
			}
		}
	}
	return nil
}
