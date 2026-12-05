@echo off
rem Builds Lumen.exe. Requires Go 1.23+ (https://go.dev/dl/).
rem The icon and publisher details come from rsrc_windows_amd64.syso,
rem made by tools\make_resources.py (re-run it after changing them).
go build -trimpath -ldflags "-s -w -H windowsgui" -o Lumen.exe .
if errorlevel 1 (
  echo Build failed.
  exit /b 1
)
echo Built Lumen.exe
