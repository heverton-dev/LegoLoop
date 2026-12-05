#!/bin/bash
# Uso: lote-combos.sh <numeros...>  — gera spec, monta PSD e roda o gate de cada combo nas duas versões
N="$(cd "$(dirname "$0")/../.." && pwd)"; T="$N/06-processo/ferramentas"; cd "$N/03-arte-final"
for c in "$@"; do for v in preco beneficio; do nn=$(printf %02d $c)
  python3 "$T/2026-12-04_gerar-spec-combo.py" ../00-briefing/dados/2026-12-04_planilha-combos-scanner.xlsx $c $v 2026-12-04_spec-combo$nn-$v.json >/dev/null
  python3 "$T/2026-12-04_montar-psd.py" 2026-12-04_spec-combo$nn-$v.json 2026-12-04_combo$nn-$v-story.psd >/dev/null
  r=$(timeout 75 python3 "$T/2026-12-04_auditar-psd.py" 2026-12-04_combo$nn-$v-story.psd 2026-12-04_regras-gate.json "$N/04-auditoria/2026-12-04_gate-combo$nn-$v.json" | grep -E "FALHA|RESULTADO" | tr '\n' ' ')
  echo "combo$nn $v: $r"
done; done
# atualiza o leia-me de cada pasta (mapa do scaffold)
python3 "$(dirname "$0")/2026-12-04_gerar-leia-me.py" "$N" >/dev/null 2>&1
