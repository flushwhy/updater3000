@echo off
setlocal
set CGO_ENABLED=0
if not exist dist mkdir dist

echo == Windows tests ==
go test ./...
if errorlevel 1 exit /b %errorlevel%
go vet ./...
if errorlevel 1 exit /b %errorlevel%

echo == Windows executable ==
go build -trimpath -ldflags="-s -w" -o dist\updater3000.exe .\cmd\updater3000
if errorlevel 1 exit /b %errorlevel%

dist\updater3000.exe --help >nul 2>&1
if errorlevel 3 exit /b 1
if not errorlevel 2 exit /b 1

echo Windows executable build passed.
exit /b 0
