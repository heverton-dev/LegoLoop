#!/usr/bin/env python3
"""Etapa n04_arte_final: produção integral com heróis filtrados por peça,
arquétipos de grid distintos sem repetição consecutiva, suporte a faixas e copy dupla.
Uso: uv run --with pillow --with openpyxl python 2026-12-05_produzir-campanha.py <pasta-do-projeto>
"""
from __future__ import annotations

import importlib
import importlib.util
import json
import re
import subprocess
import sys
from pathlib import Path
from typing import Any

from PIL import Image

SCRIPT_DIR = Path(__file__).resolve().parent


def _carregar_comum():
    spec = importlib.util.spec_from_file_location("comum_esteira", SCRIPT_DIR / "2026-12-05_comum.py")
    mod = importlib.util.module_from_spec(spec)
    assert spec and spec.loader
    spec.loader.exec_module(mod)
    return mod


C = _carregar_comum()

FORMATOS = [
    {"id": "9x16", "dx": 0, "w": 1080, "h": 1920},
    {"id": "4x5", "dx": 1280, "w": 1080, "h": 1350},
    {"id": "1x1", "dx": 2560, "w": 1080, "h": 1080},
]

LAYOUT_FMT = {
    "9x16": {
        "h": 1920, "hero_k": 1.0, "hero_y": 480, "logo_y": 148,
        "tit_y": 875, "tit_sz": 44, "tit_lead": 54, "sub_y": 1015, "sub_sz": 22,
        "card_y": 1110, "card_h": 345, "item_sz": 26, "item_gap": 62,
        "desc_sz": 42, "preco_sz": 44,
        "cta_y": 1576, "cta_h": 78, "cta_sz": 29,
        "leg_y": 1825, "ft": 9, "fb": 19,
    },
    "4x5": {
        "h": 1350, "hero_k": 0.72, "hero_y": 330, "logo_y": 102,
        "tit_y": 658, "tit_sz": 38, "tit_lead": 46, "sub_y": 748, "sub_sz": 20,
        "card_y": 798, "card_h": 250, "item_sz": 23, "item_gap": 46,
        "desc_sz": 36, "preco_sz": 38,
        "cta_y": 1105, "cta_h": 68, "cta_sz": 25,
        "leg_y": 1272, "ft": 7, "fb": 15,
    },
    "1x1": {
        "h": 1080, "hero_k": 0.54, "hero_y": 255, "logo_y": 76,
        "tit_y": 512, "tit_sz": 34, "tit_lead": 40, "sub_y": 582, "sub_sz": 18,
        "card_y": 620, "card_h": 200, "item_sz": 21, "item_gap": 38,
        "desc_sz": 31, "preco_sz": 33,
        "cta_y": 862, "cta_h": 58, "cta_sz": 23,
        "leg_y": 994, "ft": 6, "fb": 14,
    },
}

ARQUETIPOS_ORDEM = [
    "capa_heroica",
    "split_assimetrico",
    "destaque_lateral",
    "combo_modular",
    "tabela_faixas",
    "badge_economia",
    "grade_interfaces",
    "pilha_diagonal_arco_s",
]


def _slug(s: str) -> str:
    s = re.sub(r"[^a-zA-Z0-9]+", "-", s.lower()).strip("-")
    return s[:40] or "peca"


def _formatar_moeda(val: Any) -> str:
    if isinstance(val, (int, float)):
        s = f"{val:,.2f}".replace(",", "X").replace(".", ",").replace("X", ".")
        return f"R$ {s}"
    return str(val or "").strip()


def _formatar_linhas_oferta(itens: list[Any], faixas: list[Any]) -> list[str]:
    linhas: list[str] = []
    for it in itens[:4]:
        if isinstance(it, dict):
            q = it.get("qtd")
            nm = it.get("item") or ""
            linhas.append(f"{q}x {nm}" if q else str(nm))
        else:
            linhas.append(str(it))
    for fx in faixas[:4]:
        if isinstance(fx, dict):
            q = fx.get("qtd")
            nm = fx.get("item") or ""
            extra = fx.get("desconto") or fx.get("preco") or ""
            base = f"{q}x {nm}" if q else str(nm)
            linhas.append(f"{base} · {extra}".strip(" ·"))
        else:
            linhas.append(str(fx))
    return linhas


def _resolver_caminho_ativo(proj: Path, arq_str: str) -> Path | None:
    p = Path(arq_str)
    if p.is_file():
        return p
    rel = proj / arq_str
    if rel.is_file():
        return rel
    return None


def _buscar_planta_biblioteca(aid: str) -> dict[str, Any] | None:
    if not aid.startswith("anatomia_"):
        return None
    try:
        achados = C.buscar_biblioteca_fts5(f"composicoes {aid}", limite=25)
    except Exception:
        return None
    for item in achados:
        meta = item.get("metadados") or {}
        if meta.get("arquetipo_id") == aid and isinstance(meta.get("planta_formatos"), dict):
            return {
                "arquetipo_id": aid,
                "formatos": meta["planta_formatos"],
                "ui_detectada": meta.get("ui_detectada") or {},
                "luz_sombra": meta.get("luz_sombra") or {},
                "paleta": meta.get("paleta") or {},
            }
    return None


def _carregar_plantas_anatomia(proj: Path, anat_ap: dict[str, Any]) -> dict[str, dict[str, Any]]:
    """Indexa plantas 9:16/4:5/1:1 em 02-conceito/anatomia/json e anatomia-aprovada.json."""
    plantas: dict[str, dict[str, Any]] = {}
    json_dir = proj / "02-conceito" / "anatomia" / "json"
    if json_dir.is_dir():
        for jp in sorted(json_dir.glob("*.json")):
            try:
                doc = json.loads(jp.read_text(encoding="utf-8"))
            except (OSError, json.JSONDecodeError):
                continue
            aid = str(doc.get("arquetipo_id") or "")
            if aid and isinstance(doc.get("formatos"), dict):
                plantas[aid] = doc
    for doc in anat_ap.get("anatomias") or []:
        if not isinstance(doc, dict):
            continue
        aid = str(doc.get("arquetipo_id") or "")
        if aid and isinstance(doc.get("formatos"), dict):
            plantas.setdefault(aid, doc)
    return plantas


