package add_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"tvm/internal/actions/testutil"
	"tvm/internal/actions/add"
	"tvm/internal/config"
	"tvm/internal/dependencies"
)

func TestAddMergesLocalConfigAndRejectsMissingSpecs(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "java", Resolved: "21.0.0"})
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "node", Resolved: "20.0.0"})

	cfg := config.New()
	cfg.Tools["java"] = "17"
	if err := config.Save(config.LocalPath(ctx.CWD), cfg); err != nil {
		t.Fatalf("Save local config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := add.Add(ctx, []string{"node@20", "java@21"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Add exit code = %d, stderr = %q", code, stderr.String())
	}
	loaded, err := config.Load(config.LocalPath(ctx.CWD))
	if err != nil {
		t.Fatalf("Load local config: %v", err)
	}
	if loaded.Tools["java"] != "21.0.0" || loaded.Tools["node"] != "20.0.0" {
		t.Fatalf("tools = %#v, want merged tools", loaded.Tools)
	}

	stdout.Reset()
	stderr.Reset()
	code = add.Add(ctx, nil, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Add succeeded without specs")
	}
	if !strings.Contains(stderr.String(), "usage: tvm add") {
		t.Fatalf("stderr = %q, want usage", stderr.String())
	}
}

func TestAddToolNoneRemovesToolFromLocalConfig(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "java"})
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "node"})

	cfg := config.New()
	cfg.Tools["java"] = "21"
	cfg.Tools["node"] = "24"
	if err := config.Save(config.LocalPath(ctx.CWD), cfg); err != nil {
		t.Fatalf("Save local config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := add.Add(ctx, []string{"java@none"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Add exit code = %d, stderr = %q", code, stderr.String())
	}
	loaded, err := config.Load(config.LocalPath(ctx.CWD))
	if err != nil {
		t.Fatalf("Load local config: %v", err)
	}
	if _, ok := loaded.Tools["java"]; ok {
		t.Fatalf("java tool still present: %#v", loaded.Tools)
	}
	if got := loaded.Tools["node"]; got != "24" {
		t.Fatalf("node tool = %q, want 24", got)
	}
	if !strings.Contains(stdout.String(), "java = none") {
		t.Fatalf("stdout = %q, want java none message", stdout.String())
	}
}

func TestAddRejectsUnknownTool(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()

	var stdout, stderr bytes.Buffer
	code := add.Add(ctx, []string{"python@3.12"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Add succeeded for unknown tool")
	}
	if !strings.Contains(stderr.String(), `unsupported tool "python"`) {
		t.Fatalf("stderr = %q, want unsupported tool", stderr.String())
	}
}

func TestAddRejectsNonResolvingProvider(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.NonResolving{ToolName: "python"})

	var stdout, stderr bytes.Buffer
	code := add.Add(ctx, []string{"python@3.12"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Add succeeded for non-resolving provider")
	}
	if !strings.Contains(stderr.String(), "does not support version resolution") {
		t.Fatalf("stderr = %q, want version resolution error", stderr.String())
	}
}

func TestAddRejectsResolutionFailure(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "java", Err: errors.New("bad version")})

	var stdout, stderr bytes.Buffer
	code := add.Add(ctx, []string{"java@bad"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Add succeeded despite resolution failure")
	}
	if !strings.Contains(stderr.String(), "bad version") {
		t.Fatalf("stderr = %q, want resolution error", stderr.String())
	}
}
