# wireless-monitor

Stream your laptop's screen to any browser on your Wi-Fi with sub-second latency (WebRTC).

## Status

- [x] Milestone 0 — spike (capture → stream validated)
- [x] Milestone 1 — host streamer (Go)
- [x] Milestone 1.5 — browser viewer (WebRTC via MediaMTX)
- [x] Milestone 5 — Windows host (standalone `.exe`)
- [ ] Milestone 6 — polish (mDNS, kiosk wrapper, hardware encode, auto-start)
- ~~Milestones 2–4 — Android app~~ (dropped: the browser is the client)

## What it does

`host-streamer` captures the screen and streams it to a browser. It's a **single
self-contained binary** with MediaMTX embedded inside (extracted to your cache dir on first run).

```
screen → wf-recorder / ffmpeg (H.264) → ffmpeg (RTMP) → MediaMTX (embedded) → browser (WebRTC)
```

## Prerequisites

- **Linux only:** `ffmpeg` (`sudo pacman -S ffmpeg`) and `wf-recorder` (`sudo pacman -S wf-recorder`).
- **Windows: none** — the `.exe` bundles ffmpeg + MediaMTX inside itself.

## Usage

### Linux (Arch / Hyprland)

```bash
cd host-streamer
go build -o host-streamer .
./host-streamer
```

Open the printed URL (e.g. `http://192.168.1.8:8889/desktop`) in any browser on the same
Wi-Fi. Ctrl+C to stop.

### Windows (fully self-contained)

```powershell
# build on Windows, or cross-compile from Linux:
#   GOOS=windows go build -o host-streamer.exe .
.\host-streamer.exe
```

No installs needed — ffmpeg and MediaMTX are embedded. Open `http://<ip>:8889/desktop` in a
browser. Captures via ffmpeg's `gdigrab`.

## Layout

- `host-streamer/` — the streamer (Go; embeds MediaMTX, plus ffmpeg on Windows)
- `PLAN.md` / `PLAN.html` — the full plan
