@echo off
chcp 65001 >nul
setlocal

set APP_DIR=cmd\app
set VERSION=v1.0.0.23-2aa170

if not exist "versioninfo.json" (
    echo Error: versioninfo.json not found!
    pause
    exit /b 1
)

if exist "%APP_DIR%\resources.syso" del /f /q "%APP_DIR%\resources.syso"
goversioninfo -64 -icon app.ico -o "%APP_DIR%\resources.syso" versioninfo.json
if %ERRORLEVEL% NEQ 0 (
    echo Failed to generate resources.syso
    pause
    exit /b 1
)

echo Building OnecCleaner %VERSION%
go build -ldflags="-s -w -H=windowsgui -X main.Version=%VERSION%" -o OnecCleaner.exe ./%APP_DIR%

if %ERRORLEVEL% EQU 0 (
    echo Done: OnecCleaner.exe
) else (
    echo Build failed
)
pause