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


def _classificar_papel_ref(nome: str, ent: dict[str, Any], padrao: str = "promocional") -> str:
    nm_arq = nome.lower()
    capas_cfg = {Path(str(x.get("arquivo") if isinstance(x, dict) else x)).name.lower() for x in (ent.get("referencias_capa") or [])}
    promos_cfg = {Path(str(x.get("arquivo") if isinstance(x, dict) else x)).name.lower() for x in (ent.get("referencias_promocao") or [])}
    if nm_arq in capas_cfg:
        return "capa"
    if nm_arq in promos_cfg:
        return "promocional"
    stem = Path(nome).stem.lower()
    if "capa" in stem or "cover" in stem:
        return "capa"
    return padrao


def _preparar_0r(proj: Path, data: str, ent: dict[str, Any]) -> dict[str, Any]:
    ref_dir = proj / "00-briefing" / "referencias"
    exts = (".jpg", ".jpeg", ".png", ".webp")
    classificadas: list[dict[str, str]] = []
    if ref_dir.is_dir():
        for pasta, papel_fixo in ((ref_dir / "capa", "capa"), (ref_dir / "promocionais", "promocional")):
            if pasta.is_dir():
                for f in sorted(pasta.iterdir()):
                    if f.is_file() and f.suffix.lower() in exts:
                        classificadas.append({"arquivo": f"{pasta.name}/{f.name}", "papel": papel_fixo})
        for f in sorted(ref_dir.iterdir()):
            if f.is_file() and f.suffix.lower() in exts:
                classificadas.append({"arquivo": f.name, "papel": _classificar_papel_ref(f.name, ent)})
    refs = [c["arquivo"] for c in classificadas]
    refs_capa = [c["arquivo"] for c in classificadas if c["papel"] == "capa"]
    refs_promo = [c["arquivo"] for c in classificadas if c["papel"] == "promocional"]
    arqs_0r = sorted((proj / "00-briefing").glob("*reinterpretacao-0r*.md"))
    if arqs_0r:
        caminho_0r = arqs_0r[-1]
    else:
        caminho_0r = proj / "00-briefing" / f"{data}_ficha-reinterpretacao-0r.md"
        texto = (
            f"# Ficha de Reinterpretação 0R • {data}\n\n"
            f"- **Referências detectadas ({len(refs)}):** {', '.join(refs) or 'nenhuma'}\n"
            f"- **Referências de CAPA ({len(refs_capa)}):** {', '.join(refs_capa) or 'nenhuma'}\n"
            f"- **Referências de PROMOÇÃO ({len(refs_promo)}):** {', '.join(refs_promo) or 'nenhuma'}\n"
            "- **Preservar:** estrutura modular de ofertas, hierarquia visual e foco em produtos oficiais.\n"
            "- **Descartar obrigatoriamente:** tema sazonal alheio, excesso de dourado (> 5%), ruído de fundo e todo texto/copyright gerado por IA.\n"
            "- **Textos legais válidos:** exclusivamente os definidos em `00-briefing/textos/`.\n"
        )
        caminho_0r.write_text(texto, encoding="utf-8")
    return {
        "referencias": refs,
        "referencias_capa": refs_capa,
        "referencias_promocao": refs_promo,
        "classificadas": classificadas,
        "ficha_0r": str(caminho_0r.relative_to(proj)),
    }


ARQUETIPOS_GRID = [
    "capa_heroica",
    "split_assimetrico",
    "destaque_lateral",
    "combo_modular",
    "tabela_faixas",
    "badge_economia",
    "grade_interfaces",
]


def _escolher_arquetipo(idx: int, tem_faixas: bool, anterior: str | None) -> str:
    if idx == 0:
        return "capa_heroica"
    if tem_faixas:
        candidatos = ["tabela_faixas", "badge_economia", "grade_interfaces", "destaque_lateral"]
    else:
        candidatos = ["split_assimetrico", "destaque_lateral", "combo_modular", "badge_economia"]
    for c in candidatos:
        if c != anterior:
            return c
    return ARQUETIPOS_GRID[(idx + 1) % len(ARQUETIPOS_GRID)]


