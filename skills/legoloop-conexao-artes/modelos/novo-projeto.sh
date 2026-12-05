#!/usr/bin/env bash
# Uso: novo-projeto.sh <raiz-campanhas> <nome-projeto> -> cria estrutura cronologica 00-briefing .. 05-processo
set -e
R="$1"
N="$2"
D=$(date +%F)
P="$R/$N"
H="$(cd "$(dirname "$0")/.." && pwd)"

mkdir -p \
  "$P"/00-briefing/{dados,referencias,textos} \
  "$P"/01-selecao-ativos/{produtos,elementos} \
  "$P"/02-conceito \
  "$P"/03-producao/{com-preco,sem-preco} \
  "$P"/04-entrega/{01-folha-selecao,02-psd,03-storyboard,04-auditoria,com-preco/9x16,com-preco/4x5,com-preco/1x1,sem-preco/9x16,sem-preco/4x5,sem-preco/1x1} \
  "$P"/05-processo/{ferramentas,memoria}

find "$H/scripts" -maxdepth 1 -type f -exec cp {} "$P/05-processo/ferramentas/" \;
cp "$H"/referencias/*regras-gate*.json "$P/05-processo/ferramentas/"
cp "$H/referencias/2026-12-04_anticorpos.jsonl" "$P/05-processo/memoria/${D}_anticorpos.jsonl"
sed "s/__PROJETO__/$N/; s/__DATA__/$D/" "$H/modelos/memoria-execucao.json" > "$P/${D}_memoria-execucao.json"
python "$H/scripts/2026-12-04_gerar-leia-me.py" "$P" "$D" >/dev/null 2>&1 || python3 "$H/scripts/2026-12-04_gerar-leia-me.py" "$P" "$D" >/dev/null
echo "$P"
