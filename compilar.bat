@echo off
setlocal

pushd "%~dp0"
if errorlevel 1 (
    echo ERROR: No se pudo abrir la carpeta del proyecto.
    pause
    exit /b 1
)

echo ========================================
echo       Compilando IC-SDR para Windows
echo ========================================
echo.

powershell.exe -NoProfile -ExecutionPolicy Bypass -File ".\build-release.ps1"
set "BUILD_EXIT_CODE=%ERRORLEVEL%"

echo.
if not "%BUILD_EXIT_CODE%"=="0" (
    echo ERROR: La compilacion ha fallado ^(codigo %BUILD_EXIT_CODE%^).
    echo Revisa los mensajes anteriores para conocer la causa.
) else (
    echo Compilacion completada correctamente.
    echo Ejecutable: dist\IC-SDR-Go\IC-SDR-Go.exe
)
echo.
pause

popd
exit /b %BUILD_EXIT_CODE%
