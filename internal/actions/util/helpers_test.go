package util_test

import (
	"errors"
	"strings"
	"testing"

	"tvm/internal/actions/util"
	"tvm/internal/actions/testutil"
	"tvm/internal/core"
	"tvm/internal/dependencies"
)

func TestResolveToolVersionResolvesAlias(t *testing.T) {
	ctx := core.Context{Registry: dependencies.NewRegistry()}
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "java", Resolved: "21.0.11"})

	got, err := util.ResolveToolVersion(ctx, "java", "lts")
	if err != nil {
		t.Fatalf("ResolveToolVersion(java, lts) error = %v", err)
	}
	if got != "21.0.11" {
		t.Fatalf("ResolveToolVersion(java, lts) = %q, want 21.0.11", got)
	}
}

func TestResolveToolVersionPreservesConcreteVersion(t *testing.T) {
	ctx := core.Context{Registry: dependencies.NewRegistry()}
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "node"})

	got, err := util.ResolveToolVersion(ctx, "node", "20.20.1")
	if err != nil {
		t.Fatalf("ResolveToolVersion(node, 20.20.1) error = %v", err)
	}
	if got != "20.20.1" {
		t.Fatalf("ResolveToolVersion(node, 20.20.1) = %q, want 20.20.1", got)
	}
}

func TestResolveToolVersionErrorsOnUnknownTool(t *testing.T) {
	ctx := core.Context{Registry: dependencies.NewRegistry()}

	_, err := util.ResolveToolVersion(ctx, "unknown", "1.0")
	if err == nil {
		t.Fatal("ResolveToolVersion(unknown, 1.0) = nil, want error")
	}
}

func TestResolveToolVersionErrorsOnResolutionFailure(t *testing.T) {
	ctx := core.Context{Registry: dependencies.NewRegistry()}
	ctx.Registry.Register(testutil.AddDefaultProvider{ToolName: "java", Err: errors.New("network error")})

	_, err := util.ResolveToolVersion(ctx, "java", "lts")
	if err == nil {
		t.Fatal("ResolveToolVersion(java, lts) = nil, want error")
	}
	if !strings.Contains(err.Error(), "network error") {
		t.Fatalf("error = %q, want network error", err.Error())
	}
}

func TestResolveToolVersionErrorsOnNonResolvingProvider(t *testing.T) {
	ctx := core.Context{Registry: dependencies.NewRegistry()}
	ctx.Registry.Register(testutil.NonResolving{ToolName: "python"})

	_, err := util.ResolveToolVersion(ctx, "python", "3.12")
	if err == nil {
		t.Fatal("ResolveToolVersion(python, 3.12) = nil, want error")
	}
}

func TestParseActivationArgsDefaultOnly(t *testing.T) {
	req, err := util.ParseActivationArgs([]string{"--default-only"})
	if err != nil {
		t.Fatalf("ParseActivationArgs() returned error: %v", err)
	}
	if !req.DefaultOnly {
		t.Fatal("DefaultOnly = false, want true")
	}
}

func TestParseActivationArgsNoneSelection(t *testing.T) {
	req, err := util.ParseActivationArgs([]string{"none"})
	if err != nil {
		t.Fatalf("ParseActivationArgs() returned error: %v", err)
	}
	if !req.EmptySelection {
		t.Fatal("EmptySelection = false, want true")
	}
	if len(req.Specs) != 0 {
		t.Fatalf("Specs = %#v, want none", req.Specs)
	}
}

func TestParseActivationArgsRejectsDuplicateTools(t *testing.T) {
	_, err := util.ParseActivationArgs([]string{"java@17", "node@20", "java@21"})
	if err == nil {
		t.Fatal("ParseActivationArgs() accepted duplicate tools")
	}
	if !strings.Contains(err.Error(), `duplicate tool "java"`) {
		t.Fatalf("error = %q, want duplicate tool error", err.Error())
	}
}

func TestParseRemoteSpecAcceptsToolAndSelector(t *testing.T) {
	tool, selector, err := util.ParseRemoteSpec("node@20-lts")
	if err != nil {
		t.Fatalf("ParseRemoteSpec() returned error: %v", err)
	}
	if tool != "node" || selector != "20-lts" {
		t.Fatalf("ParseRemoteSpec() = %q, %q; want node, 20-lts", tool, selector)
	}
}
