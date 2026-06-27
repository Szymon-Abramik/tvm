package configaction_test

import (
	"bytes"
	"strings"
	"testing"

	"tvm/internal/actions/testutil"
	"tvm/internal/actions/config"
)

func TestConfigReportsPathsAndSupportedTools(t *testing.T) {
	ctx := testutil.TestContext(t)
	var stdout, stderr bytes.Buffer
	code := configaction.Config(ctx, nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Config exit code = %d, stderr = %q", code, stderr.String())
	}
	got := stdout.String()
	for _, want := range []string{"local config:", "default config:", "install store:", "supported tools:", "java", "node", "maven", "gradle"} {
		if !strings.Contains(got, want) {
			t.Fatalf("config output missing %q:\n%s", want, got)
		}
	}
}

func TestConfigRejectsExtraArguments(t *testing.T) {
	ctx := testutil.TestContext(t)
	var stdout, stderr bytes.Buffer
	code := configaction.Config(ctx, []string{"extra"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("Config accepted extra args")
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
