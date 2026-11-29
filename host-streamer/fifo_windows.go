//go:build windows

package main

import "errors"

// makeFifo is unused on Windows (capture is done by ffmpeg directly).
func makeFifo(path string) error {
	return errors.New("named pipes are not used on Windows")
}
