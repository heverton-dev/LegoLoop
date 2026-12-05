#!/bin/bash
# Exporta cada PSD de 03-arte-final: PNG em alta (07-entrega/03-alta-resolucao) + JPG por canal. Pula o que já está atualizado.
N="$(cd "$(dirname "$0")/../.." && pwd)"; B=~/pc/x/photocraft-0.23.1-linux-x86_64/bin/photocraft-cli; X="$N/05-exportacao"; HR="$N/07-entrega/03-alta-resolucao"; mkdir -p "$HR"
cd "$N/03-arte-final"; ini=$(date +%s)
for f in 2026-12-04_*-story.psd 2026-12-04_*-feed.psd 2026-12-04_*-quadrado.psd; do
  [ $(( $(date +%s) - ini )) -gt 150 ] && { echo "PARCIAL"; exit 2; }
  b=${f%.psd}; png="$HR/$b.png"; [ "$png" -nt "$f" ] && continue
  $B convert "$f" "$png" >/dev/null 2>&1
  case $f in *-story.psd) $B convert "$f" "$X/whatsapp-story/$b.jpg" --quality 90 >/dev/null 2>&1;;
    *) $B convert "$f" "$X/instagram-feed/$b.jpg" --quality 90 >/dev/null 2>&1; cp "$X/instagram-feed/$b.jpg" "$X/linkedin/$b.jpg";; esac
done; echo COMPLETO
# atualiza o leia-me de cada pasta (mapa do scaffold)
python3 "$(dirname "$0")/2026-12-04_gerar-leia-me.py" "$N" >/dev/null 2>&1
