@echo off
rem Switch the console to UTF-8; otherwise non-ASCII characters in this file are garbled on a GBK terminal.
chcp 65001 >nul 2>&1
rem ARTEX supervised start script (Windows)
rem
rem Usage:
rem   start.bat                  run in the foreground (Ctrl-C to stop)
rem   start.bat -addr :9000      extra arguments are passed through to artex
rem
rem It does exactly one thing: run artex.exe and decide, from the exit code, whether to start it again.
rem
rem   0      user stopped normally  -> leave the loop
rem   75     restart requested      -> rerun immediately ("update" or "rollback" clicked in the UI)
rem   other  crash                 -> rerun after a backoff (1, 2, 4 ... capped at 60 seconds)
rem
rem Downloads, SHA256 verification and binary swapping do not live here; artex performs them at startup
rem (selfupdate package). This script stays deliberately dumb - see the header of start.sh for the details.

setlocal enabledelayedexpansion
cd /d "%~dp0"

set "BIN=artex.exe"
if not exist "%BIN%" (
	echo [artex] cannot find executable %BIN% 1>&2
	exit /b 1
)

set "RESTART_CODE=75"
set "MAX_DELAY=60"
set /a delay=1

:loop
"%BIN%" %*
set "code=!ERRORLEVEL!"

if "!code!"=="0" (
	echo [artex] exited normally
	exit /b 0
)

if "!code!"=="%RESTART_CODE%" (
	rem Update or rollback is ready: on rerun artex completes the swap at startup.
	echo [artex] restart requested (applying the new version)...
	set /a delay=1
	goto loop
)

echo [artex] exited abnormally ^(code=!code!^), restarting in !delay!s 1>&2
rem timeout fails in a redirected console, so fall back to ping (an N-second delay needs N+1 pings).
set /a pings=!delay!+1
ping -n !pings! 127.0.0.1 >nul 2>&1
set /a delay=!delay!*2
if !delay! gtr %MAX_DELAY% set /a delay=%MAX_DELAY%
goto loop
