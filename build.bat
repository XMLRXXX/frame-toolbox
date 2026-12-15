@echo off
chcp 65001 >nul
setlocal
cd /d "%~dp0"

where go >nul 2>nul || (echo 需要先装 Go 1.21 以上 & exit /b 1)
set /p VER=<VERSION

echo [1/3] 生成图标与版本信息
goversioninfo -64 -o cmd\frametoolbox\rsrc_windows_amd64.syso -icon build\icon.ico -manifest build\app.manifest build\versioninfo.json
if errorlevel 1 goto :fail

rem 不要加 -s -w：剥掉符号表容易被杀软当成加壳木马
echo [2/3] 编译 %VER%
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags "-H=windowsgui -X main.version=%VER%" -o FrameToolbox.exe .\cmd\frametoolbox
if errorlevel 1 goto :fail

echo [3/3] 完成
echo   FrameToolbox.exe  %VER%
exit /b 0

:fail
echo 构建失败
exit /b 1
