@echo off
setlocal
rem Relance en administrateur si nécessaire (en gardant les arguments)
net session >nul 2>&1
if %errorlevel% neq 0 (
    if "%~1"=="" (
        powershell -NoProfile -Command "Start-Process -FilePath '%~f0' -Verb RunAs"
    ) else (
        powershell -NoProfile -Command "Start-Process -FilePath '%~f0' -ArgumentList '%*' -Verb RunAs"
    )
    exit /b
)
cd /d "%~dp0"
chcp 65001 >nul
title Mitsabo PC
mitsabo.exe %*
echo.
pause
