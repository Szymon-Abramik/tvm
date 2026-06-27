package output

import (
	"fmt"
	"io"
)

// Print wypisuje wartość do podanego pisarza bez znaku nowej linii.
//
// Parametry:
//   - w: strumień wyjściowy
//   - value: tekst do wypisania
func Print(w io.Writer, value string) {
	fmt.Fprint(w, value)
}

// Printf wypisuje sformatowany tekst do podanego pisarza bez znaku nowej linii.
//
// Parametry:
//   - w: strumień wyjściowy
//   - format: format zgodny z fmt.Printf
//   - args: argumenty do formatu
func Printf(w io.Writer, format string, args ...any) {
	fmt.Fprintf(w, format, args...)
}

// Line wypisuje wartość do podanego pisarza zakończoną znakiem nowej linii.
//
// Parametry:
//   - w: strumień wyjściowy
//   - value: tekst do wypisania
func Line(w io.Writer, value string) {
	fmt.Fprintln(w, value)
}

// Linef wypisuje sformatowany tekst zakończony znakiem nowej linii.
//
// Parametry:
//   - w: strumień wyjściowy
//   - format: format zgodny z fmt.Printf
//   - args: argumenty do formatu
func Linef(w io.Writer, format string, args ...any) {
	fmt.Fprintf(w, format+"\n", args...)
}

// EmptyLine wypisuje pustą linię do podanego pisarza.
//
// Parametry:
//   - w: strumień wyjściowy
func EmptyLine(w io.Writer) {
	fmt.Fprintln(w)
}

// Usage wypisuje komunikat użycia w formacie "usage: <wartość>".
//
// Parametry:
//   - w: strumień wyjściowy
//   - value: opis użycia
func Usage(w io.Writer, value string) {
	Linef(w, "usage: %s", value)
}

// Error wypisuje błąd w formacie "tvm: <błąd>".
//
// Parametry:
//   - w: strumień wyjściowy
//   - err: błąd do wypisania
func Error(w io.Writer, err error) {
	Linef(w, "tvm: %v", err)
}

// Errorf wypisuje sformatowany błąd w formacie "tvm: <komunikat>".
//
// Parametry:
//   - w: strumień wyjściowy
//   - format: format błędu
//   - args: argumenty do formatu
func Errorf(w io.Writer, format string, args ...any) {
	Linef(w, "tvm: "+format, args...)
}

// Warningf wypisuje sformatowane ostrzeżenie w formacie "warning: <komunikat>".
//
// Parametry:
//   - w: strumień wyjściowy
//   - format: format ostrzeżenia
//   - args: argumenty do formatu
func Warningf(w io.Writer, format string, args ...any) {
	Linef(w, "warning: "+format, args...)
}

// Promptf wypisuje sformatowany prompt do podanego pisarza (bez znaku nowej linii).
//
// Parametry:
//   - w: strumień wyjściowy
//   - format: format prompta
//   - args: argumenty do formatu
func Promptf(w io.Writer, format string, args ...any) {
	fmt.Fprintf(w, format, args...)
}