def _resolver_metricas_planta(fmt_id: str, m_base: dict[str, Any], peca: dict[str, Any]) -> tuple[dict[str, Any], dict[str, Any] | None]:
    """Combina métricas base com caixas/planos medidos da planta anatômica, se houver."""
    m = dict(m_base)
    m.update({
        "planta_ativa": False, "oferta_aberta": False,
        "tit_cx": 540, "card_x": None, "card_w": 814,
        "cta_x": 265, "cta_w": 550, "logo_x": 540, "logo_w": 240, "legal_x": 540,
    })
    planta = peca.get("planta_anatomia")
    pf = (planta.get("formatos") or {}).get(fmt_id) if isinstance(planta, dict) else None
    if not isinstance(pf, dict):
        return m, None

    W, H = int(pf.get("largura") or 1080), int(pf.get("altura") or m["h"])
    tx0, ty0, tx1, ty1 = pf.get("titulo") or [96, m["tit_y"] - 40, W - 96, m["sub_y"] + 24]
    tit_h = max(80, int(ty1) - int(ty0))
    if tit_h < 130:
        m["tit_sz"] = min(m["tit_sz"], 32)
        m["tit_lead"] = min(m["tit_lead"], 38)
        m["sub_sz"] = min(m["sub_sz"], 18)
    m["tit_cx"] = (int(tx0) + int(tx1)) // 2
    m["tit_y"] = max(int(ty0) + m["tit_sz"], min(int(ty1) - 46, int(ty0) + round(tit_h * 0.38)))
    m["sub_y"] = min(int(ty1) - 12, m["tit_y"] + m["tit_lead"] + 34)

    ox0, oy0, ox1, oy1 = pf.get("oferta") or [133, m["card_y"], 947, m["card_y"] + m["card_h"]]
    m["card_x"] = int(ox0)
    m["card_w"] = max(360, int(ox1) - int(ox0))
    m["card_y"] = int(oy0)
    m["card_h"] = max(170, int(oy1) - int(oy0))

    cx0, cy0, cx1, cy1 = pf.get("cta") or [265, m["cta_y"], 815, m["cta_y"] + m["cta_h"]]
    m["cta_x"] = int(cx0)
    m["cta_w"] = max(320, int(cx1) - int(cx0))
    m["cta_y"] = int(cy0)
    m["cta_h"] = max(52, min(96, int(cy1) - int(cy0)))

    lx, ly, lw = pf.get("logo") or [540, m["logo_y"], 240]
    m["logo_x"], m["logo_y"], m["logo_w"] = int(lx), int(ly), max(140, int(lw))

    gx0, gy0, gx1, _ = pf.get("legal") or [96, m["leg_y"] - 18, W - 96, H - m["fb"] - 10]
    m["legal_x"] = (int(gx0) + int(gx1)) // 2
    m["leg_y"] = max(m["cta_y"] + m["cta_h"] + 22, min(H - m["fb"] - 42, int(gy0) + 18))

    ui = planta.get("ui_detectada") or {}
    m["planta_ativa"] = True
    m["oferta_aberta"] = bool(ui.get("oferta_aberta_sem_card"))
    return m, pf


