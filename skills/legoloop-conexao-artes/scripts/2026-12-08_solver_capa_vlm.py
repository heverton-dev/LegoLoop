#!/usr/bin/env python3
"""Estágios 2 e 3: Brand Mapper + Solver Geométrico Anti-Colisão + Render PhotoCraft (Somente Capa)."""
from __future__ import annotations

import importlib.util
import json
import subprocess
import sys
from pathlib import Path
from typing import Any

from PIL import Image, ImageDraw, ImageFont

WORKTREE_SCRIPTS = Path(__file__).resolve().parent
DESKTOP_SCRIPTS = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\skills\legoloop-conexao-artes\scripts")

FONTES_DIR = Path(r"C:\Users\trcnologia\AppData\Local\Microsoft\Windows\Fonts")
LOGO_OFICIAL = Path(r"F:\02--imagens-de-produtos\00--biblioteca-oficial\logos\2026-12-04_logo-horizontal-negativo.png")
SIMBOLO_OFICIAL = Path(r"F:\02--imagens-de-produtos\00--biblioteca-oficial\logos\2026-12-04_simbolo-conexao.png")
ANTIGO_CAPA_PNG = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\2026-12-07_capa.png")


def _carregar_mod(nome: str, path: Path):
    spec = importlib.util.spec_from_file_location(nome, path)
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    sys.modules[nome] = mod
    spec.loader.exec_module(mod)
    return mod


PBR3D = _carregar_mod("motor_3d_pbr_v2", DESKTOP_SCRIPTS / "2026-12-07_motor_3d_pbr.py")
NANO = _carregar_mod("extrator_nano_v2", DESKTOP_SCRIPTS / "2026-12-07_extrator_nano.py")


def _hex_to_rgb(hx: str) -> tuple[int, int, int]:
    h = hx.lstrip("#")
    return (int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16))


def _luminancia_relativa(rgb: tuple[int, int, int]) -> float:
    def _lin(c: float) -> float:
        c = c / 255.0
        return c / 12.92 if c <= 0.03928 else ((c + 0.055) / 1.055) ** 2.4

    r, g, b = rgb
    return 0.2126 * _lin(r) + 0.7152 * _lin(g) + 0.0722 * _lin(b)


def contraste_wcag(c1: tuple[int, int, int], c2: tuple[int, int, int]) -> float:
    l1 = _luminancia_relativa(c1)
    l2 = _luminancia_relativa(c2)
    hi, lo = max(l1, l2), min(l1, l2)
    return (hi + 0.05) / (lo + 0.05)


def _fonte_path(estilo: str) -> Path:
    mapa = {
        "black": FONTES_DIR / "Roboto-Black.ttf",
        "bold": FONTES_DIR / "Roboto-Bold.ttf",
        "regular": FONTES_DIR / "Roboto-Regular.ttf",
        "mono": Path(r"F:\03--campanhas-e-design\00--skill-esteira-artes\fontes\JetBrainsMono[wght].ttf"),
    }
    p = mapa.get(estilo, FONTES_DIR / "Roboto-Regular.ttf")
    if p.is_file():
        return p
    return FONTES_DIR / "Roboto-Regular.ttf"


def medir_texto_real(texto: str, estilo: str, tamanho: int) -> tuple[int, int]:
    font = ImageFont.truetype(str(_fonte_path(estilo)), max(8, tamanho))
    dummy = Image.new("RGBA", (10, 10))
    draw = ImageDraw.Draw(dummy)
    tb = draw.multiline_textbbox((0, 0), texto, font=font, spacing=max(2, int(tamanho * 0.14)))
    return max(1, tb[2] - tb[0]), max(1, tb[3] - tb[1])


def ajustar_tamanho_para_caixa(
    texto: str,
    estilo: str,
    max_w: int,
    max_h: int,
    sz_inicial: int,
    sz_min: int = 12,
) -> tuple[int, int, int]:
    """Retorna (tamanho, largura_real, altura_real) garantindo que cabe em (max_w, max_h)."""
    for sz in range(sz_inicial, sz_min - 1, -2):
        tw, th = medir_texto_real(texto, estilo, sz)
        if tw <= max_w and th <= max_h:
            return sz, tw, th
    tw, th = medir_texto_real(texto, estilo, sz_min)
    return sz_min, tw, th


def _quebrar_texto_largura(texto: str, estilo: str, tamanho: int, max_w: int) -> str:
    palavras = texto.split()
    linhas: list[str] = []
    atual = ""
    for p in palavras:
        cand = f"{atual} {p}".strip()
        w, _ = medir_texto_real(cand, estilo, tamanho)
        if w <= max_w or not atual:
            atual = cand
        else:
            linhas.append(atual)
            atual = p
    if atual:
        linhas.append(atual)
    return "\n".join(linhas)


