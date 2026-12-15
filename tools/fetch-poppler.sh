#!/usr/bin/env bash
# 拉一份 poppler-windows 的 Release 包，只挑 pdftoppm.exe 及其运行必需 DLL，
# 压成 internal/pdfbin/bin/poppler.zip 供 go:embed 打进 exe（约 21MB，不进仓库）。
set -euo pipefail
cd "$(dirname "$0")/.."
VER="26.09.0-0"
URL="https://github.com/oschwartz10612/poppler-windows/releases/download/v${VER}/Release-${VER}.zip"
OUT="internal/pdfbin/bin/poppler.zip"
TMP="$(mktemp -d)"
echo "下载 $URL"
curl -fL --retry 3 -o "$TMP/poppler.zip" "$URL"
mkdir -p "$(dirname "$OUT")"
python3 - "$TMP/poppler.zip" "$OUT" <<'PY'
import sys, zipfile
src, dst = sys.argv[1], sys.argv[2]
names = [
    "pdftoppm.exe", "poppler.dll", "icudt78.dll", "icuuc78.dll",
    "libcrypto-3-x64.dll", "libcurl.dll", "jpeg8.dll", "freetype.dll",
    "zstd.dll", "msvcp140.dll", "lcms2.dll", "Lerc.dll", "tiff.dll",
    "openjp2.dll", "libssh2.dll", "libpng16.dll", "liblzma.dll",
    "vcruntime140.dll", "vcruntime140_1.dll", "deflate.dll", "zlib.dll",
    "psl-5.dll",
    "api-ms-win-crt-conio-l1-1-0.dll", "api-ms-win-crt-convert-l1-1-0.dll",
    "api-ms-win-crt-environment-l1-1-0.dll", "api-ms-win-crt-filesystem-l1-1-0.dll",
    "api-ms-win-crt-heap-l1-1-0.dll", "api-ms-win-crt-locale-l1-1-0.dll",
    "api-ms-win-crt-math-l1-1-0.dll", "api-ms-win-crt-multibyte-l1-1-0.dll",
    "api-ms-win-crt-private-l1-1-0.dll", "api-ms-win-crt-process-l1-1-0.dll",
    "api-ms-win-crt-runtime-l1-1-0.dll", "api-ms-win-crt-stdio-l1-1-0.dll",
    "api-ms-win-crt-string-l1-1-0.dll", "api-ms-win-crt-time-l1-1-0.dll",
    "api-ms-win-crt-utility-l1-1-0.dll",
]
with zipfile.ZipFile(src) as zin, zipfile.ZipFile(dst, "w", zipfile.ZIP_DEFLATED) as zout:
    found = {}
    for zi in zin.infolist():
        b = zi.filename.replace("\\", "/").split("/")[-1]
        if b.lower() in {n.lower() for n in names} and b not in found:
            found[b] = zi
    miss = [n for n in names if n not in found]
    if miss:
        sys.exit("缺少文件: " + ", ".join(miss))
    for n in names:
        zi = found[n]
        data = zin.read(zi)
        info = zipfile.ZipInfo(n, date_time=zi.date_time)
        info.external_attr = 0o755 << 16
        zout.writestr(info, data)
print("写入", dst)
PY
rm -rf "$TMP"
ls -l "$OUT"
