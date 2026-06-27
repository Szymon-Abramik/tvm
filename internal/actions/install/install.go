package install

import (
	"bufio"
	"io"
	"os"
	"runtime"
	"strings"
	"time"

	"tvm/internal/actions/util"
	"tvm/internal/config"
	"tvm/internal/core"
	"tvm/internal/dependencies"
	"tvm/internal/output"
	"tvm/internal/store"
)

// Install instaluje narzędzia na podstawie podanych specyfikacji.
//
// Parametry:
//   - ctx: kontekst wykonania
//   - args: lista specyfikacji narzędzi
//   - stdout: wyjście standardowe
//   - stderr: wyjście błędów
//
// Zwraca:
//   - 0 gdy sukces
//   - 1 gdy błąd
func Install(ctx core.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	return installOrPlan(ctx, args, stdout, stderr, false)
}

// Plan wyświetla plan instalacji bez jej wykonywania.
//
// Parametry:
//   - ctx: kontekst wykonania
//   - args: lista specyfikacji narzędzi
//   - stdout: wyjście standardowe
//   - stderr: wyjście błędów
//
// Zwraca:
//   - 0 gdy sukces
//   - 1 gdy błąd
func Plan(ctx core.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	return installOrPlan(ctx, args, stdout, stderr, true)
}

func installOrPlan(ctx core.Context, args []string, stdout io.Writer, stderr io.Writer, dryRun bool) int {
	req, err := util.ParseActivationArgs(args)
	if err != nil {
		output.Error(stderr, err)
		return 1
	}
	cfg, _, projectDir, specs, ok, err := config.ResolveActivationConfig(ctx.CWD, ctx.Home, ctx.Registry, req)
	if err != nil {
		output.Error(stderr, err)
		return 1
	}
	st := store.EffectiveStore(ctx.Home, ctx.Store, cfg.Settings["store_dir"], projectDir)
	if err := st.EnsureBaseDirs(); err != nil {
		output.Error(stderr, err)
		return 1
	}
	if !ok || len(specs) == 0 {
		action := "install"
		if dryRun {
			action = "plan"
		}
		output.Errorf(stderr, "no tools to %s. Pass specs or create ./tvm.toml/default config.", action)
		return 1
	}
	for _, s := range specs {
		provider, ok := ctx.Registry.Get(s.Name)
		if !ok {
			output.Errorf(stderr, "unsupported tool %q", s.Name)
			return 1
		}
		installCtx := dependencies.InstallContext{
			ToolName:   s.Name,
			Version:    s.Version,
			InstallDir: st.InstallDir(s.Name, s.Version),
			CacheDir:   st.CacheDir(),
			OS:         runtime.GOOS,
			Arch:       runtime.GOARCH,
		}
		if !dryRun {
			installCtx.ConfirmWeakChecksum = confirmWeakChecksum(stderr)
			installCtx.Progress = stderr
		}
		requestedVersion := s.Version
		if resolver, ok := provider.(dependencies.VersionResolver); ok {
			resolvedVersion, err := resolver.ResolveVersion(installCtx)
			if err != nil {
				output.Error(stderr, err)
				return 1
			}
			installCtx.Version = resolvedVersion
			installCtx.InstallDir = st.InstallDir(s.Name, resolvedVersion)
		}
		if dryRun {
			output.Printf(stdout, "planned install %s@%s", s.Name, requestedVersion)
		} else {
			output.Printf(stdout, "planning install %s@%s", s.Name, requestedVersion)
		}
		if installCtx.Version != requestedVersion {
			output.Printf(stdout, " -> %s", installCtx.Version)
		}
		output.EmptyLine(stdout)
		for _, line := range provider.Plan(installCtx) {
			output.Linef(stdout, "  %s", line)
		}
		if dryRun {
			continue
		}
		if err := provider.Install(installCtx); err != nil {
			output.Error(stderr, err)
			return 1
		}
		metadata := dependencies.InstallMetadata{
			ToolName:         s.Name,
			RequestedVersion: requestedVersion,
			ResolvedVersion:  installCtx.Version,
			InstalledAt:      time.Now().UTC(),
		}
		if metadataProvider, ok := provider.(dependencies.InstallMetadataProvider); ok {
			extra, err := metadataProvider.InstallMetadata(installCtx, requestedVersion)
			if err != nil {
				output.Error(stderr, err)
				return 1
			}
			metadata.Channel = extra.Channel
			metadata.RemoteNote = extra.RemoteNote
		}
		if err := dependencies.WriteInstallMetadata(installCtx.InstallDir, metadata); err != nil {
			output.Error(stderr, err)
			return 1
		}
		output.Line(stdout, "  install step completed")
	}
	return 0
}

func confirmWeakChecksum(stderr io.Writer) func(dependencies.WeakChecksumPrompt) bool {
	return func(prompt dependencies.WeakChecksumPrompt) bool {
		output.Warningf(stderr, "%s@%s has no %s checksum at %s", prompt.ToolName, prompt.Version, prompt.StrongChecksumType, prompt.StrongChecksumURL)
		output.Warningf(stderr, "%s is weaker verification. Archive: %s", prompt.WeakChecksumType, prompt.ArchiveURL)
		output.Promptf(stderr, "continue using %s checksum from %s? [y/N] ", prompt.WeakChecksumType, prompt.WeakChecksumURL)
		answer, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && strings.TrimSpace(answer) == "" {
			output.EmptyLine(stderr)
			return false
		}
		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "y", "yes":
			return true
		default:
			return false
		}
	}
}
