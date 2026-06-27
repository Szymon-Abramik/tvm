package main

import (
	"os"

	"tvm/internal/cli"
)

// main jest punktem wejścia programu TVM.
//
// Zwraca:
//   - kod wyjścia: 0 gdy sukces, 1 gdy błąd
func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