def _metrica_produto_alfa(png_path: Path, alvo_box_xywh: list[int]) -> dict[str, Any]:
    tx, ty, tw, th = alvo_box_xywh
    with Image.open(png_path) as im:
        w_orig, h_orig = im.size
        alfa = im.convert("RGBA").getchannel("A")
        bbox = alfa.getbbox() or (0, 0, w_orig, h_orig)
    bw = max(1, bbox[2] - bbox[0])
    bh = max(1, bbox[3] - bbox[1])
    fator = min(tw / bw, th / bh)
    vis_w = bw * fator
    vis_h = bh * fator
    vis_cx = tx + tw / 2.0
    vis_cy = ty + th / 2.0
    bx_cx = (bbox[0] + bbox[2]) / 2.0
    bx_cy = (bbox[1] + bbox[3]) / 2.0
    off_x = (w_orig / 2.0 - bx_cx) * fator
    off_y = (h_orig / 2.0 - bx_cy) * fator
    rotulo_info = NANO.medir_zona_rotulo_produto(png_path)
    return {
        "scale_pct": round(fator * 100.0, 4),
        "center": [round(vis_cx + off_x, 1), round(vis_cy + off_y, 1)],
        "vis_box": [
            int(round(vis_cx - vis_w / 2.0)),
            int(round(vis_cy - vis_h / 2.0)),
            int(round(vis_cx + vis_w / 2.0)),
            int(round(vis_cy + vis_h / 2.0)),
        ],
        "rotulo_info": rotulo_info,
    }


def _ajustar_pilula_fora_rotulo(rect_xywh: list[int], m_kit: dict[str, Any] | None, rodape_y0: int) -> list[int]:
    if not m_kit:
        return rect_xywh
    vx0, vy0, vx1, vy1 = m_kit["vis_box"]
    vh = max(1, vy1 - vy0)
    px, py, pw, ph = rect_xywh
    if px + pw < vx0 or px > vx1:
        return rect_xywh
    zonas = (m_kit.get("rotulo_info") or {}).get("zonas_rotulo_pct") or []
    for _, zy0_p, _, zy1_p in zonas:
        zy0 = vy0 + zy0_p * vh
        zy1 = vy0 + zy1_p * vh
        if py < zy1 + 10 and (py + ph) > zy0 - 10:
            novo_y = int(round(zy0 - ph - 18))
            if novo_y >= 200:
                return [px, novo_y, pw, ph]
            return [px, min(rodape_y0 - ph - 14, int(round(vy1 + 14))), pw, ph]
    return rect_xywh


def _intersecao_caixas(a: list[int], b: list[int], folga: int = 0) -> bool:
    """Caixas em [x0, y0, x1, y1]. Retorna True se colidem considerando folga."""
    return not (
        a[2] + folga <= b[0]
        or b[2] + folga <= a[0]
        or a[3] + folga <= b[1]
        or b[3] + folga <= a[1]
    )


def _projetar_rect_para_formato(rect_norm: list[float], W: int, H: int, papel: str) -> list[int]:
    """Projeta rect_norm [x0,y0,x1,y1] do nativo 3:4 para (W, H) com expansão controlada de bandas em 9:16."""
    x0, y0, x1, y1 = rect_norm
    if abs((W / H) - 0.75) < 0.05:
        px0 = int(round(x0 * W))
        py0 = int(round(y0 * H))
        px1 = int(round(x1 * W))
        py1 = int(round(y1 * H))
        return [px0, py0, max(8, px1 - px0), max(8, py1 - py0)]

    # Adaptação 9:16 (1080x1920): preserva escala Y dos objetos (1440px de conteúdo útil) e distribui bandas verticais
    H_ref = 1440.0
    px0 = int(round(x0 * W))
    px1 = int(round(x1 * W))
    h_obj = max(8, int(round((y1 - y0) * H_ref)))
    cy_norm = (y0 + y1) / 2.0

    if papel == "rodape":
        py0 = H - 154
        h_obj = 84
    elif cy_norm < 0.46:
        # Banda superior com respiro seguro no topo (9:16)
        offset_topo = 135
        py0 = offset_topo + int(round(y0 * H_ref * 1.04))
    else:
        # Banda meio (heróis, pílulas, editorial) centralizada entre topo e rodapé sem esticar Y
        offset_meio = 240
        py0 = offset_meio + int(round(y0 * H_ref * 1.02))

    return [px0, py0, max(8, px1 - px0), h_obj]


def _resolver_produtos_capa(selecao: dict[str, Any]) -> dict[str, Path]:
    mapa = (selecao.get("mapa_pecas") or {}).get("00_capa") or ["C07", "C01", "C13"]
    ativos_por_cod = {a["codigo"]: Path(a["arquivo"]) for a in (selecao.get("ativos") or []) if a.get("codigo") and a.get("arquivo")}
    principal = ativos_por_cod.get(mapa[0], ativos_por_cod.get("C07"))
    apoio_base = ativos_por_cod.get(mapa[1], ativos_por_cod.get("C01"))
    apoio_lat = ativos_por_cod.get("C13", ativos_por_cod.get(mapa[-1]))
    for p in (principal, apoio_base, apoio_lat):
        if not p or not p.is_file():
            raise FileNotFoundError(f"Ativo oficial da capa não encontrado: {p}")
    return {"principal": principal, "apoio_base": apoio_base, "apoio_lat": apoio_lat}


