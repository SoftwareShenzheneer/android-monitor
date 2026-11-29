// Command host-streamer captures the laptop screen and streams it to a browser
// over Wi-Fi with sub-second latency, via WebRTC (MediaMTX, embedded).
//
//   Linux:   wf-recorder (capture) -> FFmpeg (H.264 -> FLV) -> MediaMTX (RTMP) -> browser (WebRTC)
//   Windows: FFmpeg (gdigrab capture + H.264) -> MediaMTX (RTMP) -> browser (WebRTC)
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/mdp/qrterminal/v3"
)

const (
	fifoPath   = "/tmp/screen.ts"
	streamPath = "desktop"
	rtmpURL    = "rtmp://localhost:1935/" + streamPath
)

// Minimal MediaMTX config: allow publishing to any path via the "all_others" wildcard.
const mediamtxConfig = "paths:\n  all_others:\n"

func main() {
	// Required tools (Linux only — Windows embeds ffmpeg).
	if runtime.GOOS == "linux" {
		for _, t := range []string{"ffmpeg", "wf-recorder"} {
			if _, err := exec.LookPath(t); err != nil {
				fmt.Fprintf(os.Stderr, "error: %s not found in PATH\n", t)
				os.Exit(1)
			}
		}
	}

	ff, err := ffmpegPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	ip := lanIP()
	url := fmt.Sprintf("http://%s:8889/%s", ip, streamPath)

	fmt.Println("\n  Wireless Monitor — host streamer")
	fmt.Printf("  Browser: %s\n", url)
	fmt.Println("  Open it on any device on the same Wi-Fi (sub-second latency).\n")
	qrterminal.Generate(url, qrterminal.L, os.Stdout)
	fmt.Println()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, ff); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("\nstopped.")
}

func run(ctx context.Context, ffmpeg string) error {
	// 1) start the embedded MediaMTX bridge.
	mtx, err := startMediaMTX()
	if err != nil {
		return err
	}
	mtxDone := make(chan error, 1)
	go func() { mtxDone <- mtx.Wait() }()

	waitForPort(1935) // MediaMTX's RTMP listener

	// 2) capture (Linux only) + push to MediaMTX.
	var capture *exec.Cmd
	var push *exec.Cmd

	if runtime.GOOS == "linux" {
		_ = os.Remove(fifoPath)
		if err := makeFifo(fifoPath); err != nil {
			return fmt.Errorf("create fifo: %w", err)
		}
		defer os.Remove(fifoPath)

		capture = exec.Command("wf-recorder",
			"-f", fifoPath,
			"-m", "mpegts",
			"-c", "libx264",
			"-p", "preset=veryfast",
			"-p", "tune=zerolatency",
			"-p", "g=30",
			"-r", "30",
			"-D",
		)
		capture.Stdout = os.Stdout
		capture.Stderr = os.Stderr
		if err := capture.Start(); err != nil {
			return fmt.Errorf("start wf-recorder: %w", err)
		}

		push = exec.Command(ffmpeg, "-hide_banner", "-loglevel", "error",
			"-i", fifoPath, "-c", "copy", "-f", "flv", rtmpURL)
	} else {
		// Windows: ffmpeg captures the desktop directly (GDI grab).
		push = exec.Command(ffmpeg, "-hide_banner", "-loglevel", "error",
			"-f", "gdigrab", "-framerate", "30", "-i", "desktop",
			"-c:v", "libx264", "-preset", "veryfast", "-tune", "zerolatency", "-g", "30",
			"-pix_fmt", "yuv420p",
			"-f", "flv", rtmpURL)
	}
	push.Stdout = os.Stdout
	push.Stderr = os.Stderr
	if err := push.Start(); err != nil {
		return fmt.Errorf("start ffmpeg: %w", err)
	}

	captureDone := make(chan error, 1)
	if capture != nil {
		go func() { captureDone <- capture.Wait() }()
	}
	pushDone := make(chan error, 1)
	go func() { pushDone <- push.Wait() }()

	// 3) supervise.
	select {
	case <-ctx.Done():
		interrupt(push)
		if capture != nil {
			interrupt(capture)
		}
		interrupt(mtx)
		return nil

	case err := <-mtxDone:
		interrupt(push)
		if capture != nil {
			interrupt(capture)
		}
		if err != nil {
			return fmt.Errorf("MediaMTX exited: %w", err)
		}
		return errors.New("MediaMTX stopped")

	case err := <-captureDone:
		interrupt(push)
		interrupt(mtx)
		if err != nil {
			return fmt.Errorf("wf-recorder exited: %w", err)
		}
		return errors.New("wf-recorder stopped")

	case err := <-pushDone:
		interrupt(mtx)
		if capture != nil {
			interrupt(capture)
		}
		if err != nil {
			return fmt.Errorf("ffmpeg exited: %w", err)
		}
		return errors.New("ffmpeg stopped")
	}
}

func interrupt(cmd *exec.Cmd) {
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Signal(os.Interrupt)
	}
}

// startMediaMTX extracts the embedded MediaMTX binary to the user cache dir and
// runs it with a minimal config. Reuses the binary across runs.
func startMediaMTX() (*exec.Cmd, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "host-streamer")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	exe := filepath.Join(dir, mediamtxExeName)
	if info, statErr := os.Stat(exe); statErr != nil || info.Size() != int64(len(mediamtxBinary)) {
		if err := os.WriteFile(exe, mediamtxBinary, 0o755); err != nil {
			return nil, err
		}
	}
	cfg := filepath.Join(dir, "mediamtx.yml")
	if err := os.WriteFile(cfg, []byte(mediamtxConfig), 0o644); err != nil {
		return nil, err
	}

	cmd := exec.Command(exe, cfg)
	cmd.Dir = dir // keep MediaMTX's generated files (auto.crt/key) out of the project dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}

// waitForPort blocks until localhost:port accepts a connection (or ~15s).
func waitForPort(port int) {
	for i := 0; i < 60; i++ {
		c, err := net.DialTimeout("tcp", fmt.Sprintf("localhost:%d", port), 400*time.Millisecond)
		if err == nil {
			_ = c.Close()
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// lanIP returns the most likely LAN IPv4 address: a private (RFC1918) address
// on an up, non-loopback, non-virtual interface (skips VPN/TUN, docker, etc.).
func lanIP() string {
	if ifaces, err := net.Interfaces(); err == nil {
		for _, ifc := range ifaces {
			if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
				continue
			}
			name := strings.ToLower(ifc.Name)
			if strings.Contains(name, "tun") || strings.Contains(name, "tap") ||
				strings.Contains(name, "mihomo") || strings.Contains(name, "docker") ||
				strings.Contains(name, "veth") || strings.Contains(name, "virbr") {
				continue
			}
			if ip := firstPrivate(ifc); ip != "" {
				return ip
			}
		}
	}
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.To4() != nil && rfc1918(ipnet.IP) {
				return ipnet.IP.String()
			}
		}
	}
	return "127.0.0.1"
}

func firstPrivate(ifc net.Interface) string {
	addrs, err := ifc.Addrs()
	if err != nil {
		return ""
	}
	for _, a := range addrs {
		if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.To4() != nil && rfc1918(ipnet.IP) {
			return ipnet.IP.String()
		}
	}
	return ""
}

// rfc1918 reports whether ip is in 10/8, 172.16/12, or 192.168/16.
func rfc1918(ip net.IP) bool {
	v4 := ip.To4()
	if v4 == nil {
		return false
	}
	return v4[0] == 10 ||
		(v4[0] == 172 && v4[1]&0xf0 == 16) ||
		(v4[0] == 192 && v4[1] == 168)
}
