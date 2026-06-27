package help

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunPrintsGlobalHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(nil, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run(nil) exit code = %d, stderr = %q", code, stderr.String())
	}
	for _, want := range []string{"Project config:", "Install and discovery:", `Run "tvm help COMMAND"`} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("stdout = %q, want %q", stdout.String(), want)
		}
	}
}

func TestRunPrintsCommandHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"install"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run(install) exit code = %d, stderr = %q", code, stderr.String())
	}
	for _, want := range []string{"tvm install --config PATH", "tvm install node@20 java@21"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("stdout = %q, want %q", stdout.String(), want)
		}
	}
}

func TestRunRejectsInvalidHelpTopics(t *testing.T) {
	tests := [][]string{
		{"unknown"},
		{"install", "plan"},
	}
	for _, args := range tests {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Run(args, &stdout, &stderr)
			if code == 0 {
				t.Fatalf("Run(%v) succeeded, want failure", args)
			}
			if !strings.Contains(stderr.String(), "tvm:") {
				t.Fatalf("stderr = %q, want tvm error", stderr.String())
			}
			if stdout.String() != "" {
				t.Fatalf("stdout = %q, want empty stdout", stdout.String())
			}
		})
	}
}
