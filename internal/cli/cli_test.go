package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"tvm/internal/actions/testutil"
	"tvm/internal/core"
	"tvm/internal/dependencies"
	"tvm/internal/store"
)

func TestHelpCommandDispatches(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("TVM_HOME", "")
	code, stdout, stderr := runCLI([]string{"help"})
	if code != 0 {
		t.Fatalf("help exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "tvm - tiny tool version manager") {
		t.Fatalf("stdout = %q, want help", stdout)
	}
	for _, want := range []string{
		"Project config:",
		"Defaults and activation:",
		"Install and discovery:",
		"Diagnostics:",
		"Shell integration:",
		`Run "tvm help COMMAND" for command-specific usage.`,
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("stdout = %q, want help entry %q", stdout, want)
		}
	}
	if strings.Contains(stdout, "tvm install --config PATH") || strings.Contains(stdout, "tvm shell --config PATH") {
		t.Fatalf("stdout = %q, want detailed usage only in command help", stdout)
	}
}

func TestCommandHelpDispatches(t *testing.T) {
	tests := map[string][]string{
		"shell": {
			"tvm shell --config PATH",
			"tvm shell node@20 java@21",
			"tvm shell none",
		},
		"install": {
			"tvm install --config PATH",
			"tvm install node@20 java@21",
		},
		"plan": {
			"tvm plan --config PATH",
			"tvm plan node@20 java@21",
		},
		"ls-remote": {
			"tvm ls-remote tool@selector",
		},
	}
	for command, wants := range tests {
		t.Run(command, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("TVM_HOME", "")
			code, stdout, stderr := runCLI([]string{"help", command})
			if code != 0 {
				t.Fatalf("help %s exit code = %d, stderr = %q", command, code, stderr)
			}
			for _, want := range wants {
				if !strings.Contains(stdout, want) {
					t.Fatalf("stdout = %q, want %q", stdout, want)
				}
			}
		})
	}
}

func TestNoArgsPrintsHelp(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("TVM_HOME", "")
	code, stdout, stderr := runCLI(nil)
	if code != 0 {
		t.Fatalf("no-args exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Usage:") {
		t.Fatalf("stdout = %q, want usage", stdout)
	}
}

func TestNoArgCommandsRejectExtraArguments(t *testing.T) {
	tests := [][]string{
		{"current", "extra"},
		{"config", "extra"},
	}
	for _, args := range tests {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("TVM_HOME", "")
			code, _, stderr := runCLI(args)
			if code == 0 {
				t.Fatalf("Run(%v) succeeded, want failure", args)
			}
			if !strings.Contains(stderr, "does not accept arguments") {
				t.Fatalf("stderr = %q, want extra args error", stderr)
			}
			if !strings.Contains(stderr, "Usage:") {
				t.Fatalf("stderr = %q, want help", stderr)
			}
		})
	}
}

func TestHelpRejectsUnknownOrTooManyTopics(t *testing.T) {
	tests := [][]string{
		{"help", "unknown"},
		{"help", "shell", "install"},
	}
	for _, args := range tests {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("TVM_HOME", "")
			code, _, stderr := runCLI(args)
			if code == 0 {
				t.Fatalf("Run(%v) succeeded, want failure", args)
			}
			if !strings.Contains(stderr, "tvm:") {
				t.Fatalf("stderr = %q, want tvm error", stderr)
			}
			if !strings.Contains(stderr, "Usage:") {
				t.Fatalf("stderr = %q, want global help", stderr)
			}
		})
	}
}

func TestGlobalCommandIsRemoved(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("TVM_HOME", "")
	code, _, stderr := runCLI([]string{"global", "java@21"})
	if code == 0 {
		t.Fatal("global command succeeded, want failure")
	}
	if !strings.Contains(stderr, `unknown command "global"`) {
		t.Fatalf("stderr = %q, want unknown command", stderr)
	}
}

