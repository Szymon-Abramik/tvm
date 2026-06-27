package init_test

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"tvm/internal/actions/testutil"
	initpkg "tvm/internal/actions/init"
	"tvm/internal/config"
)

func TestInitCreatesLocalConfigFromDefaults(t *testing.T) {
	ctx := testutil.TestContext(t)
	defaultPath := config.DefaultPath(ctx.Home)
	defaultCfg := config.New()
	defaultCfg.Tools["java"] = "25.0.3"
	defaultCfg.Tools["node"] = "24.18.0"
	if err := config.Save(defaultPath, defaultCfg); err != nil {
		t.Fatalf("Save default config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := initpkg.Init(ctx, nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Init exit code = %d, stderr = %q", code, stderr.String())
	}
	cfg, err := config.Load(config.LocalPath(ctx.CWD))
	if err != nil {
		t.Fatalf("Load local config: %v", err)
	}
	if len(cfg.Tools) == 0 {
		t.Fatalf("tools = %#v, want default tools", cfg.Tools)
	}
	if cfg.Tools["java"] != "25.0.3" || cfg.Tools["node"] != "24.18.0" {
		t.Fatalf("tools = %#v, want current init defaults", cfg.Tools)
	}
	if len(cfg.Settings) != 0 || len(cfg.Env) != 0 {
		t.Fatalf("config = %#v, want only default tools", cfg)
	}

	stdout.Reset()
	stderr.Reset()
	code = initpkg.Init(ctx, nil, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Init overwrote existing config")
	}
	if !strings.Contains(stderr.String(), "already exists") {
		t.Fatalf("stderr = %q, want already exists", stderr.String())
	}
}

func TestInitStripsSettingsAndEnvFromDefaultConfig(t *testing.T) {
	ctx := testutil.TestContext(t)
	defaultPath := config.DefaultPath(ctx.Home)
	defaultCfg := config.New()
	defaultCfg.Settings["store_dir"] = "/custom"
	defaultCfg.Tools["java"] = "21.0.11"
	defaultCfg.Env["MY_VAR"] = "value"
	if err := config.Save(defaultPath, defaultCfg); err != nil {
		t.Fatalf("Save default config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := initpkg.Init(ctx, nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Init exit code = %d, stderr = %q", code, stderr.String())
	}
	cfg, err := config.Load(config.LocalPath(ctx.CWD))
	if err != nil {
		t.Fatalf("Load local config: %v", err)
	}
	if len(cfg.Settings) != 0 {
		t.Fatalf("Settings = %#v, want empty", cfg.Settings)
	}
	if len(cfg.Env) != 0 {
		t.Fatalf("Env = %#v, want empty", cfg.Env)
	}
	if cfg.Tools["java"] != "21.0.11" {
		t.Fatalf("java = %q, want 21.0.11", cfg.Tools["java"])
	}
}

func TestInitFailsOnMalformedDefaultConfig(t *testing.T) {
	ctx := testutil.TestContext(t)
	defaultPath := config.DefaultPath(ctx.Home)
	config.Save(defaultPath, config.New())
	if err := os.WriteFile(defaultPath, []byte("invalid toml [[[["), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := initpkg.Init(ctx, nil, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Init succeeded despite malformed default config")
	}
	if config.Exists(config.LocalPath(ctx.CWD)) {
		t.Fatal("Init wrote local config despite error")
	}
}

func TestInitCreatesEmptyConfigWhenNoDefaults(t *testing.T) {
	ctx := testutil.TestContext(t)
	var stdout, stderr bytes.Buffer
	code := initpkg.Init(ctx, nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Init exit code = %d, stderr = %q", code, stderr.String())
	}
	cfg, err := config.Load(config.LocalPath(ctx.CWD))
	if err != nil {
		t.Fatalf("Load local config: %v", err)
	}
	if len(cfg.Tools) != 0 {
		t.Fatalf("tools = %#v, want empty tools", cfg.Tools)
	}
}

func TestInitRejectsArguments(t *testing.T) {
	ctx := testutil.TestContext(t)
	var stdout, stderr bytes.Buffer
	code := initpkg.Init(ctx, []string{"java@21"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Init accepted arguments")
	}
	if !strings.Contains(stderr.String(), "usage: tvm init") {
		t.Fatalf("stderr = %q, want usage", stderr.String())
	}
}
