//go:build windows

package main

import (
	_ "embed"
	"os"
	"path/filepath"
)

//go:embed embed/ffmpeg-windows-amd64.exe
var ffmpegBinary []byte

// ffmpegPath extracts the embedded ffmpeg.exe to the cache dir (once) and
// returns its path, so the Windows binary is fully self-contained.
func ffmpegPath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "host-streamer")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	exe := filepath.Join(dir, "ffmpeg.exe")
	if info, statErr := os.Stat(exe); statErr != nil || info.Size() != int64(len(ffmpegBinary)) {
		if err := os.WriteFile(exe, ffmpegBinary, 0o755); err != nil {
			return "", err
		}
	}
	return exe, nil
}
