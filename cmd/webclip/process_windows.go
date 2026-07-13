//go:build windows

package main

import (
	"os"
	"os/exec"
)

func terminationSignals() []os.Signal {
	return []os.Signal{os.Interrupt}
}

func restartCurrentProcess(executable string) error {
	command := exec.Command(executable, os.Args[1:]...)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	return command.Start()
}
