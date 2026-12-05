#!/usr/bin/env bash
# Uso: novo-projeto.sh <raiz-campanhas> <nome-projeto>   → cria artes--<nome>/ com a estrutura padrão e a memória inicial
set -e; R="$1"; N="$2"; D=$(date +%F); P="$R/artes--$N"; H="$(cd "$(dirname "$0")/.." && pwd)"
mkdir -p "$P"/00-briefing/{dados,referencias,textos} "$P"/01-conceito "$P"/02-key-visual/{produtos,elementos} "$P"/03-arte-final "$P"/04-auditoria "$P"/05-exportacao/{whatsapp-story,instagram-feed,linkedin} "$P"/06-processo/{ferramentas,memoria} "$P"/07-entrega
find "$H/scripts" -maxdepth 1 -type f -exec cp {} "$P/06-processo/ferramentas/" \;; cp "$H"/referencias/*regras-gate*.json "$P/03-arte-final/"; cp "$H/referencias/2026-12-04_anticorpos.jsonl" "$P/06-processo/memoria/${D}_anticorpos.jsonl"
sed "s/__PROJETO__/$N/; s/__DATA__/$D/" "$H/modelos/memoria-execucao.json" > "$P/${D}_memoria-execucao.json"
python3 "$H/scripts/2026-12-04_gerar-leia-me.py" "$P" "$D" >/dev/null
echo "$P"