def _gerar_copy_dupla(
    campanha_nome: str,
    slogan: str,
    fio_condutor: str,
    gatilhos: list[str],
    ofertas_info: dict[str, Any],
    ent: dict[str, Any],
) -> dict[str, Any]:
    capa_parc = C.calcular_parcelamento(None, ent.get("capa_parcelamento") if isinstance(ent.get("capa_parcelamento"), dict) else None, ent)
    pecas: dict[str, Any] = {
        "00_capa": {
            "tipo": "capa",
            "arquetipo_grid": "capa_heroica",
            "produtos_chave": ["implantes", "kits", "componentes"],
            "itens": ["Implantes Linha Completa", "Kits Cirúrgicos", "Componentes Protéticos"],
            "faixas": [],
            "elegivel_parcelado": bool(capa_parc.get("elegivel")),
            "parcelamento": capa_parc,
            "copy_com_preco": {
                "headline": "PRECISÃO CLÍNICA COM CONDIÇÕES DE NOVEMBRO",
                "subtitulo": ent.get("capa_sub_preco") or "Combos exclusivos e descontos progressivos em toda a linha",
                "cta": "CONHECER AS CONDIÇÕES",
                "foco": "preco_desconto",
            },
            "copy_com_preco_parcelado": {
                "headline": "PRECISÃO CLÍNICA PARCELADA EM CONDIÇÕES ESPECIAIS",
                "subtitulo": ent.get("capa_sub_parcelado") or "Planos facilitados e combos parcelados em toda a linha",
                "cta": "SIMULAR PARCELAMENTO",
                "foco": "preco_parcelado",
            } if capa_parc.get("elegivel") else None,
            "copy_sem_preco": {
                "headline": "INTEGRAÇÃO CIRÚRGICA QUE ELEVA SEU CONSULTÓRIO",
                "subtitulo": ent.get("capa_sub_beneficio") or "Previsibilidade clínica do implante à prótese final",
                "cta": "CONHECER A LINHA",
                "objetivo_clinico": "Padronizar o fluxo cirúrgico e protético com alta previsibilidade",
                "foco": "objetivo_clinico",
            },
        }
    }
    conteudo = ofertas_info.get("conteudo") or {}
    promos = []
    if isinstance(conteudo, dict):
        for v in conteudo.values():
            if isinstance(v, list):
                promos.extend(r for r in v if isinstance(r, dict))

    anterior = "capa_heroica"
    hooks_obj = [
        "Precisão desde o primeiro caso clínico",
        "Fluxo cirúrgico avançado em um só conjunto",
        "Da cirurgia à prótese sem etapas soltas",
        "Reposição programada para escala clínica",
        "Estabilidade biológica em cada conexão",
        "Compatibilidade plena entre interfaces",
    ]
    headlines_preco = [
        "ECONOMIA REAL PARA COMEÇAR COM PRECISÃO",
        "ALTA PERFORMANCE COM CONDIÇÃO ESPECIAL",
        "SOLUÇÃO COMPLETA COM DESCONTO EXCLUSIVO",
        "ESCALA CLÍNICA COM MARGEM PROGRESSIVA",
        "CONEXÃO PRECISA COM ATÉ 68% OFF",
        "CONJUNTOS COMPLETOS A PARTIR DE R$ 150",
    ]
    for i, reg in enumerate(promos, 1):
        pid = str(reg.get("id") or f"{i:02d}_{_slugificar(str(reg.get('titulo') or 'oferta'))}")
        itens = reg.get("itens") or []
        faixas = reg.get("faixas") or []
        arq = _escolher_arquetipo(i, bool(faixas), anterior)
        anterior = arq
        grupo = str(reg.get("grupo") or "CONDIÇÃO ESPECIAL").upper()
        desc = str(reg.get("desconto") or "OFERTA").upper()
        tit_raw = str(reg.get("titulo") or pid).upper()
        h_preco = headlines_preco[(i - 1) % len(headlines_preco)]
        obj = hooks_obj[(i - 1) % len(hooks_obj)]
        preco_raw = reg.get("preco") or reg.get("valor") or reg.get("preco_combo") or ""
        parc = C.calcular_parcelamento(preco_raw, reg, ent)
        eleg_parc = bool(parc.get("elegivel"))
        pecas[pid] = {
            "id": pid,
            "tipo": "promocional",
            "titulo_oferta": tit_raw,
            "grupo": grupo,
            "arquetipo_grid": arq,
            "itens": itens,
            "faixas": faixas,
            "observacao": str(reg.get("observacao") or ""),
            "preco": preco_raw,
            "bruto_total": reg.get("bruto_total") or reg.get("valor_bruto") or "",
            "desconto": desc,
            "elegivel_parcelado": eleg_parc,
            "parcelamento": parc,
            "copy_com_preco": {
                "headline": h_preco,
                "subtitulo": f"{campanha_nome} · {grupo}",
                "cta": "GARANTIR CONDIÇÃO" if not faixas else "SOLICITAR TABELA",
                "foco": "preco_desconto",
            },
            "copy_com_preco_parcelado": {
                "headline": f"{h_preco}",
                "subtitulo": f"{parc.get('condicao') or grupo}",
                "cta": "GARANTIR PARCELAMENTO" if not faixas else "SOLICITAR PARCELAMENTO",
                "foco": "preco_parcelado",
            } if eleg_parc else None,
            "copy_sem_preco": {
                "headline": obj.upper(),
                "subtitulo": f"{grupo} · {slogan}",
                "cta": "CONHECER DETALHES",
                "objetivo_clinico": obj,
                "foco": "objetivo_clinico",
            },
        }
    return {
        "esquema": "legoloop-conexao-artes/copy-aprovada/v2",
        "campanha": campanha_nome,
        "fio_condutor": fio_condutor,
        "gatilhos_mentais": gatilhos,
        "pecas": pecas,
    }


