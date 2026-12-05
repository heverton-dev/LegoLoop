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
        "estrutura": "vitrine-arco",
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
        "estrutura": "assimetrica-destaque",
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


def _gerar_luz_e_sombra_individuais(
    conceito_dir: Path,
    rid: str,
    rota: dict[str, Any],
    posicoes: list[dict[str, Any]],
) -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    conceito_dir.mkdir(parents=True, exist_ok=True)
    lr, lg, lb = rota["luz_rgb"]
    rr, rg, rb = rota["rim_rgb"]
    luzes: list[dict[str, Any]] = []
    sombras: list[dict[str, Any]] = []

    for p in posicoes:
        slug = p["slug"]
        cx, cy, w_v, h_v = p["vis_cx"], p["vis_cy"], p["vis_w"], p["vis_h"]

        # Camada individual de luz / halo do produto
        rx, ry = int(w_v * 0.78), int(h_v * 0.78)
        pad_l = 160
        lw, lh = rx * 2 + pad_l * 2, ry * 2 + pad_l * 2
        im_l = Image.new("RGBA", (lw, lh), (0, 0, 0, 0))
        dl = ImageDraw.Draw(im_l)
        lcx, lcy = lw // 2, lh // 2
        dl.ellipse((lcx - rx, lcy - ry, lcx + rx, lcy + ry), fill=(lr, lg, lb, rota["luz_alfa"]))
        dl.ellipse(
            (lcx - int(rx * 0.62), lcy - int(ry * 0.58), lcx + int(rx * 0.62), lcy + int(ry * 0.48)),
            fill=(rr, rg, rb, rota["rim_alfa"]),
        )
        im_l = im_l.filter(ImageFilter.GaussianBlur(70))
        luz_p = conceito_dir / f"luz_{rid}_{slug}.png"
        im_l.save(luz_p, format="PNG")
        luzes.append({"nome": f"LUZ-{slug}", "path": str(luz_p), "center": [cx, cy]})

        # Camada individual de sombra de contato + penumbra sob a base do produto
        sx = int(w_v * 0.46)
        sy_pen = max(12, int(h_v * 0.085))
        sy_con = max(7, int(h_v * 0.04))
        pad_s = 60
        sw, sh = sx * 2 + pad_s * 2, sy_pen * 2 + pad_s * 2
        im_s = Image.new("RGBA", (sw, sh), (0, 0, 0, 0))
        ds = ImageDraw.Draw(im_s)
        scx, scy = sw // 2, sh // 2
        ds.ellipse((scx - sx, scy - sy_pen, scx + sx, scy + sy_pen), fill=(4, 7, 14, 110))
        ds.ellipse((scx - int(sx * 0.72), scy - sy_con, scx + int(sx * 0.72), scy + sy_con), fill=(2, 4, 10, 175))
        im_s = im_s.filter(ImageFilter.GaussianBlur(20))
        sombra_p = conceito_dir / f"sombra_{rid}_{slug}.png"
        im_s.save(sombra_p, format="PNG")
        sombras.append({"nome": f"SOMBRA-{slug}", "path": str(sombra_p), "center": [cx, cy + int(h_v * 0.48)]})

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
    heroi = next((a for a in ativos if "kit-startflex-02" in a.get("nome", "")), ativos[0])
    sec_esq = next((a for a in ativos if "kit-protetico" in a.get("nome", "")), ativos[min(1, len(ativos) - 1)])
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


