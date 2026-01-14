@echo off
echo ============================================
echo YouTube Downloader - Simple Build Script
echo ============================================
echo.

REM Clean old builds
echo Cleaning old build files...
if exist youtube-downloader.exe del youtube-downloader.exe
echo.

REM Build optimized executable
echo Building optimized executable...
go build -ldflags="-s -w" -o youtube-downloader.exe main.go

if errorlevel 1 (
    echo.
    echo ERROR: Build failed!
    echo.
    pause
    exit /b 1
)

echo.
echo ============================================
echo Build Complete!
echo ============================================
echo.

REM Show file size
for %%A in (youtube-downloader.exe) do (
    set size=%%~zA
    set /a sizeMB=%%~zA/1024/1024
)
echo File: youtube-downloader.exe
echo Size: %sizeMB% MB
echo.
echo Success! You can now use youtube-downloader.exe
echo ============================================
echo.

pause
