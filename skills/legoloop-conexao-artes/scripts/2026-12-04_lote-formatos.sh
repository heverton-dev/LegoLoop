#!/bin/bash
# Uso: lote-formatos.sh <feed|quadrado> <ids...> (ids: capa, 01..08 com versão: 01-preco, 01-beneficio …)
N="$(cd "$(dirname "$0")/../.." && pwd)"; T="$N/06-processo/ferramentas"; cd "$N/03-arte-final"; fmt=$1; shift
for id in "$@"; do
  if [ "$id" = capa ]; then src=2026-12-04_spec-capa.json; base=capa-campanha; else src=2026-12-04_spec-combo$id.json; base=combo$id; fi
  python3 "$T/2026-12-04_desdobrar-formato.py" $src $fmt 2026-12-04_spec-$base-$fmt.json >/dev/null
  python3 "$T/2026-12-04_montar-psd.py" 2026-12-04_spec-$base-$fmt.json 2026-12-04_$base-$fmt.psd >/dev/null
  r=$(timeout 70 python3 "$T/2026-12-04_auditar-psd.py" 2026-12-04_$base-$fmt.psd 2026-12-04_regras-gate-$fmt.json "$N/04-auditoria/2026-12-04_gate-$base-$fmt.json" | grep -E "FALHA|RESULTADO" | tr '\n' ' ')
  echo "$base $fmt: $r"
done
# atualiza o leia-me de cada pasta (mapa do scaffold)
python3 "$(dirname "$0")/2026-12-04_gerar-leia-me.py" "$N" >/dev/null 2>&1
