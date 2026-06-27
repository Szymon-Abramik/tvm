package current_test

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"tvm/internal/actions/testutil"
	"tvm/internal/actions/current"
	"tvm/internal/dependencies"
	"tvm/internal/environment"
)

func TestCurrentPrintsActiveEnvironment(t *testing.T) {
	ctx := testutil.TestContext(t)
	t.Setenv("TVM_ACTIVE", "1")
	t.Setenv("TVM_SOURCE", "manual")
	t.Setenv(environment.ActiveToolsEnv, "java@21")
	t.Setenv("JAVA_HOME", "/tools/java")
	t.Setenv("NODE_HOME", "/tools/node")

	var stdout, stderr bytes.Buffer
	code := current.Current(ctx, nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Current exit code = %d, stderr = %q", code, stderr.String())
	}
	got := stdout.String()
	for _, want := range []string{"TVM_ACTIVE=1", "TVM_SOURCE=manual", "TVM_ACTIVE_TOOLS=java@21", "JAVA_HOME=/tools/java", "NODE_HOME=/tools/node"} {
		if !strings.Contains(got, want) {
			t.Fatalf("current output missing %q:\n%s", want, got)
		}
	}
}

func TestCurrentWithEmptyRegistry(t *testing.T) {
	ctx := testutil.TestContext(t)
	ctx.Registry = dependencies.NewRegistry()

	var stdout, stderr bytes.Buffer
	code := current.Current(ctx, nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Current exit code = %d, stderr = %q", code, stderr.String())
	}
	got := stdout.String()
	for _, want := range []string{"TVM_ACTIVE=", "TVM_SOURCE=", "TVM_HOME=", "PATH entries controlled by tvm"} {
		if !strings.Contains(got, want) {
			t.Fatalf("current output missing %q:\n%s", want, got)
		}
	}
}

func TestCurrentDoesNotRequireEnvironment(t *testing.T) {
	ctx := testutil.TestContext(t)
	for _, key := range []string{"TVM_ACTIVE", "TVM_SOURCE", environment.ActiveToolsEnv, "JAVA_HOME", "NODE_HOME"} {
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("Unsetenv(%q): %v", key, err)
		}
	}
	var stdout, stderr bytes.Buffer
	code := current.Current(ctx, nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Current exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "TVM_ACTIVE=") {
		t.Fatalf("stdout = %q, want current keys", stdout.String())
	}
}

func TestCurrentRejectsExtraArguments(t *testing.T) {
	ctx := testutil.TestContext(t)
	var stdout, stderr bytes.Buffer
	code := current.Current(ctx, []string{"extra"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Current accepted extra args")
	}
	if !strings.Contains(stderr.String(), "does not accept arguments") {
		t.Fatalf("stderr = %q, want extra args error", stderr.String())
	}
	if !strings.Contains(stderr.String(), "Usage:") {
		t.Fatalf("stderr = %q, want command help", stderr.String())
	}
	if stdout.String() != "" {
		t.Fatalf("stdout = %q, want empty stdout", stdout.String())
	}
}
