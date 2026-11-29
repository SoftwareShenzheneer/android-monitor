# Implementation Notes (handoff / reversion)

A record of what has been done and why, so a future agent (or you) can understand
the current state and revert decisions if needed. Last updated 2026-11-29.

## Current state

A **wireless monitor**: the laptop screen streams to **any browser** over Wi-Fi with
sub-second latency (WebRTC).

- Host = one self-contained Go binary, `host-streamer` (Linux) / `host-streamer.exe` (Windows),
  which **embeds** MediaMTX and (on Windows) ffmpeg.
- Linux pipeline: `wf-recorder` (capture → H.264) → FIFO → ffmpeg (copy → RTMP) → MediaMTX → WebRTC.
- Windows pipeline: ffmpeg `gdigrab` (capture + encode) → RTMP → MediaMTX → WebRTC.
- Receiver: any device opens `http://<ip>:8889/desktop` in a browser.

## What was done (chronological)

1. **Milestone 0 — spike.** Validated `wf-recorder` → H.264 → stream on Hyprland.
   Key learnings baked into the commands: `-p g=30` (1 s GOP → fast mid-stream join) and
   **no `-re`** on a live FIFO (that flag is for replaying files; it starved the stream).
2. **Milestone 1 — host-streamer (Go).** IP detection (skips VPN/TUN), launches ffmpeg,
   prints URL + terminal QR (`qrterminal`).
3. **Milestone 1.5 — browser viewer.** Switched transport to **MediaMTX**: ffmpeg pushes RTMP
   to MediaMTX, which serves WebRTC (sub-second) + HLS (fallback). The browser became the client.
4. **Milestone 5 — Windows host.** Cross-compiled `host-streamer.exe`; embedded MediaMTX **and**
   ffmpeg so the `.exe` is fully standalone (confirmed working out of the box).
5. **Browser pivot.** The native Qt6 Android app was **dropped** — `app/` deleted, and
   README / PLAN.md / PLAN.html rewritten to be browser-only (Android Milestones 2–4 marked dropped).

## Key decisions (why)

- **RTMP → MediaMTX → WebRTC** (not raw TCP, not RTSP): browsers only speak HTTP/WebSocket/WebRTC.
- **Embedded binaries** via `go:embed` + build tags (`mediamtx_embed_linux.go`,
  `mediamtx_embed_windows.go`, `ffmpeg_windows.go`), extracted to the user cache dir on first run.
  Rationale: single executable, no installs. Cost: the binaries are large (~500 MB total).
- **Capture:** `wf-recorder` on Linux (Wayland needs it; wl-screenrec was dropped — its Rust
  bindings don't build against FFmpeg 9). ffmpeg `gdigrab` on Windows (`ddagrab` is a later opt).

## How to revert

- **Restore the Android app (`app/`):** it was a skeleton only — `CMakeLists.txt`,
  `src/main.cpp`, `src/streamsource.{h,cpp}`, `qml/Main.qml`, `android/AndroidManifest.xml`.
  Recreate those and un-drop Milestones 2–4 in PLAN.md / PLAN.html (the plan history has the old text).
- **Stop embedding (use system deps):** delete `*_embed_*.go`, change `ffmpegPath()` (return
  `"ffmpeg"`) and `startMediaMTX()` (run a system `mediamtx`) back to system binaries, and remove
  `fetch-embed.sh` + the `.gitignore` embed entry.
- **Keep the binaries in git instead of fetching:** remove `host-streamer/embed/` from `.gitignore`
  and commit the ~274 MB of binaries; `fetch-embed.sh` becomes optional.

## fetch-embed.sh

`host-streamer/embed/` is **git-ignored** (the MediaMTX + ffmpeg binaries are large). Run
`./host-streamer/fetch-embed.sh` before building to download them (curl + tar + python3 required).
