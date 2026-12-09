#!/usr/bin/env python3
"""Etapa n03_conceito (após P3 · Ativos): renderiza 3 rotas via PhotoCraft CLI
usando os ativos escolhidos, prancha comparativa P5 · Conceito e versão ajustada caso aprovada com ressalvas.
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
            "params": {"kind": "ellipse", "rect": [gx - 360, gy - 260, 620, 480], "fill": hex_luz, "stroke": None},
            "depois": [
                {"cmd": "edit.transform", "params": {"rotate": -10.0, "reference": "center"}},
                {"cmd": "layer.rasterize.shape", "params": {}},
                {"cmd": "filter.blur.gaussianBlur", "params": {"radius": 75}},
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
            blur_l = 65
            rot_l = 0.0
        else:
            lw, lh = max(360, int(g["bw"] * 1.15)), max(220, int(g["bh"] * 0.95))
            lx = g["cx"] - int(g["bw"] * 0.08) - lw // 2
            ly = g["cy"] - int(g["bh"] * 0.14) - lh // 2
            op_l = round(op_key * (0.68 if idx == 0 else 0.56), 2)
            blur_l = 65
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


def _selecionar_ativos_para_alvo(
    proj: Path, selecao: dict[str, Any], codigos_preferidos: list[str] | None = None
) -> list[dict[str, Any]]:
    """Seleciona ativos priorizando os códigos mapeados para a peça sem repetir arquivo."""
    todos = list(selecao.get("ativos") or [])
    if not todos:
        return []
    por_cod = {str(a.get("codigo")): a for a in todos if a.get("codigo")}
    lista: list[dict[str, Any]] = []
    usados_arq: set[str] = set()
    for cod in (codigos_preferidos or []):
        at = por_cod.get(str(cod))
        if not at:
            continue
        arq = str(at.get("arquivo", ""))
        if arq and arq not in usados_arq:
            lista.append(at)
            usados_arq.add(arq)
    for at in _selecionar_ativos_planos(proj, selecao):
        arq = str(at.get("arquivo", ""))
        if arq and arq not in usados_arq:
            lista.append(at)
            usados_arq.add(arq)
    base = lista or todos
    # Prioriza diversidade visual entre kits, proteticos e implantes para heroi + planos
    ordem: list[dict[str, Any]] = []
    cats_vistas: set[str] = set()
    for pref in ("kit", "implante", "protetico", "componente"):
        cand = next((a for a in base if pref in str(a.get("categoria", "")).lower() or pref in str(a.get("nome", "")).lower()), None)
        if cand and cand not in ordem:
            ordem.append(cand)
            cats_vistas.add(str(cand.get("codigo")))
    for a in base:
        if a not in ordem:
            ordem.append(a)
    return ordem


def _carregar_plantas_conceito(anat_info: dict[str, Any], proj: Path) -> dict[str, dict[str, Any]]:
    """Indexa plantas anatômicas de 02-conceito/anatomia/json e de anat_info."""
    plantas: dict[str, dict[str, Any]] = {}
    jdir = proj / "02-conceito" / "anatomia" / "json"
    if jdir.is_dir():
        for jp in sorted(jdir.glob("*.json")):
            try:
                doc = json.loads(jp.read_text(encoding="utf-8"))
            except (OSError, json.JSONDecodeError):
                continue
            aid = str(doc.get("arquetipo_id") or "")
            if aid and isinstance(doc.get("formatos"), dict):
                plantas[aid] = doc
    for doc in anat_info.get("anatomias") or []:
        if not isinstance(doc, dict):
            continue
        aid = str(doc.get("arquetipo_id") or "")
        if aid and isinstance(doc.get("formatos"), dict):
            plantas.setdefault(aid, doc)
    return plantas


def _rotulo_arquetipo(aid: str) -> str:
    limpo = aid.replace("anatomia_", "").replace("_", " ").strip()
    if len(limpo) > 22:
        limpo = limpo[:22].rstrip()
    return limpo.title() if limpo else "P4"


def _resolver_rotas_conceito(anat_info: dict[str, Any], proj: Path) -> list[dict[str, Any]]:
    """Monta rotas P5 a partir da capa eleita e das estruturas promocionais mapeadas em P4."""
    plantas = _carregar_plantas_conceito(anat_info or {}, proj)
    planejadas = (anat_info or {}).get("rotas_planejadas") or []
    cardapio = (anat_info or {}).get("cardapio_ofertas") or []

    capa_id = next(
        (str(c.get("recomendado")) for c in cardapio if c.get("codigo") == "00_capa" and c.get("recomendado") in plantas),
        "",
    )
    if not capa_id:
        capa_id = next((aid for aid, d in plantas.items() if d.get("papel") == "capa"), "")

    rotas: list[dict[str, Any]] = []
    if capa_id:
        base_c = dict(ROTAS_BASE[0])
        rotas.append(
            {
                **base_c,
                "id": "capa",
                "papel": "capa",
                "nome": f"Capa · {_rotulo_arquetipo(capa_id)}",
                "arquetipo": capa_id,
                "estrutura": capa_id,
                "planta_anatomia": plantas[capa_id],
            }
        )

    if planejadas:
        base_idx = {r["id"]: r for r in ROTAS_BASE}
        for i, item in enumerate(planejadas[:3]):
            rid = str(item.get("rota") or f"rota-{chr(65 + i)}")
            aid = str(item.get("arquetipo") or "")
            base = dict(base_idx.get(rid, ROTAS_BASE[min(i, len(ROTAS_BASE) - 1)]))
            planta = plantas.get(aid)
            rotas.append(
                {
                    **base,
                    "id": rid,
                    "papel": "promocional",
                    "nome": f"Promo · {_rotulo_arquetipo(aid)}" if aid else base["nome"],
                    "arquetipo": aid or base["estrutura"],
                    "estrutura": aid or base["estrutura"],
                    "planta_anatomia": planta,
                }
            )
    else:
        for base in ROTAS_BASE:
            rotas.append({**base, "papel": "promocional", "arquetipo": base["estrutura"], "planta_anatomia": None})
    return rotas


def _preparar_alvo_rota(
    proj: Path, rota: dict[str, Any], briefing: dict[str, Any], selecao: dict[str, Any], piloto: dict[str, Any]
) -> dict[str, Any]:
    """Resolve copy, itens e ativos específicos para Capa ou para Oferta Piloto."""
    mapa_pecas = selecao.get("mapa_pecas") or {}
    campanha = str(briefing.get("campanha", "CAMPANHA CONEXÃO")).upper()
    copy_p = proj / "00-briefing" / "copy-aprovada.json"
    copy_dados = json.loads(copy_p.read_text(encoding="utf-8")) if copy_p.is_file() else {}
    copy_pecas = copy_dados.get("pecas") or {}

    if rota.get("papel") == "capa":
        cp_capa = copy_pecas.get("00_capa") or {}
        br_capa = briefing.get("capa") or {}
        itens_raw = cp_capa.get("itens") or ["Implantes Linha Completa", "Kits Cirúrgicos", "Componentes Protéticos"]
        itens = [
            it if isinstance(it, dict) else {"qtd": "", "item": str(it)}
            for it in itens_raw[:4]
        ]
        cods = mapa_pecas.get("00_capa") or []
        return {
            "modo": "capa",
            "headline": str(cp_capa.get("headline") or br_capa.get("titulo_principal") or campanha).upper(),
            "subtitulo": str(cp_capa.get("subtitulo") or briefing.get("slogan") or "PRECISÃO CIRÚRGICA COMPLETA").upper(),
            "cta": str(cp_capa.get("cta") or "CONHECER A LINHA").upper(),
            "tag": str((br_capa.get("versoes") or {}).get("com_preco", {}).get("destaque") or "LINHA COMPLETA").upper(),
            "apoio": str(briefing.get("fio_condutor") or "Do implante à prótese com precisão clínica."),
            "itens": itens,
            "ativos": _selecionar_ativos_para_alvo(proj, selecao, cods),
        }

    cp = _obter_copy_piloto(proj, piloto, briefing)
    cods = mapa_pecas.get(piloto.get("id", "")) or []
    return {
        "modo": "promocional",
        "headline": cp["headline"],
        "subtitulo": cp["subtitulo"],
        "cta": cp["cta"],
        "tag": str(piloto.get("desconto", "OFERTA"))[:14],
        "por_label": str(piloto.get("por_label") or "POR APENAS").upper(),
        "preco": str(piloto.get("preco", "CONSULTE"))[:16],
        "bruto_total": str(piloto.get("bruto_total") or ""),
        "itens": list(piloto.get("itens") or []),
        "ativos": _selecionar_ativos_para_alvo(proj, selecao, cods),
    }


def _colocar_produtos_por_anatomia(
    proj: Path,
    rota: dict[str, Any],
    ativos: list[dict[str, Any]],
) -> list[tuple[str, str, dict[str, Any], list[int], int, int, float, float]]:
    """Gera especificações (nome, slug, ativo, center, max_w, max_h, angulo, opacidade) guiadas pela planta P4."""
    arquetipo = str(rota.get("arquetipo") or rota.get("estrutura") or "")
    planta = rota.get("planta_anatomia") if isinstance(rota.get("planta_anatomia"), dict) else None
    pf = (planta.get("formatos") or {}).get("9x16") if planta else None

    if arquetipo == "pilha_diagonal_arco_s":
        grade_arco = [
            ([275, 690], 340, 220, -12.0, 1.0),
            ([345, 955], 390, 240, 7.0, 1.0),
            ([260, 1225], 250, 220, -9.0, 1.0),
        ]
        res: list[tuple[str, str, dict[str, Any], list[int], int, int, float, float]] = []
        for idx, at in enumerate(ativos[:3]):
            centro, mw, mh, ang, op = grade_arco[idx]
            slug = str(at.get("codigo") or f"P{idx + 1}").upper()
            res.append((f"04_PRODUTO-{slug}", slug, at, centro, mw, mh, ang, op))
        return res

    herois_slots = list(pf.get("herois") or []) if isinstance(pf, dict) else []
    if herois_slots:
        res = []
        for idx, slot in enumerate(herois_slots[: min(4, len(ativos))]):
            at = ativos[idx]
            cx = max(145, min(935, int(slot.get("cx", 540))))
            cy = max(470, min(1160, int(slot.get("cy", 760))))
            larg = max(180, min(520, int(slot.get("larg_w", 340))))
            ang = float(slot.get("angulo", 0.0) or 0.0)
            op = float(slot.get("opacidade", 1.0) or 1.0)
            slug = str(at.get("codigo") or f"P{idx + 1}").upper()
            res.append((f"04_PRODUTO-{slug}", slug, at, [cx, cy], larg, int(larg * 0.92), ang, op))
        # Evita oclusao excessiva entre produtos quando 2+ planos caem próximos
        for i in range(1, len(res)):
            prev = res[i - 1]
            cur = res[i]
            dx = abs(cur[3][0] - prev[3][0])
            dy = abs(cur[3][1] - prev[3][1])
            min_sep_x = (prev[4] + cur[4]) * 0.42
            min_sep_y = (prev[5] + cur[5]) * 0.42
            if dx < min_sep_x and dy < min_sep_y:
                novo_cx = min(890, prev[3][0] + int(min_sep_x)) if prev[3][0] < 540 else max(190, prev[3][0] - int(min_sep_x))
                novo_cy = min(1140, max(540, cur[3][1]))
                res[i] = (cur[0], cur[1], cur[2], [novo_cx, novo_cy], cur[4], cur[5], cur[6], cur[7])
        return res

    return [
        (nm, sl, at, ctr, mw, mh, 0.0, 1.0)
        for nm, sl, at, ctr, mw, mh in _configs_plano_por_estrutura(arquetipo, ativos)
    ]


def _resolver_geometria_p4(
    rota: dict[str, Any], posicoes_prod: list[dict[str, Any]], w: int = 1080, h: int = 1920
) -> dict[str, Any]:
    """Calcula coordenadas de logo, título, oferta e CTA alinhadas à planta P4 sem sobreposição."""
    planta = rota.get("planta_anatomia") if isinstance(rota.get("planta_anatomia"), dict) else None
    pf = (planta.get("formatos") or {}).get("9x16") if planta else None
    ui = (planta.get("ui_detectada") or {}) if planta else {}
    arquetipo = str(rota.get("arquetipo") or rota.get("estrutura") or "")

    prod_x0 = min((p["geo"]["bx0"] for p in posicoes_prod), default=140)
    prod_x1 = max((p["geo"]["bx1"] for p in posicoes_prod), default=940)
    prod_y0 = min((p["geo"]["by0"] for p in posicoes_prod), default=520)
    prod_y1 = max((p["geo"]["by1"] for p in posicoes_prod), default=860)

    # Logo + badge de rota sem colisao
    lx, ly, lw = (pf.get("logo") or [236, 136, 260]) if pf else [236, 136, 260]
    lx = max(195, min(w - 195, int(lx)))
    ly = max(118, min(172, int(ly)))
    lw = max(210, min(300, int(lw)))
    rota_lbl_align = "left" if lx >= 640 else "right"
    rota_lbl_x = 96 if rota_lbl_align == "left" else 984

    # Titulo + Subtitulo
    tx0, ty0, tx1, ty1 = (pf.get("titulo") or [96, 210, 984, 490]) if pf else [96, 855, 984, 1025]
    tx0, tx1 = max(88, int(tx0)), min(w - 88, int(tx1))
    tit_w = max(380, tx1 - tx0)
    if tx0 < 180 and tx1 < 760:
        tit_align, tit_x = "left", tx0
    elif tx0 > 320 and tx1 > 820:
        tit_align, tit_x = "right", tx1
    else:
        tit_align, tit_x = "center", (tx0 + tx1) // 2

    if pf:
        tit_sz = 40 if tit_w < 640 else 44
        tit_lead = tit_sz + 8
        tit_y = max(210, min(prod_y0 - 110 if prod_y0 > 380 else 280, int(ty0) + 52))
    else:
        tit_sz, tit_lead, tit_y = 44, 54, 885
        tit_align, tit_x, tit_w = ("center", 540, 888)

    # Zona de Oferta e CTA
    oferta_aberta = bool(ui.get("oferta_aberta_sem_card")) or arquetipo == "pilha_diagonal_arco_s"
    if pf:
        ox0, oy0, ox1, oy1 = pf.get("oferta") or [144, 1065, 936, 1460]
        cx0, cy0, cx1, cy1 = pf.get("cta") or [220, 1555, 860, 1635]
    else:
        ox0, oy0, ox1, oy1 = [144, 1065, 936, 1405]
        cx0, cy0, cx1, cy1 = [265, 1576, 815, 1654]

    if arquetipo == "pilha_diagonal_arco_s" or (pf and prod_x1 <= 490):
        ofe_rect = [520, max(620, min(920, int(oy0))), 464, 480]
    elif pf and prod_x0 >= 510 and int(ox0) < 460:
        ofe_rect = [96, max(620, min(960, int(oy0))), 420, 460]
    else:
        oy_start = max(int(oy0), prod_y1 + 28) if pf else int(oy0)
        oy_start = min(oy_start, 1280)
        ox_s = max(96, min(220, int(ox0)))
        ow_s = max(560, min(w - ox_s - 96, int(ox1) - int(ox0)))
        oh_s = max(290, min(1500 - oy_start, int(oy1) - int(oy0)))
        ofe_rect = [ox_s, oy_start, ow_s, oh_s]

    cta_w = max(310, min(860, int(cx1) - int(cx0)))
    cta_x = max(96, min(w - 96 - cta_w, int(cx0)))
    cta_h = max(62, min(84, int(cy1) - int(cy0)))
    cta_y = max(ofe_rect[1] + ofe_rect[3] + 24, min(1685, max(1515, int(cy0))))
    leg_y = max(cta_y + cta_h + 62, 1815)

    return {
        "planta_ativa": bool(pf) or arquetipo == "pilha_diagonal_arco_s",
        "oferta_aberta": oferta_aberta,
        "logo": [lx, ly, lw],
        "rota_lbl_x": rota_lbl_x,
        "rota_lbl_align": rota_lbl_align,
        "tit_x": tit_x,
        "tit_y": tit_y,
        "tit_w": tit_w,
        "tit_align": tit_align,
        "tit_sz": tit_sz,
        "tit_lead": tit_lead,
        "ofe_rect": ofe_rect,
        "cta_rect": [cta_x, cta_y, cta_w, cta_h],
        "leg_y": leg_y,
    }


def _construir_spec_rota(
    proj: Path,
    rota: dict[str, Any],
    briefing: dict[str, Any],
    selecao: dict[str, Any],
    piloto: dict[str, Any],
    conceito_dir: Path,
) -> dict[str, Any]:
    planta = rota.get("planta_anatomia")
    tem_dna_real = isinstance(planta, dict) and (bool(planta.get("dna_nano")) or bool(planta.get("referencia")))
    if (tem_dna_real or rota.get("usar_gemeo") is True) and rota.get("usar_gemeo", True) and list(selecao.get("ativos") or []):
        spec_g = importlib.util.spec_from_file_location("gemeo_estrutural_v2", SCRIPT_DIR / "2026-12-07_gemeo_estrutural.py")
        if spec_g and spec_g.loader:
            mod_g = importlib.util.module_from_spec(spec_g)
            sys.modules["gemeo_estrutural_v2"] = mod_g
            spec_g.loader.exec_module(mod_g)
            em_pytest = "pytest" in sys.modules
            return mod_g.construir_spec_rota_gemeo(proj, rota, briefing, selecao, piloto, conceito_dir, formato="9x16", indexar_fts5=not em_pytest)

    W, H = 1080, 1920
    rid = rota["id"]
    validade = briefing.get("validade", "nov • 2026")
    legal = briefing.get("capa", {}).get("legal", "© Todos os direitos reservados a Conexão Sistema de Próteses LTDA.")
    alvo = _preparar_alvo_rota(proj, rota, briefing, selecao, piloto)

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
                "params": {"path": str(simbolo_oficial), "scale": 390.0, "fit": False, "smartObject": True, "center": [920.0, 825.0]},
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

    planos = alvo["ativos"]
    posicoes_luz: list[dict[str, Any]] = []
    camadas_produtos: list[dict[str, Any]] = []
    if planos:
        configs_prod = _colocar_produtos_por_anatomia(proj, rota, planos)
        for nome_cam, slug, ativo, centro_vis, max_w_vis, max_h_vis, angulo, opacidade in configs_prod:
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
                if abs(angulo) > 0.5:
                    depois_prod.append({"cmd": "edit.transform", "params": {"rotate": round(angulo, 1), "reference": "center"}})
                if "START" in slug or slug == "KIT-START-FLEX":
                    depois_prod.append(
                        {
                            "cmd": "layer.layerStyle.dropShadow",
                            "params": {"color": "#010308", "opacity": 38, "blend": "multiply", "angle": 132, "useGlobalLight": False, "distance": 16, "spread": 4, "size": 28, "add": True},
                        }
                    )
                prod_entry: dict[str, Any] = {
                    "nome": nome_cam,
                    "cmd": "file.placeEmbedded",
                    "params": {"path": str(arq), "scale": m["scale_pct"], "fit": False, "smartObject": True, "center": m["center_place"]},
                    "depois": depois_prod,
                }
                if opacidade < 0.99:
                    prod_entry["props"] = {"name": nome_cam, "opacity": round(opacidade, 2)}
                camadas_produtos.append(prod_entry)
                op_s_clip = 52 if g["eh_vertical"] or "PROTETICO" in slug else 44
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

    geo = _resolver_geometria_p4(rota, posicoes_luz, W, H)
    tmp_img = Image.new("RGB", (W, H))
    tmp_draw = ImageDraw.Draw(tmp_img)
    f_tit = ImageFont.truetype(C._fonte_path("r"), geo["tit_sz"])
    linhas_tit = _quebrar_titulo_sem_orfa(tmp_draw, alvo["headline"], f_tit, geo["tit_w"])[:2]
    headline_unico = "\n".join(linhas_tit)
    align_tit = geo["tit_align"]
    x_tit = geo["tit_x"]
    y_tit_base = geo["tit_y"]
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
                "size": geo["tit_sz"],
                "leading": geo["tit_lead"],
                "color": "#FFFFFF",
                "align": align_tit,
            },
        }
    )
    grupos_nomes["05_TIPOGRAFIA"].append("TITULO")
    pos_texto: list[dict[str, Any]] = []
    palavra_destaque = next(
        (p for p in ["BLACK FRIDAY", "BLACK PARAM", "IMPLANTE À PRÓTESE", "PRECISÃO", "PERFORMANCE", "MARGEM PROGRESSIVA"] if p in headline_unico),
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
    y_sub = y_tit_base + len(linhas_tit) * geo["tit_lead"] + 12
    sub_sz = 22 if geo["tit_w"] < 640 else 24
    f_sub = ImageFont.truetype(C._fonte_path("r"), sub_sz)
    linhas_sub = _quebrar_texto_por_largura(tmp_draw, alvo["subtitulo"], f_sub, geo["tit_w"])[:2]
    camadas.append(
        {
            "nome": "SUBTITULO",
            "cmd": "type.create",
            "props": {"name": "SUBTITULO"},
            "params": {
                "x": x_tit,
                "y": y_sub,
                "text": "\n".join(linhas_sub),
                "font": "Roboto",
                "weight": 400,
                "size": sub_sz,
                "leading": sub_sz + 6,
                "color": "#DCE3EC",
                "align": align_tit,
            },
        }
    )
    grupos_nomes["05_TIPOGRAFIA"].append("SUBTITULO")

    ox, oy, ow, oh = geo["ofe_rect"]
    itens = alvo["itens"]
    if alvo["modo"] == "capa":
        oh_capa = max(250, min(oh, 132 + len(itens[:4]) * 54 + 34))
        if not geo["oferta_aberta"]:
            camadas.append(
                {"nome": "02_PAINEL-OFERTA", "cmd": "shape.create", "params": {"kind": "rect", "rect": [ox, oy, ow, oh_capa], "fill": rota["painel_fill"], "stroke": {"color": rota["painel_borda"], "width": 2}, "radii": 18}}
            )
        cx_cap = ox + ow // 2
        camadas.append(
            {"nome": "05_SELO-CAPA", "cmd": "type.create", "params": {"x": cx_cap, "y": oy + 52, "text": alvo["tag"][:24], "font": "JetBrains Mono", "weight": 800, "size": 30, "color": "#D9BC6E", "align": "center"}}
        )
        for idx, it in enumerate(itens[:4]):
            txt_it = str(it.get("item", "") if isinstance(it, dict) else it)[:36]
            camadas.append(
                {"nome": f"05_ITEM-{idx + 1:02d}", "cmd": "type.create", "params": {"x": cx_cap, "y": oy + 120 + idx * 54, "text": txt_it, "font": "Roboto", "weight": 500, "size": 28, "color": "#FFFFFF", "align": "center"}}
            )
    else:
        if not geo["oferta_aberta"]:
            camadas.append(
                {"nome": "02_PAINEL-OFERTA", "cmd": "shape.create", "params": {"kind": "rect", "rect": [ox, oy, ow, oh], "fill": rota["painel_fill"], "stroke": {"color": rota["painel_borda"], "width": 2}, "radii": 18}}
            )
        col_unica = ow < 640
        if col_unica:
            cx_of = ox + ow // 2
            camadas.extend(
                [
                    {"nome": "05_DESCONTO-TAG", "cmd": "type.create", "params": {"x": cx_of, "y": oy + 58, "text": alvo["tag"], "font": "JetBrains Mono", "weight": 800, "size": 46, "color": "#D9BC6E", "align": "center"}},
                    {"nome": "05_POR-LABEL", "cmd": "type.create", "params": {"x": cx_of, "y": oy + 114, "text": alvo["por_label"], "font": "Roboto", "weight": 400, "size": 19, "color": "#DCE3EC", "align": "center"}},
                    {"nome": "05_PRECO-LIQUIDO", "cmd": "type.create", "params": {"x": cx_of, "y": oy + 178, "text": alvo["preco"], "font": "Roboto", "weight": 800, "size": 42, "color": "#FFFFFF", "align": "center"}},
                ]
            )
            for idx, it in enumerate(itens[:3]):
                camadas.append(
                    {"nome": f"05_ITEM-{idx + 1:02d}", "cmd": "type.create", "params": {"x": cx_of, "y": oy + 244 + idx * 48, "text": f"{it.get('qtd', 1)}x {it.get('item', '')}"[:32], "font": "Roboto", "weight": 500, "size": 24, "color": "#FFFFFF", "align": "center"}}
                )
        else:
            x_div = ox + int(ow * 0.56)
            x_pr = ox + int(ow * 0.78)
            camadas.extend(
                [
                    {"nome": "07_DIVISORIA", "cmd": "shape.create", "params": {"kind": "rect", "rect": [x_div, oy + 36, 2, max(180, oh - 72)], "fill": rota["painel_borda"]}},
                    {"nome": "05_DESCONTO-TAG", "cmd": "type.create", "params": {"x": x_pr, "y": oy + 98, "text": alvo["tag"], "font": "JetBrains Mono", "weight": 700, "size": 48, "color": "#D9BC6E", "align": "center"}},
                    {"nome": "05_POR-LABEL", "cmd": "type.create", "params": {"x": x_pr, "y": oy + 164, "text": alvo["por_label"], "font": "Roboto", "weight": 400, "size": 19, "color": "#DCE3EC", "align": "center"}},
                    {"nome": "05_PRECO-LIQUIDO", "cmd": "type.create", "params": {"x": x_pr, "y": oy + 232, "text": alvo["preco"], "font": "Roboto", "weight": 800, "size": 40, "color": "#FFFFFF", "align": "center"}},
                ]
            )
            for idx, it in enumerate(itens[:4]):
                camadas.append(
                    {"nome": f"05_ITEM-{idx + 1:02d}", "cmd": "type.create", "params": {"x": ox + 36, "y": oy + 76 + idx * 58, "text": f"{it.get('qtd', 1)}x {it.get('item', '')}"[:30], "font": "Roboto", "weight": 500, "size": 27, "color": "#FFFFFF", "align": "left"}}
                )
            if alvo.get("bruto_total"):
                camadas.append(
                    {"nome": "05_BRUTO-TOTAL", "cmd": "type.create", "params": {"x": ox + 36, "y": oy + oh - 38, "text": f"DE {alvo['bruto_total']}", "font": "JetBrains Mono", "weight": 400, "size": 20, "color": "#94A3B8", "align": "left"}}
                )

    grupos_nomes["06_CARD-OFERTA"] = [c["nome"] for c in camadas if c["nome"] not in (
        grupos_nomes["01_FUNDO"] + grupos_nomes["02_ILUMINACAO"] + grupos_nomes["03_SOMBRAS"] + grupos_nomes["04_PRODUTOS"] + grupos_nomes["05_TIPOGRAFIA"]
    )]

    cta_x, cta_y, cta_w, cta_h = geo["cta_rect"]
    lg_x, lg_y, lg_w = geo["logo"]
    acabamento_nomes = ["FILETE-TOPO", "FILETE-BASE", "LEGAL-DATA", "LEGAL-COPYRIGHT", "ROTA-LABEL"]
    camadas.extend(
        [
            {"nome": "CTA-PILULA", "cmd": "shape.create", "params": {"kind": "rect", "rect": [cta_x, cta_y, cta_w, cta_h], "fill": "#D9BC6E", "radii": cta_h // 2}},
            {"nome": "CTA-TEXTO", "cmd": "type.create", "props": {"name": "CTA-TEXTO"}, "params": {"x": cta_x + cta_w // 2, "y": cta_y + round(cta_h * 0.63), "text": alvo["cta"][:24], "font": "Roboto", "weight": 800, "size": 27, "color": "#0B1B3A", "align": "center"}},
            {"nome": "FILETE-TOPO", "cmd": "shape.create", "params": {"kind": "rect", "rect": [0, 0, W, 9], "fill": C.FILL_FILETE_DOURADO}},
            {"nome": "FILETE-BASE", "cmd": "shape.create", "params": {"kind": "rect", "rect": [0, H - 19, W, 19], "fill": C.FILL_FILETE_DOURADO}},
            {"nome": "LEGAL-DATA", "cmd": "type.create", "props": {"name": "LEGAL-DATA"}, "params": {"x": 540, "y": geo["leg_y"], "text": validade, "font": "JetBrains Mono", "weight": 400, "size": 16, "color": "#94A3B8", "align": "center"}},
            {"nome": "LEGAL-COPYRIGHT", "cmd": "type.create", "props": {"name": "LEGAL-COPYRIGHT"}, "params": {"x": 540, "y": geo["leg_y"] + 28, "text": legal, "font": "Roboto", "weight": 400, "size": 16, "color": "#94A3B8", "align": "center"}},
            {"nome": "ROTA-LABEL", "cmd": "type.create", "props": {"name": "ROTA-LABEL"}, "params": {"x": geo["rota_lbl_x"], "y": lg_y + 6, "text": rota["id"].upper().replace("-", " "), "font": "JetBrains Mono", "weight": 500, "size": 18, "color": "#D9BC6E", "align": geo["rota_lbl_align"], "tracking": 240}},
        ]
    )
    if logo_oficial.is_file():
        camadas.append(
            {
                "nome": "06_LOGO-CONEXAO",
                "cmd": "file.placeEmbedded",
                "params": {"path": str(logo_oficial), "scale": round(lg_w / 3344 * 100, 4), "fit": False, "smartObject": True, "center": [lg_x, lg_y]},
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
        "rota": {k: v for k, v in rota.items() if k != "planta_anatomia"},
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
    f_lab = ImageFont.truetype(C._fonte_path("m"), 20)
    titulo_comp = (
        "Conceito Visual · Capa + Rotas Eleitas P4 (9:16)"
        if cols >= 4
        else "Conceito Visual · Comparativo das 3 Rotas (9:16)"
    )
    draw.text((pad, 40), titulo_comp, font=f_tit, fill=(255, 255, 255))

    for idx, (label, png) in enumerate(rotas_png):
        x = pad + idx * (w_mini + gap)
        draw.text((x, 96), label[:40], font=f_lab, fill=(217, 188, 110))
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
            args = [cli, "run", "--approve-high-memory", str(psd_3)]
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
    return ana.executar_etapa_anatomia(proj, raiz_bib=raiz_bib, gravar_h2a=False, data_override=data)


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

    rotas_exec = _resolver_rotas_conceito(anat_info, proj)
    rotas_png = []
    specs_geradas = {}
    rotas_aplicadas = []
    specs_lista: list[tuple[str, dict[str, Any]]] = []
    visib_resumo = {}
    for rota in rotas_exec:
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
        rotas_aplicadas.append({"id": rid, "papel": rota.get("papel", "promocional"), "arquetipo": rota.get("arquetipo"), "nome": rota["nome"]})
        specs_lista.append((rid, spec))

    psd_3 = _montar_psd_3rotas_conceito(conceito_dir, data, specs_lista, cli)
    comp_png = conceito_dir / f"{data}_rotas-comparativo.png"
    _renderizar_comparativo(rotas_png, comp_png)

    # Renderiza comparativo lado-a-lado 4 linhas (Original | Overlay Gemeo 2.0 | Recriada Conexao 9:16)
    spec_g = importlib.util.spec_from_file_location("gemeo_estrutural_v2", SCRIPT_DIR / "2026-12-07_gemeo_estrutural.py")
    if spec_g and spec_g.loader:
        mod_g = sys.modules.get("gemeo_estrutural_v2") or importlib.util.module_from_spec(spec_g)
        if "gemeo_estrutural_v2" not in sys.modules:
            sys.modules["gemeo_estrutural_v2"] = mod_g
            spec_g.loader.exec_module(mod_g)
        linhas_4: list[tuple[str, Path, Path, Path]] = []
        rotulos_map = {"capa": "CAPA · K (Ref 01)", "rota-A": "JA · ROTA A (Ref 04)", "rota-B": "JB · ROTA B (Ref 03)", "rota-C": "JC · ROTA C (Ref 01)"}
        for (rid, sp), (_, png_rec) in zip(specs_lista, rotas_png):
            meta_ref = mod_g.ROTA_PARA_REF_PADRAO.get(rid)
            if not meta_ref or not png_rec.is_file():
                continue
            ref_orig = proj / "00-briefing" / "referencias" / meta_ref["ref"]
            if ref_orig.is_file():
                ov_p = conceito_dir / f"{data}_{rid}-gemeo-overlay-1x1.png"
                gemeo_sp = sp.get("gemeo_estrutural") or mod_g.definir_gemeo_por_rota(rid)
                mod_g.renderizar_overlay_referencia(ref_orig, gemeo_sp, ov_p)
                linhas_4.append((rotulos_map.get(rid, rid.upper()), ref_orig, ov_p, png_rec))
        if linhas_4:
            comp_orig_rec = conceito_dir / f"{data}_comparativo-original-vs-recriada.png"
            mod_g.renderizar_comparativo_linhas(linhas_4, comp_orig_rec)

    rota_esc_p = conceito_dir / "rota-escolhida.json"
    dna_info = extrair_dna_e_arquetipos(specs_lista, "rota-C")
    for anat in anat_info["anatomias"]:
        dna_info["catalogo_arquetipos"][anat["arquetipo_id"]] = {"descricao": f"Anatomia extraída ({anat['herois']['disposicao']}, sombra {anat['luz_sombra']['tipo_sombra']})", "grupo_layout": anat["herois"]["disposicao"]}
    if rota_esc_p.is_file():
        rota_esc = json.loads(rota_esc_p.read_text(encoding="utf-8"))
        cat_atual = rota_esc.get("catalogo_arquetipos") or {}
        cat_atual.update(dna_info["catalogo_arquetipos"])
        rota_esc["catalogo_arquetipos"] = cat_atual
        rota_esc["specs_rotas"] = specs_geradas
        rota_esc["rotas_aplicadas"] = rotas_aplicadas
        rota_esc["psd_3_rotas"] = str(psd_3.relative_to(proj))
        rota_esc["comparativo_png"] = str(comp_png.relative_to(proj))
        if anat_info["componentes_novos"] or anat_info["inventario_reutilizado"]:
            rota_esc["componentes_inventario"] = anat_info["componentes_novos"] or anat_info["inventario_reutilizado"]
        rota_esc_p.write_text(json.dumps(rota_esc, ensure_ascii=False, indent=2), encoding="utf-8")
    else:
        rota_esc = {
            "esquema": "legoloop-conexao-artes/conceito/v3",
            "status": "aguardando_p5",
            "rota_recomendada": "rota-C",
            "rota_aprovada": None,
            "gradiente_aprovado": ROTAS_BASE[2]["gradiente"],
            "dna_visual": dna_info["dna_visual"],
            "catalogo_arquetipos": dna_info["catalogo_arquetipos"],
            "componentes_inventario": anat_info["componentes_novos"] or anat_info["inventario_reutilizado"],
            "psd_3_rotas": str(psd_3.relative_to(proj)),
            "specs_rotas": specs_geradas,
            "rotas_aplicadas": rotas_aplicadas,
            "comparativo_png": str(comp_png.relative_to(proj)),
            "ajustes_p5": [],
        }
        rota_esc_p.write_text(json.dumps(rota_esc, ensure_ascii=False, indent=2), encoding="utf-8")

    C.rodar_leia_me(proj, data)
    abs_mod = importlib.import_module("2026-12-05_absorver-conceito-psd")
    for r_id, _ in specs_lista:
        abs_mod.absorver_conceito_psd(proj, r_id, psd_3)
    C.atualizar_memoria(
        proj,
        "n03_conceito",
        "aguardando_p5",
        "Abrir 02-conceito/<data>_conceito-3-rotas.psd ou escolher a rota em 02-conceito/rota-escolhida.json (P5 · Conceito) para avançar a n04_arte_final.",
        artefatos={"psd_3_rotas": str(psd_3.relative_to(proj)), "comparativo_rotas": str(comp_png.relative_to(proj)), "rota_escolhida": "02-conceito/rota-escolhida.json"},
    )
    print(json.dumps({"ok": True, "psd_3_rotas": str(psd_3), "comparativo": str(comp_png), "rotas": list(specs_geradas.keys())}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