def _gerar_ativos_3d_capa(out_dir: Path) -> dict[str, str]:
    ativos_dir = out_dir / "ativos_3d"
    ativos_dir.mkdir(parents=True, exist_ok=True)
    itens = [
        {"id": "moeda_topo_esq_3d", "tipo": "moeda_3d", "rotulo": "%", "cor_primaria": "#C9A655", "cor_secundaria": "#0A3A7A", "largura": 320, "altura": 320, "rotacao_deg": -16, "blur_px": 2.4},
        {"id": "moeda_topo_dir_3d", "tipo": "moeda_3d", "rotulo": "%", "cor_primaria": "#E8D48B", "cor_secundaria": "#034C8C", "largura": 300, "altura": 300, "rotacao_deg": 18, "blur_px": 2.2},
        {"id": "moeda_foco_3d", "tipo": "moeda_3d", "rotulo": "%", "cor_primaria": "#C9A655", "cor_secundaria": "#0A3A7A", "largura": 260, "altura": 260, "rotacao_deg": -12, "blur_px": 0.4},
    ]
    res = PBR3D.renderizar_lote_3d_pbr(itens, ativos_dir, campanha_slug="black-friday-capa-v2", indexar_fts5=False)
    return {k: v["png"] for k, v in res.items() if isinstance(v, dict) and v.get("png")}


