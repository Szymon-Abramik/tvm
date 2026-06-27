package list_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tvm/internal/actions/list"
	"tvm/internal/actions/testutil"
	"tvm/internal/config"
	"tvm/internal/dependencies"
	"tvm/internal/environment"
)

func TestListMarksActiveAndDefaultVersions(t *testing.T) {
	ctx := testutil.TestContext(t)
	t.Setenv(environment.ActiveToolsEnv, "java@17;node@20")
	testutil.InstallVersion(t, ctx, "java", "17")
	testutil.InstallVersion(t, ctx, "java", "21")
	testutil.InstallVersion(t, ctx, "node", "20")
	cfg := config.New()
	cfg.Tools["java"] = "21"
	cfg.Tools["node"] = "20"
	if err := config.Save(config.DefaultPath(ctx.Home), cfg); err != nil {
		t.Fatalf("Save default config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := list.List(ctx, nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("List exit code = %d, stderr = %q", code, stderr.String())
	}
	want := "java:\n> 17\n  21 (default)\nnode:\n> 20 (default)\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestListWithoutActiveToolsOnlyMarksDefault(t *testing.T) {
	ctx := testutil.TestContext(t)
	t.Setenv(environment.ActiveToolsEnv, "")
	testutil.InstallVersion(t, ctx, "java", "17")
	testutil.InstallVersion(t, ctx, "java", "21")
	cfg := config.New()
	cfg.Tools["java"] = "21"
	if err := config.Save(config.DefaultPath(ctx.Home), cfg); err != nil {
		t.Fatalf("Save default config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := list.List(ctx, nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("List exit code = %d, stderr = %q", code, stderr.String())
	}
	want := "java:\n  17\n  21 (default)\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestListDoesNotMarkDefaultWhenDefaultConfigIsMissing(t *testing.T) {
	ctx := testutil.TestContext(t)
	t.Setenv(environment.ActiveToolsEnv, "")
	testutil.InstallVersion(t, ctx, "java", "25")
	testutil.InstallVersion(t, ctx, "node", "24.18.0")

	var stdout, stderr bytes.Buffer
	code := list.List(ctx, nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("List exit code = %d, stderr = %q", code, stderr.String())
	}
	if strings.Contains(stdout.String(), "(default)") {
		t.Fatalf("stdout = %q, want no default marker without default config", stdout.String())
	}
}

func TestListMarksDefaultSelectorOnInstalledVersion(t *testing.T) {
	ctx := testutil.TestContext(t)
	t.Setenv(environment.ActiveToolsEnv, "node@20.20.1")
	testutil.InstallVersion(t, ctx, "node", "20.20.1")
	cfg := config.New()
	cfg.Tools["node"] = "20"
	if err := config.Save(config.DefaultPath(ctx.Home), cfg); err != nil {
		t.Fatalf("Save default config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := list.List(ctx, nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("List exit code = %d, stderr = %q", code, stderr.String())
	}
	want := "node:\n> 20.20.1 (default)\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestListMarksDefaultNodeLTSUsingInstallMetadata(t *testing.T) {
	ctx := testutil.TestContext(t)
	t.Setenv(environment.ActiveToolsEnv, "node@20.20.1")
	ltsDir := testutil.InstallDir(ctx, "node", "20.20.1")
	testutil.InstallVersion(t, ctx, "node", "20.20.1")
	testutil.InstallVersion(t, ctx, "node", "23.5.0")
	if err := dependencies.WriteInstallMetadata(ltsDir, dependencies.InstallMetadata{
		ToolName:         "node",
		RequestedVersion: "lts",
		ResolvedVersion:  "20.20.1",
		Channel:          "lts",
		RemoteNote:       "lts/iron",
	}); err != nil {
		t.Fatalf("WriteInstallMetadata() returned error: %v", err)
	}
	cfg := config.New()
	cfg.Tools["node"] = "lts"
	if err := config.Save(config.DefaultPath(ctx.Home), cfg); err != nil {
		t.Fatalf("Save default config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := list.List(ctx, nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("List exit code = %d, stderr = %q", code, stderr.String())
	}
	want := "node:\n> 20.20.1 (default)\n  23.5.0\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestListFiltersByTool(t *testing.T) {
	ctx := testutil.TestContext(t)
	t.Setenv(environment.ActiveToolsEnv, "java@25;node@24.18.0")
	testutil.InstallVersion(t, ctx, "java", "25")
	testutil.InstallVersion(t, ctx, "node", "24.18.0")

	var stdout, stderr bytes.Buffer
	code := list.List(ctx, []string{"java"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("List exit code = %d, stderr = %q", code, stderr.String())
	}
	want := "java:\n> 25\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestListFiltersByToolSelector(t *testing.T) {
	ctx := testutil.TestContext(t)
	t.Setenv(environment.ActiveToolsEnv, "node@24.18.0")
	testutil.InstallVersion(t, ctx, "node", "22.21.1")
	testutil.InstallVersion(t, ctx, "node", "24.18.0")

	var stdout, stderr bytes.Buffer
	code := list.List(ctx, []string{"node@24"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("List exit code = %d, stderr = %q", code, stderr.String())
	}
	want := "node@24:\n> 24.18.0\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestListFiltersByLTSSelector(t *testing.T) {
	ctx := testutil.TestContext(t)
	t.Setenv(environment.ActiveToolsEnv, "java@25")
	testutil.InstallVersion(t, ctx, "java", "21.0.11")
	testutil.InstallVersion(t, ctx, "java", "25")

	var stdout, stderr bytes.Buffer
	code := list.List(ctx, []string{"java@lts"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("List exit code = %d, stderr = %q", code, stderr.String())
	}
	want := "java@lts:\n> 25\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestListFiltersNodeLTSByInstallMetadata(t *testing.T) {
	ctx := testutil.TestContext(t)
	t.Setenv(environment.ActiveToolsEnv, "node@20.20.1")
	ltsDir := testutil.InstallDir(ctx, "node", "20.20.1")
	testutil.InstallVersion(t, ctx, "node", "20.20.1")
	testutil.InstallVersion(t, ctx, "node", "23.5.0")
	if err := dependencies.WriteInstallMetadata(ltsDir, dependencies.InstallMetadata{
		ToolName:         "node",
		RequestedVersion: "lts",
		ResolvedVersion:  "20.20.1",
		Channel:          "lts",
		RemoteNote:       "lts/iron",
	}); err != nil {
		t.Fatalf("WriteInstallMetadata() returned error: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := list.List(ctx, []string{"node@lts"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("List exit code = %d, stderr = %q", code, stderr.String())
	}
	want := "node@lts:\n> 20.20.1\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestListReportsMissingInstallMetadata(t *testing.T) {
	ctx := testutil.TestContext(t)
	testutil.MkdirAll(t, testutil.InstallDir(ctx, "node", "20.20.1"), testutil.InstallDir(ctx, "node", "23.5.0"))

	var stdout, stderr bytes.Buffer
	code := list.List(ctx, []string{"node@lts"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("List succeeded with missing install metadata")
	}
	if !strings.Contains(stderr.String(), "read install metadata") {
		t.Fatalf("stderr = %q, want read install metadata error", stderr.String())
	}
}

func TestListRejectsUnsupportedSelector(t *testing.T) {
	ctx := testutil.TestContext(t)
	testutil.InstallVersion(t, ctx, "maven", "3.9.16")

	var stdout, stderr bytes.Buffer
	code := list.List(ctx, []string{"maven@lts"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("List accepted unsupported selector")
	}
	if !strings.Contains(stderr.String(), `unsupported maven selector "lts"`) {
		t.Fatalf("stderr = %q, want unsupported selector", stderr.String())
	}
}

func TestListReportsNoInstalledVersionsForFilter(t *testing.T) {
	ctx := testutil.TestContext(t)
	testutil.InstallVersion(t, ctx, "node", "22.21.1")

	var stdout, stderr bytes.Buffer
	code := list.List(ctx, []string{"node@24"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("List exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "no installed versions found for node@24") {
		t.Fatalf("stdout = %q, want no installed filtered versions", stdout.String())
	}
}

func TestListNoInstalledTools(t *testing.T) {
	ctx := testutil.TestContext(t)
	var stdout, stderr bytes.Buffer
	code := list.List(ctx, nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("List exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "no installed tools yet") {
		t.Fatalf("stdout = %q, want no installed tools message", stdout.String())
	}
}

func TestListReportsInvalidDefaultConfig(t *testing.T) {
	ctx := testutil.TestContext(t)
	testutil.InstallVersion(t, ctx, "java", "21")
	if err := os.MkdirAll(filepath.Join(ctx.Home, ".tvm"), 0o755); err != nil {
		t.Fatalf("MkdirAll default dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(ctx.Home, ".tvm", "config.toml"), []byte("broken"), 0o644); err != nil {
		t.Fatalf("write default config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := list.List(ctx, nil, &stdout, &stderr)
	if code == 0 {
		t.Fatal("List succeeded with invalid default config")
	}
	if !strings.Contains(stderr.String(), "expected key = value") {
		t.Fatalf("stderr = %q, want parse error", stderr.String())
	}
}
