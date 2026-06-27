package cli

import (
	"io"

	"tvm/internal/actions/add"
	"tvm/internal/actions/config"
	"tvm/internal/actions/current"
	"tvm/internal/actions/default"
	initpkg "tvm/internal/actions/init"
	"tvm/internal/actions/install"
	"tvm/internal/actions/list"
	"tvm/internal/actions/remote"
	"tvm/internal/actions/shell"
	"tvm/internal/core"
	"tvm/internal/help"
	"tvm/internal/output"
)

var newContext = core.NewContext

// Run uruchamia odpowiednią akcję na podstawie pierwszego argumentu.
// Obsługuje komendy: help, init, add, default, shell, hook, _activate, install, plan, ls, ls-remote, current, config.
//
// Parametry:
//   - args: lista argumentów (pierwszy to nazwa komendy)
//   - stdout: wyjście
//   - stderr: wyjście błędów
//
// Zwraca:
//   - 0 gdy sukces, 1 gdy błąd lub nieznana komenda
func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	ctx, err := newContext()
	if err != nil {
		output.Error(stderr, err)
		return 1
	}
	if len(args) == 0 {
		help.Global(stdout)
		return 0
	}

	switch args[0] {
	case "help":
		return help.Run(args[1:], stdout, stderr)
	case "init":
		return initpkg.Init(ctx, args[1:], stdout, stderr)
	case "add":
		return add.Add(ctx, args[1:], stdout, stderr)
	case "default":
		return defaultaction.Default(ctx, args[1:], stdout, stderr)
	case "shell":
		return shell.ShellWithoutHook(args[1:], stdout, stderr)
	case "hook":
		return shell.Hook(args[1:], stdout, stderr)
	case "_activate":
		return shell.Activate(ctx, args[1:], stdout, stderr)
	case "install":
		return install.Install(ctx, args[1:], stdout, stderr)
	case "plan":
		return install.Plan(ctx, args[1:], stdout, stderr)
	case "ls":
		return list.List(ctx, args[1:], stdout, stderr)
	case "ls-remote":
		return remote.ListRemote(ctx, args[1:], stdout, stderr)
	case "current":
		return current.Current(ctx, args[1:], stdout, stderr)
	case "config":
		return configaction.Config(ctx, args[1:], stdout, stderr)
	default:
		output.Errorf(stderr, "unknown command %q", args[0])
		output.EmptyLine(stderr)
		help.Global(stderr)
		return 1
	}
}
