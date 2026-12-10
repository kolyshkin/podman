package main

import (
	"syscall"
)

func setUMask() {
	// Be sure we can create directories with 0755 mode.
	syscall.Umask(0o022)
}

func earlyInitHook() {
	setUMask()
}