def _coletar_pecas_briefing(
    proj: Path,
    briefing: dict[str, Any],
    copy_cfg: dict[str, Any],
    selecao: dict[str, Any],
) -> list[dict[str, Any]]:
    copy_pecas = copy_cfg.get("pecas") or {}
    ativos_idx = {a["codigo"]: a for a in (selecao.get("ativos") or []) if "codigo" in a}
    mapa_pecas = selecao.get("mapa_pecas") or {}
    campanha = str(briefing.get("campanha", "CAMPANHA CONEXÃO")).upper()
    slogan = str(briefing.get("slogan", "Condições especiais em implantes, kits cirúrgicos e componentes")).upper()

    def _ativos_da_peca(pid: str) -> list[dict[str, Any]]:
        cods = mapa_pecas.get(pid) or list(ativos_idx.keys())[:2]
        res = []
        for c in cods:
            at = ativos_idx.get(c)
            if not at:
                continue
            p_abs = _resolver_caminho_ativo(proj, str(at.get("arquivo", "")))
            if p_abs is not None:
                res.append({**at, "path_abs": str(p_abs)})
        return res

    capa_cp = copy_pecas.get("00_capa") or {}
    anat_p = proj / "02-conceito" / "anatomia-aprovada.json"
    cardapio_idx: dict[str, str] = {}
    anat_ap: dict[str, Any] = {}
    if anat_p.is_file():
        anat_ap = json.loads(anat_p.read_text(encoding="utf-8"))
        for item in anat_ap.get("cardapio_ofertas") or []:
            cod = str(item.get("codigo") or "")
            arq_rec = str(item.get("aprovado") or item.get("recomendado") or "")
            if cod and arq_rec:
                cardapio_idx[cod] = arq_rec
    plantas_idx = _carregar_plantas_anatomia(proj, anat_ap)
    ent_p = proj / "00-briefing" / "inputs-entrevista.json"
    ent = json.loads(ent_p.read_text(encoding="utf-8")) if ent_p.is_file() else {}

    def _planta_para(aid: str) -> dict[str, Any] | None:
        if aid not in plantas_idx:
            ach = _buscar_planta_biblioteca(aid)
            if ach:
                plantas_idx[aid] = ach
        return plantas_idx.get(aid)

    arq_capa = str(cardapio_idx.get("00_capa") or capa_cp.get("arquetipo_grid") or "capa_heroica")
    capa_parc = capa_cp.get("parcelamento") or C.calcular_parcelamento(None, ent.get("capa_parcelamento") if isinstance(ent.get("capa_parcelamento"), dict) else None, ent)
    pecas: list[dict[str, Any]] = [
        {
            "codigo": "00_capa",
            "tipo": "capa",
            "arquetipo_grid": arq_capa,
            "planta_anatomia": _planta_para(arq_capa),
            "copy_com_preco": capa_cp.get("copy_com_preco") or {"headline": campanha, "subtitulo": slogan, "cta": "CONHECER AS CONDIÇÕES"},
            "copy_com_preco_parcelado": capa_cp.get("copy_com_preco_parcelado"),
            "copy_sem_preco": capa_cp.get("copy_sem_preco") or {"headline": "INTEGRAÇÃO CIRÚRGICA COMPLETA", "subtitulo": slogan, "cta": "CONHECER A LINHA", "objetivo_clinico": "Previsibilidade clínica"},
            "linhas": capa_cp.get("itens") or ["Implantes Linha Completa", "Kits Cirúrgicos", "Componentes Protéticos"],
            "tem_faixas": False,
            "desconto": "ATÉ 77% OFF",
            "por_label": "CONDIÇÕES ESPECIAIS",
            "preco": "CONSULTE",
            "bruto": "",
            "elegivel_parcelado": bool(capa_parc.get("elegivel")),
            "parcelamento": capa_parc,
            "ativos_peca": _ativos_da_peca("00_capa"),
        }
    ]

    conteudo = (briefing.get("dados") or {}).get("conteudo") or {}
    idx = 0
    anterior = arq_capa
    if isinstance(conteudo, dict):
        for chave, val in conteudo.items():
            if not isinstance(val, list):
                continue
            for reg in val:
                if not isinstance(reg, dict):
                    continue
                idx += 1
                pid = str(reg.get("id") or f"{idx:02d}_{_slug(str(reg.get('titulo') or chave))}")
                cp = copy_pecas.get(pid) or {}
                itens = reg.get("itens") or []
                faixas = reg.get("faixas") or []
                linhas = _formatar_linhas_oferta(itens, faixas)
                if not linhas:
                    linhas = [str(reg.get("titulo") or pid)]
                arq = str(cardapio_idx.get(pid) or cp.get("arquetipo_grid") or "")
                if not arq or arq == anterior:
                    pool = ["tabela_faixas", "badge_economia", "grade_interfaces"] if faixas else ["split_assimetrico", "destaque_lateral", "combo_modular"]
                    arq = next((c for c in pool if c != anterior), ARQUETIPOS_ORDEM[(idx + 1) % len(ARQUETIPOS_ORDEM)])
                anterior = arq
                tit = str(reg.get("titulo") or reg.get("nome") or pid).upper()
                desc = str(reg.get("desconto") or "OFERTA").upper()
                preco_raw = reg.get("preco") or reg.get("valor") or reg.get("preco_combo") or "CONSULTE"
                preco = _formatar_moeda(preco_raw)
                bruto = _formatar_moeda(reg.get("bruto_total") or reg.get("valor_bruto") or "")
                grupo = str(reg.get("grupo") or "CONDIÇÃO ESPECIAL").upper()
                parc = cp.get("parcelamento") or C.calcular_parcelamento(preco_raw, reg, ent)
                pecas.append(
                    {
                        "codigo": pid,
                        "tipo": "promocional",
                        "arquetipo_grid": arq,
                        "planta_anatomia": _planta_para(arq),
                        "copy_com_preco": cp.get("copy_com_preco") or {"headline": tit, "subtitulo": f"{campanha} · {grupo}", "cta": "GARANTIR CONDIÇÃO"},
                        "copy_com_preco_parcelado": cp.get("copy_com_preco_parcelado") or ({"headline": tit, "subtitulo": str(parc.get("condicao") or grupo), "cta": "GARANTIR PARCELAMENTO"} if parc.get("elegivel") else None),
                        "copy_sem_preco": cp.get("copy_sem_preco") or {"headline": f"SOLUÇÃO CLÍNICA · {tit}", "subtitulo": f"{grupo} · {slogan}", "cta": "CONHECER DETALHES", "objetivo_clinico": f"Integração clínica em {tit.lower()}"},
                        "linhas": linhas,
                        "tem_faixas": bool(faixas),
                        "desconto": desc,
                        "por_label": "POR APENAS" if not faixas else "CONDIÇÃO",
                        "preco": preco,
                        "bruto": f"DE {bruto}" if bruto else "",
                        "elegivel_parcelado": bool(parc.get("elegivel")),
                        "parcelamento": parc,
                        "ativos_peca": _ativos_da_peca(pid),
                    }
                )
    return pecas


def _quebrar_2_linhas(texto: str, max_chars: int = 28) -> str:
    palavras = texto.split()
    if len(texto) <= max_chars or len(palavras) <= 2:
        return texto
    meio = len(palavras) // 2
    return " ".join(palavras[:meio]) + "\n" + " ".join(palavras[meio:])


def _escala_para_alvo(path_abs: str, alvo_px: float) -> float:
    try:
        with Image.open(path_abs) as im:
            bbox = im.getbbox() or (0, 0, im.width, im.height)
            lado = max(bbox[2] - bbox[0], bbox[3] - bbox[1], 1)
            return round((alvo_px / lado) * 100.0, 2)
    except OSError:
        return 25.0


