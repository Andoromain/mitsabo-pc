//go:build windows

package console

import (
	"syscall"
	"unsafe"
)

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode = kernel32.NewProc("SetConsoleMode")
	procSetOutputCP    = kernel32.NewProc("SetConsoleOutputCP")
	procSetCP          = kernel32.NewProc("SetConsoleCP")
)

const (
	enableEchoInput                 = 0x0004
	enableVirtualTerminalProcessing = 0x0004
)

func getMode(h syscall.Handle) (uint32, bool) {
	var m uint32
	r, _, _ := procGetConsoleMode.Call(uintptr(h), uintptr(unsafe.Pointer(&m)))
	return m, r != 0
}

func setMode(h syscall.Handle, m uint32) {
	procSetConsoleMode.Call(uintptr(h), uintptr(m))
}

// Setup : console en UTF-8 et couleurs ANSI.
func Setup() {
	procSetOutputCP.Call(65001)
	procSetCP.Call(65001)
	if h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE); err == nil {
		if m, ok := getMode(h); ok {
			setMode(h, m|enableVirtualTerminalProcessing)
		}
	}
}

func disableEcho() func() {
	h, err := syscall.GetStdHandle(syscall.STD_INPUT_HANDLE)
	if err != nil {
		return func() {}
	}
	m, ok := getMode(h)
	if !ok {
		return func() {}
	}
	setMode(h, m&^enableEchoInput)
	return func() { setMode(h, m) }
}
