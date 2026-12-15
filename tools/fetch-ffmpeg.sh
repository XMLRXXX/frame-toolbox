#!/usr/bin/env bash
# 拉一份 Windows 静态版 ffmpeg 放进 internal/ffmpeg/bin/，供 go:embed 打进 exe
set -euo pipefail
cd "$(dirname "$0")/.."
URL="https://github.com/GyanD/codexffmpeg/releases/download/7.1/ffmpeg-7.1-essentials_build.zip"
TMP="$(mktemp -d)"
echo "下载 $URL"
curl -fL --retry 3 -o "$TMP/ff.zip" "$URL"
unzip -o -j "$TMP/ff.zip" "*/bin/ffmpeg.exe" -d internal/ffmpeg/bin >/dev/null
rm -rf "$TMP"
ls -l internal/ffmpeg/bin/ffmpeg.exe
