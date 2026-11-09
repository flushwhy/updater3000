@echo off
setlocal
set CGO_ENABLED=1

if not exist dist mkdir dist

where gcc >nul 2>nul
if errorlevel 1 (
    echo MinGW-w64 gcc is required on the Windows Jenkins agent.
    exit /b 127
)

echo == Windows Go tests ==
go test ./...
if errorlevel 1 exit /b %errorlevel%

echo == Windows DLL ==
go build -buildmode=c-shared -o dist\updater3000.dll .\cmd\updater3000
if errorlevel 1 exit /b %errorlevel%

echo == Windows C ABI smoke host ==
gcc -std=c11 -Wall -Wextra -Werror -I include tools\abi_smoke.c -o dist\updater3000-abi-smoke.exe
if errorlevel 1 exit /b %errorlevel%

dist\updater3000-abi-smoke.exe "%CD%\dist\updater3000.dll"
if errorlevel 1 exit /b %errorlevel%

echo Windows DLL and C ABI smoke test passed.
