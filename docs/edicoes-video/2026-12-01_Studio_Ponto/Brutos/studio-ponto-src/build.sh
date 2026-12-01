#!/usr/bin/env bash
set -euo pipefail
mkdir -p dist
echo "=== Compilando Studio Ponto (Linux/macOS) ==="
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/studio-ponto .
echo "Binario gerado com sucesso em dist/studio-ponto"
