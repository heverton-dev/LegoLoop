#!/usr/bin/env python3
"""Compilador Neuro-Simbólico IR + Render PBR 3D + Auditoria Pixel-a-Pixel (Capa v3)."""
from __future__ import annotations

import importlib.util
import json
import math
import subprocess
import sys
from pathlib import Path
from typing import Any

import cv2
import numpy as np
from PIL import Image, ImageChops, ImageDraw, ImageFilter, ImageFont

SCRIPTS_DIR = Path(__file__).resolve().parent
DESKTOP_SCRIPTS = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\skills\legoloop-conexao-artes\scripts")
ANTIGO_CAPA_PNG = Path(
    r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\2026-12-07_capa.png"
)
V2_CAPA_PNG = Path(
    r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-v2\02_capa_novo_nativo.png"
)
V2_ATIVOS_3D_DIR = Path(
    r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-v2\ativos_3d"
)


def _load(nome: str, path: Path):
    spec = importlib.util.spec_from_file_location(nome, path)
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    sys.modules[nome] = mod
    spec.loader.exec_module(mod)
    return mod


COMUM = _load("comum_v3", SCRIPTS_DIR / "2026-12-05_comum.py")
SOLVER_V2 = _load("solver_v2_helpers", SCRIPTS_DIR / "2026-12-08_solver_capa_vlm.py")
NANO = _load("extrator_nano_v3", DESKTOP_SCRIPTS / "2026-12-07_extrator_nano.py")


def _hex_to_rgb(hx: str) -> tuple[int, int, int]:
    h = hx.lstrip("#")
    return (int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16))


def _quebrar_sem_viuvas(texto: str, estilo: str, tamanho: int, max_w: int, min_palavras: int = 3) -> str:
    linhas_raw = SOLVER_V2._quebrar_texto_largura(texto, estilo, tamanho, max_w).splitlines()
    if len(linhas_raw) >= 2 and len(linhas_raw[-1].split()) < min_palavras:
        # Tenta equilibrar movendo palavra da penúltima linha para a última
        for _ in range(min_palavras):
            if len(linhas_raw[-1].split()) >= min_palavras or len(linhas_raw[-2].split()) <= 2:
                break
            pal_pen = linhas_raw[-2].split()
            mov = pal_pen.pop()
            linhas_raw[-2] = " ".join(pal_pen)
            linhas_raw[-1] = f"{mov} {linhas_raw[-1]}".strip()
    return "\n".join(linhas_raw)


def _gerar_camadas_pbr_produto(
    png_path: Path,
    alvo_w: int,
    alvo_h: int,
    rot_deg: float,
    pbr_cfg: dict[str, Any],
    out_dir: Path,
    prefixo: str,
    gerar_sombra_piso: bool = False,
) -> dict[str, Any]:
    """Pré-processa PNG oficial em alta resolução e gera mapas PBR com alfa exato."""
    out_dir.mkdir(parents=True, exist_ok=True)
    with Image.open(png_path) as im:
        rgba = im.convert("RGBA")
        bbox = rgba.getchannel("A").getbbox() or (0, 0, rgba.width, rgba.height)
        crop = rgba.crop(bbox)

    fator = min(alvo_w / max(1, crop.width), alvo_h / max(1, crop.height))
    nw = max(1, int(round(crop.width * fator)))
    nh = max(1, int(round(crop.height * fator)))
    resized = crop.resize((nw, nh), Image.Resampling.LANCZOS)

    pad = 40
    canvas = Image.new("RGBA", (nw + pad * 2, nh + pad * 2), (0, 0, 0, 0))
    canvas.paste(resized, (pad, pad), resized)
    if abs(rot_deg) > 0.1:
        # PIL rotate usa sentido anti-horário positivo; PhotoCraft/CSS usa horário positivo
        canvas = canvas.rotate(-rot_deg, resample=Image.Resampling.BICUBIC, expand=True)

    cw, ch = canvas.size
    alfa = canvas.getchannel("A")
    alfa_np = np.array(alfa, dtype=np.float32) / 255.0

    # 1. PRODUTO-BASE
    base_p = out_dir / f"{prefixo}_PRODUTO-BASE.png"
    canvas.save(base_p)

    # 2. CLIP-CORE-SHADOW (Multiply na face inferior-direita oposta à key light top-left)
    yy, xx = np.mgrid[0:ch, 0:cw].astype(np.float32)
    ang_rad = math.radians(float(pbr_cfg.get("key_light_angle_deg", -42.0)))
    dx_l, dy_l = math.cos(ang_rad), math.sin(ang_rad)
    proj = (xx / max(1, cw) - 0.5) * dx_l + (yy / max(1, ch) - 0.5) * dy_l
    # Lado sombreado (oposto à luz): proj negativo/baixo -> escurece suavemente
    sombra_t = np.clip(0.55 - proj * 0.95, 0.0, 1.0)
    core_r = (255.0 * (1.0 - 0.72 * sombra_t)).astype(np.uint8)
    core_g = (255.0 * (1.0 - 0.65 * sombra_t)).astype(np.uint8)
    core_b = (255.0 * (1.0 - 0.45 * sombra_t)).astype(np.uint8)
    core_a = (alfa_np * 255.0).astype(np.uint8)
    core_img = Image.fromarray(np.stack([core_r, core_g, core_b, core_a], axis=-1), mode="RGBA")
    core_p = out_dir / f"{prefixo}_CLIP-CORE-SHADOW.png"
    core_img.save(core_p)

    # 3. CLIP-RIM-LIGHT (Screen na borda interna superior-esquerda)
    desloc = ImageChops.offset(alfa, 6, 6)
    desloc_arr = np.array(desloc, dtype=np.float32) / 255.0
    desloc_arr[:6, :] = 0.0
    desloc_arr[:, :6] = 0.0
    borda_fria = np.clip(alfa_np - desloc_arr, 0.0, 1.0)
    # Concentra na metade superior-esquerda
    peso_tl = np.clip(1.0 - ((xx / max(1, cw)) * 0.65 + (yy / max(1, ch)) * 0.65), 0.1, 1.0)
    borda_fria = borda_fria * peso_tl
    borda_img = Image.fromarray((borda_fria * 255.0).astype(np.uint8), mode="L").filter(ImageFilter.GaussianBlur(1.4))
    bf_np = np.array(borda_img, dtype=np.float32) / 255.0 * alfa_np

    rim_rgb = _hex_to_rgb(str(pbr_cfg.get("rim_light_color", "#8CC0FF")))
    spec_rgb = _hex_to_rgb(str(pbr_cfg.get("rim_specular_color", "#E8D48B")))
    spec_mask = np.clip((bf_np - 0.35) * 1.8, 0.0, 1.0)
    rr = np.clip(rim_rgb[0] * bf_np + spec_rgb[0] * spec_mask * 0.55, 0, 255).astype(np.uint8)
    rg = np.clip(rim_rgb[1] * bf_np + spec_rgb[1] * spec_mask * 0.55, 0, 255).astype(np.uint8)
    rb = np.clip(rim_rgb[2] * bf_np + spec_rgb[2] * spec_mask * 0.55, 0, 255).astype(np.uint8)
    ra = np.clip(bf_np * 255.0, 0, 255).astype(np.uint8)
    rim_img = Image.fromarray(np.stack([rr, rg, rb, ra], axis=-1), mode="RGBA")
    rim_p = out_dir / f"{prefixo}_CLIP-RIM-LIGHT.png"
    rim_img.save(rim_p)

    # 4. SOMBRA-PISO-CONTATO (opcional para o apoio de base no chão)
    piso_p: Path | None = None
    if gerar_sombra_piso:
        sw, sh = int(cw * 1.18), max(90, int(ch * 0.28))
        piso = Image.new("RGBA", (sw, sh), (0, 0, 0, 0))
        d = ImageDraw.Draw(piso)
        # Penumbra ampla
        d.ellipse([int(sw * 0.06), int(sh * 0.20), int(sw * 0.94), int(sh * 0.88)], fill=(2, 5, 14, 150))
        piso = piso.filter(ImageFilter.GaussianBlur(18))
        # Núcleo de contato denso
        nuc = Image.new("RGBA", (sw, sh), (0, 0, 0, 0))
        dn = ImageDraw.Draw(nuc)
        dn.ellipse([int(sw * 0.14), int(sh * 0.34), int(sw * 0.86), int(sh * 0.68)], fill=(1, 3, 10, 215))
        nuc = nuc.filter(ImageFilter.GaussianBlur(7))
        piso = Image.alpha_composite(piso, nuc)
        piso_p = out_dir / f"{prefixo}_SOMBRA-PISO-CONTATO.png"
        piso.save(piso_p)

    vis_bbox = alfa.getbbox() or (0, 0, cw, ch)
    return {
        "canvas_size": [cw, ch],
        "vis_bbox_local": list(vis_bbox),
        "base": str(base_p),
        "core_shadow": str(core_p),
        "rim_light": str(rim_p),
        "sombra_piso": str(piso_p) if piso_p else None,
    }


