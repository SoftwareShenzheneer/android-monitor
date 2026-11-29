#!/bin/bash
# Downloads the binaries that `go:embed` bakes into host-streamer, into embed/.
# Run this before `go build` — the embed/ dir is git-ignored (the binaries are large).
#
#   MediaMTX v1.21.4  (Linux + Windows)
#   FFmpeg  n9.1      (Windows, static GPL build — includes libx264)
#
# Requires: curl, tar, python3
set -euo pipefail

cd "$(dirname "$0")"
EMBED="embed"
mkdir -p "$EMBED"

# need <file>: returns 0 if the file is missing (and must be fetched).
need() {
  if [ -f "$EMBED/$1" ]; then
    echo "  skip (already present): $1"
    return 1
  fi
  return 0
}

# --- MediaMTX (Linux) ---
if need mediamtx-linux-amd64; then
  echo "  fetching MediaMTX linux…"
  curl -fL -o /tmp/mtx-linux.tar.gz \
    https://github.com/bluenviron/mediamtx/releases/download/v1.21.4/mediamtx_v1.21.4_linux_amd64.tar.gz
  tar -xzf /tmp/mtx-linux.tar.gz -C /tmp mediamtx
  mv /tmp/mediamtx "$EMBED/mediamtx-linux-amd64"
  rm -f /tmp/mtx-linux.tar.gz
fi

# --- MediaMTX (Windows) ---
if need mediamtx-windows-amd64.exe; then
  echo "  fetching MediaMTX windows…"
  curl -fL -o /tmp/mtx-win.zip \
    https://github.com/bluenviron/mediamtx/releases/download/v1.21.4/mediamtx_v1.21.4_windows_amd64.zip
  python3 - "$EMBED" <<'PY'
import zipfile, os, sys, shutil
z = zipfile.ZipFile('/tmp/mtx-win.zip')
for n in z.namelist():
    if n.endswith('mediamtx.exe'):
        with z.open(n) as s, open(os.path.join(sys.argv[1], 'mediamtx-windows-amd64.exe'), 'wb') as d:
            shutil.copyfileobj(s, d)
        break
PY
  rm -f /tmp/mtx-win.zip
fi

# --- FFmpeg (Windows) ---
if need ffmpeg-windows-amd64.exe; then
  echo "  fetching FFmpeg windows (static)…"
  curl -fL -o /tmp/ffmpeg-win.zip \
    https://github.com/FFmpeg-Builds/FFmpeg-Builds/releases/download/latest/ffmpeg-n9.1-latest-win64-gpl-9.1.zip
  python3 - "$EMBED" <<'PY'
import zipfile, os, sys, shutil
z = zipfile.ZipFile('/tmp/ffmpeg-win.zip')
for n in z.namelist():
    if n.endswith('/bin/ffmpeg.exe'):
        with z.open(n) as s, open(os.path.join(sys.argv[1], 'ffmpeg-windows-amd64.exe'), 'wb') as d:
            shutil.copyfileobj(s, d)
        break
PY
  rm -f /tmp/ffmpeg-win.zip
fi

echo "  done. embed/ contents:"
ls -la "$EMBED"
