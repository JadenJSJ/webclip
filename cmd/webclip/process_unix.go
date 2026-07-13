//go:build !windows

package main

import (
	"os"
	"syscall"
)

func terminationSignals() []os.Signal {
	return []os.Signal{os.Interrupt, syscall.SIGTERM}
}

func restartCurrentProcess(executable string) error {
	return syscall.Exec(executable, os.Args, os.Environ())
}
