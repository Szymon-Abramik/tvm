package remote

import (
	"io"
	"runtime"

	"tvm/internal/actions/util"
	"tvm/internal/core"
	"tvm/internal/dependencies"
	"tvm/internal/output"
)

// ListRemote wyświetla dostępne zdalne wersje narzędzia.
//
// Parametry:
//   - ctx: kontekst wykonania
//   - args: lista argumentów (oczekiwany jeden argument tool[@selector])
//   - stdout: wyjście standardowe
//   - stderr: wyjście błędów
//
// Zwraca:
//   - 0 gdy sukces
//   - 1 gdy błąd
func ListRemote(ctx core.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) != 1 {
		output.Usage(stderr, "tvm ls-remote tool[@selector]")
		return 1
	}
	toolName, selector, err := util.ParseRemoteSpec(args[0])
	if err != nil {
		output.Error(stderr, err)
		return 1
	}
	provider, ok := ctx.Registry.Get(toolName)
	if !ok {
		output.Errorf(stderr, "unsupported tool %q", toolName)
		return 1
	}
	lister, ok := provider.(dependencies.RemoteVersionLister)
	if !ok {
		output.Errorf(stderr, "tool %q does not support remote version listing", toolName)
		return 1
	}
	versions, err := lister.RemoteVersions(dependencies.InstallContext{
		ToolName: toolName,
		Version:  selector,
		OS:       runtime.GOOS,
		Arch:     runtime.GOARCH,
	}, selector)
	if err != nil {
		output.Error(stderr, err)
		return 1
	}
	if len(versions) == 0 {
		output.Printf(stdout, "no remote versions found for %s", toolName)
		if selector != "" {
			output.Printf(stdout, "@%s", selector)
		}
		output.EmptyLine(stdout)
		return 0
	}
	output.Printf(stdout, "%s", toolName)
	if selector != "" {
		output.Printf(stdout, "@%s", selector)
	}
	output.Line(stdout, ":")
	for _, version := range versions {
		if version.Note == "" {
			output.Linef(stdout, "  %s", version.Version)
			continue
		}
		output.Linef(stdout, "  %s (%s)", version.Version, version.Note)
	}
	return 0
}
