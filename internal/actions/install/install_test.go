package install_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tvm/internal/actions/install"
	"tvm/internal/actions/testutil"
	"tvm/internal/config"
	"tvm/internal/dependencies"
)

func TestInstallRunsProviderInstall(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.InstallProvider{})

	var stdout, stderr bytes.Buffer
	code := install.Install(ctx, []string{"fake@1.0"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Install exit code = %d, stderr = %q", code, stderr.String())
	}
	markerPath := filepath.Join(ctx.Store.Root, "installs", "fake", "1.0", "installed.txt")
	content, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", markerPath, err)
	}
	if string(content) != "fake@1.0" {
		t.Fatalf("marker content = %q, want fake@1.0", string(content))
	}
	if !strings.Contains(stdout.String(), "planning install fake@1.0") {
		t.Fatalf("stdout = %q, want planning output", stdout.String())
	}
	if !strings.Contains(stdout.String(), "install step completed") {
		t.Fatalf("stdout = %q, want completed output", stdout.String())
	}
}

func TestInstallUsesResolvedVersionAndWritesMetadata(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.ResolvingInstallProvider{})

	var stdout, stderr bytes.Buffer
	code := install.Install(ctx, []string{"fake@20"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Install exit code = %d, stderr = %q", code, stderr.String())
	}
	markerPath := filepath.Join(ctx.Store.Root, "installs", "fake", "20.20.1", "installed.txt")
	content, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", markerPath, err)
	}
	if string(content) != "fake@20.20.1" {
		t.Fatalf("marker content = %q, want fake@20.20.1", string(content))
	}
	metadataContent, err := os.ReadFile(filepath.Join(ctx.Store.Root, "installs", "fake", "20.20.1", dependencies.MetadataFileName))
	if err != nil {
		t.Fatalf("ReadFile(metadata) returned error: %v", err)
	}
	var metadata dependencies.InstallMetadata
	if err := json.Unmarshal(metadataContent, &metadata); err != nil {
		t.Fatalf("Unmarshal(metadata) returned error: %v", err)
	}
	if metadata.RequestedVersion != "20" || metadata.ResolvedVersion != "20.20.1" {
		t.Fatalf("metadata = %#v, want requested/resolved versions", metadata)
	}
	if !strings.Contains(stdout.String(), "planning install fake@20 -> 20.20.1") {
		t.Fatalf("stdout = %q, want resolved planning output", stdout.String())
	}
}

