package shellx

import (
	"fmt"
	"strings"

	"tvm/internal/environment"
	"tvm/internal/stringx"
)

// ShellKind identyfikuje obsługiwane rodzaje powłok dla składni aktywacji środowiska.
type ShellKind string

const (
	// Bash to rodzaj powłoki Bash (Linux/macOS).
	Bash ShellKind = "bash"
	// GitBash to rodzaj powłoki Git Bash (Windows).
	GitBash ShellKind = "git-bash"
	// PowerShell to rodzaj powłoki PowerShell (Windows).
	PowerShell ShellKind = "powershell"
)

// ParseKind przekształca nazwę powłoki na odpowiadającą jej stałą ShellKind.
//
// Parametry:
//   - raw: surowa nazwa powłoki (bash, git-bash, powershell)
//
// Zwraca:
//   - ShellKind
//   - błąd gdy powłoka nie jest obsługiwana
func ParseKind(raw string) (ShellKind, error) {
	switch strings.ToLower(raw) {
	case "bash":
		return Bash, nil
	case "git-bash", "gitbash":
		return GitBash, nil
	case "powershell", "pwsh", "ps":
		return PowerShell, nil
	default:
		return "", fmt.Errorf("unsupported shell %q; expected bash, git-bash, or powershell", raw)
	}
}

// RenderHook generuje kod integracji powłoki (hook) dla wskazanego rodzaju.
//
// Parametry:
//   - kind: rodzaj powłoki
//
// Zwraca:
//   - łańcuch z kodem do ewaluacji w powłoce
func RenderHook(kind ShellKind) string {
	switch kind {
	case Bash:
		return bashHook("bash")
	case GitBash:
		return bashHook("git-bash")
	case PowerShell:
		return powerShellHook()
	default:
		return ""
	}
}

// RenderActivate generuje skrypt aktywacji środowiska dla wskazanej powłoki na podstawie struktury Activation.
//
// Parametry:
//   - kind: rodzaj powłoki
//   - activation: struktura opisująca zmiany środowiska
//
// Zwraca:
//   - łańcuch ze skryptem aktywacji do ewaluacji w powłoce
func RenderActivate(kind ShellKind, activation environment.Activation) string {
	switch kind {
	case Bash, GitBash:
		return renderBashActivate(kind, activation)
	case PowerShell:
		return renderPowerShellActivate(activation)
	default:
		return ""
	}
}

func bashHook(kind string) string {
	return fmt.Sprintf(`# tvm shell integration
# Add this block to ~/.bashrc or ~/.bash_profile.
tvm() {
  if [ "$#" -gt 0 ] && [ "$1" = "shell" ]; then
    shift
    local __tvm_script __tvm_status
    __tvm_script="$(command tvm _activate %s "$@")"
    __tvm_status=$?
    if [ "$__tvm_status" -ne 0 ]; then return "$__tvm_status"; fi
    eval "$__tvm_script"
  else
    command tvm "$@"
  fi
}

# Apply ~/.tvm/config.toml defaults automatically when a new terminal starts.
# Set TVM_AUTO_DEFAULT=0 before loading this hook to disable it.
TVM_AUTO_DEFAULT_VALUE="${TVM_AUTO_DEFAULT:-1}"
if [ "$TVM_AUTO_DEFAULT_VALUE" != "0" ]; then
  TVM_AUTO_DEFAULT_SCRIPT="$(command tvm _activate %s --default-only)"
  TVM_AUTO_DEFAULT_STATUS=$?
  if [ "$TVM_AUTO_DEFAULT_STATUS" = "0" ]; then
    eval "$TVM_AUTO_DEFAULT_SCRIPT"
  fi
fi
unset TVM_AUTO_DEFAULT_VALUE TVM_AUTO_DEFAULT_SCRIPT TVM_AUTO_DEFAULT_STATUS
`, kind, kind)
}

