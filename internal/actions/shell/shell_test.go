package shell_test

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"tvm/internal/actions/shell"
	"tvm/internal/actions/testutil"
	"tvm/internal/config"
)

func TestHookRendersSupportedShells(t *testing.T) {
	tests := map[string]string{
		"bash":       "tvm _activate bash",
		"git-bash":   "tvm _activate git-bash",
		"powershell": "_activate powershell",
	}
	for shellName, want := range tests {
		var stdout, stderr bytes.Buffer
		code := shell.Hook([]string{shellName}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("Hook(%q) exit code = %d, stderr = %q", shellName, code, stderr.String())
		}
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("Hook(%q) = %q, want %q", shellName, stdout.String(), want)
		}
	}
}

func TestHookRejectsMissingAndUnsupportedShell(t *testing.T) {
	for _, args := range [][]string{nil, []string{"fish"}} {
		var stdout, stderr bytes.Buffer
		code := shell.Hook(args, &stdout, &stderr)
		if code == 0 {
			t.Fatalf("Hook(%v) succeeded, want failure", args)
		}
		if stderr.String() == "" {
			t.Fatalf("Hook(%v) stderr is empty", args)
		}
	}
}

func TestActivateWithInlineSpecsRendersShellEnvironment(t *testing.T) {
	ctx := testutil.TestContext(t)
	testutil.InstallVersion(t, ctx, "java", "21")
	nodeDir := testutil.InstallVersion(t, ctx, "node", "20.20.1")
	testutil.MkdirAll(t, filepath.Join(nodeDir, "bin"))

	var stdout, stderr bytes.Buffer
	code := shell.Activate(ctx, []string{"bash", "java@21", "node@20.20.1"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Activate exit code = %d, stderr = %q", code, stderr.String())
	}
	got := stdout.String()
	for _, want := range []string{
		"export JAVA_HOME=",
		"export NODE_HOME=",
		"export TVM_ACTIVE_TOOLS='java@21;node@20.20.1'",
		"export PATH=",
		"\"${TVM_ORIGINAL_PATH}\"",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("activation missing %q:\n%s", want, got)
		}
	}
}

func TestActivateRejectsInstallWithoutMetadata(t *testing.T) {
	ctx := testutil.TestContext(t)
	testutil.MkdirAll(t, testutil.InstallDir(ctx, "java", "21"))

	var stdout, stderr bytes.Buffer
	code := shell.Activate(ctx, []string{"bash", "java@21"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Activate succeeded with install missing metadata")
	}
	if !strings.Contains(stderr.String(), "read install metadata") {
		t.Fatalf("stderr = %q, want read install metadata error", stderr.String())
	}
}

func TestActivateNoneRendersEmptySelection(t *testing.T) {
	ctx := testutil.TestContext(t)
	var stdout, stderr bytes.Buffer
	code := shell.Activate(ctx, []string{"bash", "none"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Activate exit code = %d, stderr = %q", code, stderr.String())
	}
	got := stdout.String()
	if !strings.Contains(got, "export PATH=\"${TVM_ORIGINAL_PATH}\"") {
		t.Fatalf("activation = %q, want original PATH restore", got)
	}
	if !strings.Contains(got, "export TVM_ACTIVE_TOOLS=''") {
		t.Fatalf("activation = %q, want empty active tools", got)
	}
	if strings.Contains(got, "JAVA_HOME") || strings.Contains(got, "NODE_HOME") {
		t.Fatalf("activation = %q, want no tool env", got)
	}
}

func TestActivateUsesLocalConfigBeforeDefaultConfig(t *testing.T) {
	ctx := testutil.TestContext(t)
	testutil.InstallVersion(t, ctx, "java", "17")
	local := config.New()
	local.Tools["java"] = "17"
	if err := config.Save(config.LocalPath(ctx.CWD), local); err != nil {
		t.Fatalf("Save local config: %v", err)
	}
	def := config.New()
	def.Tools["java"] = "21"
	if err := config.Save(config.DefaultPath(ctx.Home), def); err != nil {
		t.Fatalf("Save default config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := shell.Activate(ctx, []string{"bash"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Activate exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "TVM_ACTIVE_TOOLS='java@17'") {
		t.Fatalf("activation = %q, want local java@17", stdout.String())
	}
}

func TestActivateDefaultOnlyIgnoresLocalConfig(t *testing.T) {
	ctx := testutil.TestContext(t)
	testutil.InstallVersion(t, ctx, "java", "21")
	local := config.New()
	local.Tools["java"] = "17"
	if err := config.Save(config.LocalPath(ctx.CWD), local); err != nil {
		t.Fatalf("Save local config: %v", err)
	}
	def := config.New()
	def.Tools["java"] = "21"
	if err := config.Save(config.DefaultPath(ctx.Home), def); err != nil {
		t.Fatalf("Save default config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := shell.Activate(ctx, []string{"powershell", "--default-only"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Activate exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "$env:TVM_ACTIVE_TOOLS = 'java@21'") {
		t.Fatalf("activation = %q, want default java@21", stdout.String())
	}
}

func TestActivateWithConfigDirectory(t *testing.T) {
	ctx := testutil.TestContext(t)
	testutil.InstallVersion(t, ctx, "maven", "3.9.16")
	cfg := config.New()
	cfg.Tools["maven"] = "3.9.16"
	if err := config.Save(config.LocalPath(ctx.CWD), cfg); err != nil {
		t.Fatalf("Save config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := shell.Activate(ctx, []string{"bash", "--config", ctx.CWD}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Activate exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "TVM_ACTIVE_TOOLS='maven@3.9.16'") {
		t.Fatalf("activation = %q, want maven config", stdout.String())
	}
}

func TestActivateReturnsEmptyWhenNoConfig(t *testing.T) {
	ctx := testutil.TestContext(t)
	var stdout, stderr bytes.Buffer
	code := shell.Activate(ctx, []string{"bash"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Activate exit code = %d, stderr = %q", code, stderr.String())
	}
	if stdout.String() != "" {
		t.Fatalf("stdout = %q, want empty activation", stdout.String())
	}
}

func TestActivateRejectsInvalidArgumentCombinations(t *testing.T) {
	ctx := testutil.TestContext(t)
	tests := [][]string{
		{"bash", "--config", ctx.CWD, "java@21"},
		{"bash", "--config", ctx.CWD, "--default-only"},
		{"bash", "--unknown"},
		{"fish"},
		nil,
	}
	for _, args := range tests {
		var stdout, stderr bytes.Buffer
		code := shell.Activate(ctx, args, &stdout, &stderr)
		if code == 0 {
			t.Fatalf("Activate(%v) succeeded, stdout = %q", args, stdout.String())
		}
		if stderr.String() == "" {
			t.Fatalf("Activate(%v) stderr is empty", args)
		}
	}
}

func TestActivateRejectsUnsupportedProviderSelector(t *testing.T) {
	ctx := testutil.TestContext(t)
	var stdout, stderr bytes.Buffer
	code := shell.Activate(ctx, []string{"bash", "maven@lts"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Activate accepted unsupported maven selector")
	}
	if !strings.Contains(stderr.String(), `unsupported maven selector "lts"`) {
		t.Fatalf("stderr = %q, want unsupported selector", stderr.String())
	}
}

func TestShellWithoutHookExplainsIntegration(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := shell.ShellWithoutHook([]string{"java@21"}, &stdout, &stderr); code == 0 {
		t.Fatal("ShellWithoutHook succeeded, want failure")
	}
	if !strings.Contains(stderr.String(), "must run through shell integration") {
		t.Fatalf("stderr = %q, want integration guidance", stderr.String())
	}
}
