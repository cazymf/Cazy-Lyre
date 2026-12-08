@echo off
setlocal
cd /d "%~dp0"
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
set GO111MODULE=off
set "output=Cazy_Lyre_build_%RANDOM%_%RANDOM%.exe"
go build -trimpath -ldflags "-H=windowsgui -s -w" -o "%output%" .
if errorlevel 1 exit /b 1
where objcopy >nul 2>&1
if errorlevel 1 goto :without_icon
where py >nul 2>&1
if errorlevel 1 goto :without_icon
py -3 embed_icon_pe.py "%output%" Cazy_Pink_Icon.ico
if errorlevel 1 echo Icon resource step failed. The EXE is still built.
goto :finish
:without_icon
echo Python and GNU objcopy are needed to embed the EXE icon when building from source.
echo You can use Create_Cazy_Lyre_Desktop_Shortcut.ps1 to set the icon on a shortcut instead.
:finish
move /y "%output%" Cazy_Lyre.exe >nul
if errorlevel 1 exit /b 1
echo Built Cazy_Lyre.exe