func powerShellHook() string {
	return `# tvm PowerShell integration
# Add this block to your $PROFILE.
$script:TVM_BIN = (Get-Command tvm -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1).Source
if (-not $script:TVM_BIN) {
  $script:TVM_BIN = (Get-Command tvm.exe -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1).Source
}
if (-not $script:TVM_BIN) {
  Write-Warning "tvm executable not found in PATH. PowerShell integration was not loaded."
  return
}

function tvm {
  param([Parameter(ValueFromRemainingArguments=$true)][string[]]$TvmArgs)
  if ($TvmArgs.Count -gt 0 -and $TvmArgs[0] -eq "shell") {
    $rest = @()
    if ($TvmArgs.Count -gt 1) { $rest = $TvmArgs[1..($TvmArgs.Count - 1)] }
    $__tvm_script = & $script:TVM_BIN _activate powershell @rest | Out-String
    $__tvm_status = $LASTEXITCODE
    if ($__tvm_status -ne 0) {
      $global:LASTEXITCODE = $__tvm_status
      return
    }
    Invoke-Expression $__tvm_script
  } else {
    & $script:TVM_BIN @TvmArgs
  }
}

# Apply ~/.tvm/config.toml defaults automatically when a new terminal starts.
# Set TVM_AUTO_DEFAULT=0 before loading this hook to disable it.
$script:TVM_AUTO_DEFAULT_VALUE = if ($env:TVM_AUTO_DEFAULT) { $env:TVM_AUTO_DEFAULT } else { "1" }
if ($script:TVM_AUTO_DEFAULT_VALUE -ne "0") {
  $script:TVM_AUTO_DEFAULT_SCRIPT = & $script:TVM_BIN _activate powershell --default-only | Out-String
  $script:TVM_AUTO_DEFAULT_STATUS = $LASTEXITCODE
  if ($script:TVM_AUTO_DEFAULT_STATUS -eq 0) {
    Invoke-Expression $script:TVM_AUTO_DEFAULT_SCRIPT
  }
}
Remove-Variable -Name TVM_AUTO_DEFAULT_VALUE -Scope Script -ErrorAction SilentlyContinue
Remove-Variable -Name TVM_AUTO_DEFAULT_SCRIPT -Scope Script -ErrorAction SilentlyContinue
Remove-Variable -Name TVM_AUTO_DEFAULT_STATUS -Scope Script -ErrorAction SilentlyContinue
`
}

func renderBashActivate(kind ShellKind, a environment.Activation) string {
	var b strings.Builder
	b.WriteString("# tvm activation script\n")
	b.WriteString("if [ -n \"${TVM_ENV_KEYS+x}\" ]; then\n")
	b.WriteString("  for key in ${TVM_ENV_KEYS//:/ }; do unset \"$key\"; done\n")
	b.WriteString("fi\n")
	b.WriteString("if [ -z \"${TVM_ORIGINAL_PATH+x}\" ]; then export TVM_ORIGINAL_PATH=\"$PATH\"; fi\n")

	pathEntries := activationPathsForShell(kind, a.PathEntries)
	if len(pathEntries) > 0 {
		quotedEntries := make([]string, 0, len(pathEntries))
		for _, entry := range pathEntries {
			quotedEntries = append(quotedEntries, bashSingleQuote(entry))
		}
		b.WriteString("export PATH=")
		b.WriteString(strings.Join(quotedEntries, ":"))
		b.WriteString(":\"${TVM_ORIGINAL_PATH}\"\n")
	} else {
		b.WriteString("export PATH=\"${TVM_ORIGINAL_PATH}\"\n")
	}
	b.WriteString("hash -r 2>/dev/null || true\n")

	keys := stringx.SortedMapKeys(a.Env)
	for _, key := range keys {
		b.WriteString("export ")
		b.WriteString(key)
		b.WriteString("=")
		b.WriteString(bashSingleQuote(activationEnvValueForShell(kind, key, a.Env[key])))
		b.WriteString("\n")
	}
	b.WriteString("export TVM_ENV_KEYS=")
	b.WriteString(bashSingleQuote(strings.Join(a.EnvKeys, ":")))
	b.WriteString("\n")
	for _, warning := range a.Warnings {
		b.WriteString("echo ")
		b.WriteString(bashSingleQuote(warning))
		b.WriteString(" >&2\n")
	}
	return b.String()
}

func renderPowerShellActivate(a environment.Activation) string {
	var b strings.Builder
	b.WriteString("# tvm activation script\n")
	b.WriteString("if (Test-Path Env:TVM_ENV_KEYS) { foreach ($key in ($env:TVM_ENV_KEYS -split ';')) { if ($key) { Remove-Item \"Env:$key\" -ErrorAction SilentlyContinue } } }\n")
	b.WriteString("if (-not (Test-Path Env:TVM_ORIGINAL_PATH)) { $env:TVM_ORIGINAL_PATH = $env:PATH }\n")
	sep := ";"
	if len(a.PathEntries) > 0 {
		pathValue := strings.Join(a.PathEntries, sep) + sep
		b.WriteString("$env:PATH = ")
		b.WriteString(powerShellSingleQuote(pathValue))
		b.WriteString(" + $env:TVM_ORIGINAL_PATH\n")
	} else {
		b.WriteString("$env:PATH = $env:TVM_ORIGINAL_PATH\n")
	}
	keys := stringx.SortedMapKeys(a.Env)
	for _, key := range keys {
		b.WriteString("$env:")
		b.WriteString(key)
		b.WriteString(" = ")
		b.WriteString(powerShellSingleQuote(a.Env[key]))
		b.WriteString("\n")
	}
	b.WriteString("$env:TVM_ENV_KEYS = ")
	b.WriteString(powerShellSingleQuote(strings.Join(a.EnvKeys, ";")))
	b.WriteString("\n")
	for _, warning := range a.Warnings {
		b.WriteString("Write-Error ")
		b.WriteString(powerShellSingleQuote(warning))
		b.WriteString("\n")
	}
	return b.String()
}
