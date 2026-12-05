#!/usr/bin/env python3
"""Etapa n01_briefing: pré-voo de fontes, reinterpretação 0R, planilha e configuração da capa.
Uso: uv run python 2026-12-05_preparar-briefing.py <pasta-do-projeto>
"""
from __future__ import annotations

import datetime
import json
import re
import sys
from pathlib import Path
from typing import Any

import openpyxl

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))


def _carregar_comum():
    import importlib.util
    spec = importlib.util.spec_from_file_location("comum_esteira", SCRIPT_DIR / "2026-12-05_comum.py")
    mod = importlib.util.module_from_spec(spec)
    assert spec and spec.loader
    spec.loader.exec_module(mod)
    return mod


C = _carregar_comum()


def _slugificar(texto: str) -> str:
    t = texto.lower().strip()
    trocas = str.maketrans("áàãâäéèêëíìîïóòõôöúùûüçñ", "aaaaaeeeeiiiiooooouuuucn")
    t = t.translate(trocas)
    t = re.sub(r"[^a-z0-9]+", "-", t).strip("-")
    return t or "campanha"


def _ler_planilha_xlsx(xlsx_path: Path) -> list[dict[str, Any]]:
    wb = openpyxl.load_workbook(xlsx_path, data_only=True)
    ws = wb.active
    linhas = list(ws.iter_rows(values_only=True))
    if not linhas:
        return []
    cab = [str(c or f"col_{i}").strip() for i, c in enumerate(linhas[0])]
    itens = []
    for idx, row in enumerate(linhas[1:], 1):
        if not any(v is not None and str(v).strip() for v in row):
            continue
        reg = {"linha": idx}
        for k, v in zip(cab, row):
            reg[k] = v
        itens.append(reg)
    return itens


def _coletar_promocionais(proj: Path, data: str) -> dict[str, Any]:
    dados_dir = proj / "00-briefing" / "dados"
    jsons = sorted(dados_dir.glob("*.json"))
    xlsxs = sorted(dados_dir.glob("*.xlsx"))
    if jsons:
        alvo = jsons[-1]
        conteudo = json.loads(alvo.read_text(encoding="utf-8"))
        return {"fonte": str(alvo.relative_to(proj)), "tipo": "json", "conteudo": conteudo}
    if xlsxs:
        alvo = xlsxs[-1]
        itens = _ler_planilha_xlsx(alvo)
        out = dados_dir / f"{data}_ofertas-extraidas.json"
        conteudo = {"origem_xlsx": alvo.name, "promocionais": itens}
        out.write_text(json.dumps(conteudo, ensure_ascii=False, indent=2), encoding="utf-8")
        return {"fonte": str(out.relative_to(proj)), "tipo": "xlsx", "conteudo": conteudo}
    return {"fonte": None, "tipo": "vazio", "conteudo": {}}


def _preparar_0r(proj: Path, data: str, ent: dict[str, Any]) -> dict[str, Any]:
    ref_dir = proj / "00-briefing" / "referencias"
    refs = sorted(
        f.name for f in ref_dir.iterdir()
        if f.is_file() and f.suffix.lower() in (".jpg", ".jpeg", ".png", ".webp")
    ) if ref_dir.is_dir() else []
    arqs_0r = sorted((proj / "00-briefing").glob("*reinterpretacao-0r*.md"))
    if arqs_0r:
        caminho_0r = arqs_0r[-1]
    else:
        caminho_0r = proj / "00-briefing" / f"{data}_ficha-reinterpretacao-0r.md"
        texto = (
            f"# Ficha de Reinterpretação 0R — {data}\n\n"
            f"- **Referências detectadas ({len(refs)}):** {', '.join(refs) or 'nenhuma'}\n"
            "- **Preservar:** estrutura modular de ofertas, hierarquia visual e foco em produtos oficiais.\n"
            "- **Descartar obrigatoriamente:** excesso de dourado (> 5%), ruído de fundo e todo texto/copyright gerado por IA.\n"
            "- **Textos legais válidos:** exclusivamente os definidos em `00-briefing/textos/`.\n"
        )
        caminho_0r.write_text(texto, encoding="utf-8")
    return {"referencias": refs, "ficha_0r": str(caminho_0r.relative_to(proj))}


