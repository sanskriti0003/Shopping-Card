@echo off
echo Starting Shopping Cart Frontend...
echo.
cd /d "%~dp0\frontend"
call npm install
call npm start
pause