func TestDefaultCommandDispatches(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("TVM_HOME", "")
	registry := dependencies.NewRegistry()
	registry.Register(testutil.AddDefaultProvider{ToolName: "java", Resolved: "21.0.11"})
	withContext(t, core.Context{
		CWD:      t.TempDir(),
		Home:     home,
		Store:    store.New(home, ""),
		Registry: registry,
	})
	code, stdout, stderr := runCLI([]string{"default", "java@21"})
	if code != 0 {
		t.Fatalf("default exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "updated default config") {
		t.Fatalf("stdout = %q, want default update message", stdout)
	}
}

func TestInitAddConfigAndListDispatch(t *testing.T) {
	home := t.TempDir()
	cwd := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("TVM_HOME", "")
	chdir(t, cwd)
	registry := dependencies.NewRegistry()
	registry.Register(testutil.AddDefaultProvider{ToolName: "java", Resolved: "25.0.3"})
	registry.Register(testutil.AddDefaultProvider{ToolName: "node", Resolved: "24.18.0"})
	withContext(t, core.Context{
		CWD:      cwd,
		Home:     home,
		Store:    store.New(home, ""),
		Registry: registry,
	})

	code, stdout, stderr := runCLI([]string{"init"})
	if code != 0 {
		t.Fatalf("init exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "created") {
		t.Fatalf("stdout = %q, want created", stdout)
	}

	code, stdout, stderr = runCLI([]string{"add", "java@21"})
	if code != 0 {
		t.Fatalf("add exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, `java = "25.0.3"`) {
		t.Fatalf("stdout = %q, want java update", stdout)
	}

	code, stdout, stderr = runCLI([]string{"config"})
	if code != 0 {
		t.Fatalf("config exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "supported tools:") {
		t.Fatalf("stdout = %q, want config output", stdout)
	}

	code, stdout, stderr = runCLI([]string{"ls"})
	if code != 0 {
		t.Fatalf("ls exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "no installed tools yet") {
		t.Fatalf("stdout = %q, want no installs", stdout)
	}
}

func TestPlanCommandDispatches(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("TVM_HOME", "")
	code, stdout, stderr := runCLI([]string{"plan", "java@11.0.28"})
	if code != 0 {
		t.Fatalf("plan exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "planned install java@11.0.28") {
		t.Fatalf("stdout = %q, want plan output", stdout)
	}
}

func TestHookShellCurrentAndRemoteDispatch(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("TVM_HOME", "")

	code, stdout, stderr := runCLI([]string{"hook", "bash"})
	if code != 0 {
		t.Fatalf("hook exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "tvm _activate bash") {
		t.Fatalf("stdout = %q, want bash hook", stdout)
	}

	code, _, stderr = runCLI([]string{"shell", "java@21"})
	if code == 0 {
		t.Fatal("shell without hook succeeded")
	}
	if !strings.Contains(stderr, "must run through shell integration") {
		t.Fatalf("stderr = %q, want shell guidance", stderr)
	}

	code, stdout, stderr = runCLI([]string{"current"})
	if code != 0 {
		t.Fatalf("current exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "TVM_ACTIVE=") {
		t.Fatalf("stdout = %q, want current output", stdout)
	}

	code, _, stderr = runCLI([]string{"ls-remote", "unknown@1"})
	if code == 0 {
		t.Fatal("ls-remote unknown succeeded")
	}
	if !strings.Contains(stderr, `unsupported tool "unknown"`) {
		t.Fatalf("stderr = %q, want unsupported tool", stderr)
	}
}

func runCLI(args []string) (int, string, string) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := Run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func chdir(t *testing.T, dir string) {
	t.Helper()
	previous, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir(%q): %v", dir, err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(previous); err != nil {
			t.Fatalf("restore cwd %q: %v", previous, err)
		}
	})
}

func withContext(t *testing.T, ctx core.Context) {
	t.Helper()
	previous := newContext
	newContext = func() (core.Context, error) {
		return ctx, nil
	}
	t.Cleanup(func() {
		newContext = previous
	})
}
