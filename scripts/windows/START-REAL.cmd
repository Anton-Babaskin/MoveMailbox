@echo off
setlocal
cd /d "%~dp0"
chcp 65001 >nul

echo.
echo  MoveMailbox - real migration mode
echo  ---------------------------------
echo  This mode requires imapsync.exe 2.314 or newer next to the application or in PATH.
echo  Test both connections before starting a migration.
echo.

"%~dp0movemailbox.exe" --open=true

if errorlevel 1 (
  echo.
  echo  MoveMailbox could not start.
  echo  Read the message above: it explains what to do. It is also in movemailbox.log.
  echo.
  pause
)
