@echo off
REM Qodora AI - rebuild QodoraAI.exe from source (Windows, Go required)
REM Designed and Developed by Shiboshree Roy
setlocal
cd /d "%~dp0"
where go >nul 2>nul
if errorlevel 1 (
  echo Go is not installed. Install Go from https://go.dev/dl/ then run this again.
  pause
  exit /b 1
)
if not exist resource_windows_amd64.syso (
  echo Icon/version resource missing - building without embedded icon.
  echo To add it: go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest
  echo then: goversioninfo -64 -icon qodora-ai.ico -o resource_windows_amd64.syso versioninfo.json
)
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags "-s -w" -o QodoraAI.exe .
if errorlevel 1 (
  echo Build FAILED.
  pause
  exit /b 1
)
echo.
echo Done: QodoraAI.exe built successfully.
echo Keep QodoraAI.exe together with the models and engines folders.
pause
