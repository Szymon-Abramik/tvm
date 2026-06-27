//go:build !windows

package download

import (
	"io"
	"syscall"
	"unsafe"
)

type fdWriter interface {
	Fd() uintptr
}

func terminalWidth(w io.Writer) (int, bool) {
	file, ok := w.(fdWriter)
	if !ok {
		return 0, false
	}
	var size struct {
		rows uint16
		cols uint16
		x    uint16
		y    uint16
	}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, file.Fd(), uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&size)))
	if errno != 0 || size.cols == 0 {
		return 0, false
	}
	return int(size.cols), true
}
