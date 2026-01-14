@echo off
echo ============================================
echo YouTube Downloader - Build Script
echo ============================================
echo.

REM Clean old builds
echo [1/4] Cleaning old build files...
if exist youtube-downloader.exe del youtube-downloader.exe
if exist *.syso del *.syso
echo      Done!
echo.

REM Generate icon resources (optional - comment out if you don't have the icon)
echo [2/4] Generating icon resources...
if exist youtube_simple.ico (
    goversioninfo -icon=youtube_simple.ico
    if errorlevel 1 (
        echo      Warning: Icon generation failed, continuing without icon...
    ) else (
        echo      Icon resources generated!
    )
) else (
    echo      No icon file found, skipping icon generation...
)
echo.

REM Build optimized executable
echo [3/4] Building optimized executable...
go build -ldflags="-s -w" -o youtube-downloader.exe main.go
if errorlevel 1 (
    echo      ERROR: Build failed!
    pause
    exit /b 1
)
echo      Build successful!
echo.

REM Show result
echo [4/4] Build complete!
echo.
echo ============================================
echo Build Summary
echo ============================================
if exist youtube-downloader.exe (
    for %%A in (youtube-downloader.exe) do (
        echo File: youtube-downloader.exe
        echo Size: %%~zA bytes
        echo.
        echo Build completed successfully!
    )
) else (
    echo ERROR: Executable not found!
)
echo ============================================
echo.

pause
