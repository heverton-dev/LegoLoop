#!/usr/bin/env sh
set -eu
CGO_ENABLED=0 go build -ldflags="-s -w" -o studio-terminal .
echo "Build concluido: ./studio-terminal"
