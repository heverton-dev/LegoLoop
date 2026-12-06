#!/usr/bin/env python3
"""Etapa n03_conceito (após Seleção de Ativos H3): renderiza 3 rotas via PhotoCraft CLI
usando os ativos escolhidos, prancha comparativa H2 e versão ajustada caso aprovada com ressalvas.
Uso: uv run python 2026-12-05_gerar-previa-conceito.py <pasta-do-projeto>
"""
from __future__ import annotations

import importlib.util
import json
import subprocess
import sys
from pathlib import Path
from typing import Any

from PIL import Image, ImageDraw, ImageFilter, ImageFont

SCRIPT_DIR = Path(__file__).resolve().parent


def _carregar_comum():
    spec = importlib.util.spec_from_file_location("comum_esteira", SCRIPT_DIR / "2026-12-05_comum.py")
    mod = importlib.util.module_from_spec(spec)
    assert spec and spec.loader
    spec.loader.exec_module(mod)
    return mod


C = _carregar_comum()

ROTAS_BASE = [
    {
        "id": "rota-A",
        "nome": "Clássico Vitrine",
        "estrutura": "editorial-minimalista",
        "titulo_peso": 400,
        "painel_fill": "#121E33",
        "painel_borda": "#2A4365",
        "gradiente": [[0, "#0A3A7A"], [0.55, "#0B244A"], [1, "#080B12"]],
        "luz_rgb": [45, 115, 220],
        "luz_alfa": 68,
        "rim_rgb": [217, 188, 110],
        "rim_alfa": 28,
    },
    {
        "id": "rota-B",
        "nome": "Assimétrico Destaque",
        "estrutura": "editorial-minimalista",
        "titulo_peso": 700,
        "painel_fill": "#111A2B",
        "painel_borda": "#508BBF",
        "gradiente": [[0, "#071E44"], [0.5, "#0E2D63"], [1, "#07090E"]],
        "luz_rgb": [56, 189, 248],
        "luz_alfa": 74,
        "rim_rgb": [245, 196, 81],
        "rim_alfa": 36,
    },
    {
        "id": "rota-C",
        "nome": "Editorial Minimalista",
        "estrutura": "editorial-minimalista",
        "titulo_peso": 300,
        "painel_fill": "#0D1420",
        "painel_borda": "#253652",
        "gradiente": [[0, "#080A0F"], [0.48, "#0D244D"], [1, "#07090D"]],
        "luz_rgb": [42, 92, 175],
        "luz_alfa": 48,
        "rim_rgb": [217, 188, 110],
        "rim_alfa": 18,
    },
]


def _eleger_oferta_piloto(briefing: dict[str, Any]) -> dict[str, Any]:
    conteudo = (briefing.get("dados") or {}).get("conteudo") or {}
    candidatas: list[dict[str, Any]] = []
    if isinstance(conteudo, dict):
        for _, v in conteudo.items():
            if isinstance(v, list):
                candidatas.extend(x for x in v if isinstance(x, dict))
    if not candidatas:
        return {
            "titulo": briefing.get("campanha", "CAMPANHA CONEXÃO"),
            "grupo": "Campanha",
            "itens": [{"qtd": 1, "item": briefing.get("slogan", "Condições especiais")}],
            "preco": "CONSULTE",
            "desconto": "ESPECIAL",
        }
    return max(
        candidatas,
        key=lambda o: len(o.get("itens") or []) * 3 + len(o.get("faixas") or []) * 2 + len(str(o.get("titulo", ""))) // 15,
    )


def _obter_copy_piloto(proj: Path, piloto: dict[str, Any], briefing: dict[str, Any]) -> dict[str, str]:
    campanha = str(briefing.get("campanha", "CAMPANHA CONEXÃO")).upper()
    copy_p = proj / "00-briefing" / "copy-aprovada.json"
    if copy_p.is_file():
        dados = json.loads(copy_p.read_text(encoding="utf-8"))
        peca = (dados.get("pecas") or {}).get(piloto.get("id", "")) or {}
        if peca.get("headline"):
            return {
                "headline": str(peca["headline"]).upper(),
                "subtitulo": str(peca.get("subtitulo") or f"{campanha} · CONDIÇÃO ESPECIAL").upper(),
                "cta": str(peca.get("cta") or "GARANTIR CONDIÇÃO").upper(),
            }
    return {
        "headline": "DO IMPLANTE À PRÓTESE COM PREVISIBILIDADE CLÍNICA",
        "subtitulo": f"{campanha} · {str(piloto.get('grupo', 'CONDIÇÃO ESPECIAL')).upper()}",
        "cta": "GARANTIR CONDIÇÃO",
    }


def _metricas_visuais(arq: Path, max_w_vis: int, max_h_vis: int, centro_vis: list[int]) -> dict[str, Any]:
    with Image.open(arq) as im:
        w0, h0 = im.size
        bbox = im.getbbox() or (0, 0, w0, h0)
    bw = max(1, bbox[2] - bbox[0])
    bh = max(1, bbox[3] - bbox[1])
    ratio = min(max_w_vis / bw, max_h_vis / bh)
    # Centro visual real no arquivo original vs centro do canvas da imagem
    cx_orig_vis = (bbox[0] + bbox[2]) / 2.0
    cy_orig_vis = (bbox[1] + bbox[3]) / 2.0
    dx_place = (w0 / 2.0 - cx_orig_vis) * ratio
    dy_place = (h0 / 2.0 - cy_orig_vis) * ratio
    cx_place = int(round(centro_vis[0] + dx_place))
    cy_place = int(round(centro_vis[1] + dy_place))
    return {
        "ratio": ratio,
        "scale_pct": round(ratio * 100, 3),
        "center_place": [cx_place, cy_place],
        "w_s": max(1, int(round(w0 * ratio))),
        "h_s": max(1, int(round(h0 * ratio))),
        "vis_cx": centro_vis[0],
        "vis_cy": centro_vis[1],
        "vis_w": int(round(bw * ratio)),
        "vis_h": int(round(bh * ratio)),
    }


def _hex_rgb(rgb: list[int]) -> str:
    return "#{:02X}{:02X}{:02X}".format(rgb[0], rgb[1], rgb[2])


