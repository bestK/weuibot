@echo off
chcp 65001 >nul
setlocal EnableDelayedExpansion

echo ========================================
echo   WeUIBot Build Script
echo ========================================
echo.

:: Variables
set BUILD_DIR=build
set BINARY_NAME=weuibot.exe
set WORKER_NAME=worker.exe
set BUILD_MODE=release
if /I "%~1"=="debug" set BUILD_MODE=debug
set GO_LDFLAGS=-s -w -H=windowsgui
if /I "%BUILD_MODE%"=="debug" set GO_LDFLAGS=-H=windowsgui
echo Build Mode: %BUILD_MODE%
set GO_EXE=
for /f "delims=" %%i in ('where go 2^>nul') do (
    set GO_EXE=%%i
    goto :go_found
)
if exist "D:\Go\bin\go.exe" (
    set GO_EXE=D:\Go\bin\go.exe
    goto :go_found
)
echo go not found in PATH!
echo Install Go and ensure go.exe is available.
exit /b 1

:go_found

:: Clean old build
echo [1/9] Cleaning old build...
if exist "%BUILD_DIR%" rmdir /s /q "%BUILD_DIR%"
mkdir "%BUILD_DIR%"

:: Generate Windows resource (.syso)
echo.
echo [2/9] Generating Windows resources...
if not exist "icon.ico" (
    echo icon.ico not found!
    exit /b 1
)
if not exist "weuibot.manifest" (
    echo weuibot.manifest not found!
    exit /b 1
)
set RSRC_EXE=
for /f "delims=" %%i in ('where rsrc 2^>nul') do (
    set RSRC_EXE=%%i
    goto :rsrc_found
)
if exist "%USERPROFILE%\go\bin\rsrc.exe" (
    set RSRC_EXE=%USERPROFILE%\go\bin\rsrc.exe
    goto :rsrc_found
)
if exist "D:\Go\bin\rsrc.exe" (
    set RSRC_EXE=D:\Go\bin\rsrc.exe
    goto :rsrc_found
)
echo rsrc not found in PATH!
echo Install: go install github.com/akavel/rsrc@latest
exit /b 1

:rsrc_found
"%RSRC_EXE%" -manifest "weuibot.manifest" -ico "icon.ico" -o "rsrc.syso"
if errorlevel 1 (
    echo Generate rsrc.syso failed!
    exit /b 1
)
echo     Done: rsrc.syso

:: Build main program (scripts embedded via go:embed)
echo.
echo [3/9] Building main program (with out embedded scripts)...
"%GO_EXE%" build -ldflags="%GO_LDFLAGS%" -o "%BUILD_DIR%\%BINARY_NAME%" .
if errorlevel 1 (
    echo Build failed!
    exit /b 1
)
echo     Done: %BINARY_NAME%

:: Build AHK Worker (with embedded scripts)
echo.
echo [4/9] Building AHK Worker...
if exist "worker\main.go" (
    :: Copy scripts to worker dir for embedding
    xcopy /E /I /Y /Q "plugins\autohotkey\scripts" "worker\scripts" >nul
    :: Build worker
    "%GO_EXE%" build -ldflags="%GO_LDFLAGS%" -o "plugins\autohotkey\%WORKER_NAME%" ./worker
    if errorlevel 1 (
        echo Build AHK Worker failed!
        exit /b 1
    )
    echo     Done: %WORKER_NAME%
) else (
    echo     Skipped - source not found
)

:: Copy AHK DLL
echo.
echo [5/9] Copying AHK runtime...
mkdir "%BUILD_DIR%\plugins\autohotkey" 2>nul
copy /y "plugins\autohotkey\AutoHotkey64.dll" "%BUILD_DIR%\plugins\autohotkey\" >nul
echo     Done: AutoHotkey64.dll

:: Copy config
echo.
echo [6/9] Copying config...
copy /y "config.yaml" "%BUILD_DIR%\" >nul
echo     Done: config.yaml

:: Copy AHK Worker
echo.
echo [7/9] Copying AHK Worker...
if exist "plugins\autohotkey\%WORKER_NAME%" (
    copy /y "plugins\autohotkey\%WORKER_NAME%" "%BUILD_DIR%\plugins\autohotkey\" >nul
    echo     Done: %WORKER_NAME%
) else (
    echo     Skipped - file not found
)

:: Copy Scripts folder
echo.
echo [8/9] Copying Scripts folder...
if exist "scripts\" (
    xcopy /E /I /Y /Q "scripts" "%BUILD_DIR%\scripts" >nul
    echo     Done: scripts/
) else (
    echo     Skipped - scripts folder not found
)

:: UPX compress
echo.
echo [9/9] UPX compressing...
if /I "%BUILD_MODE%"=="debug" (
    echo     Skipped - debug mode
) else (
    where upx >nul 2>&1
    if errorlevel 1 (
        echo     Skipped - upx not found in PATH
    ) else (
        upx -9 --best --lzma "%BUILD_DIR%\%BINARY_NAME%" >nul 2>&1
        if errorlevel 1 (
            echo     Warning: Failed to compress %BINARY_NAME%
        ) else (
            echo     Done: %BINARY_NAME%
        )
        upx -9 --best --lzma "%BUILD_DIR%\plugins\autohotkey\%WORKER_NAME%" >nul 2>&1
        if errorlevel 1 (
            echo     Warning: Failed to compress %WORKER_NAME%
        ) else (
            echo     Done: %WORKER_NAME%
        )
    )
)

echo.
echo Complete!
echo.
echo ========================================
echo   Build Success!
echo   Output: %BUILD_DIR%\
echo ========================================
echo.
echo Structure:
echo   %BUILD_DIR%\
echo   +-- %BINARY_NAME%
echo   +-- config.yaml
echo   +-- scripts\
echo   +-- plugins\autohotkey\
echo       +-- AutoHotkey64.dll
echo       +-- %WORKER_NAME%
echo.

endlocal
