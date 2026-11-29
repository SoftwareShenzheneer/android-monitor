//go:build linux

package main

import "syscall"

// makeFifo creates a named pipe at path. Linux/Unix only.
func makeFifo(path string) error {
	return syscall.Mkfifo(path, 0o600)
}