def _medir_geometria_produto(p: dict[str, Any]) -> dict[str, Any]:
    with Image.open(p["arq"]) as im:
        a = im.convert("RGBA").resize((p["w_s"], p["h_s"]), Image.LANCZOS).getchannel("A")
    bb = a.getbbox() or (0, 0, p["w_s"], p["h_s"])
    cx_p, cy_p = p["center_place"]
    x0, y0 = cx_p - p["w_s"] // 2, cy_p - p["h_s"] // 2
    bx0, by0, bx1, by1 = x0 + bb[0], y0 + bb[1], x0 + bb[2], y0 + bb[3]
    bw, bh = max(1, bx1 - bx0), max(1, by1 - by0)
    eh_vertical = bh > bw * 1.25

    xs_base: list[float] = []
    ys_base: list[float] = []
    if not eh_vertical:
        x_ini = bb[0] + int((bb[2] - bb[0]) * 0.14)
        x_fim = bb[0] + int((bb[2] - bb[0]) * 0.82)
        passo = max(2, (x_fim - x_ini) // 18)
        for x in range(x_ini, x_fim + 1, passo):
            col_ys = [y for y in range(bb[1], bb[3]) if a.getpixel((x, y)) > 128]
            if col_ys:
                xs_base.append(float(x0 + x))
                ys_base.append(float(y0 + col_ys[-1]))
    angulo_base = 0.0
    base_cx, base_cy = float((bx0 + bx1) / 2.0), float(by1)
    base_w = float(bw)
    if len(xs_base) >= 3:
        import math
        mx = sum(xs_base) / len(xs_base)
        my = sum(ys_base) / len(ys_base)
        num = sum((x - mx) * (y - my) for x, y in zip(xs_base, ys_base))
        den = sum((x - mx) ** 2 for x in xs_base)
        slope = (num / den) if den > 1e-3 else 0.0
        angulo_base = max(-22.0, min(22.0, math.degrees(math.atan(slope))))
        base_cx, base_cy = mx, my
        base_w = max(80.0, xs_base[-1] - xs_base[0])

    apoio_x, apoio_y, apoio_w = int((bx0 + bx1) // 2), int(by1), max(40, int(bw * 0.52))
    if eh_vertical:
        y_lim = bb[3] - max(4, int((bb[3] - bb[1]) * 0.06))
        xs_ap = [x0 + x for y in range(y_lim, bb[3]) for x in range(bb[0], bb[2]) if a.getpixel((x, y)) > 128]
        if xs_ap:
            apoio_x = (min(xs_ap) + max(xs_ap)) // 2
            apoio_w = max(44, max(xs_ap) - min(xs_ap))

    return {
        "bx0": bx0, "by0": by0, "bx1": bx1, "by1": by1,
        "bw": bw, "bh": bh,
        "cx": (bx0 + bx1) // 2, "cy": (by0 + by1) // 2,
        "eh_vertical": eh_vertical,
        "angulo_base": round(angulo_base, 1),
        "base_cx": int(round(base_cx)), "base_cy": int(round(base_cy)), "base_w": int(round(base_w)),
        "apoio_x": apoio_x, "apoio_y": apoio_y, "apoio_w": apoio_w,
    }


def _camadas_luz_sombra_nativas(
    rota: dict[str, Any],
    posicoes: list[dict[str, Any]],
) -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    hex_luz = _hex_rgb(rota["luz_rgb"])
    op_key = round(max(0.32, min(0.50, rota["luz_alfa"] / 255.0 * 1.55)), 2)
    luzes: list[dict[str, Any]] = []
    sombras: list[dict[str, Any]] = []

    if not posicoes:
        return luzes, sombras

    geos = [p["geo"] for p in posicoes]
    min_x = min(g["bx0"] for g in geos)
    max_x = max(g["bx1"] for g in geos)
    min_y = min(g["by0"] for g in geos)
    max_y = max(g["by1"] for g in geos)
    gx, gy = (min_x + max_x) // 2, (min_y + max_y) // 2

    luzes.append(
        {
            "nome": "LUZ-KEY-CENA",
            "cmd": "shape.create",
            "props": {"name": "LUZ-KEY-CENA", "blend": "Screen", "opacity": op_key},
            "params": {"kind": "ellipse", "rect": [gx - 420, gy - 310, 740, 560], "fill": hex_luz, "stroke": None},
            "depois": [
                {"cmd": "edit.transform", "params": {"rotate": -10.0, "reference": "center"}},
                {"cmd": "layer.rasterize.shape", "params": {}},
                {"cmd": "filter.blur.gaussianBlur", "params": {"radius": 145}},
            ],
        }
    )

    for idx, p in enumerate(posicoes):
        slug = p["slug"]
        g = p["geo"]
        if g["eh_vertical"]:
            lw, lh = max(240, int(g["bw"] * 2.4)), max(340, int(g["bh"] * 1.15))
            lx = g["cx"] - int(g["bw"] * 0.65) - lw // 2
            ly = g["cy"] - int(g["bh"] * 0.10) - lh // 2
            op_l = round(op_key * 0.72, 2)
            blur_l = 115
            rot_l = 0.0
        else:
            lw, lh = max(360, int(g["bw"] * 1.15)), max(220, int(g["bh"] * 0.95))
            lx = g["cx"] - int(g["bw"] * 0.08) - lw // 2
            ly = g["cy"] - int(g["bh"] * 0.14) - lh // 2
            op_l = round(op_key * (0.68 if idx == 0 else 0.56), 2)
            blur_l = 120
            rot_l = g["angulo_base"]

        luz_item: dict[str, Any] = {
            "nome": f"LUZ-{slug}",
            "cmd": "shape.create",
            "props": {"name": f"LUZ-{slug}", "blend": "Screen", "opacity": op_l},
            "params": {"kind": "ellipse", "rect": [lx, ly, lw, lh], "fill": hex_luz, "stroke": None},
            "depois": [],
        }
        if abs(rot_l) > 0.5:
            luz_item["depois"].append({"cmd": "edit.transform", "params": {"rotate": rot_l, "reference": "center"}})
        luz_item["depois"].extend([
            {"cmd": "layer.rasterize.shape", "params": {}},
            {"cmd": "filter.blur.gaussianBlur", "params": {"radius": blur_l}},
        ])
        luzes.append(luz_item)

        if g["eh_vertical"]:
            cw, ch = max(68, int(g["apoio_w"] * 1.32)), 22
            sombras.append(
                {
                    "nome": f"SOMBRA-CONTATO-{slug}",
                    "cmd": "shape.create",
                    "props": {"name": f"SOMBRA-CONTATO-{slug}", "blend": "Multiply", "opacity": 0.48},
                    "params": {"kind": "ellipse", "rect": [g["apoio_x"] - cw // 2, g["apoio_y"] - ch // 2 + 2, cw, ch], "fill": "#030816", "stroke": None},
                    "depois": [
                        {"cmd": "layer.rasterize.shape", "params": {}},
                        {"cmd": "filter.blur.gaussianBlur", "params": {"radius": 10}},
                    ],
                }
            )
            pw, ph = max(135, int(g["bw"] * 1.32)), 44
            px, py = g["apoio_x"] + 58 - pw // 2, g["apoio_y"] + 16 - ph // 2
            sombras.append(
                {
                    "nome": f"SOMBRA-PROJ-{slug}",
                    "cmd": "shape.create",
                    "props": {"name": f"SOMBRA-PROJ-{slug}", "blend": "Multiply", "opacity": 0.26},
                    "params": {"kind": "ellipse", "rect": [px, py, pw, ph], "fill": "#030816", "stroke": None},
                    "depois": [
                        {"cmd": "edit.transform", "params": {"rotate": 18.0, "reference": "center"}},
                        {"cmd": "layer.rasterize.shape", "params": {}},
                        {"cmd": "filter.blur.gaussianBlur", "params": {"radius": 26}},
                    ],
                }
            )
        else:
            cw, ch = max(220, int(g["base_w"] * 0.96)), max(48, int(g["bh"] * 0.19))
            sombras.append(
                {
                    "nome": f"SOMBRA-CONTATO-{slug}",
                    "cmd": "shape.create",
                    "props": {"name": f"SOMBRA-CONTATO-{slug}", "blend": "Multiply", "opacity": 0.46},
                    "params": {"kind": "ellipse", "rect": [g["base_cx"] - cw // 2, g["base_cy"] - ch // 2 - 4, cw, ch], "fill": "#030816", "stroke": None},
                    "depois": [
                        {"cmd": "edit.transform", "params": {"rotate": g["angulo_base"], "reference": "center"}},
                        {"cmd": "layer.rasterize.shape", "params": {}},
                        {"cmd": "filter.blur.gaussianBlur", "params": {"radius": 16}},
                    ],
                }
            )
            pw, ph = max(280, int(g["base_w"] * 1.15)), max(95, int(g["bh"] * 0.38))
            sombras.append(
                {
                    "nome": f"SOMBRA-PROJ-{slug}",
                    "cmd": "shape.create",
                    "props": {"name": f"SOMBRA-PROJ-{slug}", "blend": "Multiply", "opacity": 0.28},
                    "params": {"kind": "ellipse", "rect": [g["base_cx"] + 22 - pw // 2, g["base_cy"] + 16 - ph // 2, pw, ph], "fill": "#030816", "stroke": None},
                    "depois": [
                        {"cmd": "edit.transform", "params": {"rotate": g["angulo_base"], "reference": "center"}},
                        {"cmd": "layer.rasterize.shape", "params": {}},
                        {"cmd": "filter.blur.gaussianBlur", "params": {"radius": 42}},
                    ],
                }
            )

    return luzes, sombras


def _calcular_visibilidade_produtos(posicoes: list[dict[str, Any]]) -> dict[str, float]:
    from PIL import ImageChops
    W, H = 1080, 1920
    mascaras: list[tuple[str, Image.Image, int, int]] = []
    for p in posicoes:
        with Image.open(p["arq"]) as im:
            a = im.convert("RGBA").resize((p["w_s"], p["h_s"]), Image.LANCZOS).getchannel("A")
        cx, cy = p["center_place"]
        mascaras.append((p["nome_cam"], a, cx - p["w_s"] // 2, cy - p["h_s"] // 2))

    oclusao_acum = Image.new("L", (W, H), 0)
    visibilidade: dict[str, float] = {}
    for nome_cam, mask, x0, y0 in reversed(mascaras):
        m_bytes = mask.tobytes()
        o_crop = oclusao_acum.crop((x0, y0, x0 + mask.width, y0 + mask.height)).tobytes()
        total = 0
        visiveis = 0
        for mv, ov in zip(m_bytes, o_crop):
            if mv > 30:
                total += 1
                if ov <= 30:
                    visiveis += 1
        visibilidade[nome_cam] = round((visiveis / max(1, total)) * 100.0, 1)
        layer = Image.new("L", (W, H), 0)
        layer.paste(mask, (x0, y0))
        oclusao_acum = ImageChops.lighter(oclusao_acum, layer)
    return visibilidade


def _quebrar_texto_por_largura(
    draw: ImageDraw.ImageDraw, texto: str, fonte: ImageFont.FreeTypeFont, largura_max: int
) -> list[str]:
    palavras = texto.split()
    if not palavras:
        return []
    linhas: list[str] = []
    atual = palavras[0]
    for p in palavras[1:]:
        cand = f"{atual} {p}"
        bx = draw.textbbox((0, 0), cand, font=fonte)
        if (bx[2] - bx[0]) <= largura_max:
            atual = cand
        else:
            linhas.append(atual)
            atual = p
    linhas.append(atual)
    return linhas


def _gerar_arquitetura_piloto(proj: Path, data: str, piloto: dict[str, Any], out_png: Path) -> dict[str, Any]:
    W, H = 1080, 1920
    img = Image.new("RGB", (W, H), (14, 21, 34))
    draw = ImageDraw.Draw(img)
    f_tit = ImageFont.truetype(C._fonte_path("r"), 28)
    f_lbl = ImageFont.truetype(C._fonte_path("m"), 17)

    zonas = [
        ("ZONA 01 · MARGEM SEGURA / HEROI MULTI-PLANO (Y 110..840)", (96, 110, 984, 840), (58, 130, 246)),
        ("ZONA 02 · TITULO + SUBTITULO ACOPLADOS (GAP <= 18px)", (96, 870, 984, 1020), (34, 197, 94)),
        ("ZONA 03 · PAINEL ITENS REAIS (Y 1055..1490)", (96, 1055, 666, 1490), (217, 188, 110)),
        ("ZONA 04 · PAINEL PRECO / DESCONTO (Y 1055..1490)", (690, 1055, 984, 1490), (217, 188, 110)),
        ("ZONA 05 · CTA CENTRALIZADO (Y 1545..1605)", (334, 1545, 745, 1605), (217, 188, 110)),
        ("ZONA 06 · RODAPE LEGAL CONTRASTE >= 4.5:1", (96, 1795, 984, 1885), (148, 163, 184)),
    ]
    draw.text((96, 42), f"n03a Arquitetura Piloto · {piloto.get('titulo', 'Oferta')[:34]}", font=f_tit, fill=(255, 255, 255))
    overflow_count = 0
    for rotulo, box, cor in zonas:
        draw.rectangle(box, outline=cor, width=3)
        pad_x, pad_y = 14, 10
        largura_util = (box[2] - box[0]) - (2 * pad_x)
        altura_util = (box[3] - box[1]) - (2 * pad_y)
        fonte_uso = f_lbl
        linhas = _quebrar_texto_por_largura(draw, rotulo, fonte_uso, largura_util)
        alt_linha = 22
        if len(linhas) * alt_linha > altura_util:
            fonte_uso = ImageFont.truetype(C._fonte_path("m"), 14)
            linhas = _quebrar_texto_por_largura(draw, rotulo, fonte_uso, largura_util)
            alt_linha = 18
        if len(linhas) * alt_linha > altura_util:
            max_linhas = max(1, altura_util // alt_linha)
            linhas = linhas[:max_linhas]
        y_cursor = box[1] + pad_y
        for linha in linhas:
            bx = draw.textbbox((box[0] + pad_x, y_cursor), linha, font=fonte_uso)
            if bx[2] > box[2] - 6 or bx[3] > box[3] - 4:
                overflow_count += 1
            draw.text((box[0] + pad_x, y_cursor), linha, font=fonte_uso, fill=cor)
            y_cursor += alt_linha
    img.save(out_png)
    arq_json = proj / "02-conceito" / "piloto-arquitetura.json"
    dados = {
        "esquema": "legoloop-conexao-artes/arquitetura-piloto/v3",
        "oferta_piloto": piloto,
        "gap_titulo_subtitulo_px": 16,
        "overflow": overflow_count,
        "planta_png": str(out_png.relative_to(proj)),
    }
    arq_json.write_text(json.dumps(dados, ensure_ascii=False, indent=2), encoding="utf-8")
    return dados


def _selecionar_ativos_planos(proj: Path, selecao: dict[str, Any]) -> list[dict[str, Any]]:
    escolhidos = set(selecao.get("escolhidos_codigos") or [])
    ativos = [a for a in (selecao.get("ativos") or []) if not escolhidos or a.get("codigo") in escolhidos]
    if not ativos:
        return []
    heroi = next((a for a in ativos if "start-flex-frontal" in a.get("nome", "")), next((a for a in ativos if "kit-startflex-02" in a.get("nome", "")), ativos[0]))
    sec_esq = next((a for a in ativos if "kit-protetico" in a.get("nome", "")), ativos[min(1, len(ativos) - 1)])
    if "kit-protetico" in sec_esq.get("nome", ""):
        frontal_prot = Path(sec_esq["arquivo"]).with_name("kit-protetico-01.png")
        if frontal_prot.is_file():
            sec_esq = dict(sec_esq, arquivo=str(frontal_prot), nome="kit-protetico-01")
    flex_1 = next((a for a in ativos if "familia-flex_u01" in a.get("nome", "")), next((a for a in ativos if "familia-flex" in a.get("nome", "")), ativos[min(2, len(ativos) - 1)]))
    flex_2 = next((a for a in ativos if "familia-flex_u04" in a.get("nome", "")), flex_1)
    return [heroi, sec_esq, flex_1, flex_2]


def _quebrar_titulo_sem_orfa(
    draw: ImageDraw.ImageDraw, texto: str, fonte: ImageFont.FreeTypeFont, largura_max: int
) -> list[str]:
    linhas = _quebrar_texto_por_largura(draw, texto, fonte, largura_max)
    if len(linhas) >= 2 and len(linhas[-1].split()) == 1:
        penult = linhas[-2].split()
        if len(penult) >= 3:
            movida = penult.pop()
            linhas[-2] = " ".join(penult)
            linhas[-1] = f"{movida} {linhas[-1]}"
    return linhas


def _configs_plano_por_estrutura(estrutura: str, planos: list[dict[str, Any]]) -> list[tuple[str, str, dict[str, Any], list[int], int, int]]:
    p_heroi = planos[0]
    p_esq = planos[1] if len(planos) > 1 else planos[0]
    p_imp1 = planos[2] if len(planos) > 2 else planos[0]
    p_imp2 = planos[3] if len(planos) > 3 else p_imp1
    # (nome_camada, slug_limpo, ativo, centro_visual, max_w_vis, max_h_vis)
    # Composicao de palco em profundidade: kit secundario atras-esq, heroi frente-dir, implantes ancorando frente-esq
    if estrutura == "assimetrica-destaque":
        return [
            ("PRODUTO-KIT-PROTETICO", "KIT-PROTETICO", p_esq, [335, 350], 435, 275),
            ("PRODUTO-KIT-START-FLEX", "KIT-START-FLEX", p_heroi, [645, 560], 585, 345),
            ("PRODUTO-IMPLANTE-HE", "IMPLANTE-HE", p_imp2, [275, 595], 105, 255),
            ("PRODUTO-IMPLANTE-CM", "IMPLANTE-CM", p_imp1, [180, 635], 132, 325),
        ]
    return [
        ("PRODUTO-KIT-PROTETICO", "KIT-PROTETICO", p_esq, [335, 350], 435, 275),
        ("PRODUTO-KIT-START-FLEX", "KIT-START-FLEX", p_heroi, [645, 560], 585, 345),
        ("PRODUTO-IMPLANTE-HE", "IMPLANTE-HE", p_imp2, [275, 595], 105, 255),
        ("PRODUTO-IMPLANTE-CM", "IMPLANTE-CM", p_imp1, [180, 635], 132, 325),
    ]


def _calcular_simetria_grupo(posicoes: list[dict[str, Any]], canvas_w: int = 1080) -> dict[str, int]:
    if not posicoes:
        return {"margem_esq_px": 0, "margem_dir_px": 0, "desvio_centro_px": 0}
    min_x = min(p["vis_cx"] - p["vis_w"] // 2 for p in posicoes)
    max_x = max(p["vis_cx"] + p["vis_w"] // 2 for p in posicoes)
    m_esq = max(0, min_x)
    m_dir = max(0, canvas_w - max_x)
    return {"margem_esq_px": m_esq, "margem_dir_px": m_dir, "desvio_centro_px": abs(m_esq - m_dir)}


def _construir_spec_rota(
    proj: Path,
    rota: dict[str, Any],
    briefing: dict[str, Any],
    selecao: dict[str, Any],
    piloto: dict[str, Any],
    conceito_dir: Path,
) -> dict[str, Any]:
    W, H = 1080, 1920
    rid = rota["id"]
    validade = briefing.get("validade", "nov • 2026")
    legal = briefing.get("capa", {}).get("legal", "© Todos os direitos reservados a Conexão Sistema de Próteses LTDA.")
    estrutura = rota.get("estrutura", "vitrine-arco")
    copy_piloto = _obter_copy_piloto(proj, piloto, briefing)

    simbolo_oficial = Path(r"F:\02--imagens-de-produtos\00--biblioteca-oficial\logos\2026-12-04_simbolo-conexao.png")
    logo_oficial = Path(r"F:\02--imagens-de-produtos\00--biblioteca-oficial\logos\2026-12-04_logo-horizontal-negativo.png")

    camadas: list[dict[str, Any]] = [
        {
            "nome": "FUNDO-GRADIENTE",
            "cmd": "gradient.fill.create",
            "params": {"from": [540, 0], "to": [540, H], "style": "linear", "stops": rota["gradiente"], "dither": True},
        },
    ]
    fundo_nomes = ["FUNDO-GRADIENTE"]
    if simbolo_oficial.is_file():
        camadas.append(
            {
                "nome": "01_MARCA-DAGUA",
                "cmd": "file.placeEmbedded",
                "params": {"path": str(simbolo_oficial), "scale": 591.6, "fit": False, "smartObject": True, "center": [1180.5, 825.5]},
                "depois": [{"cmd": "edit.transform", "params": {"rotate": -9.1, "reference": "center"}}],
                "props": {"name": "01_MARCA-DAGUA", "opacity": 0.039},
            }
        )
        fundo_nomes.append("01_MARCA-DAGUA")

    grupos_nomes: dict[str, list[str]] = {
        "01_FUNDO": fundo_nomes,
        "02_ILUMINACAO": [],
        "03_SOMBRAS": [],
        "04_PRODUTOS": [],
        "05_TIPOGRAFIA": [],
        "06_CARD-OFERTA": [],
        "07_CTA": [],
        "08_ACABAMENTO-LEGAL": [],
    }

    planos = _selecionar_ativos_planos(proj, selecao)
    posicoes_luz: list[dict[str, Any]] = []
    camadas_produtos: list[dict[str, Any]] = []
    if planos:
        for nome_cam, slug, ativo, centro_vis, max_w_vis, max_h_vis in _configs_plano_por_estrutura(estrutura, planos):
            arq = Path(ativo["arquivo"])
            if not arq.is_absolute():
                arq = proj / arq
            if arq.is_file():
                m = _metricas_visuais(arq, max_w_vis, max_h_vis, centro_vis)
                m["nome_cam"] = nome_cam
                m["slug"] = slug
                m["arq"] = arq
                g = _medir_geometria_produto(m)
                m["geo"] = g
                posicoes_luz.append(m)

                r_l, g_l, b_l = rota["luz_rgb"]
                hex_luz_clip = _hex_rgb([min(255, int(r_l * 0.7 + 75)), min(255, int(g_l * 0.7 + 75)), min(255, int(b_l * 0.7 + 75))])
                depois_prod: list[dict[str, Any]] = []
                if slug == "KIT-START-FLEX":
                    depois_prod.append(
                        {
                            "cmd": "layer.layerStyle.dropShadow",
                            "params": {"color": "#010308", "opacity": 38, "blend": "multiply", "angle": 132, "useGlobalLight": False, "distance": 16, "spread": 4, "size": 28, "add": True},
                        }
                    )
                camadas_produtos.append(
                    {
                        "nome": nome_cam,
                        "cmd": "file.placeEmbedded",
                        "params": {"path": str(arq), "scale": m["scale_pct"], "fit": False, "smartObject": True, "center": m["center_place"]},
                        "depois": depois_prod,
                    }
                )
                op_s_clip = 52 if g["eh_vertical"] or slug == "KIT-PROTETICO" else 44
                op_l_clip = 28 if g["eh_vertical"] else 22
                camadas_produtos.append(
                    {
                        "nome": f"CLIP-SOMBRA-{slug}",
                        "cmd": "gradient.fill.create",
                        "props": {"name": f"CLIP-SOMBRA-{slug}", "blend": "Multiply", "opacity": round(op_s_clip / 100.0, 2), "clipped": True},
                        "params": {
                            "from": [g["bx1"], g["by1"]],
                            "to": [g["cx"] - int(g["bw"] * 0.14), g["cy"] - int(g["bh"] * 0.14)],
                            "style": "linear",
                            "stops": [[0, "#040A18"], [1, "#040A18"]],
                            "transparency": [[0, 76], [0.55, 22], [1, 0]],
                            "mode": "multiply",
                            "opacity": op_s_clip,
                        },
                        "depois": [{"cmd": "layer.rasterize.fillContent", "params": {}}],
                    }
                )
                camadas_produtos.append(
                    {
                        "nome": f"CLIP-LUZ-{slug}",
                        "cmd": "gradient.fill.create",
                        "props": {"name": f"CLIP-LUZ-{slug}", "blend": "Screen", "opacity": round(op_l_clip / 100.0, 2), "clipped": True},
                        "params": {
                            "from": [g["bx0"], g["by0"]],
                            "to": [g["cx"] + int(g["bw"] * 0.08), g["cy"] + int(g["bh"] * 0.08)],
                            "style": "linear",
                            "stops": [[0, hex_luz_clip], [1, hex_luz_clip]],
                            "transparency": [[0, 72], [0.45, 20], [1, 0]],
                            "mode": "screen",
                            "opacity": op_l_clip,
                        },
                        "depois": [{"cmd": "layer.rasterize.fillContent", "params": {}}],
                    }
                )
    if posicoes_luz:
        luzes, sombras = _camadas_luz_sombra_nativas(rota, posicoes_luz)
        for lz in luzes:
            camadas.append(lz)
            grupos_nomes["02_ILUMINACAO"].append(lz["nome"])
        for sb in sombras:
            camadas.append(sb)
            grupos_nomes["03_SOMBRAS"].append(sb["nome"])
        for cp in camadas_produtos:
            camadas.append(cp)
            grupos_nomes["04_PRODUTOS"].append(cp["nome"])
        visib = _calcular_visibilidade_produtos(posicoes_luz)
        simetria = _calcular_simetria_grupo(posicoes_luz, W)
    else:
        visib = {}
        simetria = {}

    tmp_img = Image.new("RGB", (W, H))
    tmp_draw = ImageDraw.Draw(tmp_img)
    f_tit = ImageFont.truetype(C._fonte_path("r"), 44)
    linhas_tit = _quebrar_titulo_sem_orfa(tmp_draw, copy_piloto["headline"], f_tit, 888)[:2]
    headline_unico = "\n".join(linhas_tit)
    align_tit = "center" if estrutura == "editorial-minimalista" else "left"
    x_tit = 540 if align_tit == "center" else 96
    y_tit_base = 885
    camadas.append(
        {
            "nome": "TITULO",
            "cmd": "type.create",
            "props": {"name": "TITULO"},
            "params": {
                "x": x_tit,
                "y": y_tit_base,
                "text": headline_unico,
                "font": "Roboto",
                "weight": rota["titulo_peso"],
                "size": 44,
                "leading": 54,
                "color": "#FFFFFF",
                "align": align_tit,
            },
        }
    )
    grupos_nomes["05_TIPOGRAFIA"].append("TITULO")
    pos_texto: list[dict[str, Any]] = []
    palavra_destaque = next(
        (p for p in ["IMPLANTE À PRÓTESE", "PRECISÃO", "PERFORMANCE", "MARGEM PROGRESSIVA", "CADA CONEXÃO", "CADA INTERFACE", "SEU CONSULTÓRIO"] if p in headline_unico),
        "",
    )
    if palavra_destaque:
        ini = headline_unico.index(palavra_destaque)
        fim = ini + len(palavra_destaque)
        pos_texto.append(
            {
                "camada": "TITULO",
                "runs": [
                    {"range": [0, len(headline_unico)], "weight": rota["titulo_peso"], "color": "#FFFFFF"},
                    {"range": [ini, fim], "weight": 900, "color": "#D9BC6E"},
                ],
            }
        )
    y_sub = y_tit_base + len(linhas_tit) * 54 + 10
    camadas.append(
        {
            "nome": "SUBTITULO",
            "cmd": "type.create",
            "props": {"name": "SUBTITULO"},
            "params": {
                "x": x_tit,
                "y": y_sub,
                "text": copy_piloto["subtitulo"][:56],
                "font": "Roboto",
                "weight": 400,
                "size": 24,
                "color": "#DCE3EC",
                "align": align_tit,
            },
        }
    )
    grupos_nomes["05_TIPOGRAFIA"].append("SUBTITULO")

    itens = piloto.get("itens") or []
    if estrutura == "assimetrica-destaque":
        # Coluna de preco à esquerda com borda dourada (sem bloco cheio dourado) + itens à direita
        camadas.extend(
            [
                {"nome": "07_PAINEL-PRECO", "cmd": "shape.create", "params": {"kind": "rect", "rect": [96, 1065, 310, 415], "fill": rota["painel_fill"], "stroke": {"color": "#D9BC6E", "width": 2}, "radii": 16}},
                {"nome": "07_PAINEL-ITENS", "cmd": "shape.create", "params": {"kind": "rect", "rect": [430, 1065, 554, 415], "fill": rota["painel_fill"], "stroke": {"color": rota["painel_borda"], "width": 2}, "radii": 16}},
                {"nome": "05_DESCONTO-TAG", "cmd": "type.create", "params": {"x": 251, "y": 1185, "text": str(piloto.get("desconto", "OFERTA"))[:14], "font": "JetBrains Mono", "weight": 800, "size": 44, "color": "#D9BC6E", "align": "center"}},
                {"nome": "05_POR-LABEL", "cmd": "type.create", "params": {"x": 251, "y": 1270, "text": "POR APENAS", "font": "Roboto", "weight": 400, "size": 18, "color": "#DCE3EC", "align": "center"}},
                {"nome": "05_PRECO-LIQUIDO", "cmd": "type.create", "params": {"x": 251, "y": 1340, "text": str(piloto.get("preco", "CONSULTE"))[:16], "font": "Roboto", "weight": 800, "size": 36, "color": "#FFFFFF", "align": "center"}},
            ]
        )
        for idx, it in enumerate(itens[:4]):
            camadas.append(
                {
                    "nome": f"05_ITEM-{idx + 1:02d}",
                    "cmd": "type.create",
                    "params": {"x": 462, "y": 1145 + idx * 72, "text": f"{it.get('qtd', 1)}x {it.get('item', '')}"[:34], "font": "Roboto", "weight": 500, "size": 24, "color": "#FFFFFF", "align": "left"},
                }
            )
        if piloto.get("bruto_total"):
            camadas.append(
                {"nome": "05_BRUTO-TOTAL", "cmd": "type.create", "params": {"x": 462, "y": 1435, "text": f"DE {piloto['bruto_total']}", "font": "JetBrains Mono", "weight": 400, "size": 20, "color": "#94A3B8", "align": "left"}}
            )
    elif estrutura == "editorial-minimalista":
        # Card unificado dimensionado ao conteudo com fontes ampliadas (zero coluna vazia)
        camadas.extend(
            [
                {"nome": "07_PAINEL-UNICO", "cmd": "shape.create", "params": {"kind": "rect", "rect": [144, 1065, 792, 340], "fill": rota["painel_fill"], "stroke": {"color": rota["painel_borda"], "width": 1}, "radii": 18}},
                {"nome": "07_DIVISORIA", "cmd": "shape.create", "params": {"kind": "rect", "rect": [556, 1105, 2, 260], "fill": "#253652"}},
                {"nome": "05_DESCONTO-TAG", "cmd": "type.create", "params": {"x": 746, "y": 1175, "text": str(piloto.get("desconto", "OFERTA"))[:14], "font": "JetBrains Mono", "weight": 700, "size": 52, "color": "#D9BC6E", "align": "center"}},
                {"nome": "05_POR-LABEL", "cmd": "type.create", "params": {"x": 746, "y": 1245, "text": "POR APENAS", "font": "Roboto", "weight": 400, "size": 20, "color": "#DCE3EC", "align": "center"}},
                {"nome": "05_PRECO-LIQUIDO", "cmd": "type.create", "params": {"x": 746, "y": 1318, "text": str(piloto.get("preco", "CONSULTE"))[:16], "font": "Roboto", "weight": 800, "size": 42, "color": "#FFFFFF", "align": "center"}},
            ]
        )
        for idx, it in enumerate(itens[:4]):
            camadas.append(
                {
                    "nome": f"05_ITEM-{idx + 1:02d}",
                    "cmd": "type.create",
                    "params": {"x": 188, "y": 1140 + idx * 62, "text": f"{it.get('qtd', 1)}x {it.get('item', '')}"[:34], "font": "Roboto", "weight": 500, "size": 30, "color": "#FFFFFF", "align": "left"},
                }
            )
        if piloto.get("bruto_total"):
            camadas.append(
                {"nome": "05_BRUTO-TOTAL", "cmd": "type.create", "params": {"x": 188, "y": 1358, "text": f"DE {piloto['bruto_total']}", "font": "JetBrains Mono", "weight": 400, "size": 22, "color": "#94A3B8", "align": "left"}}
            )
    else:
        # vitrine-arco: 2 cards compactos e proporcionais
        camadas.extend(
            [
                {"nome": "07_PAINEL-ITENS", "cmd": "shape.create", "params": {"kind": "rect", "rect": [144, 1065, 422, 340], "fill": rota["painel_fill"], "stroke": {"color": rota["painel_borda"], "width": 1}, "radii": 14}},
                {"nome": "07_PAINEL-PRECO", "cmd": "shape.create", "params": {"kind": "rect", "rect": [590, 1065, 346, 340], "fill": rota["painel_fill"], "stroke": {"color": "#D9BC6E", "width": 2}, "radii": 14}},
                {"nome": "05_DESCONTO-TAG", "cmd": "type.create", "params": {"x": 763, "y": 1175, "text": str(piloto.get("desconto", "OFERTA"))[:14], "font": "JetBrains Mono", "weight": 700, "size": 52, "color": "#D9BC6E", "align": "center"}},
                {"nome": "05_POR-LABEL", "cmd": "type.create", "params": {"x": 763, "y": 1245, "text": "POR APENAS", "font": "Roboto", "weight": 400, "size": 20, "color": "#DCE3EC", "align": "center"}},
                {"nome": "05_PRECO-LIQUIDO", "cmd": "type.create", "params": {"x": 763, "y": 1318, "text": str(piloto.get("preco", "CONSULTE"))[:16], "font": "Roboto", "weight": 800, "size": 42, "color": "#FFFFFF", "align": "center"}},
            ]
        )
        for idx, it in enumerate(itens[:4]):
            camadas.append(
                {
                    "nome": f"05_ITEM-{idx + 1:02d}",
                    "cmd": "type.create",
                    "params": {"x": 182, "y": 1140 + idx * 62, "text": f"{it.get('qtd', 1)}x {it.get('item', '')}"[:34], "font": "Roboto", "weight": 500, "size": 29, "color": "#FFFFFF", "align": "left"},
                }
            )
        if piloto.get("bruto_total"):
            camadas.append(
                {"nome": "05_BRUTO-TOTAL", "cmd": "type.create", "params": {"x": 182, "y": 1358, "text": f"DE {piloto['bruto_total']}", "font": "JetBrains Mono", "weight": 400, "size": 22, "color": "#94A3B8", "align": "left"}}
            )

    grupos_nomes["06_CARD-OFERTA"] = [c["nome"] for c in camadas if c["nome"] not in (
        grupos_nomes["01_FUNDO"] + grupos_nomes["02_ILUMINACAO"] + grupos_nomes["03_SOMBRAS"] + grupos_nomes["04_PRODUTOS"] + grupos_nomes["05_TIPOGRAFIA"]
    )]

    acabamento_nomes = ["FILETE-TOPO", "FILETE-BASE", "LEGAL-DATA", "LEGAL-COPYRIGHT", "ROTA-LABEL"]
    camadas.extend(
        [
            {"nome": "CTA-PILULA", "cmd": "shape.create", "params": {"kind": "rect", "rect": [265, 1576, 550, 78], "fill": "#D9BC6E", "radii": 39}},
            {"nome": "CTA-TEXTO", "cmd": "type.create", "props": {"name": "CTA-TEXTO"}, "params": {"x": 540, "y": 1625, "text": copy_piloto["cta"][:24], "font": "Roboto", "weight": 800, "size": 29, "color": "#0B1B3A", "align": "center"}},
            {"nome": "FILETE-TOPO", "cmd": "shape.create", "params": {"kind": "rect", "rect": [0, 0, W, 9], "fill": C.FILL_FILETE_DOURADO}},
            {"nome": "FILETE-BASE", "cmd": "shape.create", "params": {"kind": "rect", "rect": [0, H - 19, W, 19], "fill": C.FILL_FILETE_DOURADO}},
            {"nome": "LEGAL-DATA", "cmd": "type.create", "props": {"name": "LEGAL-DATA"}, "params": {"x": 540, "y": 1825, "text": validade, "font": "JetBrains Mono", "weight": 400, "size": 16, "color": "#94A3B8", "align": "center"}},
            {"nome": "LEGAL-COPYRIGHT", "cmd": "type.create", "props": {"name": "LEGAL-COPYRIGHT"}, "params": {"x": 540, "y": 1855, "text": legal, "font": "Roboto", "weight": 400, "size": 16, "color": "#94A3B8", "align": "center"}},
            {"nome": "ROTA-LABEL", "cmd": "type.create", "props": {"name": "ROTA-LABEL"}, "params": {"x": 984, "y": 152, "text": rota["id"].upper().replace("-", " "), "font": "JetBrains Mono", "weight": 500, "size": 18, "color": "#D9BC6E", "align": "right", "tracking": 240}},
        ]
    )
    if logo_oficial.is_file():
        camadas.append(
            {
                "nome": "06_LOGO-CONEXAO",
                "cmd": "file.placeEmbedded",
                "params": {"path": str(logo_oficial), "scale": round(280 / 3344 * 100, 4), "fit": False, "smartObject": True, "center": [236, 146]},
            }
        )
        acabamento_nomes.append("06_LOGO-CONEXAO")
    for c in camadas:
        if c.get("cmd") == "type.create" and not c.get("props"):
            c["props"] = {"name": c["nome"]}

    grupos_nomes["07_CTA"] = ["CTA-PILULA", "CTA-TEXTO"]
    grupos_nomes["08_ACABAMENTO-LEGAL"] = acabamento_nomes
    grupos = [{"nome": g, "camadas": cs} for g, cs in grupos_nomes.items() if cs]

    return {
        "documento": {"width": W, "height": H, "name": rota["id"], "background": "transparent"},
        "rota": rota,
        "piloto": piloto,
        "visibilidade_produtos_pct": visib,
        "simetria_grupo_heroi": simetria,
        "camadas": camadas,
        "pos_texto": pos_texto,
        "grupos": grupos,
    }


def _renderizar_comparativo(rotas_png: list[tuple[str, Path]], out_png: Path) -> None:
    cols = len(rotas_png)
    w_mini = 540
    h_mini = 960
    gap = 40
    pad = 50
    W = pad * 2 + cols * w_mini + (cols - 1) * gap
    H = 140 + h_mini + pad
    quadro = Image.new("RGB", (W, H), (14, 21, 34))
    draw = ImageDraw.Draw(quadro)
    f_tit = ImageFont.truetype(C._fonte_path("r"), 34)
    f_lab = ImageFont.truetype(C._fonte_path("m"), 22)
    draw.text((pad, 40), "Conceito Visual · Comparativo das 3 Rotas (9:16)", font=f_tit, fill=(255, 255, 255))

    for idx, (label, png) in enumerate(rotas_png):
        x = pad + idx * (w_mini + gap)
        draw.text((x, 96), label, font=f_lab, fill=(217, 188, 110))
        if png.is_file():
            with Image.open(png) as im:
                mini = im.convert("RGB").resize((w_mini, h_mini), Image.LANCZOS)
                quadro.paste(mini, (x, 134))
    quadro.save(out_png)


def _montar_psd_3rotas_conceito(conceito_dir: Path, data: str, specs_lista: list[tuple[str, dict[str, Any]]], cli: str) -> Path:
    psd_3 = conceito_dir / f"{data}_conceito-3-rotas.psd"
    logs: list[str] = []

    for idx, (rid, spec) in enumerate(specs_lista):
        dx = idx * 1160
        if idx == 0:
            args = [cli, "run", "--new", json.dumps({"width": 1080, "height": 1920, "name": "rota-A", "artboard": True, "background": "transparent"})]
            args += ["--cmd", "layer.artboard.set", "--params", json.dumps({"name": rid})]
        else:
            args = [cli, "run", str(psd_3)]
            args += ["--cmd", "layer.new.artboard", "--params", json.dumps({"rect": [dx, 0, 1080, 1920], "name": rid, "background": "transparent"})]
        for cam in spec["camadas"]:
            p = C.deslocar_params_artboard(cam["cmd"], dict(cam["params"]), dx)
            args += ["--cmd", cam["cmd"], "--params", json.dumps(p, ensure_ascii=False)]
            for d in cam.get("depois", []):
                dp = C.deslocar_params_artboard(d["cmd"], dict(d["params"]), dx)
                args += ["--cmd", d["cmd"], "--params", json.dumps(dp, ensure_ascii=False)]
            props_art = dict(cam.get("props") or {})
            props_art["name"] = f"{rid}_{cam['nome']}"
            args += ["--cmd", "layer.setProps", "--params", json.dumps(props_art, ensure_ascii=False)]
        for t in spec.get("pos_texto", []):
            args += ["--cmd", "layer.select", "--params", json.dumps({"name": f"{rid}_{t['camada']}"})]
            for run in t["runs"]:
                args += ["--cmd", "type.setStyle", "--params", json.dumps(dict(run), ensure_ascii=False)]
        for g in spec.get("grupos", []):
            for i, n in enumerate(g["camadas"]):
                args += ["--cmd", "layer.select", "--params", json.dumps({"name": f"{rid}_{n}", "mode": "replace" if i == 0 else "add"})]
            args += ["--cmd", "layer.groupLayers", "--params", json.dumps({"name": g["nome"]})]
            args += ["--cmd", "layer.moveTo", "--params", json.dumps({"target": rid, "position": "into"})]

        psd_tmp = conceito_dir / f".tmp_{data}_3r.psd"
        args += ["--out", str(psd_3 if idx == 0 else psd_tmp)]
        res = subprocess.run(args, capture_output=True, text=True)
        logs.append(f"=== {rid} (rc={res.returncode}) ===\n{res.stdout}{res.stderr}")
        if res.returncode != 0:
            if psd_tmp.is_file():
                psd_tmp.unlink(missing_ok=True)
            (conceito_dir / f"{data}_conceito-3-rotas.log").write_text("\n".join(logs), encoding="utf-8")
            raise RuntimeError(f"Falha ao montar PSD 3 pranchetas ({rid}): {res.stdout}\n{res.stderr}")
        if idx > 0 and psd_tmp.is_file():
            psd_tmp.replace(psd_3)

    (conceito_dir / f"{data}_conceito-3-rotas.log").write_text("\n".join(logs), encoding="utf-8")
    return psd_3


CATALOGO_ARQUETIPOS_V3 = {
    "capa_heroica": {"descricao": "Heróis centrais em 3 planos + bloco resumo inferior", "grupo_layout": "hero_central"},
    "split_assimetrico": {"descricao": "Heróis à esquerda + painel de oferta vertical à direita", "grupo_layout": "split_lateral"},
    "destaque_lateral": {"descricao": "Produto principal ampliado + faixa de economia e CTA alinhado", "grupo_layout": "destaque_lateral"},
    "combo_modular": {"descricao": "Módulos horizontais empilhados com selo de desconto superior", "grupo_layout": "modulos_horizontais"},
    "tabela_faixas": {"descricao": "Grade escalonada por faixas de quantidade/desconto", "grupo_layout": "tabela_escalonada"},
    "badge_economia": {"descricao": "Selo circular/pílula dominante no topo + lista compacta", "grupo_layout": "badge_topo"},
    "grade_interfaces": {"descricao": "Cartões por interface/plataforma (HE, FIT, GMF, NP)", "grupo_layout": "cards_grade"},
}


def extrair_dna_e_arquetipos(specs_lista: list[tuple[str, dict[str, Any]]], rota_id: str) -> dict[str, Any]:
    rota_cfg = next((sp.get("rota") or {} for rid, sp in specs_lista if rid == rota_id), {})
    if not rota_cfg:
        rota_cfg = ROTAS_BASE[2]
    dna_visual = {
        "rota_base": rota_id,
        "gradiente": rota_cfg.get("gradiente", ROTAS_BASE[2]["gradiente"]),
        "painel_fill": rota_cfg.get("painel_fill", "#0D1420"),
        "painel_borda": rota_cfg.get("painel_borda", "#253652"),
        "titulo_peso": rota_cfg.get("titulo_peso", 300),
        "cor_destaque": "#D9BC6E",
        "cor_cta_fill": "#D9BC6E",
        "cor_cta_texto": "#0B1B3A",
        "estilo_luz": {"blend": "Screen", "opacidade_key": 0.34},
        "estilo_sombra": {"blend": "Multiply", "cor": "#030816", "opacidade_contato": 0.45},
    }
    return {"dna_visual": dna_visual, "catalogo_arquetipos": CATALOGO_ARQUETIPOS_V3}


def _carregar_anatomia():
    spec = importlib.util.spec_from_file_location("anatomia_arte", SCRIPT_DIR / "2026-12-06_anatomia-arte.py")
    mod = importlib.util.module_from_spec(spec)
    assert spec and spec.loader
    spec.loader.exec_module(mod)
    return mod


def _processar_anatomia_conceito(
    proj: Path,
    data: str,
    briefing: dict[str, Any],
    conceito_dir: Path,
    raiz_bib: str | Path | None = None,
) -> dict[str, Any]:
    h2a_p = conceito_dir / "anatomia-aprovada.json"
    if h2a_p.is_file():
        return json.loads(h2a_p.read_text(encoding="utf-8"))
    ana = _carregar_anatomia()
    ref_dir = proj / "00-briefing" / "referencias"
    exts = {".jpg", ".jpeg", ".png", ".webp"}
    refs = sorted(p for p in ref_dir.iterdir() if p.is_file() and p.suffix.lower() in exts) if ref_dir.is_dir() else []
    camp = str(briefing.get("campanha", proj.name))
    anatomias, comps_novos, invent_reuso = [], [], []
    if refs:
        for idx, rf in enumerate(refs[:3]):
            aid = "pilha_diagonal_arco_s" if idx == 0 else None
            anat = ana.analisar_anatomia_referencia(rf, arquetipo_id=aid)
            planta = conceito_dir / f"{data}_anatomia-{anat['arquetipo_id']}-planta.png"
            ana.gerar_planta_anatomia(anat, planta)
            (conceito_dir / f"{data}_anatomia-{anat['arquetipo_id']}.json").write_text(json.dumps(anat, ensure_ascii=False, indent=2), encoding="utf-8")
            ana.catalogar_anatomia_no_inventario(anat, planta, camp, raiz_bib=raiz_bib)
            anatomias.append(anat)
            comps_novos.extend(anat["componentes_novos"])
    else:
        invent_reuso = ana.C.buscar_biblioteca_fts5("anatomia OR composicoes", limite=8, raiz_bib=raiz_bib)
    return {"anatomias": anatomias, "componentes_novos": comps_novos, "inventario_reutilizado": invent_reuso}


def main() -> int:
    if len(sys.argv) < 2:
        print("Uso: 2026-12-05_gerar-previa-conceito.py <pasta-do-projeto>", file=sys.stderr)
        return 2

    proj = C.garantir_scaffold(sys.argv[1])
    data = C.resolver_data_projeto(proj)
    montar = SCRIPT_DIR / "2026-12-04_montar-psd.py"
    cli = C.achar_cli()
    briefing = json.loads((proj / "00-briefing" / "briefing.json").read_text(encoding="utf-8"))
    selecao = json.loads((proj / "01-selecao-ativos" / "selecao-produtos.json").read_text(encoding="utf-8"))

    conceito_dir = proj / "02-conceito"
    anat_info = _processar_anatomia_conceito(proj, data, briefing, conceito_dir)
    piloto = _eleger_oferta_piloto(briefing)
    planta_png = conceito_dir / f"{data}_piloto-arquitetura.png"
    _gerar_arquitetura_piloto(proj, data, piloto, planta_png)

    rotas_png = []
    specs_geradas = {}
    specs_lista: list[tuple[str, dict[str, Any]]] = []
    visib_resumo = {}
    for rota in ROTAS_BASE:
        rid = rota["id"]
        spec = _construir_spec_rota(proj, rota, briefing, selecao, piloto, conceito_dir)
        visib_resumo[rid] = spec.get("visibilidade_produtos_pct", {})
        for nome_cam, pct in visib_resumo[rid].items():
            if pct < 85.0:
                print(f"ERRO anti-oclusao {rid}/{nome_cam}: {pct}% < 85%", file=sys.stderr)
                return 3
        spec_p = conceito_dir / f"{data}_{rid}-spec.json"
        psd_p = conceito_dir / f"{data}_{rid}.psd"
        png_p = conceito_dir / f"{data}_{rid}.png"
        spec_p.write_text(json.dumps(spec, ensure_ascii=False, indent=2), encoding="utf-8")
        res = subprocess.run([sys.executable, str(montar), str(spec_p), str(psd_p), "--png", str(png_p)], capture_output=True, text=True)
        if res.returncode != 0:
            print(res.stdout + res.stderr, file=sys.stderr)
            return res.returncode
        rotas_png.append((f"{rid} · {rota['nome']}", png_p))
        specs_geradas[rid] = str(spec_p.relative_to(proj))
        specs_lista.append((rid, spec))

    psd_3 = _montar_psd_3rotas_conceito(conceito_dir, data, specs_lista, cli)
    comp_png = conceito_dir / f"{data}_rotas-comparativo.png"
    _renderizar_comparativo(rotas_png, comp_png)

    rota_esc_p = conceito_dir / "rota-escolhida.json"
    dna_info = extrair_dna_e_arquetipos(specs_lista, "rota-C")
    for anat in anat_info["anatomias"]:
        dna_info["catalogo_arquetipos"][anat["arquetipo_id"]] = {"descricao": f"Anatomia extraída ({anat['herois']['disposicao']}, sombra {anat['luz_sombra']['tipo_sombra']})", "grupo_layout": anat["herois"]["disposicao"]}
    if not rota_esc_p.is_file():
        rota_esc = {
            "esquema": "legoloop-conexao-artes/conceito/v3",
            "status": "aguardando_h2",
            "rota_recomendada": "rota-C",
            "rota_aprovada": None,
            "gradiente_aprovado": ROTAS_BASE[2]["gradiente"],
            "dna_visual": dna_info["dna_visual"],
            "catalogo_arquetipos": dna_info["catalogo_arquetipos"],
            "componentes_inventario": anat_info["componentes_novos"] or anat_info["inventario_reutilizado"],
            "psd_3_rotas": str(psd_3.relative_to(proj)),
            "specs_rotas": specs_geradas,
            "comparativo_png": str(comp_png.relative_to(proj)),
            "ajustes_h2": [],
        }
        rota_esc_p.write_text(json.dumps(rota_esc, ensure_ascii=False, indent=2), encoding="utf-8")

    C.rodar_leia_me(proj, data)
    abs_mod = importlib.import_module("2026-12-05_absorver-conceito-psd")
    for r_id, _ in specs_lista:
        abs_mod.absorver_conceito_psd(proj, r_id, psd_3)
    C.atualizar_memoria(
        proj,
        "n03_conceito",
        "aguardando_h2",
        "Abrir 02-conceito/<data>_conceito-3-rotas.psd ou escolher a rota em 02-conceito/rota-escolhida.json (Stop-Gate H2) para avançar a n04_arte_final.",
        artefatos={"psd_3_rotas": str(psd_3.relative_to(proj)), "comparativo_rotas": str(comp_png.relative_to(proj)), "rota_escolhida": "02-conceito/rota-escolhida.json"},
    )
    print(json.dumps({"ok": True, "psd_3_rotas": str(psd_3), "comparativo": str(comp_png), "rotas": list(specs_geradas.keys())}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
