@echo off
setlocal
echo === Compilando Studio Ponto (Windows Desktop) ===
set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64
if not exist dist mkdir dist
go build -trimpath -ldflags="-H windowsgui -s -w" -o dist\StudioPonto.exe .
if errorlevel 1 (
  echo Erro na compilacao.
  exit /b 1
)
echo Binario gerado com sucesso em dist\StudioPonto.exe
endlocal
