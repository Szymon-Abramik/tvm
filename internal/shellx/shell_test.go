package shellx

import (
	"strings"
	"testing"

	"tvm/internal/environment"
)

func TestBashSingleQuoteEscapes(t *testing.T) {
	got := bashSingleQuote("it's a test")
	want := `'it'\''s a test'`
	if got != want {
		t.Fatalf("bashSingleQuote() = %q, want %q", got, want)
	}
}

func TestPowerShellSingleQuoteEscapes(t *testing.T) {
	got := powerShellSingleQuote("it's a test")
	want := `'it''s a test'`
	if got != want {
		t.Fatalf("powerShellSingleQuote() = %q, want %q", got, want)
	}
}

func TestRenderHookUsesDefaultTerminologyOnly(t *testing.T) {
	got := RenderHook(Bash)
	for _, want := range []string{"--default-only", "TVM_AUTO_DEFAULT"} {
		if !strings.Contains(got, want) {
			t.Fatalf("hook missing %q: %q", want, got)
		}
	}
	if !strings.Contains(got, "__tvm_status=$?") || !strings.Contains(got, `return "$__tvm_status"`) {
		t.Fatalf("hook does not preserve activation exit status: %q", got)
	}
	if strings.Contains(got, "_activate bash --default-only 2>/dev/null") {
		t.Fatalf("hook hides auto-default activation errors: %q", got)
	}
	if !strings.Contains(got, "TVM_AUTO_DEFAULT_STATUS=$?") || !strings.Contains(got, `if [ "$TVM_AUTO_DEFAULT_STATUS" = "0" ]; then`) {
		t.Fatalf("hook does not guard auto-default eval by exit status: %q", got)
	}
}

func TestRenderPowerShellHookShowsAutoDefaultErrors(t *testing.T) {
	got := RenderHook(PowerShell)
	if strings.Contains(got, "_activate powershell --default-only 2>$null") {
		t.Fatalf("powershell hook hides auto-default activation errors: %q", got)
	}
	if strings.Contains(got, "[string[]]$Args") {
		t.Fatalf("powershell hook uses reserved $Args parameter:\n%s", got)
	}
	for _, want := range []string{
		"[string[]]$TvmArgs",
		"$TvmArgs.Count -gt 0",
		"@TvmArgs",
		`Write-Warning "tvm executable not found in PATH. PowerShell integration was not loaded."`,
		"$__tvm_status = $LASTEXITCODE",
		"if ($__tvm_status -ne 0)",
		"$global:LASTEXITCODE = $__tvm_status",
		"$script:TVM_AUTO_DEFAULT_STATUS = $LASTEXITCODE",
		"if ($script:TVM_AUTO_DEFAULT_STATUS -eq 0)",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("powershell hook missing %q:\n%s", want, got)
		}
	}
}

func TestRenderBashActivateExportsEnvAndRestoresOriginalPathBase(t *testing.T) {
	got := RenderActivate(Bash, environment.Activation{
		PathEntries: []string{"/tools/java/bin", "/tools/node/bin"},
		Env: map[string]string{
			"JAVA_HOME":                "/tools/java",
			environment.ActiveToolsEnv: "java@21;node@20",
		},
		EnvKeys:  []string{"JAVA_HOME", environment.ActiveToolsEnv},
		Warnings: []string{"warn me"},
	})

	for _, want := range []string{
		"export PATH='/tools/java/bin':'/tools/node/bin':\"${TVM_ORIGINAL_PATH}\"",
		"hash -r 2>/dev/null || true",
		"export JAVA_HOME='/tools/java'",
		"export TVM_ACTIVE_TOOLS='java@21;node@20'",
		"export TVM_ENV_KEYS='JAVA_HOME:TVM_ACTIVE_TOOLS'",
		"echo 'warn me' >&2",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("activation missing %q:\n%s", want, got)
		}
	}
	for _, removed := range []string{"TVM_OLD_PS1", "export PS1=", "(tvm)"} {
		if strings.Contains(got, removed) {
			t.Fatalf("activation contains prompt marker %q:\n%s", removed, got)
		}
	}
}

func TestRenderPowerShellActivate(t *testing.T) {
	got := RenderActivate(PowerShell, environment.Activation{
		PathEntries: []string{`C:\tools\java\bin`},
		Env: map[string]string{
			"JAVA_HOME": `C:\tools\java`,
		},
		EnvKeys: []string{"JAVA_HOME"},
	})

	for _, want := range []string{
		`$env:PATH = 'C:\tools\java\bin;' + $env:TVM_ORIGINAL_PATH`,
		`$env:JAVA_HOME = 'C:\tools\java'`,
		`$env:TVM_ENV_KEYS = 'JAVA_HOME'`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("powershell activation missing %q:\n%s", want, got)
		}
	}
}

func TestActivationEscapesCustomEnvValues(t *testing.T) {
	activation := environment.Activation{
		Env:     map[string]string{"MY_VAR": "value with ' quote and $ dollar"},
		EnvKeys: []string{"MY_VAR"},
	}

	bash := RenderActivate(Bash, activation)
	for _, want := range []string{
		"export MY_VAR='value with '\\'' quote and $ dollar'",
		"export TVM_ENV_KEYS='MY_VAR'",
	} {
		if !strings.Contains(bash, want) {
			t.Fatalf("bash activation missing %q:\n%s", want, bash)
		}
	}

	powerShell := RenderActivate(PowerShell, activation)
	for _, want := range []string{
		"$env:MY_VAR = 'value with '' quote and $ dollar'",
		"$env:TVM_ENV_KEYS = 'MY_VAR'",
	} {
		if !strings.Contains(powerShell, want) {
			t.Fatalf("powershell activation missing %q:\n%s", want, powerShell)
		}
	}
}
