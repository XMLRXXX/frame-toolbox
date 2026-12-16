# 拉一份 Windows 静态版 ffmpeg 放进 internal\ffmpeg\bin\，供 go:embed 打进 exe
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$dest = Join-Path $root 'internal\ffmpeg\bin'
$url  = 'https://github.com/GyanD/codexffmpeg/releases/download/7.1/ffmpeg-7.1-essentials_build.zip'
$tmp  = Join-Path $env:TEMP ('ffmpeg-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $tmp -Force | Out-Null
New-Item -ItemType Directory -Path $dest -Force | Out-Null

Write-Host "下载 $url"
Invoke-WebRequest $url -OutFile (Join-Path $tmp 'ff.zip') -UseBasicParsing
Expand-Archive (Join-Path $tmp 'ff.zip') -DestinationPath $tmp -Force
$exe = Get-ChildItem $tmp -Recurse -Filter ffmpeg.exe | Select-Object -First 1
Copy-Item $exe.FullName (Join-Path $dest 'ffmpeg.exe') -Force
Remove-Item $tmp -Recurse -Force
Get-Item (Join-Path $dest 'ffmpeg.exe') | Select-Object FullName, Length