def _formatar_bloco_peca_md(codigo: str, p: dict[str, Any]) -> list[str]:
    cp_p, cp_parc, cp_s = p.get("copy_com_preco") or {}, p.get("copy_com_preco_parcelado") or {}, p.get("copy_sem_preco") or {}
    parc = p.get("parcelamento") or {}
    bloco = [f"### {codigo} · {p.get('titulo_oferta') or codigo}"]
    bloco.append(f"- **Tipo:** {p.get('tipo', '')} | **Grupo:** {p.get('grupo', '-')} | **Arquétipo de grid:** `{p.get('arquetipo_grid', '')}`")
    if p.get("produtos_chave"):
        bloco.append(f"- **Produtos-chave:** {', '.join(str(x) for x in p['produtos_chave'])}")
    if p.get("preco") or p.get("desconto") or p.get("bruto_total"):
        parc_txt = f" | Parcelado `{parc.get('destaque')}`" if parc.get("destaque") else ""
        bloco.append(f"- **Comercial:** Preço `{p.get('preco') or '-'}` | Bruto `{p.get('bruto_total') or '-'}` | Desconto `{p.get('desconto') or '-'}`{parc_txt}")
    if p.get("observacao"):
        bloco.append(f"- **Observação:** {p['observacao']}")
    for it in p.get("itens") or []:
        if isinstance(it, dict):
            bruto_it = f" (bruto R$ {it['bruto']:,.2f})".replace(",", "X").replace(".", ",").replace("X", ".") if it.get("bruto") else ""
            bloco.append(f"  - Item: {it.get('qtd', '')}x {it.get('item', '')}{bruto_it}")
        else:
            bloco.append(f"  - Item: {it}")
    for fx in p.get("faixas") or []:
        det = fx.get("desconto") or fx.get("preco") or ""
        bloco.append(f"  - Faixa: {fx.get('qtd', '')}x {fx.get('item', '')} • {det}")
    bloco.extend([
        f"- **Copy com preço cheio** (`{cp_p.get('foco', 'preco_desconto')}`): **{cp_p.get('headline', '')}** • _{cp_p.get('subtitulo', '')}_ | CTA: `{cp_p.get('cta', '')}`",
        (
            f"- **Copy com preço parcelado** (`{cp_parc.get('foco', 'preco_parcelado')}`): **{cp_parc.get('headline', '')}** • _{cp_parc.get('subtitulo', parc.get('condicao', ''))}_ | CTA: `{cp_parc.get('cta', 'GARANTIR PARCELAMENTO')}`"
            if p.get("elegivel_parcelado") and cp_parc
            else "- **Copy com preço parcelado:** _Não aplicável (sem parcelamento explícito na planilha)_"
        ),
        f"- **Copy sem preço** (`{cp_s.get('foco', 'objetivo_clinico')}`): **{cp_s.get('headline', '')}** • _{cp_s.get('subtitulo', '')}_ | CTA: `{cp_s.get('cta', '')}`",
        f"- **Objetivo clínico:** {cp_s.get('objetivo_clinico', '')}", "",
    ])
    return bloco