func TestInstallWritesProviderMetadata(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(metadataProvider{})

	var stdout, stderr bytes.Buffer
	code := install.Install(ctx, []string{"node@lts"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Install exit code = %d, stderr = %q", code, stderr.String())
	}
	metadataContent, err := os.ReadFile(filepath.Join(ctx.Store.Root, "installs", "node", "20.20.1", dependencies.MetadataFileName))
	if err != nil {
		t.Fatalf("ReadFile(metadata) returned error: %v", err)
	}
	var metadata dependencies.InstallMetadata
	if err := json.Unmarshal(metadataContent, &metadata); err != nil {
		t.Fatalf("Unmarshal(metadata) returned error: %v", err)
	}
	if metadata.ToolName != "node" || metadata.RequestedVersion != "lts" || metadata.ResolvedVersion != "20.20.1" {
		t.Fatalf("metadata = %#v, want node requested/resolved versions", metadata)
	}
	if metadata.Channel != "lts" || metadata.RemoteNote != "lts/iron" {
		t.Fatalf("metadata = %#v, want provider channel/note", metadata)
	}
}

func TestPlanUsesResolvedVersionWithoutInstalling(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.ResolvingInstallProvider{})

	var stdout, stderr bytes.Buffer
	code := install.Plan(ctx, []string{"fake@20"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Plan exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "planned install fake@20 -> 20.20.1") {
		t.Fatalf("stdout = %q, want resolved planning output", stdout.String())
	}
	if !strings.Contains(stdout.String(), "source: test") {
		t.Fatalf("stdout = %q, want provider plan output", stdout.String())
	}
	markerPath := filepath.Join(ctx.Store.Root, "installs", "fake", "20.20.1", "installed.txt")
	if _, err := os.Stat(markerPath); !os.IsNotExist(err) {
		t.Fatalf("Stat(%q) error = %v, want not installed", markerPath, err)
	}
}

type metadataProvider struct {
	testutil.InstallProvider
}

func (metadataProvider) Name() string { return "node" }

func (metadataProvider) ResolveVersion(dependencies.InstallContext) (string, error) {
	return "20.20.1", nil
}

func (metadataProvider) InstallMetadata(dependencies.InstallContext, string) (dependencies.InstallMetadata, error) {
	return dependencies.InstallMetadata{Channel: "lts", RemoteNote: "lts/iron"}, nil
}

func TestInstallRejectsUnsupportedTool(t *testing.T) {
	ctx := testutil.TestContext(t)
	var stdout, stderr bytes.Buffer
	code := install.Install(ctx, []string{"python@3.12"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Install succeeded for unsupported tool")
	}
	if !strings.Contains(stderr.String(), `unsupported tool "python"`) {
		t.Fatalf("stderr = %q, want unsupported tool", stderr.String())
	}
}

func TestInstallUsesLocalConfigWhenNoInlineSpecs(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.InstallProvider{})
	cfg := config.New()
	cfg.Tools["fake"] = "1.0"
	if err := config.Save(config.LocalPath(ctx.CWD), cfg); err != nil {
		t.Fatalf("Save local config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := install.Install(ctx, nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Install exit code = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(ctx.Store.Root, "installs", "fake", "1.0", "installed.txt")); err != nil {
		t.Fatalf("fake install missing: %v", err)
	}
}

func TestPlanUsesConfigPathDirectoryAndDoesNotInstall(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.InstallProvider{})
	project := t.TempDir()
	cfg := config.New()
	cfg.Tools["fake"] = "2.0"
	if err := config.Save(config.LocalPath(project), cfg); err != nil {
		t.Fatalf("Save project config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := install.Plan(ctx, []string{"--config", project}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Plan exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "planned install fake@2.0") {
		t.Fatalf("stdout = %q, want fake plan", stdout.String())
	}
	if _, err := os.Stat(filepath.Join(ctx.Store.Root, "installs", "fake", "2.0", "installed.txt")); !os.IsNotExist(err) {
		t.Fatalf("fake install exists after plan, err = %v", err)
	}
}

func TestInstallRejectsMissingTools(t *testing.T) {
	ctx := testutil.TestContext(t)
	var stdout, stderr bytes.Buffer
	code := install.Install(ctx, nil, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Install succeeded without tools")
	}
	if !strings.Contains(stderr.String(), "no tools to install") {
		t.Fatalf("stderr = %q, want no tools", stderr.String())
	}
}

func TestPlanRejectsInvalidConfigCombination(t *testing.T) {
	ctx := testutil.TestContext(t)
	var stdout, stderr bytes.Buffer
	code := install.Plan(ctx, []string{"--config", ctx.CWD, "java@21"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Plan accepted --config with inline specs")
	}
	if !strings.Contains(stderr.String(), "cannot combine --config with inline tool specs") {
		t.Fatalf("stderr = %q, want combination error", stderr.String())
	}
}

func TestInstallStopsWhenResolverFails(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.FailingResolverProvider{})

	var stdout, stderr bytes.Buffer
	code := install.Install(ctx, []string{"fake@bad"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Install succeeded despite resolver failure")
	}
	if !strings.Contains(stderr.String(), "resolver failed") {
		t.Fatalf("stderr = %q, want resolver failure", stderr.String())
	}
}

func TestInstallStopsWhenProviderInstallFails(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.FailingInstallProvider{})

	var stdout, stderr bytes.Buffer
	code := install.Install(ctx, []string{"fake@1.0"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Install succeeded despite provider install failure")
	}
	if !strings.Contains(stderr.String(), "install failed") {
		t.Fatalf("stderr = %q, want install failure", stderr.String())
	}
}