def main() -> int:
    if len(sys.argv) < 2:
        print("Uso: 2026-12-05_preparar-briefing.py <pasta-do-projeto>", file=sys.stderr)
        return 2

    proj = C.garantir_scaffold(sys.argv[1])
    data = C.resolver_data_projeto(proj)

    # 1. Pré-voo de fontes + biblioteca FTS5
    fontes_info = C.preflight_fontes()
    bib_db = C.inicializar_biblioteca_fts5()

    # 2. Ler entradas da entrevista
    ent_path = proj / "00-briefing" / "inputs-entrevista.json"
    ent = json.loads(ent_path.read_text(encoding="utf-8")) if ent_path.is_file() else {}
    campanha_nome = ent.get("campanha") or ent.get("nome_campanha") or proj.name.replace("-", " ").upper()
    slug = ent.get("slug") or _slugificar(campanha_nome)
    slogan = ent.get("slogan") or "Condições especiais em implantes, kits cirúrgicos e componentes"
    validade = ent.get("validade") or f"{datetime.date.today().strftime('%b').lower()} • {datetime.date.today().year}"

    # 3. Textos da capa única (1 Projeto = 1 Campanha = 1 Capa)
    capa_json_p = proj / "00-briefing" / "textos" / "capa.json"
    capa_cfg = {
        "regra": "1 Projeto = 1 Campanha = 1 Capa",
        "titulo_principal": campanha_nome.upper(),
        "slogan": slogan,
        "validade": validade,
        "versoes": {
            "com_preco": {
                "destaque": "CONDIÇÕES ESPECIAIS",
                "subtitulo": ent.get("capa_sub_preco") or "Condições especiais e combos promocionais",
            },
            "sem_preco": {
                "destaque": "INTEGRAÇÃO CLÍNICA",
                "subtitulo": ent.get("capa_sub_beneficio") or "Previsibilidade cirúrgica do implante à prótese",
            },
        },
        "legal": "© Todos os direitos reservados a Conexão Sistema de Próteses LTDA.",
    }
    if not capa_json_p.is_file():
        capa_json_p.write_text(json.dumps(capa_cfg, ensure_ascii=False, indent=2), encoding="utf-8")
    else:
        capa_cfg = json.loads(capa_json_p.read_text(encoding="utf-8"))

    # 4. Planilha / JSON de ofertas e Ficha 0R
    ofertas_info = _coletar_promocionais(proj, data)
    info_0r = _preparar_0r(proj, data, ent)

    briefing = {
        "esquema": "legoloop-conexao-artes/briefing/v2",
        "data": data,
        "projeto": proj.name,
        "slug": slug,
        "campanha": campanha_nome,
        "slogan": slogan,
        "validade": validade,
        "fontes": fontes_info,
        "biblioteca_design_sqlite": str(bib_db),
        "capa": capa_cfg,
        "dados": ofertas_info,
        "reinterpretacao_0r": info_0r,
        "stop_gate_h1": "Aguardando conferência humana dos textos, validade e título/slogan da capa.",
    }
    out_brief = proj / "00-briefing" / "briefing.json"
    out_brief.write_text(json.dumps(briefing, ensure_ascii=False, indent=2), encoding="utf-8")

    C.rodar_leia_me(proj, data)
    C.atualizar_memoria(
        proj,
        "n01_briefing",
        "aguardando_h1",
        "Validar 00-briefing/briefing.json e 00-briefing/textos/capa.json (Stop-Gate H1) e seguir para n02_selecao_ativos.",
        artefatos={"briefing": "00-briefing/briefing.json", "capa": "00-briefing/textos/capa.json"},
        campanha={"nome": campanha_nome, "slug": slug, "slogan": slogan, "validade": validade},
    )
    print(json.dumps({"ok": True, "briefing": str(out_brief), "fontes_ok": fontes_info["ok"], "referencias": len(info_0r["referencias"])}, ensure_ascii=False))
    return 0 if fontes_info["ok"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