def _gerar_espelho_humano_briefing(proj: Path, data: str, briefing: dict[str, Any], copy_cfg: dict[str, Any]) -> tuple[Path, Path]:
    capa = briefing.get("capa", {})
    vers = capa.get("versoes", {})
    info_0r = briefing.get("reinterpretacao_0r") or {}
    refs = info_0r.get("referencias") or []
    refs_capa = info_0r.get("referencias_capa") or []
    refs_promo = info_0r.get("referencias_promocao") or []
    elegiveis_parc = briefing.get("pecas_parcelado_elegiveis") or []
    versoes_sol = [C.versao_rotulo(v) for v in (briefing.get("versoes_solicitadas") or C.VERSOES_OFICIAIS)]
    gatilhos = ", ".join(briefing.get("gatilhos_mentais") or [])
    linhas = [
        f"# Conferência Humana de Briefing · {briefing.get('campanha', '')} ({data})", "",
        f"- **Projeto:** `{briefing.get('projeto', '')}` | **Slug:** `{briefing.get('slug', '')}` | **Validade:** {briefing.get('validade', '')}",
        f"- **Versões selecionadas:** {', '.join(versoes_sol)} | **Parcelado explícito:** {', '.join(elegiveis_parc) or 'nenhum promocional (não gerado)'}",
        f"- **Fio condutor:** {briefing.get('fio_condutor', '')}",
        f"- **Gatilhos mentais:** {gatilhos}",
        f"- **Fontes oficiais OK:** {briefing.get('fontes', {}).get('ok', False)} | **Referências 0R ({len(refs)}):** Capa ({len(refs_capa)}): {', '.join(Path(r).name for r in refs_capa) or '-'} | Promoção ({len(refs_promo)}): {', '.join(Path(r).name for r in refs_promo) or '-'}", "",
        "## Capa Única (1 Projeto = 1 Campanha = 1 Capa)",
        f"- **Título:** {capa.get('titulo_principal', '')} | **Slogan:** {capa.get('slogan', '')}",
        f"- **Versão com preço cheio:** {vers.get('com_preco', {}).get('destaque', '')} • _{vers.get('com_preco', {}).get('subtitulo', '')}_",
        f"- **Versão com preço parcelado:** {vers.get('com_preco_parcelado', {}).get('destaque', 'PARCELAMENTO ESPECIAL')} • _{vers.get('com_preco_parcelado', {}).get('subtitulo', '')}_",
        f"- **Versão sem preço:** {vers.get('sem_preco', {}).get('destaque', '')} • _{vers.get('sem_preco', {}).get('subtitulo', '')}_",
        f"- **Legal:** {capa.get('legal', '')}", "",
        "## Peças, Ofertas, Faixas e Copy Dupla/Tripla",
    ]
    txt_linhas = [f"# Textos Oficiais e Capa · {briefing.get('campanha', '')} ({data})", "", f"**Título:** {capa.get('titulo_principal', '')}", f"**Slogan:** {capa.get('slogan', '')}", f"**Legal:** {capa.get('legal', '')}", ""]
    pecas_dict = copy_cfg.get("pecas") or {}
    itens = pecas_dict.items() if isinstance(pecas_dict, dict) else [(x.get("codigo", ""), x) for x in pecas_dict]
    for codigo, p in itens:
        linhas.extend(_formatar_bloco_peca_md(codigo, p))
        cp_p, cp_s = p.get("copy_com_preco") or {}, p.get("copy_sem_preco") or {}
        txt_linhas.append(f"- **{codigo}:** `{cp_p.get('headline', '')}` | `{cp_s.get('headline', '')}` (CTA: `{cp_p.get('cta', '')}` / `{cp_s.get('cta', '')}`)")
    espec_info = briefing.get("especificacao_ofertas") or {}
    if espec_info:
        linhas.extend([
            "## Especificação Positiva de Produtos (Filtro por Lote ou por Oferta)",
            f"- **Completa:** {espec_info.get('completa', False)} | **Ofertas com termos vagos:** {espec_info.get('total_ofertas_com_genericos', 0)}/{espec_info.get('total_ofertas', 0)} | **Pendentes:** {', '.join(espec_info.get('ofertas_pendentes') or []) or 'nenhuma'}",
        ])
        for grp in espec_info.get("resumo_genericos") or []:
            lines_opt = ", ".join(o["nome"] for o in (grp.get("opcoes_catalogo") or [])[:10])
            linhas.append(f"- **Termo `{grp.get('termo')}`** ({grp.get('qtd_ofertas')} ofertas: {', '.join(grp.get('ofertas_ids') or [])}) • Catálogo: {lines_opt}")
        linhas.append("")
    linhas.extend(["## Checklist de Aprovação · P2 · Briefing", "- [ ] Fio condutor e gatilhos aprovados", "- [ ] Valores, itens, faixas e descontos conferidos", "- [ ] Especificação positiva de produtos definida por termo ou oferta", "- [ ] Copies com preço e objetivos clínicos aprovados", ""])
    md_conf = proj / "00-briefing" / f"{data}_BRIEFING_CONFERENCIA.md"
    md_txt = proj / "00-briefing" / "textos" / f"{data}_capa-e-textos.md"
    md_conf.write_text("\n".join(linhas), encoding="utf-8")
    md_txt.write_text("\n".join(txt_linhas), encoding="utf-8")
    return md_conf, md_txt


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
    fio_condutor = ent.get("fio_condutor") or "Da primeira cirurgia à reabilitação completa: precisão protética com condição estratégica."
    gatilhos_mentais = ent.get("gatilhos_mentais") or ["autoridade_clinica", "economia_progressiva", "urgencia_sazonal"]

    # 3. Textos da capa única (1 Projeto = 1 Campanha = 1 Capa)
    capa_json_p = proj / "00-briefing" / "textos" / "capa.json"
    versoes_solicitadas = C.resolver_versoes_solicitadas(ent.get("versoes_solicitadas") or ent.get("versoes"))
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
            "com_preco_parcelado": {
                "destaque": "PARCELAMENTO ESPECIAL",
                "subtitulo": ent.get("capa_sub_parcelado") or "Combos e condições parceladas em toda a linha",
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

    # 4. Planilha / JSON de ofertas, Copy Dupla v2 e Ficha 0R
    ofertas_info = _coletar_promocionais(proj, data)
    info_0r = _preparar_0r(proj, data, ent)
    copy_p = proj / "00-briefing" / "copy-aprovada.json"
    copy_cfg = _gerar_copy_dupla(campanha_nome.upper(), slogan, fio_condutor, gatilhos_mentais, ofertas_info, ent)
    if copy_p.is_file():
        existente = json.loads(copy_p.read_text(encoding="utf-8"))
        if existente.get("esquema") == "legoloop-conexao-artes/copy-aprovada/v2":
            copy_cfg = existente
    copy_p.write_text(json.dumps(copy_cfg, ensure_ascii=False, indent=2), encoding="utf-8")

    pecas_parc_elegiveis = [
        cod for cod, pd in (copy_cfg.get("pecas") or {}).items()
        if isinstance(pd, dict) and pd.get("elegivel_parcelado")
    ]
    if not pecas_parc_elegiveis:
        versoes_solicitadas = [v for v in versoes_solicitadas if not C.eh_versao_parcelada(v)]
    if not versoes_solicitadas:
        versoes_solicitadas = ["com-preco/com-preco-cheio", "sem-preco"]

    promos_brutos = (ofertas_info.get("conteudo") or {}).get("promocionais") or []
    espec_ofertas = C.auditar_especificacao_ofertas(promos_brutos, ent.get("especificacao_ofertas"))
    espec_path = proj / "00-briefing" / "especificacao-ofertas.json"
    espec_path.write_text(json.dumps(espec_ofertas, ensure_ascii=False, indent=2), encoding="utf-8")

    stop_gate_msg = (
        f"Aguardando sessão interativa para especificar ofertas vagas ({len(espec_ofertas['ofertas_pendentes'])} pendentes) antes do P3 · Ativos."
        if not espec_ofertas["completa"]
        else "Aguardando conferência humana dos textos, fio condutor, especificações positivas e validade."
    )

    briefing = {
        "esquema": "legoloop-conexao-artes/briefing/v3",
        "data": data,
        "projeto": proj.name,
        "slug": slug,
        "campanha": campanha_nome,
        "slogan": slogan,
        "validade": validade,
        "fio_condutor": fio_condutor,
        "gatilhos_mentais": gatilhos_mentais,
        "versoes_solicitadas": versoes_solicitadas,
        "pecas_parcelado_elegiveis": pecas_parc_elegiveis,
        "especificacao_ofertas": espec_ofertas,
        "fontes": fontes_info,
        "biblioteca_design_sqlite": str(bib_db),
        "capa": capa_cfg,
        "dados": ofertas_info,
        "copy_aprovada": "00-briefing/copy-aprovada.json",
        "reinterpretacao_0r": info_0r,
        "stop_gate_p2": stop_gate_msg,
    }
    out_brief = proj / "00-briefing" / "briefing.json"
    out_brief.write_text(json.dumps(briefing, ensure_ascii=False, indent=2), encoding="utf-8")
    md_conf, md_txt = _gerar_espelho_humano_briefing(proj, data, briefing, copy_cfg)

    C.rodar_leia_me(proj, data)
    C.atualizar_memoria(
        proj,
        "n01_briefing",
        "aguardando_p2",
        stop_gate_msg,
        artefatos={
            "briefing": "00-briefing/briefing.json",
            "especificacao_ofertas": "00-briefing/especificacao-ofertas.json",
            "briefing_md": str(md_conf.relative_to(proj)),
            "capa": "00-briefing/textos/capa.json",
            "textos_md": str(md_txt.relative_to(proj)),
        },
        campanha={"nome": campanha_nome, "slug": slug, "slogan": slogan, "validade": validade, "versoes_solicitadas": versoes_solicitadas},
    )
    print(json.dumps({
        "ok": True,
        "briefing": str(out_brief),
        "fontes_ok": fontes_info["ok"],
        "referencias": len(info_0r["referencias"]),
        "especificacao_completa": espec_ofertas["completa"],
        "ofertas_pendentes": espec_ofertas["ofertas_pendentes"],
    }, ensure_ascii=False))
    return 0 if fontes_info["ok"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
