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

:: Clean old build
echo [1/6] Cleaning old build...
if exist "%BUILD_DIR%" rmdir /s /q "%BUILD_DIR%"
mkdir "%BUILD_DIR%"

:: Build main program (scripts embedded via go:embed)
echo.
echo [2/6] Building main program (with out embedded scripts)...
go build -ldflags="-s -w -H=windowsgui" -o "%BUILD_DIR%\%BINARY_NAME%" .
if errorlevel 1 (
    echo Build failed!
    exit /b 1
)
echo     Done: %BINARY_NAME%

:: Build AHK Worker (with embedded scripts)
echo.
echo [3/6] Building AHK Worker...
if exist "worker\main.go" (
    :: Copy scripts to worker dir for embedding
    xcopy /E /I /Y /Q "plugins\autohotkey\scripts" "worker\scripts" >nul
    :: Build worker
    go build -ldflags="-s -w -H=windowsgui" -o "plugins\autohotkey\%WORKER_NAME%" ./worker
    if errorlevel 1 (
        rmdir /s /q "worker\scripts" 2>nul
        echo Build AHK Worker failed!
        exit /b 1
    )
    :: Cleanup
    rmdir /s /q "worker\scripts" 2>nul
    echo     Done: %WORKER_NAME%
) else (
    echo     Skipped - source not found
)

:: Copy AHK DLL
echo.
echo [4/8] Copying AHK runtime...
mkdir "%BUILD_DIR%\plugins\autohotkey" 2>nul
copy /y "plugins\autohotkey\AutoHotkey64.dll" "%BUILD_DIR%\plugins\autohotkey\" >nul
echo     Done: AutoHotkey64.dll

:: Copy config
echo.
echo [5/8] Copying config...
copy /y "config.yaml" "%BUILD_DIR%\" >nul
echo     Done: config.yaml

:: Copy AHK Worker
echo.
echo [6/8] Copying AHK Worker...
if exist "plugins\autohotkey\%WORKER_NAME%" (
    copy /y "plugins\autohotkey\%WORKER_NAME%" "%BUILD_DIR%\plugins\autohotkey\" >nul
    echo     Done: %WORKER_NAME%
) else (
    echo     Skipped - file not found
)

:: Copy Scripts folder
echo.
echo [7/8] Copying Scripts folder...
if exist "scripts\" (
    xcopy /E /I /Y /Q "scripts" "%BUILD_DIR%\scripts" >nul
    echo     Done: scripts/
) else (
    echo     Skipped - scripts folder not found
)

:: UPX compress
echo.
echo [8/8] UPX compressing...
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
