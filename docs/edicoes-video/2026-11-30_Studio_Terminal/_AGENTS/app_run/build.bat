@echo off
set CGO_ENABLED=0
go build -ldflags="-H windowsgui -s -w" -o studio-terminal.exe .
echo Build concluido: studio-terminal.exe
