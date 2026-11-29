//go:build linux

package main

// ffmpegPath returns the system ffmpeg on Linux. (wf-recorder still depends on
// system ffmpeg libraries, so bundling the CLI buys little here.)
func ffmpegPath() (string, error) {
	return "ffmpeg", nil
}
