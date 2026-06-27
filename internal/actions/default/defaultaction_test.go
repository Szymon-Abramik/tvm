package defaultaction_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"tvm/internal/actions/testutil"
	"tvm/internal/actions/default"
	"tvm/internal/config"
	"tvm/internal/dependencies"
)

func TestDefaultWritesDeduplicatedDefaultConfig(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "java"})
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "node"})

	var stdout, stderr bytes.Buffer
	code := defaultaction.Default(ctx, []string{"java@21", "node@20"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Default exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `java = "21"`) {
		t.Fatalf("stdout = %q, want updated java", stdout.String())
	}
	cfg, err := config.Load(config.DefaultPath(ctx.Home))
	if err != nil {
		t.Fatalf("Load default config: %v", err)
	}
	if got := cfg.Tools["java"]; got != "21" {
		t.Fatalf("java default = %q, want 21", got)
	}
	if got := cfg.Tools["node"]; got != "20" {
		t.Fatalf("node default = %q, want 20", got)
	}
}

func TestDefaultMergesExistingConfig(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "java", Resolved: "17"})
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "node", Resolved: "20.0.0"})

	cfg := config.New()
	cfg.Tools["java"] = "17"
	if err := config.Save(config.DefaultPath(ctx.Home), cfg); err != nil {
		t.Fatalf("Save default config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := defaultaction.Default(ctx, []string{"node@20"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Default exit code = %d, stderr = %q", code, stderr.String())
	}
	loaded, err := config.Load(config.DefaultPath(ctx.Home))
	if err != nil {
		t.Fatalf("Load default config: %v", err)
	}
	if loaded.Tools["java"] != "17" || loaded.Tools["node"] != "20.0.0" {
		t.Fatalf("tools = %#v, want merged default tools", loaded.Tools)
	}
}

func TestDefaultNoneClearsDefaultTools(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "java"})
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "node"})

	var stdout, stderr bytes.Buffer
	if code := defaultaction.Default(ctx, []string{"java@21", "node@24"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Default(set) exit code = %d, stderr = %q", code, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code := defaultaction.Default(ctx, []string{"none"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Default(none) exit code = %d, stderr = %q", code, stderr.String())
	}
	cfg, err := config.Load(config.DefaultPath(ctx.Home))
	if err != nil {
		t.Fatalf("Load default config: %v", err)
	}
	if len(cfg.Tools) != 0 {
		t.Fatalf("Tools = %#v, want no default tools", cfg.Tools)
	}
	if !strings.Contains(stdout.String(), "no default tools selected") {
		t.Fatalf("stdout = %q, want no default message", stdout.String())
	}
}

func TestDefaultToolNoneRemovesOnlyThatTool(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "java"})
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "node"})

	var stdout, stderr bytes.Buffer
	if code := defaultaction.Default(ctx, []string{"java@21", "node@24"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Default(set) exit code = %d, stderr = %q", code, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code := defaultaction.Default(ctx, []string{"java@none"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Default(java@none) exit code = %d, stderr = %q", code, stderr.String())
	}
	cfg, err := config.Load(config.DefaultPath(ctx.Home))
	if err != nil {
		t.Fatalf("Load default config: %v", err)
	}
	if _, ok := cfg.Tools["java"]; ok {
		t.Fatalf("java default still present: %#v", cfg.Tools)
	}
	if got := cfg.Tools["node"]; got != "24" {
		t.Fatalf("node default = %q, want 24", got)
	}
	if !strings.Contains(stdout.String(), "java = none") {
		t.Fatalf("stdout = %q, want java none message", stdout.String())
	}
}

func TestDefaultRejectsMissingSpecs(t *testing.T) {
	ctx := testutil.TestContext(t)
	var stdout, stderr bytes.Buffer
	code := defaultaction.Default(ctx, nil, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Default succeeded without specs")
	}
	if !strings.Contains(stderr.String(), "usage: tvm default") {
		t.Fatalf("stderr = %q, want usage", stderr.String())
	}
}

func TestDefaultRejectsUnknownTool(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()

	var stdout, stderr bytes.Buffer
	code := defaultaction.Default(ctx, []string{"python@3.12"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Default succeeded for unknown tool")
	}
	if !strings.Contains(stderr.String(), `unsupported tool "python"`) {
		t.Fatalf("stderr = %q, want unsupported tool", stderr.String())
	}
}

func TestDefaultRejectsResolutionFailure(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "java", Err: errors.New("bad version")})

	var stdout, stderr bytes.Buffer
	code := defaultaction.Default(ctx, []string{"java@bad"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Default succeeded despite resolution failure")
	}
	if !strings.Contains(stderr.String(), "bad version") {
		t.Fatalf("stderr = %q, want resolution error", stderr.String())
	}
}
