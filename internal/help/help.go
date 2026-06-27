package help

import (
	"io"
	"strings"

	"tvm/internal/output"
)

// Run uruchamia polecenie pomocy. Bez argumentów wyświetla pomoc globalną; z jednym argumentem wyświetla pomoc dla konkretnego polecenia.
//
// Parametry:
//   - args: lista argumentów (opcjonalnie temat pomocy)
//   - stdout: wyjście
//   - stderr: wyjście błędów
//
// Zwraca:
//   - 0 gdy sukces
//   - 1 gdy nieznany temat pomocy
func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	switch len(args) {
	case 0:
		Global(stdout)
		return 0
	case 1:
		if Command(args[0], stdout) {
			return 0
		}
		output.Errorf(stderr, "unknown help topic %q", args[0])
		output.EmptyLine(stderr)
		Global(stderr)
		return 1
	default:
		output.Errorf(stderr, "command %q accepts at most one topic: %v", "help", args)
		output.EmptyLine(stderr)
		Global(stderr)
		return 1
	}
}

// Global wyświetla globalny tekst pomocy TVM z listą wszystkich poleceń.
//
// Parametry:
//   - w: wyjście
func Global(w io.Writer) {
	output.Print(w, `tvm - tiny tool version manager

Usage:
  tvm COMMAND [ARGS]
  tvm help COMMAND

Project config:
  init       Create ./tvm.toml
  add        Add or remove tools in ./tvm.toml

Defaults and activation:
  default    Set or clear user-wide defaults
  shell      Activate tools in the current terminal

Install and discovery:
  install    Install configured or requested tools
  plan       Show what install would do
  ls         List installed versions
  ls-remote  List upstream versions

Diagnostics:
  current    Show active environment variables
  config     Show config and store paths

Shell integration:
  hook       Print shell integration

Run "tvm help COMMAND" for command-specific usage.
`)
}

// Command wyświetla pomoc dla konkretnego polecenia TVM.
//
// Parametry:
//   - command: nazwa polecenia
//   - w: wyjście
//
// Zwraca:
//   - true jeśli polecenie jest znane, false w przeciwnym razie
func Command(command string, w io.Writer) bool {
	switch strings.ToLower(strings.TrimSpace(command)) {
	case "init":
		output.Print(w, `Usage:
  tvm init

Create ./tvm.toml in the current directory.
`)
	case "add":
		output.Print(w, `Usage:
  tvm add node@20 java@21
  tvm add java@none

Update ./tvm.toml. Tool specs are written to the project config.
Use tool@none to remove one tool from the project config.
`)
	case "default":
		output.Print(w, `Usage:
  tvm default node@20 java@21
  tvm default java@none
  tvm default none

Update ~/.tvm/config.toml. Defaults are applied by the shell hook when no local config is active.
Use tool@none to remove one default, or none to clear all defaults.
`)
	case "shell":
		output.Print(w, `Usage:
  tvm shell
  tvm shell --config PATH
  tvm shell node@20 java@21
  tvm shell none

Activate tools in the current terminal through shell integration.
Without args, tvm uses ./tvm.toml, or default config if local config is missing.
Use --config PATH for a specific config file or directory.
Use inline specs for a temporary selection without writing files.
Use none to select no tools.
`)
	case "install":
		output.Print(w, `Usage:
  tvm install
  tvm install --config PATH
  tvm install node@20 java@21

Install tools into ~/.tvm/installs.
Without args, tvm installs ./tvm.toml, or default config if local config is missing.
Use --config PATH for a specific config file or directory.
Use inline specs to install requested tools without writing files.
`)
	case "plan":
		output.Print(w, `Usage:
  tvm plan
  tvm plan --config PATH
  tvm plan node@20 java@21

Show resolved versions, target directories, download URLs, and checksums without installing.
It uses the same selection rules as tvm install.
`)
	case "ls":
		output.Print(w, `Usage:
  tvm ls
  tvm ls tool
  tvm ls tool@selector

List installed versions from ~/.tvm/installs.
The active version is marked with > and the default version is marked with (default).
`)
	case "ls-remote":
		output.Print(w, `Usage:
  tvm ls-remote tool
  tvm ls-remote tool@selector

List versions available from the provider's upstream metadata.
Selectors can filter versions, for example node@lts, java@lts, maven@3.9, or gradle@8.
`)
	case "current":
		output.Print(w, `Usage:
  tvm current

Show environment variables controlled or inspected by tvm in the current terminal.
`)
	case "config":
		output.Print(w, `Usage:
  tvm config

Show local/default config paths, install store path, and supported tools.
`)
	case "hook":
		output.Print(w, `Usage:
  tvm hook bash
  tvm hook git-bash
  tvm hook powershell

Print shell integration code. Add the generated code to your shell startup file.
`)
	case "help":
		output.Print(w, `Usage:
  tvm help
  tvm help COMMAND

Show global help or command-specific help.
`)
	default:
		return false
	}
	return true
}
