//go:build windows

package download

import "io"

func terminalWidth(io.Writer) (int, bool) {
	return 0, false
}