def _gerar_orbital_halo_png(diam: int, out_path: Path) -> Path:
    out_path.parent.mkdir(parents=True, exist_ok=True)
    im = Image.new("RGBA", (diam, diam), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    cx, cy = diam // 2, diam // 2
    r_ext = int(diam * 0.43)
    r_int = int(diam * 0.36)
    d.ellipse([cx - r_ext, cy - r_ext, cx + r_ext, cy + r_ext], outline=(42, 117, 211, 145), width=max(8, diam // 38))
    d.ellipse([cx - r_int, cy - r_int, cx + r_int, cy + r_int], outline=(232, 212, 139, 95), width=max(3, diam // 120))
    im = im.filter(ImageFilter.GaussianBlur(max(4, diam // 70)))
    im.save(out_path)
    return out_path


def _gerar_film_grain_png(W: int, H: int, pct: float, out_path: Path) -> Path:
    out_path.parent.mkdir(parents=True, exist_ok=True)
    rng = np.random.default_rng(20261208)
    ruido = rng.normal(128.0, 26.0, size=(H // 2, W // 2)).clip(0, 255).astype(np.uint8)
    alfa_val = int(round(max(2.0, min(12.0, pct)) * 2.55))
    rgba = np.stack([ruido, ruido, ruido, np.full_like(ruido, alfa_val)], axis=-1)
    im = Image.fromarray(rgba, mode="RGBA").resize((W, H), Image.Resampling.BILINEAR)
    im.save(out_path)
    return out_path


def _gerar_sombra_oclusao_pilula_png(rw: int, rh: int, ang_deg: float, out_path: Path) -> Path:
    out_path.parent.mkdir(parents=True, exist_ok=True)
    pad = 44
    im = Image.new("RGBA", (rw + pad * 2, rh + pad * 2), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    d.rounded_rectangle([pad, pad, pad + rw, pad + rh], radius=rh // 2, fill=(2, 5, 14, 175))
    if abs(ang_deg) > 0.1:
        im = im.rotate(-ang_deg, resample=Image.Resampling.BICUBIC, expand=True)
    im = im.filter(ImageFilter.GaussianBlur(12))
    im.save(out_path)
    return out_path


def _gerar_sombra_oclusao_cluster_png(base_png: Path, out_path: Path) -> Path:
    """Sombra projetada atrás/acima do estojo sobre a base do implante."""
    out_path.parent.mkdir(parents=True, exist_ok=True)
    with Image.open(base_png) as im:
        alfa = im.convert("RGBA").getchannel("A")
    w, h = alfa.size
    # Usa a silhueta preta borrada para oclusão suave atrás do estojo
    sombra = Image.new("RGBA", (w, h), (2, 5, 14, 0))
    sombra.putalpha(alfa.point(lambda v: int(v * 0.72)))
    sombra = sombra.filter(ImageFilter.GaussianBlur(14))
    sombra.save(out_path)
    return out_path


def _localizar_ativos_3d() -> dict[str, Path]:
    mapa: dict[str, Path] = {}
    if not V2_ATIVOS_3D_DIR.is_dir():
        return mapa
    for p in V2_ATIVOS_3D_DIR.glob("*.png"):
        nm = p.name
        if "moeda_topo_esq_3d" in nm:
            mapa["moeda_topo_esq_3d"] = p
        elif "moeda_topo_dir_3d" in nm:
            mapa["moeda_topo_dir_3d"] = p
        elif "moeda_foco_3d" in nm:
            mapa["moeda_foco_3d"] = p
    return mapa


def _mover_pilula_fora_rotulo(cx: int, cy: int, pw: int, ph: int, vis_box_kit: list[int], rotulo_info: dict[str, Any], max_y: int) -> int:
    vx0, vy0, vx1, vy1 = vis_box_kit
    vh = max(1, vy1 - vy0)
    zonas = (rotulo_info or {}).get("zonas_rotulo_pct") or []
    for _, zy0_p, _, zy1_p in zonas:
        zy0 = vy0 + zy0_p * vh
        zy1 = vy0 + zy1_p * vh
        if (cy - ph // 2) < zy1 + 12 and (cy + ph // 2) > zy0 - 12:
            # Sobe a pílula acima da zona do rótulo
            return int(round(zy0 - ph // 2 - 16))
    return min(max_y, cy)


def compilar_spec_capa_ir(
    blueprint: dict[str, Any],
    brand: dict[str, Any],
    out_dir: Path,
    formato: str,
) -> tuple[dict[str, Any], dict[str, Any]]:
    """Compila 03_scene_blueprint_capa.ir.json + 02_brand_constitution.ir.json em spec PhotoCraft."""
    W, H = (1080, 1440) if formato == "3x4" else (1080, 1920)
    pbr_dir = out_dir / "pbr_cache" / formato
    pbr_dir.mkdir(parents=True, exist_ok=True)

    bg_sig = brand["background_signature"]
    gold_gov = brand["gold_governance"]
    logo_gov = brand["logo_governance"]
    floors = brand["mobile_typography_floors_1080w"]
    hc = blueprint["hero_cluster_3d"]
    tl = blueprint["typography_layout"]
    ativos = blueprint["ativos_resolvidos"]

    # 1. Rodapé (3 zonas: logo livre sem container, legal/data, CTA)
    ft = tl["footer"]
    rodape_y = int(round(H * float(ft.get("y_top_norm", 0.895))))
    if formato == "9x16":
        rodape_y = H - 186
    else:
        rodape_y = H - 150
    rodape_h = 84
    clearspace = int(logo_gov["clearspace_min_px"])
    logo_path = Path(logo_gov["logo_path"])
    with Image.open(logo_path) as im_l:
        lw_orig, lh_orig = im_l.size
    logo_w = int(round(W * float(ft.get("logo_width_norm", 0.27))))
    logo_scale = round((logo_w / max(1, lw_orig)) * 100.0, 2)
    logo_h = int(round(lh_orig * (logo_w / max(1, lw_orig))))
    logo_cx = max(clearspace + logo_w // 2, int(round(W * float(ft.get("logo_center_norm", [0.19, 0.935])[0]))))
    rodape_cy = rodape_y + rodape_h // 2
    logo_bbox = [logo_cx - logo_w // 2, rodape_cy - logo_h // 2, logo_cx + logo_w // 2, rodape_cy + logo_h // 2]

    cta_w = int(round(W * float(ft.get("cta_width_norm", 0.31))))
    cta_h = 66
    cta_cx = min(W - 44 - cta_w // 2, int(round(W * float(ft.get("cta_center_norm", [0.81, 0.935])[0]))))
    cta_x = cta_cx - cta_w // 2
    cta_y = rodape_cy - cta_h // 2
    cta_txt = str(ft.get("cta_text") or "CONHECER AS CONDIÇÕES").upper()
    cta_sz_alvo = max(int(floors["pill_and_cta_min_px"]), int(ft.get("cta_px_1080w", 21)))
    sz_cta, _, _ = SOLVER_V2.ajustar_tamanho_para_caixa(cta_txt, "bold", cta_w - 30, cta_h - 14, cta_sz_alvo, int(floors["pill_and_cta_min_px"]))
    cta_bbox = [cta_x, cta_y, cta_x + cta_w, cta_y + cta_h]

    legal_txt = f"{floors['validade_text']} • Imagens ilustrativas.\n© Conexão Próteses"
    legal_x0 = logo_bbox[2] + 18
    legal_x1 = cta_x - 18
    legal_cx = (legal_x0 + legal_x1) // 2
    sz_legal, _, _ = SOLVER_V2.ajustar_tamanho_para_caixa(legal_txt, "regular", max(140, legal_x1 - legal_x0), rodape_h, 15, 12)

    # 2. Kicker + H1 Display (com extrusão 3D)
    kk = tl["kicker"]
    kicker_txt = floors["kicker_text"]
    sz_kicker = max(int(floors["kicker_min_px"]), int(kk.get("font_px_1080w", 24)))
    tw_k, th_k = SOLVER_V2.medir_texto_real(kicker_txt, "mono", sz_kicker)
    kicker_w = max(500, tw_k + 88)
    kicker_h = max(58, th_k + 26)
    kicker_x = (W - kicker_w) // 2
    kicker_y = int(round(H * float(kk.get("y_top_norm", 0.068))))
    if formato == "9x16":
        kicker_y = max(140, kicker_y)
    else:
        kicker_y = max(78, kicker_y)
    box_kicker = [kicker_x, kicker_y, kicker_x + kicker_w, kicker_y + kicker_h]

    h1 = tl["h1_display"]
    h1_txt = str(h1.get("text") or "BLACK FRIDAY\nNOVEMBRO")
    h1_sz_min = int(floors["h1_display_min_px"])
    h1_sz_alvo = max(h1_sz_min, int(h1.get("font_px_1080w", 106)))
    sz_h1, tw_h1, th_h1 = SOLVER_V2.ajustar_tamanho_para_caixa(h1_txt, "black", 960, int(H * 0.22), h1_sz_alvo, h1_sz_min)
    h1_y0 = max(box_kicker[3] + 22, int(round(H * float(h1.get("y_top_norm", 0.132)))))
    h1_x0 = (W - tw_h1) // 2
    box_titulo = [h1_x0, h1_y0, h1_x0 + tw_h1, h1_y0 + th_h1]

    # 3. Coluna Editorial Direita (sem viúvas, respeitando pisos mobile)
    ed = tl["editorial_column"]
    ed_x0 = max(568, int(round(W * float(ed.get("x_left_norm", 0.555)))))
    ed_x1 = min(W - 48, int(round(W * float(ed.get("x_right_norm", 0.95)))))
    ed_w = max(340, ed_x1 - ed_x0)
    ed_y0 = max(box_titulo[3] + 46, int(round(H * float(ed.get("y_top_norm", 0.41)))))

    lead_txt = str(ed.get("lead_text") or "CONDIÇÕES EXCLUSIVAS\nNO SEU CONSULTÓRIO!")
    lead_min = int(floors["editorial_lead_min_px"])
    sz_lead, tw_l, th_l = SOLVER_V2.ajustar_tamanho_para_caixa(lead_txt, "bold", ed_w, 160, max(lead_min, int(ed.get("lead_px_1080w", 40))), lead_min)
    lead_box = [ed_x0, ed_y0, ed_x0 + tw_l, ed_y0 + th_l]

    body_raw = str(ed.get("body_text") or "Condições especiais em implantes, kits cirúrgicos e componentes.")
    body_min = int(floors["editorial_body_min_px"])
    sz_body = max(body_min, int(ed.get("body_px_1080w", 27)))
    body_quebrado = _quebrar_sem_viuvas(body_raw, "regular", sz_body, ed_w, int(floors["editorial_min_words_per_line"]))
    sz_body, tw_b, th_b = SOLVER_V2.ajustar_tamanho_para_caixa(body_quebrado, "regular", ed_w, rodape_y - lead_box[3] - 40, sz_body, body_min)
    body_box = [ed_x0, lead_box[3] + 20, ed_x0 + tw_b, lead_box[3] + 20 + th_b]

    # 4. Cluster 3D Coeso dos 3 Produtos (à esquerda da coluna editorial, acima do rodapé)
    heroi_top_lim = box_titulo[3] + 28
    heroi_right_lim = ed_x0 - 24
    heroi_bot_lim = rodape_y - 26
    heroi_h_disp = heroi_bot_lim - heroi_top_lim
    pbr_cfg = hc["pbr_lighting"]
    prods = hc["products"]

    # 4a. Base Anchor (START FLEX) ancorado no piso esquerdo
    pa = prods["base_anchor"]
    pa_w = min(int(W * float(pa.get("width_norm", 0.39))), heroi_right_lim - 44)
    pa_h = max(220, int(heroi_h_disp * 0.42))
    pbr_base = _gerar_camadas_pbr_produto(
        Path(ativos["apoio_base"]["arquivo"]), pa_w, pa_h, float(pa.get("rotation_deg", 1.5)), pbr_cfg, pbr_dir, "base_anchor", gerar_sombra_piso=True
    )
    pa_vb = pbr_base["vis_bbox_local"]
    pa_cw, pa_ch = pbr_base["canvas_size"]
    pa_cx = max(36 + pa_cw // 2, min(heroi_right_lim - pa_cw // 2, int(round(W * float(pa.get("x_center_norm", 0.25))))))
    # Ancora a borda visível inferior em heroi_bot_lim
    pa_cy = heroi_bot_lim - (pa_vb[3] - pa_ch // 2)
    pa_vis_box = [
        pa_cx - pa_cw // 2 + pa_vb[0],
        pa_cy - pa_ch // 2 + pa_vb[1],
        pa_cx - pa_cw // 2 + pa_vb[2],
        pa_cy - pa_ch // 2 + pa_vb[3],
    ]
    rotulo_kit = NANO.medir_zona_rotulo_produto(Path(ativos["apoio_base"]["arquivo"]))

    # 4b. Protagonist Vertical (Implante flex-01) erguendo-se atrás do estojo com 10%-18% de overlap
    pp = prods["protagonist_vertical"]
    overlap_ratio = max(0.10, min(0.18, float(hc.get("overlap_ratio_vertical", 0.14))))
    pp_w = min(int(W * float(pp.get("width_norm", 0.25))), int((heroi_right_lim - 44) * 0.68))
    # Altura estende de heroi_top_lim até penetrar 10..18% abaixo do topo do estojo
    pp_target_bot = pa_vis_box[1] + int(round((pa_vis_box[3] - pa_vis_box[1]) * overlap_ratio))
    pp_h = max(320, min(int(heroi_h_disp * 0.72), pp_target_bot - heroi_top_lim))
    # Em 9:16, permite largura um pouco maior se necessário para manter presença heroica conectada ao estojo
    if formato == "9x16":
        pp_w = max(pp_w, int((heroi_right_lim - 44) * 0.66))
    pbr_pp = _gerar_camadas_pbr_produto(
        Path(ativos["principal"]["arquivo"]), pp_w, pp_h, float(pp.get("rotation_deg", -4.5)), pbr_cfg, pbr_dir, "protagonist"
    )
    pp_vb = pbr_pp["vis_bbox_local"]
    pp_cw, pp_ch = pbr_pp["canvas_size"]
    pp_cx = max(56 + pp_cw // 2, min(heroi_right_lim - 110 - pp_cw // 2, int(round(W * float(pp.get("x_center_norm", 0.24))))))
    # Ancora a BASE visível do implante exatamente dentro do topo traseiro do estojo (garante zero flutuação!)
    pp_cy = pp_target_bot - (pp_vb[3] - pp_ch // 2)
    pp_vis_box = [
        pp_cx - pp_cw // 2 + pp_vb[0],
        pp_cy - pp_ch // 2 + pp_vb[1],
        pp_cx - pp_cw // 2 + pp_vb[2],
        pp_cy - pp_ch // 2 + pp_vb[3],
    ]

    # 4c. Lateral Balance (Ti-Base) no flanco direito do implante
    pl = prods["lateral_balance"]
    pl_w = min(int(W * float(pl.get("width_norm", 0.14))), max(110, heroi_right_lim - pp_vis_box[2] - 6))
    pl_h = max(165, int(heroi_h_disp * 0.28))
    pbr_pl = _gerar_camadas_pbr_produto(
        Path(ativos["apoio_lat"]["arquivo"]), pl_w, pl_h, float(pl.get("rotation_deg", 5.0)), pbr_cfg, pbr_dir, "lateral_balance"
    )
    pl_vb = pbr_pl["vis_bbox_local"]
    pl_cw, pl_ch = pbr_pl["canvas_size"]
    pl_cx = min(heroi_right_lim - (pl_vb[2] - pl_cw // 2) - 4, pp_vis_box[2] + (pl_vb[2] - pl_vb[0]) // 2 - 4)
    pl_cy = pp_vis_box[1] + int(round((pp_vis_box[3] - pp_vis_box[1]) * 0.34))
    pl_vis_box = [
        pl_cx - pl_cw // 2 + pl_vb[0],
        pl_cy - pl_ch // 2 + pl_vb[1],
        pl_cx - pl_cw // 2 + pl_vb[2],
        pl_cy - pl_ch // 2 + pl_vb[3],
    ]

    # Sombra de oclusão atrás do estojo sobre a base do implante
    sombra_oclusao_kit = _gerar_sombra_oclusao_cluster_png(Path(pbr_base["base"]), pbr_dir / "SOMBRA-OCLUSAO-KIT.png")

    # 5. Pílulas de Benefício inclinadas (marinho escuro + borda dourada 2px, sem tapar START FLEX)
    pil_min_px = int(floors["pill_and_cta_min_px"])
    pilulas_spec: list[dict[str, Any]] = []
    for idx, p_bp in enumerate((tl.get("pills") or [])[:2]):
        txt_p = str(p_bp["text"])
        pw_p = min(heroi_right_lim - 56, int(round(W * float(p_bp.get("width_norm", 0.39)))))
        ph_p = max(54, int(p_bp.get("height_px_1080w", 56)))
        ang_p = float(p_bp.get("angle_deg", -8.0 if idx == 0 else -3.5))
        cx_p = max(56 + pw_p // 2, min(heroi_right_lim - pw_p // 2, int(round(W * float(p_bp["center_norm"][0])))))
        cy_p = int(round(H * float(p_bp["center_norm"][1])))
        if idx == 0:
            cy_p = _mover_pilula_fora_rotulo(cx_p, cy_p, pw_p, ph_p, pa_vis_box, rotulo_kit, pa_vis_box[1] - 46)
        else:
            prev_cy = pilulas_spec[-1]["cy"]
            cy_p = max(prev_cy + ph_p + 18, cy_p)
            cy_p = _mover_pilula_fora_rotulo(cx_p, cy_p, pw_p, ph_p, pa_vis_box, rotulo_kit, pa_vis_box[1] + 10)
            if abs(cy_p - prev_cy) < ph_p + 16:
                # Mantém espaçamento mínimo sem invadir rótulo
                pilulas_spec[-1]["cy"] -= (ph_p + 16 - (cy_p - prev_cy))
                pilulas_spec[-1]["rect"][1] = pilulas_spec[-1]["cy"] - pilulas_spec[-1]["rect"][3] // 2
        rx = cx_p - pw_p // 2
        ry = cy_p - ph_p // 2
        sz_p, _, _ = SOLVER_V2.ajustar_tamanho_para_caixa(txt_p, "bold", pw_p - 34, ph_p - 14, max(pil_min_px, int(p_bp.get("font_px_1080w", 22))), pil_min_px)
        sombra_pil = _gerar_sombra_oclusao_pilula_png(pw_p, ph_p, ang_p, pbr_dir / f"SOMBRA-PILULA-{idx+1}.png")
        pilulas_spec.append({
            "id": p_bp.get("id", f"pilula_{idx+1}"),
            "texto": txt_p,
            "rect": [rx, ry, pw_p, ph_p],
            "cx": cx_p,
            "cy": cy_p,
            "angle": ang_p,
            "size": sz_p,
            "text_color": "#F5E4A8" if idx == 0 else "#FFFFFF",
            "sombra_png": str(sombra_pil),
        })

    # 6. Verificação formal de colisões
    caixas_tt = [
        ("kicker", box_kicker),
        ("titulo", box_titulo),
        ("editorial_lead", lead_box),
        ("editorial_body", body_box),
    ] + [(p["id"], [p["rect"][0], p["rect"][1], p["rect"][0] + p["rect"][2], p["rect"][1] + p["rect"][3]]) for p in pilulas_spec]
    colisoes_tt = sum(
        1
        for i in range(len(caixas_tt))
        for j in range(i + 1, len(caixas_tt))
        if SOLVER_V2._intersecao_caixas(caixas_tt[i][1], caixas_tt[j][1], folga=6)
    )
    caixas_th_txt = [("titulo", box_titulo), ("editorial_lead", lead_box), ("editorial_body", body_box)]
    caixas_heroi = [("principal", pp_vis_box), ("base", pa_vis_box), ("lat", pl_vis_box)]
    colisoes_th = sum(
        1
        for _, ct in caixas_th_txt
        for _, ch in caixas_heroi
        if SOLVER_V2._intersecao_caixas(ct, ch, folga=4)
    )

    # 7. Assets de estúdio + Adornos 3D
    halo_cfg = hc.get("orbital_halo") or {}
    halo_png = _gerar_orbital_halo_png(int(round(W * float(halo_cfg.get("radius_norm", 0.24)) * 2.1)), pbr_dir / "orbital_halo.png")
    grain_png = _gerar_film_grain_png(W, H, float(bg_sig["film_grain_pct"]), pbr_dir / "film_grain.png")
    ativos_3d = _localizar_ativos_3d()

    # 8. Montagem das camadas PhotoCraft (de baixo para cima)
    grad_stops = [[int(round(pos * 100)), col] for pos, col in bg_sig["vertical_gradient"]]
    glow = bg_sig["key_atmosphere_glow"]
    ped_glow = hc["studio_pedestal_glow"]
    wm = bg_sig["watermark"]

    camadas: list[dict[str, Any]] = [
        {
            "nome": "01_FUNDO-GRADIENTE",
            "cmd": "gradient.fill.create",
            "params": {"from": [W // 2, 0], "to": [W // 2, H], "style": "linear", "stops": grad_stops, "dither": True},
        },
        {
            "nome": "01_PEDESTAL-GLOW-HEROI",
            "cmd": "gradient.fill.create",
            "params": {
                "from": [int(W * ped_glow["center_norm"][0]), int(H * ped_glow["center_norm"][1])],
                "to": [int(W * ped_glow["center_norm"][0]), int(H * ped_glow["center_norm"][1]) + int(W * ped_glow["radius_norm"])],
                "style": "radial",
                "stops": [[0, ped_glow["color"]], [100, "#080C18"]],
            },
            "props": {"name": "01_PEDESTAL-GLOW-HEROI", "opacity": 0.42, "blend": "screen"},
        },
        {
            "nome": "01_ATMOSFERA-KEY-GLOW",
            "cmd": "gradient.fill.create",
            "params": {"from": [W // 2, int(H * 0.24)], "to": [W // 2, int(H * 0.80)], "style": "radial", "stops": [[0, glow["color"]], [100, "#080C18"]]},
            "props": {"name": "01_ATMOSFERA-KEY-GLOW", "opacity": 0.20, "blend": "screen"},
        },
    ]

    if Path(wm["path"]).is_file():
        camadas.append({
            "nome": "01_MARCA-DAGUA",
            "cmd": "file.placeEmbedded",
            "params": {"path": wm["path"], "scale": round(W * 0.34, 1), "fit": False, "smartObject": True, "center": [int(W * 0.77), int(H * 0.49)]},
            "depois": [{"cmd": "edit.transform", "params": {"rotate": float(wm["rotacao_graus"]), "reference": "center"}}],
            "props": {"name": "01_MARCA-DAGUA", "opacity": float(wm["opacidade"])},
        })

    if halo_cfg.get("present", True):
        hc_xy = [int(round(W * halo_cfg.get("center_norm", [0.5, 0.23])[0])), h1_y0 + th_h1 // 2]
        camadas.append({
            "nome": "01_HALO-ORBITAL-3D",
            "cmd": "file.placeEmbedded",
            "params": {"path": str(halo_png), "scale": 100.0, "fit": False, "smartObject": True, "center": hc_xy},
            "props": {"name": "01_HALO-ORBITAL-3D", "opacity": 0.24, "blend": "screen"},
        })

    camadas.append({
        "nome": "01_FILM-GRAIN",
        "cmd": "file.placeEmbedded",
        "params": {"path": str(grain_png), "scale": 100.0, "fit": False, "smartObject": True, "center": [W // 2, H // 2]},
        "props": {"name": "01_FILM-GRAIN", "opacity": 0.65, "blend": "overlay"},
    })

    # Adornos periféricos 3D PBR
    for orn in blueprint.get("peripheral_ornaments") or []:
        ak = str(orn.get("asset_key", ""))
        if ak not in ativos_3d:
            continue
        p_3d = ativos_3d[ak]
        with Image.open(p_3d) as im_3d:
            w3d = im_3d.width
        tam_px = int(round(W * float(orn.get("size_norm", 0.16))))
        cx_3d = int(round(W * float(orn["center_norm"][0])))
        cy_3d = int(round(H * float(orn["center_norm"][1])))
        if formato == "9x16" and cy_3d < H * 0.2:
            cy_3d = max(92, cy_3d)
        camadas.append({
            "nome": f"02_{orn['id'].upper()}",
            "cmd": "file.placeEmbedded",
            "params": {"path": str(p_3d), "scale": round(tam_px / max(1, w3d) * 100.0, 2), "fit": False, "smartObject": True, "center": [cx_3d, cy_3d]},
            "depois": [{"cmd": "edit.transform", "params": {"rotate": float(orn.get("angle_deg", 0.0)), "reference": "center"}}],
            "props": {"name": f"02_{orn['id'].upper()}", "opacity": 0.94},
        })

    # Cluster 3D Coeso dos 3 Produtos (com camadas PBR separadas para editabilidade total)
    # Plano 2 (Fundo): Protagonista Implante + Lateral Ti-Base
    for nm_grupo, pbr_item, cx_i, cy_i, z_ord in [
        ("HEROI-IMPLANTE", pbr_pp, pp_cx, pp_cy, 40),
        ("APOIO-TIBASE", pbr_pl, pl_cx, pl_cy, 41),
    ]:
        camadas.append({
            "nome": f"04_{nm_grupo}-PRODUTO-BASE",
            "cmd": "file.placeEmbedded",
            "params": {"path": pbr_item["base"], "scale": 100.0, "fit": False, "smartObject": True, "center": [cx_i, cy_i]},
        })
        camadas.append({
            "nome": f"04_{nm_grupo}-CLIP-CORE-SHADOW",
            "cmd": "file.placeEmbedded",
            "params": {"path": pbr_item["core_shadow"], "scale": 100.0, "fit": False, "smartObject": True, "center": [cx_i, cy_i]},
            "props": {"name": f"04_{nm_grupo}-CLIP-CORE-SHADOW", "opacity": float(pbr_cfg.get("core_shadow_opacity", 0.42)), "blend": "multiply"},
        })
        camadas.append({
            "nome": f"04_{nm_grupo}-CLIP-RIM-LIGHT",
            "cmd": "file.placeEmbedded",
            "params": {"path": pbr_item["rim_light"], "scale": 100.0, "fit": False, "smartObject": True, "center": [cx_i, cy_i]},
            "props": {"name": f"04_{nm_grupo}-CLIP-RIM-LIGHT", "opacity": float(pbr_cfg.get("rim_light_opacity", 0.62)), "blend": "screen"},
        })

    # Sombra de oclusão interna do estojo sobre o implante + sombra de piso do estojo
    camadas.append({
        "nome": "04_SOMBRA-OCLUSAO-INTERNA",
        "cmd": "file.placeEmbedded",
        "params": {"path": str(sombra_oclusao_kit), "scale": 100.0, "fit": False, "smartObject": True, "center": [pa_cx - 6, pa_cy - 14]},
        "props": {"name": "04_SOMBRA-OCLUSAO-INTERNA", "opacity": 0.78, "blend": "multiply"},
    })
    if pbr_base["sombra_piso"]:
        camadas.append({
            "nome": "04_SOMBRA-PISO-CONTATO",
            "cmd": "file.placeEmbedded",
            "params": {"path": pbr_base["sombra_piso"], "scale": 100.0, "fit": False, "smartObject": True, "center": [pa_cx, pa_vis_box[3] + 6]},
            "props": {"name": "04_SOMBRA-PISO-CONTATO", "opacity": 0.92, "blend": "multiply"},
        })

    # Plano 1 (Base Ancorada): Estojo START FLEX
    camadas.append({
        "nome": "04_BASE-STARTFLEX-PRODUTO-BASE",
        "cmd": "file.placeEmbedded",
        "params": {"path": pbr_base["base"], "scale": 100.0, "fit": False, "smartObject": True, "center": [pa_cx, pa_cy]},
    })
    camadas.append({
        "nome": "04_BASE-STARTFLEX-CLIP-CORE-SHADOW",
        "cmd": "file.placeEmbedded",
        "params": {"path": pbr_base["core_shadow"], "scale": 100.0, "fit": False, "smartObject": True, "center": [pa_cx, pa_cy]},
        "props": {"name": "04_BASE-STARTFLEX-CLIP-CORE-SHADOW", "opacity": 0.34, "blend": "multiply"},
    })
    camadas.append({
        "nome": "04_BASE-STARTFLEX-CLIP-RIM-LIGHT",
        "cmd": "file.placeEmbedded",
        "params": {"path": pbr_base["rim_light"], "scale": 100.0, "fit": False, "smartObject": True, "center": [pa_cx, pa_cy]},
        "props": {"name": "04_BASE-STARTFLEX-CLIP-RIM-LIGHT", "opacity": 0.50, "blend": "screen"},
    })

    # Pílulas de Benefício (marinho profundo + borda luminosa dourada 2px + sombra projetada)
    for idx, pil in enumerate(pilulas_spec):
        rx, ry, rw, rh = pil["rect"]
        camadas.append({
            "nome": f"05_SOMBRA-OCLUSAO-PILULA-{idx+1}",
            "cmd": "file.placeEmbedded",
            "params": {"path": pil["sombra_png"], "scale": 100.0, "fit": False, "smartObject": True, "center": [pil["cx"] + 4, pil["cy"] + 10]},
            "props": {"name": f"05_SOMBRA-OCLUSAO-PILULA-{idx+1}", "opacity": 0.72, "blend": "multiply"},
        })
        camadas.append({
            "nome": f"05_PILULA-{idx+1}",
            "cmd": "shape.create",
            "params": {
                "kind": "rect",
                "rect": [rx, ry, rw, rh],
                "fill": gold_gov["pill_and_cta_fill"],
                "stroke": {"color": gold_gov["pill_and_cta_stroke"], "width": int(gold_gov["pill_and_cta_stroke_px"])},
                "radii": rh // 2,
            },
            "depois": [{"cmd": "edit.transform", "params": {"rotate": pil["angle"], "reference": "center"}}],
        })
        camadas.append({
            "nome": f"05_PILULA-TXT-{idx+1}",
            "cmd": "type.create",
            "params": {"x": pil["cx"], "y": ry + int(rh * 0.56), "text": pil["texto"], "font": "Roboto", "weight": 800, "size": pil["size"], "color": pil["text_color"], "align": "center"},
            "depois": [{"cmd": "edit.transform", "params": {"rotate": pil["angle"], "reference": "center"}}],
        })

    # Kicker
    camadas.append({
        "nome": "03_PLACA-KICKER",
        "cmd": "shape.create",
        "params": {
            "kind": "rect",
            "rect": [kicker_x, kicker_y, kicker_w, kicker_h],
            "fill": gold_gov["pill_and_cta_fill"],
            "stroke": {"color": gold_gov["pill_and_cta_stroke"], "width": 2},
            "radii": kicker_h // 2,
        },
    })
    camadas.append({
        "nome": "03_TEXTO-KICKER",
        "cmd": "type.create",
        "params": {
            "x": kicker_x + kicker_w // 2,
            "y": kicker_y + int(kicker_h * 0.56),
            "text": kicker_txt,
            "font": "JetBrains Mono",
            "weight": 800,
            "size": sz_kicker,
            "color": "#FFFFFF",
            "align": "center",
            "tracking": int(floors["kicker_tracking"]),
        },
    })

    # H1 Display com camada dedicada de extrusão/sombra profunda #020611
    h1_leading = int(round(sz_h1 * float(floors["h1_leading_ratio"])))
    camadas.append({
        "nome": "03_TITULO-EXTRUSAO",
        "cmd": "type.create",
        "params": {
            "x": W // 2 + 5,
            "y": h1_y0 + int(sz_h1 * 0.85) + 7,
            "text": h1_txt,
            "font": "Roboto",
            "weight": 900,
            "size": sz_h1,
            "leading": h1_leading,
            "tracking": int(floors["h1_tracking"]),
            "color": floors["h1_extrusion_color"],
            "align": "center",
        },
    })
    camadas.append({
        "nome": "03_TITULO-DISPLAY",
        "cmd": "type.create",
        "params": {
            "x": W // 2,
            "y": h1_y0 + int(sz_h1 * 0.85),
            "text": h1_txt,
            "font": "Roboto",
            "weight": 900,
            "size": sz_h1,
            "leading": h1_leading,
            "tracking": int(floors["h1_tracking"]),
            "color": "#FFFFFF",
            "align": "center",
        },
    })

    # Coluna Editorial Direita
    lead_color = "#FAF0CA"
    camadas.append({
        "nome": "05_EDITORIAL-LEAD",
        "cmd": "type.create",
        "params": {
            "x": ed_x0,
            "y": ed_y0 + int(sz_lead * 0.85),
            "text": lead_txt,
            "font": "Roboto",
            "weight": 800,
            "size": sz_lead,
            "leading": int(round(sz_lead * 1.12)),
            "color": lead_color,
            "align": "left",
        },
    })
    camadas.append({
        "nome": "05_EDITORIAL-CORPO",
        "cmd": "type.create",
        "params": {
            "x": ed_x0,
            "y": body_box[1] + int(sz_body * 0.85),
            "text": body_quebrado,
            "font": "Roboto",
            "weight": 500,
            "size": sz_body,
            "leading": int(round(sz_body * 1.30)),
            "color": floors["editorial_body_color"],
            "align": "left",
        },
    })

    # Rodapé: Logo 100% LIVRE (SEM container/pílula!), Legal sutil, Botão CTA
    camadas.append({
        "nome": "06_LOGO-CONEXAO",
        "cmd": "file.placeEmbedded",
        "params": {"path": str(logo_path), "scale": logo_scale, "fit": False, "smartObject": True, "center": [logo_cx, rodape_cy]},
    })
    camadas.append({
        "nome": "06_LEGAL-RODAPE",
        "cmd": "type.create",
        "params": {
            "x": legal_cx,
            "y": rodape_cy - 6,
            "text": legal_txt,
            "font": "Roboto",
            "weight": 400,
            "size": sz_legal,
            "leading": int(round(sz_legal * 1.28)),
            "color": "#DCE3EC",
            "align": "center",
        },
    })
    camadas.append({
        "nome": "06_CTA-BOTAO",
        "cmd": "shape.create",
        "params": {
            "kind": "rect",
            "rect": [cta_x, cta_y, cta_w, cta_h],
            "fill": gold_gov["pill_and_cta_fill_alt"],
            "stroke": {"color": gold_gov["pill_and_cta_stroke_alt"], "width": 2},
            "radii": cta_h // 2,
        },
    })
    camadas.append({
        "nome": "06_CTA-TXT",
        "cmd": "type.create",
        "params": {"x": cta_cx, "y": cta_y + int(cta_h * 0.56), "text": cta_txt, "font": "Roboto", "weight": 800, "size": sz_cta, "color": "#F5E4A8", "align": "center"},
    })

    # 2 Faixas Douradas Metálicas (Topo 10px + Base 18px)
    h_top = int(brand["signature_bars"]["top"]["height_px"])
    h_bot = int(brand["signature_bars"]["bottom"]["height_px"])
    camadas.append({
        "nome": "07_FILETE-TOPO",
        "cmd": "shape.create",
        "params": {"kind": "rect", "rect": [0, 0, W, h_top], "fill": COMUM.FILL_FILETE_DOURADO, "stroke": None},
    })
    camadas.append({
        "nome": "07_FILETE-BASE",
        "cmd": "shape.create",
        "params": {"kind": "rect", "rect": [0, H - h_bot, W, h_bot], "fill": COMUM.FILL_FILETE_DOURADO, "stroke": None},
    })

    spec = {
        "documento": {"width": W, "height": H, "name": f"capa_ir_v3_{formato}", "background": "transparent"},
        "camadas": camadas,
    }
    meta = {
        "formato": formato,
        "dimensoes": [W, H],
        "font_sizes": {
            "kicker": sz_kicker,
            "h1_display": sz_h1,
            "editorial_lead": sz_lead,
            "editorial_body": sz_body,
            "pilula_1": pilulas_spec[0]["size"],
            "pilula_2": pilulas_spec[1]["size"],
            "cta_rodape": sz_cta,
        },
        "text_boxes": {
            "kicker": {"box": box_kicker, "color": "#FFFFFF"},
            "titulo": {"box": box_titulo, "color": "#FFFFFF"},
            "editorial_lead": {"box": lead_box, "color": lead_color},
            "editorial_body": {"box": body_box, "color": floors["editorial_body_color"]},
            "pilula_1": {"box": [pilulas_spec[0]["rect"][0], pilulas_spec[0]["rect"][1], pilulas_spec[0]["rect"][0] + pilulas_spec[0]["rect"][2], pilulas_spec[0]["rect"][1] + pilulas_spec[0]["rect"][3]], "color": pilulas_spec[0]["text_color"]},
            "pilula_2": {"box": [pilulas_spec[1]["rect"][0], pilulas_spec[1]["rect"][1], pilulas_spec[1]["rect"][0] + pilulas_spec[1]["rect"][2], pilulas_spec[1]["rect"][1] + pilulas_spec[1]["rect"][3]], "color": pilulas_spec[1]["text_color"]},
            "cta_rodape": {"box": cta_bbox, "color": "#F5E4A8"},
        },
        "logo_bbox": logo_bbox,
        "colisoes_texto_texto": colisoes_tt,
        "colisoes_texto_heroi": colisoes_th,
    }
    return spec, meta


def _renderizar_spec(spec: dict[str, Any], spec_p: Path, psd_p: Path, png_p: Path) -> None:
    montar = SCRIPTS_DIR / "2026-12-04_montar-psd.py"
    spec_p.write_text(json.dumps(spec, ensure_ascii=False, indent=2), encoding="utf-8")
    res = subprocess.run([sys.executable, str(montar), str(spec_p), str(psd_p), "--png", str(png_p)], capture_output=True, text=True)
    if res.returncode != 0:
        raise RuntimeError(f"Falha PhotoCraft ({png_p.name}): {res.stdout}\n{res.stderr}")


def auditar_png_renderizado(
    png_final: Path,
    bg_buffer_png: Path,
    spec: dict[str, Any],
    meta: dict[str, Any],
    anatomia_ir: dict[str, Any],
    blueprint_ir: dict[str, Any],
    brand_ir: dict[str, Any],
) -> dict[str, Any]:
    """Auditoria determinística real pixel-a-pixel (hard-fail se qualquer gate falhar)."""
    img_bgr = cv2.imread(str(png_final))
    bg_bgr = cv2.imread(str(bg_buffer_png))
    if img_bgr is None or bg_bgr is None:
        raise RuntimeError("Não foi possível carregar PNG final ou buffer de fundo para auditoria.")
    H, W = img_bgr.shape[:2]

    # 1. VLM & Blueprint
    vlm_anatomia_ok = bool(anatomia_ir.get("vlm_usado"))
    llm_blueprint_ok = bool(blueprint_ir.get("llm_blueprint_ok"))

    # 2. Faixas Douradas (topo y=0..9, base y=H-18..H-1)
    hsv = cv2.cvtColor(img_bgr, cv2.COLOR_BGR2HSV)
    # Dourado metálico: H entre 14..32 (escala OpenCV 0..179), S >= 45, V >= 100
    mask_gold = (hsv[:, :, 0] >= 14) & (hsv[:, :, 0] <= 32) & (hsv[:, :, 1] >= 45) & (hsv[:, :, 2] >= 100)
    top_gold_pct = float(np.mean(mask_gold[0:10, :]))
    bot_gold_pct = float(np.mean(mask_gold[H - 18 : H, :]))
    top_gold_bar_ok = top_gold_pct >= 0.90
    bottom_gold_bar_ok = bot_gold_pct >= 0.90
    gold_pixels_pct = round(float(np.mean(mask_gold)) * 100.0, 3)

    # 3. Logo livre sem container (spec + pixels ao redor)
    lx0, ly0, lx1, ly1 = meta["logo_bbox"]
    tem_shape_sob_logo = False
    for c in spec["camadas"]:
        if c["cmd"] == "shape.create" and "FILETE" not in c["nome"]:
            rx, ry, rw, rh = c["params"]["rect"]
            if SOLVER_V2._intersecao_caixas([lx0, ly0, lx1, ly1], [rx, ry, rx + rw, ry + rh], folga=2):
                tem_shape_sob_logo = True
                break
    # Verifica fundo escuro contínuo e sem borda artificial ao redor do logo no bg_buffer
    pad_l = 10
    ring = bg_bgr[max(0, ly0 - pad_l) : min(H, ly1 + pad_l), max(0, lx0 - pad_l) : min(W, lx1 + pad_l)]
    ring_rgb = (int(np.mean(ring[:, :, 2])), int(np.mean(ring[:, :, 1])), int(np.mean(ring[:, :, 0])))
    ring_gray = cv2.cvtColor(ring, cv2.COLOR_BGR2GRAY)
    lum_logo_bg = SOLVER_V2._luminancia_relativa(ring_rgb)
    fundo_escuro_logo = lum_logo_bg < 0.05 and float(np.std(ring_gray)) < 12.0 and int(np.max(ring)) < 120
    logo_free_no_container = (not tem_shape_sob_logo) and fundo_escuro_logo

    # 4. WCAG >= 8.1 real contra pixels do bg_buffer
    wcag_detalhes: dict[str, float] = {}
    for nome_txt, info in meta["text_boxes"].items():
        x0, y0, x1, y1 = info["box"]
        # Encolhe 15% para dentro da caixa (evita pegar a borda dourada da pílula)
        mx = max(4, int((x1 - x0) * 0.14))
        my = max(4, int((y1 - y0) * 0.18))
        roi = bg_bgr[max(0, y0 + my) : min(H, y1 - my), max(0, x0 + mx) : min(W, x1 - mx)]
        if roi.size == 0:
            roi = bg_bgr[max(0, y0) : min(H, y1), max(0, x0) : min(W, x1)]
        rgb_txt = _hex_to_rgb(info["color"])
        # Para texto claro, o percentil desfavorável do fundo é o mais claro (P90)
        p90_bgr = np.percentile(roi.reshape(-1, 3), 90, axis=0)
        p90_rgb = (int(p90_bgr[2]), int(p90_bgr[1]), int(p90_bgr[0]))
        ratio = SOLVER_V2.contraste_wcag(rgb_txt, p90_rgb)
        wcag_detalhes[nome_txt] = round(ratio, 2)
    wcag_min = min(wcag_detalhes.values())

    # 5. Pisos mobile
    floors = brand_ir["mobile_typography_floors_1080w"]
    fs = meta["font_sizes"]
    mobile_font_floors_ok = (
        fs["h1_display"] >= floors["h1_display_min_px"]
        and fs["kicker"] >= floors["kicker_min_px"]
        and fs["editorial_lead"] >= floors["editorial_lead_min_px"]
        and fs["editorial_body"] >= floors["editorial_body_min_px"]
        and fs["pilula_1"] >= floors["pill_and_cta_min_px"]
        and fs["pilula_2"] >= floors["pill_and_cta_min_px"]
        and fs["cta_rodape"] >= floors["pill_and_cta_min_px"]
    )

    rel = {
        "formato": meta["formato"],
        "vlm_anatomia_ok": vlm_anatomia_ok,
        "llm_blueprint_ok": llm_blueprint_ok,
        "top_gold_bar_ok": top_gold_bar_ok,
        "bottom_gold_bar_ok": bottom_gold_bar_ok,
        "logo_free_no_container": logo_free_no_container,
        "gold_pixels_pct": gold_pixels_pct,
        "wcag_aaa_min": wcag_min,
        "wcag_detalhes": wcag_detalhes,
        "mobile_font_floors_ok": mobile_font_floors_ok,
        "font_sizes": fs,
        "colisoes_texto_texto": meta["colisoes_texto_texto"],
        "colisoes_texto_heroi": meta["colisoes_texto_heroi"],
    }

    falhas: list[str] = []
    if not vlm_anatomia_ok:
        falhas.append("vlm_anatomia_ok=False")
    if not llm_blueprint_ok:
        falhas.append("llm_blueprint_ok=False")
    if not top_gold_bar_ok:
        falhas.append(f"top_gold_bar_ok=False ({top_gold_pct:.2f})")
    if not bottom_gold_bar_ok:
        falhas.append(f"bottom_gold_bar_ok=False ({bot_gold_pct:.2f})")
    if not logo_free_no_container:
        falhas.append("logo_free_no_container=False")
    if gold_pixels_pct > float(brand_ir["gold_governance"]["max_area_pct"]):
        falhas.append(f"gold_pixels_pct={gold_pixels_pct} > 5.0")
    if wcag_min < float(floors["wcag_aaa_min"]):
        falhas.append(f"wcag_aaa_min={wcag_min} < 8.1 ({wcag_detalhes})")
    if not mobile_font_floors_ok:
        falhas.append(f"mobile_font_floors_ok=False ({fs})")
    if meta["colisoes_texto_texto"] != 0 or meta["colisoes_texto_heroi"] != 0:
        falhas.append(f"colisoes tt={meta['colisoes_texto_texto']} th={meta['colisoes_texto_heroi']}")

    rel["aprovado"] = len(falhas) == 0
    rel["falhas"] = falhas
    return rel


def renderizar_comparativo_evolucao(
    ref_orig: Path,
    antes_antigo: Path,
    exp_v2: Path,
    agora_3x4: Path,
    agora_9x16: Path,
    out_png: Path,
) -> Path:
    colunas = [
        ("1. Referência Original", ref_orig),
        ("2. Antes (Motor Antigo)", antes_antigo),
        ("3. Experimento v2 (Sem IR / Chapado)", exp_v2),
        ("4. Agora v3 (Contratos IR • 3:4)", agora_3x4),
        ("5. Agora v3 (Contratos IR • 9:16)", agora_9x16),
    ]
    h_slot = 860
    gap = 24
    pad = 32
    cab = 56
    imgs: list[tuple[str, Image.Image]] = []
    for tit, p in colunas:
        with Image.open(p) as im:
            rgb = im.convert("RGB")
            nw = int(round(rgb.width * (h_slot / max(1, rgb.height))))
            imgs.append((tit, rgb.resize((nw, h_slot), Image.Resampling.LANCZOS)))
    W_tot = pad * 2 + sum(im.width for _, im in imgs) + gap * (len(imgs) - 1)
    H_tot = pad * 2 + cab + h_slot
    quadro = Image.new("RGB", (W_tot, H_tot), (8, 12, 24))
    draw = ImageDraw.Draw(quadro)
    font = ImageFont.truetype(str(SOLVER_V2._fonte_path("bold")), 22)
    x_cur = pad
    for tit, im in imgs:
        draw.text((x_cur, pad), tit, font=font, fill=(232, 212, 139))
        quadro.paste(im, (x_cur, pad + cab))
        x_cur += im.width + gap
    out_png.parent.mkdir(parents=True, exist_ok=True)
    quadro.save(out_png, quality=95)
    return out_png


def executar_capa_ir_v3(out_dir: str | Path, usar_ir_cache: bool = False) -> dict[str, Any]:
    """Executa o pipeline completo dos 3 Contratos IR na Capa (3:4 e 9:16)."""
    contratos = _load("contratos_ir_v3", SCRIPTS_DIR / "2026-12-08_contratos_ir.py")

    out = Path(out_dir)
    out.mkdir(parents=True, exist_ok=True)
    proj = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada")
    tokens_p = SCRIPTS_DIR.parent / "referencias" / "2026-12-04_tokens-marca.json"
    ref_img = proj / "00-briefing" / "referencias" / "2026-12-07_capa-ref-01-13552993.jpg"

    anat_p = out / "01_anatomia_capa.ir.json"
    overlay_p = out / "01_overlay_anatomia_capa.png"
    brand_p = out / "02_brand_constitution.ir.json"
    bp_p = out / "03_scene_blueprint_capa.ir.json"

    if usar_ir_cache and anat_p.is_file() and brand_p.is_file() and bp_p.is_file():
        anatomia_ir = json.loads(anat_p.read_text(encoding="utf-8"))
        brand_ir = json.loads(brand_p.read_text(encoding="utf-8"))
        blueprint_ir = json.loads(bp_p.read_text(encoding="utf-8"))
    else:
        anatomia_ir = contratos.gerar_anatomia_ir(ref_img, anat_p, overlay_p)
        brand_ir = contratos.gerar_brand_constitution_ir(tokens_p, brand_p)
        blueprint_ir = contratos.gerar_scene_blueprint_ir(anatomia_ir, brand_ir, proj, bp_p)

    audit_all: dict[str, Any] = {}
    pngs_finais: dict[str, Path] = {}
    for fmt, png_nome, psd_nome in [
        ("3x4", "02_capa_ir_nativo_3x4.png", "capa_ir_3x4.psd"),
        ("9x16", "03_capa_ir_9x16.png", "capa_ir_9x16.psd"),
    ]:
        spec, meta = compilar_spec_capa_ir(blueprint_ir, brand_ir, out, fmt)
        spec_p = out / f"spec_ir_{fmt}.json"
        psd_p = out / psd_nome
        png_p = out / png_nome
        _renderizar_spec(spec, spec_p, psd_p, png_p)

        # Renderiza buffer de fundo sem textos e sem o próprio logo para auditoria real pixel-a-pixel
        spec_bg = {
            "documento": spec["documento"],
            "camadas": [c for c in spec["camadas"] if c["cmd"] != "type.create" and c["nome"] != "06_LOGO-CONEXAO"],
        }
        bg_png = out / "pbr_cache" / f"bg_buffer_{fmt}.png"
        _renderizar_spec(spec_bg, out / "pbr_cache" / f"spec_bg_{fmt}.json", out / "pbr_cache" / f"bg_{fmt}.psd", bg_png)

        rel = auditar_png_renderizado(png_p, bg_png, spec, meta, anatomia_ir, blueprint_ir, brand_ir)
        audit_all[fmt] = rel
        pngs_finais[fmt] = png_p

    comp_p = out / "05_comparativo_evolucao_capa.png"
    renderizar_comparativo_evolucao(ref_img, ANTIGO_CAPA_PNG, V2_CAPA_PNG, pngs_finais["3x4"], pngs_finais["9x16"], comp_p)

    audit_p = out / "04_audit_report_capa.json"
    audit_p.write_text(json.dumps(audit_all, ensure_ascii=False, indent=2), encoding="utf-8")

    falhas_gerais = [f"{k}: {v['falhas']}" for k, v in audit_all.items() if not v["aprovado"]]
    if falhas_gerais:
        raise RuntimeError("Auditoria hard-fail: " + " | ".join(falhas_gerais))

    return {"audit": audit_all, "comparativo": str(comp_p), "pngs": {k: str(v) for k, v in pngs_finais.items()}}


if __name__ == "__main__":
    destino = sys.argv[1] if len(sys.argv) > 1 else r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v3"
    usar_cache = "--usar-ir-cache" in sys.argv
    res = executar_capa_ir_v3(destino, usar_ir_cache=usar_cache)
    print(json.dumps({"ok": True, **res}, ensure_ascii=False))
