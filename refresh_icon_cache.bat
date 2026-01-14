@echo off
echo Refreshing Windows Icon Cache...
echo.

REM Delete icon cache database
cd /d %userprofile%\AppData\Local
attrib -h IconCache.db
del IconCache.db
attrib /s /d -h -s -r IconCache.db

REM Delete thumbnail cache
del /f /s /q /a %LocalAppData%\Microsoft\Windows\Explorer\thumbcache_*.db

echo.
echo Icon cache cleared!
echo Please restart Windows Explorer or reboot your computer.
echo.
echo Press any key to restart Windows Explorer...
pause > nul

REM Restart Windows Explorer
taskkill /f /im explorer.exe
start explorer.exe

echo.
echo Done! The icon should now appear correctly.
pause