def _compor_herois_peca(
    ativos_peca: list[dict[str, Any]],
    m: dict[str, Any],
    arquetipo: str,
    dx: int,
    planta: dict[str, Any] | None = None,
    pf: dict[str, Any] | None = None,
) -> tuple[list[dict[str, Any]], dict[str, list[str]]]:
    cams: list[dict[str, Any]] = []
    grupos: dict[str, list[str]] = {"02_ILUMINACAO": [], "03_SOMBRAS": [], "04_PRODUTOS": []}
    if not ativos_peca:
        return cams, grupos

    k = m["hero_k"]
    cy_base = m["hero_y"]
    if arquetipo == "split_assimetrico":
        cx_base, alvo_base = 300, 380 * k
    elif arquetipo == "destaque_lateral":
        cx_base, alvo_base = 760, 410 * k
    else:
        cx_base, alvo_base = 540, 420 * k

    planos_pf = (pf or {}).get("herois") or []
    luz = (planta or {}).get("luz_sombra") or {}
    dx_som = int((luz.get("deslocamento_sombra_px") or [0, 14])[0]) if planos_pf else 0
    op_som = min(0.75, max(0.30, float(luz.get("opacidade_sombra", 0.45)))) if planos_pf else 0.45

    n = min(len(ativos_peca), 3)
    offsets_x = [0] if n == 1 else ([-115, 115] if n == 2 else [0, -165, 165])
    offsets_rel = [0.0] if n == 1 else ([-0.36, 0.36] if n == 2 else [0.0, -0.44, 0.44])
    for i, at in enumerate(ativos_peca[:3]):
        escala_fator = 1.0 if i == 0 else 0.76
        op_heroi = 1.0
        if i < len(planos_pf):
            p = planos_pf[i]
            cx, cy = int(p["cx"]), int(p["cy"])
            alvo = max(180.0, float(p["larg_w"]))
            escala_fator = max(0.55, alvo / max(180.0, float(planos_pf[0]["larg_w"])))
            op_heroi = float(p.get("opacidade", 1.0))
        elif planos_pf:
            p0 = planos_pf[0]
            alvo = max(180.0, float(p0["larg_w"]) * escala_fator)
            cx = max(140, min(940, int(p0["cx"]) + round(offsets_rel[i] * float(p0["larg_w"]))))
            cy = int(p0["cy"]) + (0 if i == 0 else round(24 * k))
        else:
            cx = cx_base + round(offsets_x[i] * k)
            cy = cy_base + (0 if i == 0 else round(24 * k))
            alvo = alvo_base * escala_fator
        scale = _escala_para_alvo(at["path_abs"], alvo)

        luz_nm = f"LUZ-ATIVO-0{i+1}"
        som_nm = f"SOMBRA-ATIVO-0{i+1}"
        prod_nm = f"04_PRODUTO-{at.get('codigo', i+1)}"

        r_luz = round(210 * k * escala_fator)
        cams.append(
            {
                "nome": luz_nm,
                "cmd": "shape.create",
                "props": {"name": luz_nm, "blend": "Screen", "opacity": 0.34 if i == 0 else 0.24},
                "params": C.deslocar_params_artboard(
                    "shape.create",
                    {"kind": "ellipse", "rect": [cx - r_luz, cy - r_luz, r_luz * 2, r_luz * 2], "fill": "#1D4ED8"},
                    dx,
                ),
            }
        )
        grupos["02_ILUMINACAO"].append(luz_nm)

        rw_s, rh_s = round(180 * k * escala_fator), round(34 * k)
        cams.append(
            {
                "nome": som_nm,
                "cmd": "shape.create",
                "props": {"name": som_nm, "blend": "Multiply", "opacity": op_som},
                "params": C.deslocar_params_artboard(
                    "shape.create",
                    {"kind": "ellipse", "rect": [cx - rw_s + dx_som, cy + round(155 * k * escala_fator), rw_s * 2, rh_s], "fill": "#030816"},
                    dx,
                ),
            }
        )
        grupos["03_SOMBRAS"].append(som_nm)

        prod_props: dict[str, Any] = {"name": prod_nm}
        if op_heroi < 0.99:
            prod_props["opacity"] = op_heroi
        cams.append(
            {
                "nome": prod_nm,
                "cmd": "file.placeEmbedded",
                "props": prod_props,
                "params": C.deslocar_params_artboard(
                    "file.placeEmbedded",
                    {"path": at["path_abs"], "scale": scale, "fit": False, "smartObject": True, "center": [cx, cy]},
                    dx,
                ),
            }
        )
        grupos["04_PRODUTOS"].append(prod_nm)
    return cams, grupos