def _configs_plano_por_estrutura(estrutura: str, planos: list[dict[str, Any]]) -> list[tuple[str, dict[str, Any], list[int], int, int]]:
    p_heroi = planos[0]
    p_esq = planos[1] if len(planos) > 1 else planos[0]
    p_imp1 = planos[2] if len(planos) > 2 else planos[0]
    p_imp2 = planos[3] if len(planos) > 3 else p_imp1
    # Perspectiva 3D real: Protetico recuado (~74% do Start Flex) + par de implantes descido e equilibrado nas margens
    if estrutura == "assimetrica-destaque":
        return [
            ("03_KEY-VISUAL-SEC-ESQ", p_esq, [320, 290], 435, 285),
            ("03_KEY-VISUAL-IMP-DIR-2", p_imp2, [920, 425], 112, 290),
            ("03_KEY-VISUAL-HEROI", p_heroi, [440, 565], 590, 350),
            ("03_KEY-VISUAL-IMP-DIR-1", p_imp1, [825, 500], 134, 355),
        ]
    return [
        ("03_KEY-VISUAL-SEC-ESQ", p_esq, [325, 290], 435, 285),
        ("03_KEY-VISUAL-IMP-DIR-2", p_imp2, [925, 425], 112, 290),
        ("03_KEY-VISUAL-HEROI", p_heroi, [445, 560], 590, 350),
        ("03_KEY-VISUAL-IMP-DIR-1", p_imp1, [830, 500], 134, 355),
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
    luz_png: Path,
) -> dict[str, Any]:
    W, H = 1080, 1920
    validade = briefing.get("validade", "nov • 2026")
    legal = briefing.get("capa", {}).get("legal", "© Todos os direitos reservados a Conexão Sistema de Próteses LTDA.")
    estrutura = rota.get("estrutura", "vitrine-arco")
    copy_piloto = _obter_copy_piloto(proj, piloto, briefing)

    camadas: list[dict[str, Any]] = [
        {
            "nome": "01_FUNDO",
            "cmd": "gradient.fill.create",
            "params": {"from": [540, 0], "to": [540, H], "style": "linear", "stops": rota["gradiente"], "dither": True},
        },
        {
            "nome": "02_LUZ-SOMBRA",
            "cmd": "file.placeEmbedded",
            "params": {"path": str(luz_png), "scale": 100.0, "fit": False, "smartObject": True, "center": [540, 960]},
        },
    ]

    planos = _selecionar_ativos_planos(proj, selecao)
    posicoes_luz: list[dict[str, Any]] = []
    if planos:
        for nome_cam, ativo, centro_vis, max_w_vis, max_h_vis in _configs_plano_por_estrutura(estrutura, planos):
            arq = Path(ativo["arquivo"])
            if not arq.is_absolute():
                arq = proj / arq
            if arq.is_file():
                m = _metricas_visuais(arq, max_w_vis, max_h_vis, centro_vis)
                m["nome_cam"] = nome_cam
                m["arq"] = arq
                posicoes_luz.append(m)
                camadas.append(
                    {
                        "nome": nome_cam,
                        "cmd": "file.placeEmbedded",
                        "params": {"path": str(arq), "scale": m["scale_pct"], "fit": False, "smartObject": True, "center": m["center_place"]},
                    }
                )
    if posicoes_luz:
        _gerar_luz_sombra_rota(luz_png, rota, posicoes_luz)
        visib = _calcular_visibilidade_produtos(posicoes_luz)
        simetria = _calcular_simetria_grupo(posicoes_luz, W)
    else:
        visib = {}
        simetria = {}

    tmp_img = Image.new("RGB", (W, H))
    tmp_draw = ImageDraw.Draw(tmp_img)
    f_tit = ImageFont.truetype(C._fonte_path("r"), 44)
    linhas_tit = _quebrar_titulo_sem_orfa(tmp_draw, copy_piloto["headline"], f_tit, 888)[:2]
    align_tit = "center" if estrutura == "editorial-minimalista" else "left"
    x_tit = 540 if align_tit == "center" else 96
    y_tit_base = 885
    pos_texto: list[dict[str, Any]] = []
    palavra_destaque = next(
        (p for p in ["IMPLANTE À PRÓTESE", "PRECISÃO", "PERFORMANCE", "MARGEM PROGRESSIVA", "CADA CONEXÃO", "CADA INTERFACE", "SEU CONSULTÓRIO"] if p in copy_piloto["headline"]),
        "",
    )
    for idx_l, linha_t in enumerate(linhas_tit):
        nome_cam_tit = f"04_TITULO-{idx_l + 1}" if idx_l > 0 else "04_TITULO"
        camadas.append(
            {
                "nome": nome_cam_tit,
                "cmd": "type.create",
                "props": {"name": nome_cam_tit},
                "params": {
                    "x": x_tit,
                    "y": y_tit_base + idx_l * 54,
                    "text": linha_t,
                    "font": "Roboto",
                    "weight": rota["titulo_peso"],
                    "size": 44,
                    "color": "#FFFFFF",
                    "align": align_tit,
                },
            }
        )
        if palavra_destaque and palavra_destaque in linha_t:
            ini = linha_t.index(palavra_destaque)
            fim = ini + len(palavra_destaque)
            pos_texto.append(
                {
                    "camada": nome_cam_tit,
                    "runs": [
                        {"range": [0, len(linha_t)], "weight": rota["titulo_peso"], "color": "#FFFFFF"},
                        {"range": [ini, fim], "weight": 900, "color": "#D9BC6E"},
                    ],
                }
            )
    y_sub = y_tit_base + len(linhas_tit) * 54 + 10
    camadas.append(
        {
            "nome": "05_SUBTITULO",
            "cmd": "type.create",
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

    camadas.extend(
        [
            {"nome": "07_CTA-PILULA", "cmd": "shape.create", "params": {"kind": "rect", "rect": [265, 1576, 550, 78], "fill": "#D9BC6E", "radii": 39}},
            {"nome": "05_CTA-TEXTO", "cmd": "type.create", "params": {"x": 540, "y": 1625, "text": copy_piloto["cta"][:24], "font": "Roboto", "weight": 800, "size": 29, "color": "#0B1B3A", "align": "center"}},
            {"nome": "07_FILETE-TOPO", "cmd": "shape.create", "params": {"kind": "rect", "rect": [0, 0, W, 9], "fill": "#C9A655"}},
            {"nome": "07_FILETE", "cmd": "shape.create", "params": {"kind": "rect", "rect": [0, H - 19, W, 19], "fill": "#C9A655"}},
            {"nome": "08_LEGAL-DATA", "cmd": "type.create", "params": {"x": 540, "y": 1825, "text": validade, "font": "JetBrains Mono", "weight": 400, "size": 16, "color": "#94A3B8", "align": "center"}},
            {"nome": "08_LEGAL-COPYRIGHT", "cmd": "type.create", "params": {"x": 540, "y": 1855, "text": legal, "font": "Roboto", "weight": 400, "size": 16, "color": "#94A3B8", "align": "center"}},
        ]
    )

    return {
        "documento": {"width": W, "height": H, "name": rota["id"], "background": "transparent"},
        "rota": rota,
        "piloto": piloto,
        "visibilidade_produtos_pct": visib,
        "simetria_grupo_heroi": simetria,
        "camadas": camadas,
        "pos_texto": pos_texto,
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


def main() -> int:
    if len(sys.argv) < 2:
        print("Uso: 2026-12-05_gerar-previa-conceito.py <pasta-do-projeto>", file=sys.stderr)
        return 2

    proj = C.garantir_scaffold(sys.argv[1])
    data = C.resolver_data_projeto(proj)
    montar = SCRIPT_DIR / "2026-12-04_montar-psd.py"
    briefing = json.loads((proj / "00-briefing" / "briefing.json").read_text(encoding="utf-8"))
    selecao = json.loads((proj / "01-selecao-ativos" / "selecao-produtos.json").read_text(encoding="utf-8"))

    conceito_dir = proj / "02-conceito"
    piloto = _eleger_oferta_piloto(briefing)
    planta_png = conceito_dir / f"{data}_piloto-arquitetura.png"
    _gerar_arquitetura_piloto(proj, data, piloto, planta_png)

    rotas_png = []
    specs_geradas = {}
    visib_resumo = {}
    for rota in ROTAS_BASE:
        rid = rota["id"]
        luz_png = conceito_dir / f"luz_sombra_{rid}.png"
        spec = _construir_spec_rota(proj, rota, briefing, selecao, piloto, luz_png)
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

    comp_png = conceito_dir / f"{data}_rotas-comparativo.png"
    _renderizar_comparativo(rotas_png, comp_png)

    rota_esc_p = conceito_dir / "rota-escolhida.json"
    if not rota_esc_p.is_file():
        rota_esc = {
            "esquema": "legoloop-conexao-artes/conceito/v2",
            "status": "aguardando_h2",
            "rota_recomendada": "rota-C",
            "rota_aprovada": None,
            "gradiente_aprovado": ROTAS_BASE[2]["gradiente"],
            "specs_rotas": specs_geradas,
            "comparativo_png": str(comp_png.relative_to(proj)),
            "ajustes_h2": [],
        }
        rota_esc_p.write_text(json.dumps(rota_esc, ensure_ascii=False, indent=2), encoding="utf-8")

    C.rodar_leia_me(proj, data)
    C.atualizar_memoria(
        proj,
        "n03_conceito",
        "aguardando_h2",
        "Escolher a rota em 02-conceito/rota-escolhida.json (Stop-Gate H2) usando os ativos já selecionados e avançar para n04_arte_final.",
        artefatos={"comparativo_rotas": str(comp_png.relative_to(proj)), "rota_escolhida": "02-conceito/rota-escolhida.json"},
    )
    print(json.dumps({"ok": True, "comparativo": str(comp_png), "rotas": list(specs_geradas.keys())}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
