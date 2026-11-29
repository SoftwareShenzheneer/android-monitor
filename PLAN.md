# Wireless Monitor — Development Plan

## Context

A **wireless monitor**: the laptop's screen (Arch/Hyprland now, Windows later) is streamed
over Wi-Fi to a **browser on any device** with sub-second latency (WebRTC). No input is sent
back to the laptop — display-only. This is a learning project, built step by step.

Decisions made:
- **Linux (Arch/Hyprland) first**, Windows as a later milestone.
- **Both reading text and watching motion** → target low latency (~100–300 ms) *and* crisp,
  readable text.
- **Host side is a single command/executable** (a real program on Linux, an `.exe` on Windows)
  that, when launched, prints the URL and a **QR code** any device can scan to pair.

**Scope note — what this is (and isn't):** a point-to-point **live screen mirror** (the family
of Moonlight/Sunshine, Parsec, Steam Link), *not* video-on-demand (Netflix). Netflix pre-encodes
stored content and serves it over a CDN with adaptive bitrate + DRM; we capture a live screen,
encode in real time, and push it over the LAN with low latency. What the two share is the
backbone: FFmpeg + H.264 — the same toolkit Netflix, YouTube, Twitch, and OBS use.

Current state of this machine (verified):
- Repo is scaffolded. PipeWire present.
- **Installed now**: FFmpeg 9.1, `wf-recorder` 0.6.0, `vainfo`, Go, MediaMTX (embedded in `host-streamer`).
- **Dropped**: the native Android app — the browser (WebRTC) is the primary client.

---

## Architecture

Three pieces, two of which we build:

```
[Laptop screen]
      │  capture (Hyprland portal / Windows gdigrab)
      ▼
[FFmpeg]  →  H.264 encode  →  RTMP push
      ▲
      │ launched & supervised by
[host-streamer]  (Go; embeds MediaMTX + ffmpeg)  → prints URL + QR
                                                     │
                                                     │  any device opens the URL
                                                     ▼
[MediaMTX]  →  WebRTC  →  [Browser]  (phone, tablet, laptop, TV, …)
```

### Why these choices (the non-obvious parts)

1. **Browser + WebRTC as the receiver.** Browsers can't read a raw `tcp://` MPEG-TS stream —
   they only speak HTTP/WebSocket/WebRTC. So we push the stream to **MediaMTX**, which fans it
   out to any browser over **WebRTC** (sub-second) with HLS as a fallback. This makes the
   receiver universal: any device with a browser is a wireless display, with no app to install.
2. **Host orchestrator in Go.** One small source file → one static binary per OS
   (`host-streamer` on Linux, `host-streamer.exe` on Windows via `GOOS=windows go build`),
   no runtime to install on the laptop. It supervises FFmpeg, finds the LAN IP, and renders a
   QR code in the terminal. Go is readable and easy to pick up. We do *not* reimplement
   screen capture/encoding — FFmpeg does the hard part.