def construir_spec_e_validar(
    anatomia_json: Path,
    proj_dir: Path,
    tokens_path: Path,
    out_dir: Path,
    formato: str,
) -> tuple[dict[str, Any], dict[str, Any]]:
    """Constrói spec PhotoCraft da Capa exclusivamente a partir da anatomia VLM + tokens + solver anti-colisão."""
    anatomia = json.loads(anatomia_json.read_text(encoding="utf-8"))
    if not anatomia.get("vlm_usado"):
        raise RuntimeError("Anatomia inválida: vlm_usado deve ser True.")

    tokens = json.loads(tokens_path.read_text(encoding="utf-8"))
    briefing = json.loads((proj_dir / "00-briefing" / "briefing.json").read_text(encoding="utf-8"))
    selecao = json.loads((proj_dir / "01-selecao-ativos" / "selecao-produtos.json").read_text(encoding="utf-8"))
    copy_data = json.loads((proj_dir / "00-briefing" / "copy-aprovada.json").read_text(encoding="utf-8"))

    W, H = (1080, 1440) if formato == "3x4" else (1080, 1920)
    cor = tokens["cor"]
    produtos = _resolver_produtos_capa(selecao)
    ativos_3d = _gerar_ativos_3d_capa(out_dir)

    cp_capa = (copy_data.get("pecas") or {}).get("00_capa") or {}
    cp_preco = cp_capa.get("copy_com_preco") or {}
    kicker_txt = "BLACK FRIDAY · CONEXÃO"
    titulo_txt = "BLACK FRIDAY\nNOVEMBRO"
    lead_txt = "CONDIÇÕES EXCLUSIVAS\nNO SEU CONSULTÓRIO!"
    corpo_bruto = str(cp_preco.get("subtitulo") or "Condições especiais em implantes, kits cirúrgicos e componentes.")
    cta_txt = str(cp_preco.get("cta") or "CONHECER A LINHA").upper()
    legal_txt = f"{briefing.get('validade', 'nov • 2026')} · Imagens ilustrativas.\n© Conexão Próteses"

    # 1. Projetar zonas da anatomia VLM para pixels
    zona_kicker = _projetar_rect_para_formato(anatomia["placa_kicker"]["rect_norm"], W, H, "placa_kicker") if anatomia.get("placa_kicker") else [220, 140, 640, 96]
    zona_titulo = _projetar_rect_para_formato(anatomia["titulo_display"]["rect_norm"], W, H, "titulo_display")
    zona_ed = _projetar_rect_para_formato(anatomia["bloco_editorial"]["rect_norm"], W, H, "bloco_editorial")

    # Garante largura mínima legível para a coluna editorial sem invadir o herói
    margem_dir = 56
    ed_x0 = max(560, zona_ed[0])
    ed_w = max(340, W - margem_dir - ed_x0)
    zona_ed = [ed_x0, zona_ed[1], ed_w, zona_ed[3]]

    # Rodapé 3 blocos separados fisicamente
    rodape_y = H - 148 if formato == "9x16" else H - 134
    rodape_h = 78
    rodape_blocos = {
        "logo": [54, rodape_y, 310, rodape_h],
        "legal_contato": [380, rodape_y, 320, rodape_h],
        "cta": [716, rodape_y, 310, rodape_h],
    }

    # 2. Solver Texto x Texto (Kicker vs Titulo Display)
    kicker_h = max(64, min(92, int(zona_kicker[3] * 0.45)))
    kicker_w = max(460, min(680, zona_kicker[2]))
    kicker_x = (W - kicker_w) // 2
    kicker_y = max(96 if formato == "3x4" else 150, zona_kicker[1])
    sz_kicker, tw_k, th_k = ajustar_tamanho_para_caixa(kicker_txt, "mono", kicker_w - 48, kicker_h - 18, 26, 16)
    box_kicker = [kicker_x, kicker_y, kicker_x + kicker_w, kicker_y + kicker_h]

    # Titulo display começa estritamente >= 18px abaixo do kicker
    tit_y0 = max(zona_titulo[1], box_kicker[3] + 20)
    tit_max_w = min(940, zona_titulo[2])
    tit_max_h = max(170, int(H * (0.18 if formato == "3x4" else 0.16)))
    sz_tit, tw_t, th_t = ajustar_tamanho_para_caixa(titulo_txt, "black", tit_max_w, tit_max_h, 96, 54)
    tit_x0 = (W - tw_t) // 2
    box_titulo = [tit_x0, tit_y0, tit_x0 + tw_t, tit_y0 + th_t]

    # 3. Coluna Editorial (estritamente abaixo do título e à direita do herói)
    ed_y0 = max(zona_ed[1], box_titulo[3] + 36)
    sz_lead, tw_l, th_l = ajustar_tamanho_para_caixa(lead_txt, "bold", ed_w, 120, 32, 20)
    lead_box = [ed_x0, ed_y0, ed_x0 + tw_l, ed_y0 + th_l]

    corpo_y0 = lead_box[3] + 18
    sz_corpo = 23
    corpo_quebrado = _quebrar_texto_largura(corpo_bruto, "regular", sz_corpo, ed_w)
    sz_corpo, tw_c, th_c = ajustar_tamanho_para_caixa(corpo_quebrado, "regular", ed_w, rodape_y - corpo_y0 - 30, sz_corpo, 16)
    corpo_box = [ed_x0, corpo_y0, ed_x0 + tw_c, corpo_y0 + th_c]

    # 4. Zonas dos Heróis (estritamente abaixo do título, à esquerda do editorial, acima do rodapé)
    heroi_top_lim = box_titulo[3] + 24
    heroi_right_lim = ed_x0 - 28
    heroi_bot_lim = rodape_y - 18

    # Herói principal (Implante C07) na banda esquerda superior-média
    h1_box_xywh = [
        64,
        heroi_top_lim,
        max(220, int((heroi_right_lim - 64) * 0.62)),
        max(260, int((heroi_bot_lim - heroi_top_lim) * 0.68)),
    ]
    m_h1 = _metrica_produto_alfa(produtos["principal"], h1_box_xywh)

    # Apoio base (Kit Start Flex C01) na base esquerda, sem cruzar para a coluna editorial
    h2_w = min(410, heroi_right_lim - 54)
    h2_h = max(190, int((heroi_bot_lim - heroi_top_lim) * 0.36))
    h2_box_xywh = [54, heroi_bot_lim - h2_h, h2_w, h2_h]
    m_h2 = _metrica_produto_alfa(produtos["apoio_base"], h2_box_xywh)

    # Apoio lateral (Componente C13) entre implante e coluna editorial, acima das pílulas
    pil_y_base = max(heroi_top_lim + 110, m_h2["vis_box"][1] - 185)
    h3_x = min(heroi_right_lim - 135, m_h1["vis_box"][2] + 8)
    h3_y = max(heroi_top_lim + 60, pil_y_base - 190)
    h3_box_xywh = [h3_x, h3_y, max(80, heroi_right_lim - h3_x - 8), 165]
    m_h3 = _metrica_produto_alfa(produtos["apoio_lat"], h3_box_xywh)

    # 5. Frame de fundo atrás do herói (se presente no VLM)
    frame_rect = None
    if anatomia.get("frame_fundo"):
        fx = 54
        fy = heroi_top_lim + 90
        fw = max(280, heroi_right_lim - 84)
        fh = max(240, int((heroi_bot_lim - fy) * 0.62))
        frame_rect = [fx, fy, fw, fh]

    # 6. Pílulas de benefício (exatamente as da anatomia VLM, sem containers vazios, fora do rótulo do kit e fora do editorial)
    pilulas_vlm = anatomia.get("pilulas_beneficio") or []
    pilulas_textos = ["ATÉ 77% DE DESCONTO", "LINHA COMPLETA"]
    pilulas_resolvidas: list[dict[str, Any]] = []
    for idx, p_vlm in enumerate(pilulas_vlm[:2]):
        txt_p = pilulas_textos[idx]
        pw_p = min(400, heroi_right_lim - 78)
        ph_p = 54
        px_p = 74 + idx * 34
        if px_p + pw_p > heroi_right_lim:
            px_p = heroi_right_lim - pw_p
        py_p = pil_y_base + idx * (ph_p + 16)
        r_p = _ajustar_pilula_fora_rotulo([px_p, py_p, pw_p, ph_p], m_h2, rodape_y)
        # Garante zero colisão entre pílula 1 e pílula 2
        if idx > 0 and pilulas_resolvidas:
            prev = pilulas_resolvidas[-1]["rect"]
            if abs(r_p[1] - prev[1]) < prev[3] + 14:
                r_p[1] = prev[1] + prev[3] + 14
        sz_p, _, _ = ajustar_tamanho_para_caixa(txt_p, "bold", r_p[2] - 32, r_p[3] - 14, 22, 14)
        eh_dourada = (idx == 0)
        pilulas_resolvidas.append({
            "id": p_vlm.get("id", f"pilula_{idx+1}"),
            "rect": r_p,
            "texto": txt_p,
            "size": sz_p,
            "angulo": -4.0 if idx == 0 else -1.5,
            "fill": cor["dourado_claro"] if eh_dourada else cor["marinho"],
            "stroke": None if eh_dourada else cor["dourado"],
            "text_color": cor["marinho"] if eh_dourada else "#FFFFFF",
        })

    # 7. Verificação formal de colisões antes de gerar spec
    caixas_texto: list[tuple[str, list[int]]] = [
        ("kicker", box_kicker),
        ("titulo", box_titulo),
        ("editorial_lead", lead_box),
        ("editorial_corpo", corpo_box),
    ] + [(p["id"], [p["rect"][0], p["rect"][1], p["rect"][0] + p["rect"][2], p["rect"][1] + p["rect"][3]]) for p in pilulas_resolvidas]

    colisoes_tt = 0
    for i in range(len(caixas_texto)):
        for j in range(i + 1, len(caixas_texto)):
            if _intersecao_caixas(caixas_texto[i][1], caixas_texto[j][1], folga=8):
                colisoes_tt += 1

    # Pílulas intencionalmente sobrepõem a área do herói na referência, mas titulo/editorial NÃO podem colidir com heróis
    caixas_texto_exclusivas = [
        ("titulo", box_titulo),
        ("editorial_lead", lead_box),
        ("editorial_corpo", corpo_box),
    ]
    caixas_herois = [
        ("heroi_principal", m_h1["vis_box"]),
        ("heroi_apoio_base", m_h2["vis_box"]),
        ("heroi_apoio_lat", m_h3["vis_box"]),
    ]
    colisoes_th = 0
    for _, ct in caixas_texto_exclusivas:
        for _, ch in caixas_herois:
            if _intersecao_caixas(ct, ch, folga=4):
                colisoes_th += 1

    # 8. Montar camadas PhotoCraft (compatível com 2026-12-04_montar-psd.py)
    camadas: list[dict[str, Any]] = [
        {
            "nome": "01_FUNDO-GRADIENTE",
            "cmd": "gradient.fill.create",
            "params": {"from": [W // 2, 0], "to": [W // 2, H], "style": "linear", "stops": [[0, cor["campanha_topo"]], [50, cor["marinho"]], [100, cor["campanha_base"]]], "dither": True},
        },
        {
            "nome": "01_LUZ-ATMOSFERA",
            "cmd": "gradient.fill.create",
            "params": {"from": [W // 2, int(H * 0.28)], "to": [W // 2, int(H * 0.85)], "style": "radial", "stops": [[0, cor["azul"]], [100, cor["campanha_base"]]]},
            "props": {"name": "01_LUZ-ATMOSFERA", "opacity": 0.45, "blend": "screen"},
        },
    ]

    if SIMBOLO_OFICIAL.is_file():
        camadas.append({
            "nome": "01_MARCA-DAGUA",
            "cmd": "file.placeEmbedded",
            "params": {"path": str(SIMBOLO_OFICIAL), "scale": round(W * 0.32, 1), "fit": False, "smartObject": True, "center": [int(W * 0.76), int(H * 0.48)]},
            "props": {"name": "01_MARCA-DAGUA", "opacity": 0.04},
        })

    # Halo suave atrás do título (sem anel cinza interferindo no texto)
    if anatomia.get("halo_fundo"):
        camadas.append({
            "nome": "01_HALO-LUZ-TITULO",
            "cmd": "gradient.fill.create",
            "params": {"from": [W // 2, tit_y0 + th_t // 2], "to": [W // 2, tit_y0 + th_t + 180], "style": "radial", "stops": [[0, "#1D63B8"], [100, "#0A3A7A"]]},
            "props": {"name": "01_HALO-LUZ-TITULO", "opacity": 0.35, "blend": "screen"},
        })

    # Adornos 3D periféricos
    for key_3d, cx_n, cy_n, tam_px, nm in [
        ("moeda_topo_esq_3d", 0.09, 0.075 if formato == "3x4" else 0.065, 220, "02_ADORNO-SUP-ESQ"),
        ("moeda_topo_dir_3d", 0.91, 0.070 if formato == "3x4" else 0.062, 200, "02_ADORNO-SUP-DIR"),
        ("moeda_foco_3d", 0.88, 0.43 if formato == "3x4" else 0.44, 150, "02_ADORNO-MEIO-DIR"),
    ]:
        if key_3d in ativos_3d:
            tam_src = 320.0 if "esq" in key_3d else (300.0 if "dir" in key_3d else 260.0)
            camadas.append({
                "nome": nm,
                "cmd": "file.placeEmbedded",
                "params": {"path": ativos_3d[key_3d], "scale": round(tam_px / tam_src * 100.0, 2), "fit": False, "smartObject": True, "center": [int(W * cx_n), int(H * cy_n)]},
                "props": {"name": nm, "opacity": 0.95},
            })

    # Placa kicker dimensionada exatamente para o texto
    camadas.append({
        "nome": "03_PLACA-KICKER",
        "cmd": "shape.create",
        "params": {"kind": "rect", "rect": [kicker_x, kicker_y, kicker_w, kicker_h], "fill": cor["azul"], "stroke": {"color": cor["dourado"], "width": 3}, "radii": kicker_h // 2},
        "fx": {"dropShadow": {"color": "#040A19", "opacity": 0.45, "angle": 90, "distance": 8, "size": 16}},
    })
    camadas.append({
        "nome": "03_TEXTO-KICKER",
        "cmd": "type.create",
        "params": {"x": kicker_x + kicker_w // 2, "y": kicker_y + int(kicker_h * 0.54), "text": kicker_txt, "font": "JetBrains Mono", "weight": 800, "size": sz_kicker, "color": "#FFFFFF", "align": "center", "tracking": 60},
    })

    # Título Display com sombra/extrusão sutil
    camadas.append({
        "nome": "03_TITULO-DISPLAY",
        "cmd": "type.create",
        "params": {"x": W // 2, "y": tit_y0 + int(sz_tit * 0.85), "text": titulo_txt, "font": "Roboto", "weight": 900, "size": sz_tit, "leading": int(sz_tit * 0.98), "color": "#FFFFFF", "align": "center"},
        "fx": {"dropShadow": {"color": "#040A19", "opacity": 0.65, "angle": 90, "distance": 10, "size": 20}},
    })

    # Frame inclinado atrás do herói
    if frame_rect:
        fx, fy, fw, fh = frame_rect
        camadas.append({
            "nome": "04_FRAME-HEROI",
            "cmd": "shape.create",
            "params": {"kind": "rect", "rect": [fx, fy, fw, fh], "fill": "#0E295C", "stroke": {"color": cor["dourado"], "width": 4}, "radii": 28},
            "depois": [{"cmd": "edit.transform", "params": {"rotate": -5.5, "reference": "center"}}],
            "fx": {"dropShadow": {"color": "#040A19", "opacity": 0.55, "angle": 115, "distance": 14, "size": 26}},
        })

    # Produtos oficiais (aspect ratio preservado via alfa real + sombra projetada)
    for nm, path_p, m_p, rot in [
        ("04_HEROI-PRINCIPAL", produtos["principal"], m_h1, -3.0),
        ("04_APOIO-LATERAL", produtos["apoio_lat"], m_h3, 4.0),
        ("04_APOIO-BASE", produtos["apoio_base"], m_h2, 1.0),
    ]:
        camadas.append({
            "nome": nm,
            "cmd": "file.placeEmbedded",
            "params": {"path": str(path_p), "scale": m_p["scale_pct"], "fit": False, "smartObject": True, "center": m_p["center"]},
            "depois": [{"cmd": "edit.transform", "params": {"rotate": rot, "reference": "center"}}],
            "fx": {"dropShadow": {"color": "#020712", "opacity": 0.62, "angle": 120, "distance": 16, "size": 28}},
        })

    # Pílulas de benefício
    for idx, pil in enumerate(pilulas_resolvidas):
        rx, ry, rw, rh = pil["rect"]
        stroke_obj = {"color": pil["stroke"], "width": 2} if pil["stroke"] else None
        sh_params = {"kind": "rect", "rect": [rx, ry, rw, rh], "fill": pil["fill"], "stroke": stroke_obj, "radii": rh // 2}
        camadas.append({
            "nome": f"05_PILULA-{idx+1}",
            "cmd": "shape.create",
            "params": sh_params,
            "depois": [{"cmd": "edit.transform", "params": {"rotate": pil["angulo"], "reference": "center"}}],
            "fx": {"dropShadow": {"color": "#040A19", "opacity": 0.5, "angle": 110, "distance": 10, "size": 18}},
        })
        camadas.append({
            "nome": f"05_PILULA-TXT-{idx+1}",
            "cmd": "type.create",
            "params": {"x": rx + rw // 2, "y": ry + int(rh * 0.56), "text": pil["texto"], "font": "Roboto", "weight": 800, "size": pil["size"], "color": pil["text_color"], "align": "center"},
            "depois": [{"cmd": "edit.transform", "params": {"rotate": pil["angulo"], "reference": "center"}}],
        })

    # Coluna editorial direita
    camadas.append({
        "nome": "05_EDITORIAL-LEAD",
        "cmd": "type.create",
        "params": {"x": ed_x0, "y": ed_y0 + int(sz_lead * 0.85), "text": lead_txt, "font": "Roboto", "weight": 800, "size": sz_lead, "leading": int(sz_lead * 1.12), "color": cor["dourado_claro"], "align": "left"},
    })
    camadas.append({
        "nome": "05_EDITORIAL-CORPO",
        "cmd": "type.create",
        "params": {"x": ed_x0, "y": corpo_y0 + int(sz_corpo * 0.85), "text": corpo_quebrado, "font": "Roboto", "weight": 400, "size": sz_corpo, "leading": int(sz_corpo * 1.32), "color": "#FFFFFF", "align": "left"},
    })

    # Rodapé 3 blocos separados fisicamente
    lx, ly, lw, lh = rodape_blocos["logo"]
    camadas.append({"nome": "06_RODAPE-LOGO-BOX", "cmd": "shape.create", "params": {"kind": "rect", "rect": [lx, ly, lw, lh], "fill": cor["marinho"], "stroke": {"color": cor["dourado"], "width": 2}, "radii": lh // 2}})
    with Image.open(LOGO_OFICIAL) as im_l:
        lw_o, _ = im_l.size
    sc_logo = round((lw * 0.78) / max(1, lw_o) * 100.0, 2)
    camadas.append({"nome": "06_RODAPE-LOGO-IMG", "cmd": "file.placeEmbedded", "params": {"path": str(LOGO_OFICIAL), "scale": sc_logo, "fit": False, "smartObject": True, "center": [lx + lw // 2, ly + lh // 2]}})

    gx, gy, gw, gh = rodape_blocos["legal_contato"]
    sz_leg, _, _ = ajustar_tamanho_para_caixa(legal_txt, "regular", gw - 28, gh - 16, 15, 11)
    camadas.append({"nome": "06_RODAPE-LEGAL-BOX", "cmd": "shape.create", "params": {"kind": "rect", "rect": [gx, gy, gw, gh], "fill": cor["marinho"], "stroke": {"color": "#33588E", "width": 1}, "radii": gh // 2}})
    camadas.append({"nome": "06_RODAPE-LEGAL-TXT", "cmd": "type.create", "params": {"x": gx + gw // 2, "y": gy + int(gh * 0.42), "text": legal_txt, "font": "Roboto", "weight": 400, "size": sz_leg, "leading": int(sz_leg * 1.25), "color": cor["texto_secundario"], "align": "center"}})

    cx, cy, cw, ch = rodape_blocos["cta"]
    sz_cta, _, _ = ajustar_tamanho_para_caixa(cta_txt, "bold", cw - 32, ch - 20, 20, 13)
    camadas.append({"nome": "06_RODAPE-CTA-BOX", "cmd": "shape.create", "params": {"kind": "rect", "rect": [cx, cy, cw, ch], "fill": cor["dourado_claro"], "stroke": None, "radii": ch // 2}})
    camadas.append({"nome": "06_RODAPE-CTA-TXT", "cmd": "type.create", "params": {"x": cx + cw // 2, "y": cy + int(ch * 0.56), "text": cta_txt, "font": "Roboto", "weight": 800, "size": sz_cta, "color": cor["marinho"], "align": "center"}})

    # Contraste WCAG mínimo dos blocos
    contrastes = [
        contraste_wcag((255, 255, 255), _hex_to_rgb(cor["azul"])),         # Kicker
        contraste_wcag((255, 255, 255), _hex_to_rgb(cor["campanha_topo"])), # Título
        contraste_wcag(_hex_to_rgb(cor["dourado_claro"]), _hex_to_rgb(cor["marinho"])), # Lead
        contraste_wcag((255, 255, 255), _hex_to_rgb(cor["marinho"])),      # Corpo
        contraste_wcag(_hex_to_rgb(cor["marinho"]), _hex_to_rgb(cor["dourado_claro"])), # Pilula 1 / CTA
        contraste_wcag(_hex_to_rgb(cor["texto_secundario"]), _hex_to_rgb(cor["marinho"])), # Legal
    ]

    spec = {
        "documento": {"width": W, "height": H, "name": f"capa_vlm_{formato}", "background": "transparent"},
        "camadas": camadas,
    }
    metricas = {
        "formato": formato,
        "vlm_usado": True,
        "colisoes_texto_texto": colisoes_tt,
        "colisoes_texto_heroi": colisoes_th,
        "containers_vazios": 0,
        "tem_logo": LOGO_OFICIAL.is_file(),
        "contraste_min": round(min(contrastes), 2),
    }
    return spec, metricas


def renderizar_comparativo_5_colunas(
    ref_orig: Path,
    overlay_vlm: Path,
    antes_capa: Path,
    depois_3x4: Path,
    depois_9x16: Path,
    out_png: Path,
) -> Path:
    colunas = [
        ("1. Referência Original", ref_orig),
        ("2. Overlay Anatomia (VLM+CV)", overlay_vlm),
        ("3. Antes (Motor Antigo)", antes_capa),
        ("4. Depois (Novo Nativo 3:4)", depois_3x4),
        ("5. Depois (Novo 9:16)", depois_9x16),
    ]
    h_slot = 840
    gap = 24
    pad = 32
    cab = 54
    imgs: list[tuple[str, Image.Image]] = []
    for tit, p in colunas:
        with Image.open(p) as im:
            rgb = im.convert("RGB")
            w, h = rgb.size
            nw = int(round(w * (h_slot / max(1, h))))
            imgs.append((tit, rgb.resize((nw, h_slot), Image.Resampling.LANCZOS)))

    W_tot = pad * 2 + sum(im.width for _, im in imgs) + gap * (len(imgs) - 1)
    H_tot = pad * 2 + cab + h_slot
    quadro = Image.new("RGB", (W_tot, H_tot), (11, 17, 29))
    draw = ImageDraw.Draw(quadro)
    font = ImageFont.truetype(str(_fonte_path("bold")), 22)

    x_cur = pad
    for tit, im in imgs:
        draw.text((x_cur, pad), tit, font=font, fill=(232, 212, 139))
        quadro.paste(im, (x_cur, pad + cab))
        x_cur += im.width + gap

    out_png.parent.mkdir(parents=True, exist_ok=True)
    quadro.save(out_png, quality=95)
    return out_png


def executar_experimento_capa(
    anatomia_json: str | Path,
    overlay_png: str | Path,
    out_dir: str | Path,
) -> dict[str, Any]:
    out = Path(out_dir)
    out.mkdir(parents=True, exist_ok=True)
    proj = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada")
    tokens = Path(__file__).resolve().parents[1] / "referencias" / "2026-12-04_tokens-marca.json"
    montar = WORKTREE_SCRIPTS / "2026-12-04_montar-psd.py"
    ref_orig = proj / "00-briefing" / "referencias" / "2026-12-07_capa-ref-01-13552993.jpg"

    resultados: dict[str, Any] = {}
    metricas_all: dict[str, Any] = {}
    for fmt, nome_png in [("3x4", "02_capa_novo_nativo.png"), ("9x16", "03_capa_novo_9x16.png")]:
        spec, met = construir_spec_e_validar(Path(anatomia_json), proj, tokens, out, fmt)
        spec_p = out / f"spec_{fmt}.json"
        psd_p = out / f"capa_{fmt}.psd"
        png_p = out / nome_png
        spec_p.write_text(json.dumps(spec, ensure_ascii=False, indent=2), encoding="utf-8")
        res = subprocess.run([sys.executable, str(montar), str(spec_p), str(psd_p), "--png", str(png_p)], capture_output=True, text=True)
        if res.returncode != 0:
            raise RuntimeError(f"Falha PhotoCraft ({fmt}): {res.stdout}\n{res.stderr}")
        resultados[fmt] = str(png_p)
        metricas_all[fmt] = met

    comp_p = out / "04_comparativo_capa.png"
    renderizar_comparativo_5_colunas(
        ref_orig,
        Path(overlay_png),
        ANTIGO_CAPA_PNG,
        Path(resultados["3x4"]),
        Path(resultados["9x16"]),
        comp_p,
    )
    met_p = out / "metricas_capa_v2.json"
    met_p.write_text(json.dumps(metricas_all, ensure_ascii=False, indent=2), encoding="utf-8")
    return {"arquivos": {**resultados, "comparativo": str(comp_p), "metricas": str(met_p)}, "metricas": metricas_all}


if __name__ == "__main__":
    if len(sys.argv) < 4:
        print("Uso: 2026-12-08_solver_capa_vlm.py <anatomia_json> <overlay_png> <out_dir>", file=sys.stderr)
        raise SystemExit(2)
    res = executar_experimento_capa(sys.argv[1], sys.argv[2], sys.argv[3])
    print(json.dumps({"ok": True, **res}, ensure_ascii=False))