def _compor_grid_arquetipo(
    peca: dict[str, Any],
    versao: str,
    m: dict[str, Any],
    dna: dict[str, Any],
    dx: int,
) -> tuple[list[dict[str, Any]], list[str]]:
    arq = peca["arquetipo_grid"]
    cy, ch = m["card_y"], m["card_h"]
    painel_fill = dna.get("painel_fill", "#0D1420")
    painel_borda = dna.get("painel_borda", "#253652")
    card_cams: list[dict[str, Any]] = []
    x_preco = 760

    if m.get("planta_ativa"):
        ox0, cw = int(m["card_x"]), int(m["card_w"])
        x_txt = ox0 + 34
        x_preco = min(ox0 + cw - 92, ox0 + int(cw * 0.72))
        if arq != "pilha_diagonal_arco_s" and not m.get("oferta_aberta"):
            card_cams.append({"nome": "07_PAINEL-UNICO", "cmd": "shape.create", "params": {"kind": "rect", "rect": [ox0, cy, cw, ch], "fill": painel_fill, "stroke": {"color": painel_borda, "width": 1}, "radii": 18}})
            card_cams.append({"nome": "07_DIVISORIA", "cmd": "shape.create", "params": {"kind": "rect", "rect": [ox0 + int(cw * 0.50), cy + 34, 2, max(24, ch - 68)], "fill": "#253652"}})
    elif arq == "pilha_diagonal_arco_s":
        x_txt = 130
    elif arq == "split_assimetrico":
        card_cams.append({"nome": "07_PAINEL-SPLIT-ESQ", "cmd": "shape.create", "params": {"kind": "rect", "rect": [100, cy, 420, ch], "fill": painel_fill, "stroke": {"color": painel_borda, "width": 1}, "radii": 20}})
        card_cams.append({"nome": "07_PAINEL-SPLIT-DIR", "cmd": "shape.create", "params": {"kind": "rect", "rect": [540, cy, 440, ch], "fill": "#101C32", "stroke": {"color": "#D9BC6E", "width": 1}, "radii": 20}})
        x_txt = 136
    elif arq == "tabela_faixas":
        card_cams.append({"nome": "07_PAINEL-TABELA", "cmd": "shape.create", "params": {"kind": "rect", "rect": [100, cy, 880, ch], "fill": painel_fill, "stroke": {"color": "#D9BC6E", "width": 1}, "radii": 14}})
        x_txt = 140
    elif arq == "combo_modular":
        card_cams.append({"nome": "07_MODULO-BASE", "cmd": "shape.create", "params": {"kind": "rect", "rect": [110, cy, 860, ch], "fill": "#101B2E", "stroke": {"color": painel_borda, "width": 1}, "radii": 22}})
        x_txt = 150
    elif arq == "grade_interfaces":
        card_cams.append({"nome": "07_GRADE-CARD-A", "cmd": "shape.create", "params": {"kind": "rect", "rect": [100, cy, 420, ch], "fill": painel_fill, "stroke": {"color": painel_borda, "width": 1}, "radii": 16}})
        card_cams.append({"nome": "07_GRADE-CARD-B", "cmd": "shape.create", "params": {"kind": "rect", "rect": [560, cy, 420, ch], "fill": painel_fill, "stroke": {"color": "#D9BC6E", "width": 1}, "radii": 16}})
        x_txt = 136
    else:
        card_cams.append({"nome": "07_PAINEL-UNICO", "cmd": "shape.create", "params": {"kind": "rect", "rect": [133, cy, 814, ch], "fill": painel_fill, "stroke": {"color": painel_borda, "width": 1}, "radii": 18}})
        card_cams.append({"nome": "07_DIVISORIA", "cmd": "shape.create", "params": {"kind": "rect", "rect": [556, cy + 38, 2, ch - 76], "fill": "#253652"}})
        x_txt = 179

    passo_item = min(m["item_gap"], 54, max(28, (ch - 72) // max(1, min(4, len(peca["linhas"])))))
    for i, it_txt in enumerate(peca["linhas"][:4]):
        card_cams.append(
            {
                "nome": f"05_ITEM-0{i+1}",
                "cmd": "type.create",
                "props": {"name": f"05_ITEM-0{i+1}"},
                "params": {"x": x_txt, "y": cy + 52 + i * passo_item, "text": it_txt[:34], "font": "Roboto", "weight": 500, "size": max(18, m["item_sz"] - 2), "color": "#FFFFFF", "align": "left"},
            }
        )

    if C.eh_versao_com_preco(versao):
        if C.eh_versao_parcelada(versao):
            parc = peca.get("parcelamento") or C.calcular_parcelamento(peca.get("preco"), peca, {})
            tag_topo = str(peca.get("desconto") or "PARCELADO")[:18]
            por_lbl = str(parc.get("por_label") or "PARCELAMENTO")[:22]
            dest_parc = str(parc.get("destaque") or peca.get("preco") or "CONSULTE")[:20]
            sub_parc = str(parc.get("sub_parcela") or peca.get("bruto") or "")[:36]
            card_cams.extend(
                [
                    {"nome": "05_DESCONTO-TAG", "cmd": "type.create", "props": {"name": "05_DESCONTO-TAG"}, "params": {"x": x_preco, "y": cy + int(ch * 0.28), "text": tag_topo, "font": "JetBrains Mono", "weight": 700, "size": m["desc_sz"], "color": "#D9BC6E", "align": "center"}},
                    {"nome": "05_POR-LABEL", "cmd": "type.create", "props": {"name": "05_POR-LABEL"}, "params": {"x": x_preco, "y": cy + int(ch * 0.48), "text": por_lbl, "font": "Roboto", "weight": 400, "size": 17, "color": "#DCE3EC", "align": "center"}},
                    {"nome": "05_PRECO-LIQUIDO", "cmd": "type.create", "props": {"name": "05_PRECO-LIQUIDO"}, "params": {"x": x_preco, "y": cy + int(ch * 0.69), "text": dest_parc, "font": "Roboto", "weight": 900, "size": max(28, m["preco_sz"] - 6), "color": "#FFFFFF", "align": "center"}},
                ]
            )
            if sub_parc:
                card_cams.append({"nome": "05_BRUTO-TOTAL", "cmd": "type.create", "props": {"name": "05_BRUTO-TOTAL"}, "params": {"x": x_txt, "y": cy + ch - 40, "text": sub_parc, "font": "JetBrains Mono", "weight": 400, "size": 18, "color": "#94A3B8", "align": "left"}})
        else:
            card_cams.extend(
                [
                    {"nome": "05_DESCONTO-TAG", "cmd": "type.create", "props": {"name": "05_DESCONTO-TAG"}, "params": {"x": x_preco, "y": cy + int(ch * 0.28), "text": peca["desconto"][:18], "font": "JetBrains Mono", "weight": 700, "size": m["desc_sz"], "color": "#D9BC6E", "align": "center"}},
                    {"nome": "05_POR-LABEL", "cmd": "type.create", "props": {"name": "05_POR-LABEL"}, "params": {"x": x_preco, "y": cy + int(ch * 0.48), "text": peca["por_label"], "font": "Roboto", "weight": 400, "size": 17, "color": "#DCE3EC", "align": "center"}},
                    {"nome": "05_PRECO-LIQUIDO", "cmd": "type.create", "props": {"name": "05_PRECO-LIQUIDO"}, "params": {"x": x_preco, "y": cy + int(ch * 0.69), "text": peca["preco"], "font": "Roboto", "weight": 900, "size": m["preco_sz"], "color": "#FFFFFF", "align": "center"}},
                ]
            )
            if peca.get("bruto"):
                card_cams.append({"nome": "05_BRUTO-TOTAL", "cmd": "type.create", "props": {"name": "05_BRUTO-TOTAL"}, "params": {"x": x_txt, "y": cy + ch - 40, "text": peca["bruto"], "font": "JetBrains Mono", "weight": 400, "size": 20, "color": "#94A3B8", "align": "left"}})
    else:
        obj = str((peca.get("copy_sem_preco") or {}).get("objetivo_clinico") or "INTEGRAÇÃO CLÍNICA").upper()
        card_cams.extend(
            [
                {"nome": "05_OBJETIVO-TAG", "cmd": "type.create", "props": {"name": "05_OBJETIVO-TAG"}, "params": {"x": x_preco, "y": cy + int(ch * 0.34), "text": "OBJETIVO CLÍNICO", "font": "JetBrains Mono", "weight": 700, "size": 22, "color": "#D9BC6E", "align": "center"}},
                {"nome": "05_OBJETIVO-DESC", "cmd": "type.create", "props": {"name": "05_OBJETIVO-DESC"}, "params": {"x": x_preco, "y": cy + int(ch * 0.60), "text": _quebrar_2_linhas(obj[:42], 20), "font": "Roboto", "weight": 700, "size": 22, "color": "#FFFFFF", "align": "center"}},
            ]
        )

    for cc in card_cams:
        cc["params"] = C.deslocar_params_artboard(cc["cmd"], cc["params"], dx)
    return card_cams, [cc["nome"] for cc in card_cams]


def _camadas_prancheta(
    fmt_id: str,
    dx: int,
    peca: dict[str, Any],
    versao: str,
    briefing: dict[str, Any],
    dna: dict[str, Any],
) -> tuple[list[dict[str, Any]], list[dict[str, Any]], list[dict[str, Any]]]:
    m, pf = _resolver_metricas_planta(fmt_id, LAYOUT_FMT[fmt_id], peca)
    W, H = 1080, m["h"]
    peso_tit = dna.get("titulo_peso", 300)
    legal = briefing.get("capa", {}).get("legal", "© Todos os direitos reservados a Conexão Sistema de Próteses LTDA.")
    validade = briefing.get("validade", "nov • 2026")
    grad = dna.get("gradiente") or [[0, "#080A0F"], [0.5, "#0E2D63"], [1, "#080A0F"]]

    camadas: list[dict[str, Any]] = [
        {
            "nome": "FUNDO-GRADIENTE",
            "cmd": "gradient.fill.create",
            "params": C.deslocar_params_artboard("gradient.fill.create", {"from": [540, 0], "to": [540, H], "style": "linear", "stops": grad, "dither": True}, dx),
        }
    ]
    grupos_map: dict[str, list[str]] = {"01_FUNDO": ["FUNDO-GRADIENTE"]}

    herois_cams, herois_grps = _compor_herois_peca(peca["ativos_peca"], m, peca["arquetipo_grid"], dx, peca.get("planta_anatomia"), pf)
    camadas.extend(herois_cams)
    grupos_map.update(herois_grps)

    if C.eh_versao_parcelada(versao):
        cp = peca.get("copy_com_preco_parcelado") or peca["copy_com_preco"]
    elif C.eh_versao_com_preco(versao):
        cp = peca["copy_com_preco"]
    else:
        cp = peca["copy_sem_preco"]
    tit_txt = _quebrar_2_linhas(str(cp.get("headline", peca["codigo"])).upper())
    sub_txt = str(cp.get("subtitulo", ""))[:64]
    align_tit = "left" if peca["arquetipo_grid"] == "destaque_lateral" else "center"
    x_tit = 110 if align_tit == "left" else m["tit_cx"]

    camadas.append(
        {
            "nome": "TITULO",
            "cmd": "type.create",
            "props": {"name": "TITULO"},
            "params": C.deslocar_params_artboard(
                "type.create",
                {"x": x_tit, "y": m["tit_y"], "text": tit_txt, "font": "Roboto", "weight": peso_tit, "size": m["tit_sz"], "leading": m["tit_lead"], "color": "#FFFFFF", "align": align_tit},
                dx,
            ),
        }
    )
    camadas.append(
        {
            "nome": "SUBTITULO",
            "cmd": "type.create",
            "props": {"name": "SUBTITULO"},
            "params": C.deslocar_params_artboard(
                "type.create",
                {"x": x_tit, "y": m["sub_y"], "text": sub_txt, "font": "Roboto", "weight": 400, "size": m["sub_sz"], "color": "#DCE3EC", "align": align_tit},
                dx,
            ),
        }
    )
    grupos_map["05_TIPOGRAFIA"] = ["TITULO", "SUBTITULO"]

    pos_texto: list[dict[str, Any]] = []
    if "\n" in tit_txt:
        pos_nl = tit_txt.index("\n")
        pos_texto.append({"camada": "TITULO", "runs": [{"range": [0, pos_nl], "weight": 900, "color": "#D9BC6E"}, {"range": [pos_nl + 1, len(tit_txt)], "weight": 900, "color": "#FFFFFF"}]})
    else:
        pos_texto.append({"camada": "TITULO", "runs": [{"range": [0, len(tit_txt)], "weight": 900, "color": "#D9BC6E"}]})

    card_cams, card_nomes = _compor_grid_arquetipo(peca, versao, m, dna, dx)
    camadas.extend(card_cams)
    grupos_map["06_CARD-OFERTA"] = card_nomes

    cta_y, cta_h, cta_x, cta_w = m["cta_y"], m["cta_h"], m["cta_x"], m["cta_w"]
    cta_default = "GARANTIR CONDIÇÃO" if C.eh_versao_com_preco(versao) else "CONHECER DETALHES"
    cta_txt = str(cp.get("cta") or cta_default)
    cta_cams = [
        {"nome": "CTA-PILULA", "cmd": "shape.create", "params": {"kind": "rect", "rect": [cta_x, cta_y, cta_w, cta_h], "fill": "#D9BC6E", "radii": cta_h // 2}},
        {"nome": "CTA-TEXTO", "cmd": "type.create", "props": {"name": "CTA-TEXTO"}, "params": {"x": cta_x + cta_w // 2, "y": cta_y + round(cta_h * 0.63), "text": cta_txt, "font": "Roboto", "weight": 800, "size": m["cta_sz"], "color": "#0B1B3A", "align": "center"}},
    ]
    for cc in cta_cams:
        cc["params"] = C.deslocar_params_artboard(cc["cmd"], cc["params"], dx)
        camadas.append(cc)
    grupos_map["07_CTA"] = ["CTA-PILULA", "CTA-TEXTO"]

    acab_cams = [
        {"nome": "FILETE-TOPO", "cmd": "shape.create", "params": {"kind": "rect", "rect": [0, 0, W, m["ft"]], "fill": C.FILL_FILETE_DOURADO}},
        {"nome": "FILETE-BASE", "cmd": "shape.create", "params": {"kind": "rect", "rect": [0, H - m["fb"], W, m["fb"]], "fill": C.FILL_FILETE_DOURADO}},
        {"nome": "LEGAL-DATA", "cmd": "type.create", "props": {"name": "LEGAL-DATA"}, "params": {"x": m["legal_x"], "y": m["leg_y"], "text": validade, "font": "JetBrains Mono", "weight": 400, "size": 15 if fmt_id != "9x16" else 16, "color": "#94A3B8", "align": "center"}},
        {"nome": "LEGAL-COPYRIGHT", "cmd": "type.create", "props": {"name": "LEGAL-COPYRIGHT"}, "params": {"x": m["legal_x"], "y": m["leg_y"] + 28, "text": legal, "font": "Roboto", "weight": 400, "size": 14 if fmt_id != "9x16" else 16, "color": "#94A3B8", "align": "center"}},
    ]
    for ac in acab_cams:
        ac["params"] = C.deslocar_params_artboard(ac["cmd"], ac["params"], dx)
        camadas.append(ac)
    acab_nomes = ["FILETE-TOPO", "FILETE-BASE", "LEGAL-DATA", "LEGAL-COPYRIGHT"]
    logo_oficial = Path(r"F:\02--imagens-de-produtos\00--biblioteca-oficial\logos\2026-12-04_logo-horizontal-negativo.png")
    if logo_oficial.is_file():
        lg_pos = C.deslocar_params_artboard("file.placeEmbedded", {"path": str(logo_oficial), "scale": round(m["logo_w"] / 3344 * 100, 4), "fit": False, "smartObject": True, "center": [m["logo_x"], m["logo_y"]]}, dx)
        camadas.append({"nome": "06_LOGO-CONEXAO", "cmd": "file.placeEmbedded", "props": {"name": "06_LOGO-CONEXAO"}, "params": lg_pos})
        acab_nomes.append("06_LOGO-CONEXAO")
    grupos_map["08_ACABAMENTO-LEGAL"] = acab_nomes

    grupos = [{"nome": g, "camadas": cs} for g, cs in grupos_map.items() if cs]
    return camadas, pos_texto, grupos


def _montar_psd_3pranchetas(peca_dir: Path, nome_psd: str, spec_multi: dict[str, Any], cli: str) -> tuple[int, list[str]]:
    psd_path = peca_dir / f"{nome_psd}.psd"
    logs: list[str] = []

    for idx, f in enumerate(FORMATOS):
        fid = f["id"]
        if idx == 0:
            args = [cli, "run", "--new", json.dumps({"width": f["w"], "height": f["h"], "name": fid, "artboard": True, "background": "transparent"})]
            args += ["--cmd", "layer.artboard.set", "--params", json.dumps({"name": fid})]
        else:
            args = [cli, "run", str(psd_path)]
            args += ["--cmd", "layer.new.artboard", "--params", json.dumps({"rect": [f["dx"], 0, f["w"], f["h"]], "name": fid, "background": "transparent"})]

        pr = spec_multi["pranchetas"][fid]
        for cam in pr["camadas"]:
            args += ["--cmd", cam["cmd"], "--params", json.dumps(cam["params"], ensure_ascii=False)]
            for d in cam.get("depois", []):
                args += ["--cmd", d["cmd"], "--params", json.dumps(d["params"], ensure_ascii=False)]
            props_art = dict(cam.get("props") or {})
            props_art["name"] = f"{fid}_{cam['nome']}"
            args += ["--cmd", "layer.setProps", "--params", json.dumps(props_art, ensure_ascii=False)]

        for t in pr.get("pos_texto", []):
            args += ["--cmd", "layer.select", "--params", json.dumps({"name": f"{fid}_{t['camada']}"})]
            for run in t["runs"]:
                args += ["--cmd", "type.setStyle", "--params", json.dumps(dict(run), ensure_ascii=False)]

        for g in pr.get("grupos", []):
            for i, n in enumerate(g["camadas"]):
                args += ["--cmd", "layer.select", "--params", json.dumps({"name": f"{fid}_{n}", "mode": "replace" if i == 0 else "add"})]
            args += ["--cmd", "layer.groupLayers", "--params", json.dumps({"name": g["nome"]})]
            args += ["--cmd", "layer.moveTo", "--params", json.dumps({"target": fid, "position": "into"})]

        psd_tmp = peca_dir / f".tmp_{nome_psd}.psd"
        args += ["--out", str(psd_path if idx == 0 else psd_tmp)]
        res = subprocess.run(args, capture_output=True, text=True)
        logs.append(f"=== {fid} (rc={res.returncode}) ===\n{res.stdout}{res.stderr}")
        if res.returncode != 0:
            if psd_tmp.is_file():
                psd_tmp.unlink(missing_ok=True)
            (peca_dir / f"{nome_psd}.log").write_text("\n".join(logs), encoding="utf-8")
            return res.returncode, []
        if idx > 0 and psd_tmp.is_file():
            psd_tmp.replace(psd_path)

    (peca_dir / f"{nome_psd}.log").write_text("\n".join(logs), encoding="utf-8")
    for old_png in peca_dir.glob(f"{nome_psd}_*.png"):
        old_png.unlink(missing_ok=True)
    previews: list[str] = []
    exp = subprocess.run(
        [cli, "run", str(psd_path), "--cmd", "file.export.artboardsToFiles", "--params", json.dumps({"dir": str(peca_dir), "format": "png", "prefix": f"{nome_psd}_"})],
        capture_output=True,
        text=True,
    )
    if exp.returncode == 0:
        for png in sorted(peca_dir.glob(f"{nome_psd}_*.png")):
            previews.append(png.name)
    return 0, previews


def main() -> int:
    import argparse
    ap = argparse.ArgumentParser()
    ap.add_argument("projeto")
    ap.add_argument("--filtro", default=None)
    ap.add_argument("--versoes", default=None, help="todas, sem-preco, com-preco-cheio, com-preco-parcelado ou lista separada por vírgula")
    args_cli = ap.parse_args()

    proj = C.garantir_scaffold(args_cli.projeto)
    data = C.resolver_data_projeto(proj)
    cli = C.achar_cli()

    briefing = json.loads((proj / "00-briefing" / "briefing.json").read_text(encoding="utf-8"))
    copy_p = proj / "00-briefing" / "copy-aprovada.json"
    copy_cfg = json.loads(copy_p.read_text(encoding="utf-8")) if copy_p.is_file() else {}
    sel_p = proj / "01-selecao-ativos" / "selecao-produtos.json"
    selecao = json.loads(sel_p.read_text(encoding="utf-8")) if sel_p.is_file() else {}
    rota_esc = json.loads((proj / "02-conceito" / "rota-escolhida.json").read_text(encoding="utf-8"))
    rota_id = rota_esc.get("rota_aprovada") or rota_esc.get("rota_recomendada") or "rota-C"

    abs_mod = importlib.import_module("2026-12-05_absorver-conceito-psd")
    abs_mod.absorver_conceito_psd(proj, rota_id)
    rota_esc = json.loads((proj / "02-conceito" / "rota-escolhida.json").read_text(encoding="utf-8"))
    dna = rota_esc.get("dna_visual") or {"gradiente": rota_esc.get("gradiente_aprovado") or [[0, "#080A0F"], [0.5, "#0E2D63"], [1, "#080A0F"]]}

    pecas_planejadas = _coletar_pecas_briefing(proj, briefing, copy_cfg, selecao)
    if args_cli.filtro:
        pecas_planejadas = [p for p in pecas_planejadas if args_cli.filtro in p["codigo"]]

    versoes_alvo = C.resolver_versoes_solicitadas(args_cli.versoes or briefing.get("versoes_solicitadas"))
    if args_cli.filtro and not args_cli.versoes:
        versoes_alvo = versoes_alvo[:1]

    relatorios_novos = []
    herois_intrusos_novos = 0
    repeticao_consecutiva = False
    mapa_pecas = selecao.get("mapa_pecas") or {}

    for versao in versoes_alvo:
        slug_v = C.versao_slug(versao)
        arq_anterior = None
        eh_parc = C.eh_versao_parcelada(versao)
        for peca in pecas_planejadas:
            if eh_parc and not peca.get("elegivel_parcelado"):
                continue
            if peca["arquetipo_grid"] == arq_anterior:
                repeticao_consecutiva = True
            arq_anterior = peca["arquetipo_grid"]

            peca_dir = proj / "03-producao" / versao / peca["codigo"]
            peca_dir.mkdir(parents=True, exist_ok=True)
            pranchetas = {}
            for f in FORMATOS:
                cams, pos_t, grps = _camadas_prancheta(f["id"], f["dx"], peca, versao, briefing, dna)
                pranchetas[f["id"]] = {"camadas": cams, "pos_texto": pos_t, "grupos": grps}
            nome_base = f"{data}_{peca['codigo']}-{slug_v}"
            spec_multi = {
                "esquema": "legoloop-conexao-artes/spec-artboards/v4",
                "peca": peca["codigo"],
                "versao": versao,
                "versao_slug": slug_v,
                "arquetipo_grid": peca["arquetipo_grid"],
                "ativos_usados": [a["codigo"] for a in peca["ativos_peca"]],
                "heranca_h2": rota_id,
                "gradiente_h2_aprovado": True,
                "pranchetas": pranchetas,
            }
            (peca_dir / f"{nome_base}_spec.json").write_text(json.dumps(spec_multi, ensure_ascii=False, indent=2), encoding="utf-8")
            rc, prevs = _montar_psd_3pranchetas(peca_dir, nome_base, spec_multi, cli)

            permitidos = set(mapa_pecas.get(peca["codigo"]) or [a["codigo"] for a in peca["ativos_peca"]])
            intrusos = [a["codigo"] for a in peca["ativos_peca"] if a["codigo"] not in permitidos]
            herois_intrusos_novos += len(intrusos)

            auditoria = {
                "peca": peca["codigo"],
                "versao": versao,
                "versao_slug": slug_v,
                "arquetipo_grid": peca["arquetipo_grid"],
                "planta_parametrica": bool(peca.get("planta_anatomia")),
                "ativos_usados": [a["codigo"] for a in peca["ativos_peca"]],
                "herois_intrusos": len(intrusos),
                "psd": f"{nome_base}.psd",
                "pranchetas": [f["id"] for f in FORMATOS],
                "previews": prevs,
                "preservacao_p5": True,
                "gradiente_p5_aprovado": True,
                "aprovado": rc == 0 and len(prevs) == 3 and len(intrusos) == 0,
            }
            (peca_dir / "auditoria.json").write_text(json.dumps(auditoria, ensure_ascii=False, indent=2), encoding="utf-8")
            relatorios_novos.append(auditoria)
            if rc != 0:
                return rc

    out_aud = proj / "03-producao" / "auditoria-campanha.json"
    itens_mesclados: dict[tuple[str, str], dict[str, Any]] = {}
    if out_aud.is_file() and not args_cli.filtro:
        try:
            ant = json.loads(out_aud.read_text(encoding="utf-8"))
            for r in ant.get("itens") or []:
                itens_mesclados[(str(r.get("versao", "")), str(r.get("peca", "")))] = r
        except (OSError, json.JSONDecodeError):
            pass
    for r in relatorios_novos:
        itens_mesclados[(str(r["versao"]), str(r["peca"]))] = r
    relatorios = list(itens_mesclados.values()) if itens_mesclados else relatorios_novos
    herois_intrusos_total = sum(int(r.get("herois_intrusos", 0)) for r in relatorios)
    versoes_geradas = C.descobrir_versoes_producao(proj / "03-producao") or sorted({r["versao"] for r in relatorios})
    tem_elegivel_parc = any(p.get("elegivel_parcelado") for p in pecas_planejadas)
    versoes_possiveis = [v for v in C.VERSOES_OFICIAIS if not C.eh_versao_parcelada(v) or tem_elegivel_parc]
    versoes_pendentes = [v for v in versoes_possiveis if v not in versoes_geradas]
    versoes_nao_aplicaveis = [v for v in C.VERSOES_OFICIAIS if v not in versoes_possiveis]

    consolidado = {
        "esquema": "legoloop-conexao-artes/auditoria-campanha/v4",
        "data": data,
        "rota_herdada": rota_id,
        "fio_condutor": briefing.get("fio_condutor", ""),
        "versoes_geradas": versoes_geradas,
        "versoes_pendentes": versoes_pendentes,
        "versoes_nao_aplicaveis": versoes_nao_aplicaveis,
        "total_psds": len(relatorios),
        "total_pranchetas": len(relatorios) * 3,
        "herois_intrusos": herois_intrusos_total,
        "repeticao_consecutiva_grid": repeticao_consecutiva,
        "aprovado": all(r["aprovado"] for r in relatorios) and herois_intrusos_total == 0 and not repeticao_consecutiva,
        "itens": relatorios,
    }
    out_aud.write_text(json.dumps(consolidado, ensure_ascii=False, indent=2), encoding="utf-8")

    C.rodar_leia_me(proj, data)
    C.atualizar_memoria(
        proj,
        "n04_arte_final",
        "concluido",
        "Revisar prévias em 03-producao/ ou abrir PSDs em camadas para ajustes na parada P6 · Refinamento (n05_refinamento).",
        artefatos={"auditoria_campanha": "03-producao/auditoria-campanha.json"},
        campanha={"versoes_geradas": versoes_geradas, "versoes_pendentes": versoes_pendentes},
    )
    print(json.dumps({"ok": True, "versoes_geradas": versoes_geradas, "versoes_pendentes": versoes_pendentes, "total_psds": len(relatorios), "total_pranchetas": len(relatorios) * 3, "herois_intrusos": herois_intrusos_total}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
