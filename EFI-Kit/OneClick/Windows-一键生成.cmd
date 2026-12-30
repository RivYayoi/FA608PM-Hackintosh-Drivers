@echo off
setlocal EnableExtensions DisableDelayedExpansion
set "ERRORLEVEL="
chcp 65001 >nul
pushd "%~dp0" 2>nul
if errorlevel 1 goto bad_directory
if not exist ".\Kit\FA608PM.exe" goto missing
".\Kit\FA608PM.exe"
set "rc=%ERRORLEVEL%"
if "%rc%"=="0" goto cleanup
echo.
echo 生成失败，退出码为 %rc%。请先查看上方提示。
echo 请完整解压到可写目录，并确认你有权限运行 Kit\FA608PM.exe。
goto cleanup

:missing
set "rc=2"
echo 未找到 Kit\FA608PM.exe。请完整解压压缩包，保留脚本与 Kit 文件夹的相对位置。
goto cleanup

:bad_directory
set "rc=3"
echo 无法进入脚本目录。请将压缩包完整解压到有读写权限的本地目录。
goto finish

:cleanup
popd
:finish
setlocal EnableDelayedExpansion
if "!FA608PM_TEST!"=="1" goto done
echo.
echo 按任意键关闭此窗口。
pause >nul
:done
exit /b %rc%
