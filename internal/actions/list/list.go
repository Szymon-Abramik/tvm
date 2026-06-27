package list

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"tvm/internal/actions/util"
	"tvm/internal/config"
	"tvm/internal/core"
	"tvm/internal/dependencies"
	"tvm/internal/environment"
	"tvm/internal/output"
	"tvm/internal/stringx"
)

// List wyświetla listę zainstalowanych narzędzi i ich wersji.
//
// Parametry:
//   - ctx: kontekst wykonania
//   - args: lista argumentów (opcjonalnie tool[@selector])
//   - stdout: wyjście standardowe
//   - stderr: wyjście błędów
//
// Zwraca:
//   - 0 gdy sukces
//   - 1 gdy błąd
func List(ctx core.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	filter, err := parseListFilter(args)
	if err != nil {
		output.Error(stderr, err)
		return 1
	}
	defaultVersions, err := loadDefaultVersions(ctx)
	if err != nil {
		output.Error(stderr, err)
		return 1
	}
	if err := validateListFilter(ctx, filter); err != nil {
		output.Error(stderr, err)
		return 1
	}
	activeVersions := environment.DecodeActiveTools(os.Getenv(environment.ActiveToolsEnv))

	root := ctx.Store.InstallsDir()
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			output.Linef(stdout, "no installed tools yet in %s", root)
			return 0
		}
		output.Error(stderr, err)
		return 1
	}
	if len(entries) == 0 {
		output.Linef(stdout, "no installed tools yet in %s", root)
		return 0
	}
	printed := false
	for _, toolEntry := range entries {
		if !toolEntry.IsDir() {
			continue
		}
		if filter.ToolName != "" && toolEntry.Name() != filter.ToolName {
			continue
		}
		versions, err := os.ReadDir(filepath.Join(root, toolEntry.Name()))
		if err != nil {
			continue
		}
		versionNames := installedVersionNames(versions)
		installed, err := dependencies.InstalledVersionsFromDirs(filepath.Join(root, toolEntry.Name()), toolEntry.Name(), versionNames)
		if err != nil {
			output.Error(stderr, err)
			return 1
		}
		versionNames = filterInstalledVersions(ctx, toolEntry.Name(), installed, filter.Selector)
		if len(versionNames) == 0 {
			continue
		}
		printed = true
		output.Printf(stdout, "%s", toolEntry.Name())
		if filter.Selector != "" {
			output.Printf(stdout, "@%s", filter.Selector)
		}
		output.Line(stdout, ":")
		for _, version := range stringx.Sorted(versionNames) {
			output.Linef(stdout, "%s%s%s", activeMarker(activeVersions, toolEntry.Name(), version), version, defaultMarker(ctx, defaultVersions, toolEntry.Name(), version, installed))
		}
	}
	if !printed && filter.ToolName != "" {
		output.Printf(stdout, "no installed versions found for %s", filter.ToolName)
		if filter.Selector != "" {
			output.Printf(stdout, "@%s", filter.Selector)
		}
		output.EmptyLine(stdout)
	}
	return 0
}

type listFilter struct {
	ToolName string
	Selector string
}

func parseListFilter(args []string) (listFilter, error) {
	if len(args) == 0 {
		return listFilter{}, nil
	}
	if len(args) != 1 {
		return listFilter{}, fmt.Errorf("usage: tvm ls [tool[@selector]]")
	}
	toolName, selector, err := util.ParseRemoteSpec(args[0])
	if err != nil {
		return listFilter{}, err
	}
	return listFilter{ToolName: toolName, Selector: selector}, nil
}

func filterInstalledVersions(ctx core.Context, toolName string, installed []dependencies.InstalledVersion, selector string) []string {
	versions := installedVersionNamesFromMetadata(installed)
	if selector == "" {
		return versions
	}
	provider, ok := ctx.Registry.Get(toolName)
	if !ok {
		return nil
	}
	if validator, ok := provider.(dependencies.VersionRequestValidator); ok {
		if err := validator.ValidateVersionRequest(selector); err != nil {
			return nil
		}
	}
	if resolver, ok := provider.(dependencies.InstalledVersionMetadataResolver); ok {
		if resolved, found := resolver.ResolveInstalledVersionWithMetadata(selector, installed); found {
			return []string{resolved}
		}
		return nil
	}
	if resolver, ok := provider.(dependencies.InstalledVersionResolver); ok {
		if resolved, found := resolver.ResolveInstalledVersion(selector, versions); found {
			return []string{resolved}
		}
		return nil
	}
	filtered := []string{}
	for _, version := range versions {
		if version == selector || dependencies.VersionMatchesPrefix(version, selector) {
			filtered = append(filtered, version)
		}
	}
	return filtered
}

func validateListFilter(ctx core.Context, filter listFilter) error {
	if filter.ToolName == "" {
		return nil
	}
	provider, ok := ctx.Registry.Get(filter.ToolName)
	if !ok {
		return fmt.Errorf("unsupported tool %q", filter.ToolName)
	}
	if filter.Selector == "" {
		return nil
	}
	if validator, ok := provider.(dependencies.VersionRequestValidator); ok {
		return validator.ValidateVersionRequest(filter.Selector)
	}
	return nil
}

func loadDefaultVersions(ctx core.Context) (map[string]string, error) {
	path := config.DefaultPath(ctx.Home)
	if !config.Exists(path) {
		return map[string]string{}, nil
	}
	cfg, err := config.Load(path)
	if err != nil {
		return nil, err
	}
	if err := config.ValidateConfig(ctx.Registry, path, cfg); err != nil {
		return nil, err
	}
	return cfg.Tools, nil
}

func installedVersionNames(entries []os.DirEntry) []string {
	versions := []string{}
	for _, version := range entries {
		if version.IsDir() && !strings.HasPrefix(version.Name(), ".") {
			versions = append(versions, version.Name())
		}
	}
	return versions
}

func installedVersionNamesFromMetadata(installed []dependencies.InstalledVersion) []string {
	versions := make([]string, 0, len(installed))
	for _, item := range installed {
		versions = append(versions, item.Version)
	}
	return versions
}

func activeMarker(active map[string]string, toolName string, version string) string {
	if active[toolName] == version {
		return "> "
	}
	return "  "
}

func defaultMarker(ctx core.Context, defaults map[string]string, toolName string, version string, installed []dependencies.InstalledVersion) string {
	defaultVersion := defaults[toolName]
	if defaultVersion == "" {
		return ""
	}
	if provider, ok := ctx.Registry.Get(toolName); ok {
		if resolver, ok := provider.(dependencies.InstalledVersionMetadataResolver); ok {
			if resolved, found := resolver.ResolveInstalledVersionWithMetadata(defaultVersion, installed); found {
				defaultVersion = resolved
			}
		} else if resolver, ok := provider.(dependencies.InstalledVersionResolver); ok {
			if resolved, found := resolver.ResolveInstalledVersion(defaultVersion, installedVersionNamesFromMetadata(installed)); found {
				defaultVersion = resolved
			}
		}
	}
	if defaultVersion == version {
		return " (default)"
	}
	return ""
}