3. **Hyprland capture via `wf-recorder`** — you can't `x11grab` on Wayland. Capture uses
   `wf-recorder` (wlr-screencopy; installed and maintained) → FFmpeg. `wl-screenrec` was
   **dropped** (its Rust FFmpeg bindings don't build against FFmpeg 9).
   This is the least-certain link, so it's **validated first in a spike**, before any app code.
4. **No client to build.** The browser is the client, so there's nothing to install or maintain
   on the receiving device. The host is one self-contained binary (MediaMTX + ffmpeg embedded).

---

## Supported systems

The plan is platform-agnostic. Currently supported: **Linux** (Arch/Hyprland). **Windows** and **macOS** — following soon.

---

## Milestones

### Milestone 0 — Spike: prove the risky bits before writing any app

Goal: get a known-good **"Hyprland screen → H.264 → MPEG-TS → TCP"** pipeline, verified on the
phone via VLC, *before* building anything custom.

- FFmpeg (`n9.1`), `wf-recorder` (`0.6.0`), `vainfo`, and the portal deps are **already installed**
  (`wl-screenrec` failed to build against FFmpeg 9 and was dropped).
- Sanity-capture: `wf-recorder -f /tmp/test.mp4 -c libx264 -p preset=veryfast` (Ctrl+C to stop),
  then `ffplay /tmp/test.mp4`. Nail down exact flags; verify with `pw-cli ls Node` / `pw-top`.
- Produce a test stream: capture → `libx264 -preset veryfast -tune zerolatency` → `mpegts` →
  `tcp://0.0.0.0:PORT?listen=1`.
- Verify two ways: `ffplay tcp://…` on the laptop, then **VLC on the phone** pointing at the
  same `tcp://<ip>:<port>` URL (VLC plays MPEG-TS-over-TCP, confirming the network path).
- Check for VAAPI/NVENC availability (hardware encode) to use later.

**Deliverable:** one validated FFmpeg command + confirmed phone-to-laptop connectivity.

### Milestone 1 — Host streamer (Go)

New top-level dir `host-streamer/` (`go.mod`, `main.go`):

- Detect the LAN IP (prefer the active Wi-Fi interface).
- Launch FFmpeg with the Milestone-0 command, listening on a TCP port.
- Print `tcp://<ip>:<port>` and render a **QR code** in the terminal (`github.com/skip2/go-qrcode`).
- Supervise FFmpeg (restart on exit), clean shutdown on Ctrl-C.
- `go build` → single `host-streamer` binary.

**Verify:** run it → QR + URL appear → stream pullable from VLC on the phone.

### Milestones 2–4 — ~~Android companion app~~ (dropped)

The native Qt6 Android app is deferred indefinitely — the browser (WebRTC) is the primary
client. The `app/` skeleton is removed. If a native app is ever wanted, fullscreen / zoom /
region-select / QR pairing would be re-planned then.

### Milestone 5 — Windows host ✅ (done — works out of the box)

- `host-streamer.exe` cross-compiles with MediaMTX **and** ffmpeg embedded (fully standalone).
- Windows capture via ffmpeg's `gdigrab` (Desktop Duplication `ddagrab` is a later optimization).
- Serves the same browser URL: `http://<ip>:8889/desktop`.

### Milestone 6 — Polish (stretch, pick what you want)

- Reconnect handling.
- Hardware encode (VAAPI/NVENC/AMF) to cut CPU; raise fps/res if wanted.
- mDNS/Bonjour auto-discovery so no URL/IP is needed.
- Optional OS auto-start (systemd user unit on Linux, Task Scheduler on Windows).
- Kiosk wrapper (Chromium `--kiosk` or Electron) so a cheap box boots straight into the viewer.
- Audio (out of scope now; would add an audio track + a PipeWire audio capture).

---

## Implementation Steps

The whole plan as a checklist, with the commands to run. **Completed (verified) items are
struck through** — strike each one out as it lands. Commands marked *(flags TBD)* get their
exact flags pinned during that step.

### Setup & planning

- [x] ~~Define architecture & decisions~~
- [x] ~~Write scope note (screen mirror, not Netflix)~~
- [x] ~~Scaffold project frame (`host-streamer/`, `README.md`, `.gitignore`)~~
- [x] ~~Write `PLAN.md` + `PLAN.html`~~

### Milestone 0 — Spike (validate capture → stream)

- [x] ~~Install FFmpeg + capture deps~~ — `sudo pacman -S --needed ffmpeg xdg-desktop-portal xdg-desktop-portal-hyprland wf-recorder intel-media-driver libva-utils`
- [x] ~~Confirm VAAPI hardware encode~~ — `vainfo` (H.264 `EncSlice` available)
- [x] ~~Validate Hyprland capture~~ — `wf-recorder -f /tmp/test.mp4 -c libx264 -p preset=veryfast` (1920×1080, verified with `ffprobe`)
- [x] ~~Produce test stream~~ — `mkfifo /tmp/screen.ts` → `wf-recorder -f /tmp/screen.ts -m mpegts -c libx264 -p preset=veryfast -p tune=zerolatency -p g=30 -r 30 -D &` → `ffmpeg -i /tmp/screen.ts -c copy -f mpegts tcp://0.0.0.0:8554?listen=1`
- [x] ~~Verify locally~~ — `ffmpeg -i tcp://localhost:8554 -f null -` (320 frames decoded)
- [x] ~~Verify on the phone~~ — VLC → Open network stream → `tcp://192.168.1.8:8554`

### Milestone 1 — Host streamer (Go)

- [x] ~~Install Go~~ — `sudo pacman -S go` (go1.27.4)
- [x] ~~LAN IP detection~~ (got 192.168.1.8, skips Mihomo TUN)
- [x] ~~Launch + supervise FFmpeg~~ (restarts after client disconnect)
- [x] ~~Terminal QR code~~ (`qrterminal`)
- [x] ~~Clean shutdown on Ctrl-C~~ (no stray processes)
- [x] ~~Build binary~~ — `cd host-streamer && go build -o host-streamer .`
- [x] ~~Verify run~~ — `./host-streamer` → QR + URL shown; 295 frames decoded locally

### Milestones 2–4 — ~~Android companion app~~ (dropped — browser is the client)

### Milestone 5 — Windows host

- [x] ~~Cross-compile~~ — `cd host-streamer && GOOS=windows GOARCH=amd64 go build -o host-streamer.exe .` (embeds ffmpeg + MediaMTX)
- [x] ~~Windows capture~~ — `gdigrab` in the Go command map
- [x] ~~Verify~~ — `host-streamer.exe` works out of the box (confirmed on Windows)

### Milestone 6 — Polish (stretch)

- [ ] Reconnect handling (code)
- [ ] Hardware encode (VAAPI/NVENC/AMF) (config)
- [ ] mDNS auto-discovery (code)
- [ ] OS auto-start — `systemctl --user enable --now host-streamer.service` (Linux) / Task Scheduler (Windows)
- [ ] Kiosk wrapper (Chromium `--kiosk` or Electron) (code)
- [ ] Audio (optional) (code)

---

## Critical files (what we actually create)

- `host-streamer/main.go` — Go orchestrator (IP discovery, FFmpeg + MediaMTX supervision, QR).
- `host-streamer/go.mod`, `go.sum`
- `host-streamer/embed/` — the MediaMTX + ffmpeg binaries baked into the executable.
- `README.md` — setup + run instructions for both platforms.

## Risks & mitigations

| Risk | Mitigation |
|---|---|
| Hyprland capture fiddly | Spike it first (Milestone 0); `wf-recorder` is installed and working |
| Windows `gdigrab` needs admin/flags | `ddagrab` (Desktop Duplication) as a faster fallback |
| WebRTC blocked by an odd browser/network | HLS fallback at `http://<ip>:8888/desktop/index.m3u8` |
| Large binary (embedded ffmpeg + MediaMTX) | fetch-embed.sh + gitignore to keep the repo light |

## End-to-end verification (acceptance)

1. On the laptop: run `./host-streamer` (or `host-streamer.exe`) → terminal shows a URL + QR.
2. On any device on the same Wi-Fi: open `http://<ip>:8889/desktop` in a browser → see the screen
   with sub-second latency.
3. Same URL works from Linux, Windows, phone, tablet, and TV browsers.

## Key references

- Hyprland portal/PipeWire capture: [Hyprland wiki](https://wiki.hypr.land/0.44.0/useful-utilities/xdg-desktop-portal-hyprland/)
- FFmpeg → MediaMTX publishing: [MediaMTX docs](https://mediamtx.org/docs/publish/ffmpeg)
- MediaMTX WebRTC (WHEP): [MediaMTX](https://github.com/bluenviron/mediamtx)
