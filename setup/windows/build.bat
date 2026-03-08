@echo off
chcp 65001 >nul
title SoundBrake — Build ^& Package
color 0A
REM =============================================================================
REM  SoundBrake — Windows Build + Inno Setup Packager
REM  Run from the project ROOT directory, e.g.:
REM    cd C:\path\to\soundbrake
REM    setup\windows\build.bat
REM =============================================================================

setlocal EnableDelayedExpansion

REM Always run from the project root (two levels up from this script)
cd /d "%~dp0..\.."

set APP_NAME=soundbrake
set VERSION=1.0.0
set GO="C:\Program Files\Go\bin\go.exe"

REM Inno Setup: check common install paths
set INNO=""
if exist "%ProgramFiles(x86)%\Inno Setup 6\ISCC.exe"              set INNO="%ProgramFiles(x86)%\Inno Setup 6\ISCC.exe"
if exist "%ProgramFiles%\Inno Setup 6\ISCC.exe"                    set INNO="%ProgramFiles%\Inno Setup 6\ISCC.exe"
if exist "%LocalAppData%\Programs\Inno Setup 6\ISCC.exe"           set INNO="%LocalAppData%\Programs\Inno Setup 6\ISCC.exe"

echo.
echo  ╔══════════════════════════════════════════════════════╗
echo  ║          SoundBrake %VERSION% — Windows Build               ║
echo  ╚══════════════════════════════════════════════════════╝
echo.

REM ── step 1: embed version info + icon into the EXE ─────────────────────────
echo [1/3] Embedding version info and icon into EXE (goversioninfo)...
REM goversioninfo is installed to %GOPATH%\bin or %USERPROFILE%\go\bin
set GOVIPATH=""
if exist "%GOPATH%\bin\goversioninfo.exe"          set GOVIPATH="%GOPATH%\bin\goversioninfo.exe"
if exist "%USERPROFILE%\go\bin\goversioninfo.exe"  set GOVIPATH="%USERPROFILE%\go\bin\goversioninfo.exe"
where goversioninfo >nul 2>&1
if %errorlevel% == 0 set GOVIPATH=goversioninfo

if %GOVIPATH% == "" (
    echo  goversioninfo not found, installing...
    %GO% install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest
    if exist "%USERPROFILE%\go\bin\goversioninfo.exe" set GOVIPATH="%USERPROFILE%\go\bin\goversioninfo.exe"
)

if not %GOVIPATH% == "" (
    %GOVIPATH% -64 -o resource.syso versioninfo.json
    echo  OK - resource.syso created, EXE icon will be embedded.
) else (
    echo  WARNING: goversioninfo could not be installed; EXE may lack an icon.
)
echo.

REM ── step 3: build the Go binary (no console window) ───────────────────────
echo [2/3] Compiling Go binary (windows/amd64, no console window)...
set GOOS=windows
set GOARCH=amd64
%GO% build -ldflags="-s -w -H windowsgui" -o %APP_NAME%.exe .
if errorlevel 1 (
    echo  ERROR: Go build failed!
    goto :fail
)
echo  OK - %APP_NAME%.exe produced.
echo.

REM ── step 4: Inno Setup ────────────────────────────────────────────────────
echo [3/3] Creating installer package with Inno Setup...
if %INNO% == "" (
    echo  WARNING: Inno Setup not found.
    echo  Download from: https://jrsoftware.org/isdl.php
    echo.
    echo  After installing Inno Setup, run this script again.
    echo  Compiled binary is ready: %APP_NAME%.exe
    goto :done_no_setup
)

%INNO% setup\windows\soundbrake.iss
if errorlevel 1 (
    echo  ERROR: Inno Setup compilation failed!
    goto :fail
)

echo.
echo  ╔══════════════════════════════════════════════════════╗
echo  ║  Done!                                                ║
echo  ║  setup\windows\Output\SoundBrake-Setup-%VERSION%.exe     ║
echo  ╚══════════════════════════════════════════════════════╝
goto :end

:done_no_setup
echo  Binary ready: %APP_NAME%.exe
goto :end

:fail
echo.
echo  Build FAILED. Fix the errors above and run again.
exit /b 1

:end
endlocal
