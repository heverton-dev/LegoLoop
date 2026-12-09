#!/usr/bin/env python3
"""Extrator Nano Autonomo 2.0 (CV + geometria + tipografia + protecao de rotulos).

Analisa qualquer imagem de referencia visual em nivel nanometrico para
reconstrucao fiel com identidade proprietaria da marca, sem edicoes manuais:
- Tipografia: font_size_rel, font_weight_est (distanceTransform), leading_ratio, tracking_est, align.
- Formas/Pilulas: minAreaRect angulo_exato_deg, radii_ratio, borda_px_rel, sombra, especular, margem.
- Adornos 3D / DOF: variancia Laplaciana relativa (blur_profundidade_px), vetor luz/sombra, descricao_prosa.
- Produtos PNG: detectar faixas impressas de marca/rotulo para zero oclusao por pilulas/tags.
"""

from __future__ import annotations

import math
from pathlib import Path
from typing import Any

import cv2
import numpy as np
from PIL import Image


def _rgb_para_hex(rgb: np.ndarray | tuple[float, float, float]) -> str:
    r = max(0, min(255, int(round(float(rgb[0])))))
    g = max(0, min(255, int(round(float(rgb[1])))))
    b = max(0, min(255, int(round(float(rgb[2])))))
    return f"#{r:02X}{g:02X}{b:02X}"


def _nitidez_laplaciana(gray: np.ndarray) -> float:
    if gray.size == 0 or min(gray.shape[:2]) < 6:
        return 0.0
    return float(cv2.Laplacian(gray, cv2.CV_64F).var())


def _estimar_peso_tipografico(recorte_rgb: np.ndarray, bg_rgb: np.ndarray) -> tuple[int, float]:
    """Estima peso da fonte (300..900) via razao de espessura de traco (distanceTransform)."""
    if recorte_rgb.size == 0 or min(recorte_rgb.shape[:2]) < 6:
        return 700, 0.14
    diff = np.linalg.norm(recorte_rgb.astype(np.float32) - bg_rgb.astype(np.float32), axis=2)
    limiar = max(24.0, float(np.percentile(diff, 72)))
    masc = (diff >= limiar).astype(np.uint8)
    if int(masc.sum()) < 8:
        gray = cv2.cvtColor(recorte_rgb, cv2.COLOR_RGB2GRAY)
        _, masc = cv2.threshold(gray, 0, 1, cv2.THRESH_BINARY + cv2.THRESH_OTSU)
        if float(masc.mean()) > 0.6:
            masc = 1 - masc
    if int(masc.sum()) < 8:
        return 700, 0.14
    dist = cv2.distanceTransform(masc, cv2.DIST_L2, 3)
    vals = dist[dist > 0]
    stroke_px = float(np.percentile(vals, 75) * 2.0) if vals.size else 2.0
    h_box = max(6.0, float(recorte_rgb.shape[0]))
    ratio = stroke_px / h_box
    if ratio < 0.095:
        peso = 400
    elif ratio < 0.135:
        peso = 600
    elif ratio < 0.185:
        peso = 700
    elif ratio < 0.245:
        peso = 800
    else:
        peso = 900
    return peso, round(ratio, 3)


def _estimar_tracking_e_alinhamento(
    bloco_ocr: dict[str, Any],
    recorte_rgb: np.ndarray,
    bg_rgb: np.ndarray,
) -> tuple[float, str]:
    x0 = float(bloco_ocr.get("x_pct", 0.1))
    x1 = x0 + float(bloco_ocr.get("w_pct", 0.2))
    cx = (x0 + x1) * 0.5
    if abs(cx - 0.5) <= 0.10:
        align = "center"
    elif x0 >= 0.48:
        align = "left"
    elif x1 <= 0.48:
        align = "left"
    else:
        align = "center"

    if recorte_rgb.size == 0 or min(recorte_rgb.shape[:2]) < 8:
        return 0.02, align
    diff = np.linalg.norm(recorte_rgb.astype(np.float32) - bg_rgb.astype(np.float32), axis=2)
    masc = (diff >= max(24.0, float(np.percentile(diff, 70)))).astype(np.uint8)
    cols = np.where(masc.mean(axis=0) > 0.08)[0]
    if cols.size < 6:
        return 0.02, align
    gaps = np.diff(cols)
    gaps_reais = gaps[gaps > 1] - 1
    largura_glifo = max(3.0, float(recorte_rgb.shape[0]) * 0.55)
    if gaps_reais.size == 0:
        return 0.01, align
    tracking = float(np.median(gaps_reais) / largura_glifo)
    return round(min(0.45, max(-0.04, tracking)), 3), align


def _analisar_tipografia_nano(
    arr_rgb: np.ndarray,
    bg_rgb: np.ndarray,
    ocr_itens: list[dict[str, Any]],
) -> list[dict[str, Any]]:
    h, w = arr_rgb.shape[:2]
    ordenados = sorted(ocr_itens, key=lambda b: (float(b.get("y_pct", 0.0)), float(b.get("x_pct", 0.0))))
    saida: list[dict[str, Any]] = []
    for idx, b in enumerate(ordenados):
        x0 = max(0, int(float(b.get("x_pct", 0.0)) * w))
        y0 = max(0, int(float(b.get("y_pct", 0.0)) * h))
        x1 = min(w, max(x0 + 4, int((float(b.get("x_pct", 0.0)) + float(b.get("w_pct", 0.05))) * w)))
        y1 = min(h, max(y0 + 4, int((float(b.get("y_pct", 0.0)) + float(b.get("h_pct", 0.03))) * h)))
        rec = arr_rgb[y0:y1, x0:x1]
        bg_local = np.median(rec.reshape(-1, 3), axis=0) if rec.size else bg_rgb
        peso, stroke_ratio = _estimar_peso_tipografico(rec, bg_local)
        tracking, align = _estimar_tracking_e_alinhamento(b, rec, bg_local)

        diff = np.linalg.norm(rec.astype(np.float32) - bg_local.astype(np.float32), axis=2) if rec.size else np.zeros((1, 1))
        fg_pts = rec[diff > np.percentile(diff, 70)] if rec.size else rec.reshape(-1, 3)
        cor_hex = _rgb_para_hex(np.median(fg_pts, axis=0)) if fg_pts.size else "#FFFFFF"

        h_pct = max(0.008, float(b.get("h_pct", 0.03)))
        leading = 1.15
        if idx + 1 < len(ordenados):
            prox = ordenados[idx + 1]
            mesmo_bloco = abs(float(prox.get("x_pct", 0)) - float(b.get("x_pct", 0))) < 0.18
            dy = float(prox.get("y_pct", 0)) - float(b.get("y_pct", 0))
            if mesmo_bloco and 0.005 < dy < h_pct * 3.0:
                leading = round(max(0.92, min(1.85, dy / h_pct)), 3)

        saida.append({
            "texto": str(b.get("texto", "")),
            "zona": str(b.get("zona", "apoio")),
            "x_pct": round(float(b.get("x_pct", 0.0)), 4),
            "y_pct": round(float(b.get("y_pct", 0.0)), 4),
            "w_pct": round(float(b.get("w_pct", 0.0)), 4),
            "h_pct": round(h_pct, 4),
            "font_size_rel": round(h_pct, 4),
            "font_size_1080x1920_px": max(14, min(220, round(h_pct * 1920 * 0.92))),
            "font_weight_est": peso,
            "stroke_ratio": stroke_ratio,
            "tracking_est": tracking,
            "leading_ratio": leading,
            "align": align,
            "cor_dominante_hex": cor_hex,
        })
    return saida


def _analisar_contorno_forma(
    cnt: np.ndarray,
    arr_rgb: np.ndarray,
    gray: np.ndarray,
    bg_rgb: np.ndarray,
    ocr_itens: list[dict[str, Any]],
) -> dict[str, Any] | None:
    h, w = arr_rgb.shape[:2]
    area = float(cv2.contourArea(cnt))
    area_img = float(max(1, h * w))
    if area < area_img * 0.003 or area > area_img * 0.35:
        return None
    rect_rot = cv2.minAreaRect(cnt)
    (rcx, rcy), (rw, rh), ang = rect_rot
    if rw < rh:
        rw, rh = rh, rw
        ang = ang + 90.0
    if ang > 45.0:
        ang -= 90.0
    elif ang < -45.0:
        ang += 90.0
    ang = round(float(ang), 2)

    bx, by, bw, bh = cv2.boundingRect(cnt)
    if bw < 12 or bh < 8:
        return None

    # Estima radii_ratio pela ocupacao na bounding box vs retangulo perfeito (4 cantos arredondados)
    area_bbox = float(max(1, bw * bh))
    extensao = area / area_bbox
    radii_ratio = round(min(0.5, max(0.02, (1.0 - extensao) * 1.15)), 3)

    masc_forma = np.zeros((h, w), dtype=np.uint8)
    cv2.drawContours(masc_forma, [cnt], -1, 255, thickness=-1)
    pts_forma = arr_rgb[masc_forma > 0]
    cor_hex = _rgb_para_hex(np.median(pts_forma, axis=0)) if pts_forma.size else "#1E4B9A"

    lum_forma = gray[masc_forma > 0]
    especular = round(float(np.percentile(lum_forma, 95) - np.median(lum_forma)) / 255.0, 3) if lum_forma.size else 0.0
    std_lum = float(np.std(lum_forma)) if lum_forma.size else 0.0
    textura = "metalico_3d" if especular > 0.22 else ("gradiente" if std_lum > 18.0 else "lisa")

    # Detecta borda via erosao e delta de luminancia na casca
    kernel = np.ones((3, 3), dtype=np.uint8)
    erod = cv2.erode(masc_forma, kernel, iterations=1)
    casca = (masc_forma > 0) & (erod == 0)
    miolo = erod > 0
    tem_borda = False
    if int(casca.sum()) > 10 and int(miolo.sum()) > 10:
        delta_borda = abs(float(np.mean(gray[casca])) - float(np.mean(gray[miolo])))
        tem_borda = delta_borda > 14.0
    borda_px_rel = round((2.0 if tem_borda else 0.0) / max(1, h), 4)

    # Detecta sombra projetada imediatamente abaixo da bounding box
    y_sob0 = min(h - 1, by + bh)
    y_sob1 = min(h, y_sob0 + max(4, bh // 3))
    tem_sombra = False
    if y_sob1 > y_sob0 and bx + bw > bx:
        faixa_sob = gray[y_sob0:y_sob1, bx : min(w, bx + bw)]
        faixa_bg = float(np.mean(cv2.cvtColor(np.uint8([[bg_rgb]]), cv2.COLOR_RGB2GRAY)))
        if faixa_sob.size and float(np.percentile(faixa_sob, 25)) < faixa_bg - 14.0:
            tem_sombra = True

    # Verifica OCR interno
    cx_pct = rcx / w
    cy_pct = rcy / h
    bx0_pct, by0_pct = bx / w, by / h
    bx1_pct, by1_pct = (bx + bw) / w, (by + bh) / h
    textos_dentro = [
        o for o in ocr_itens
        if (o["x_pct"] + o["w_pct"] * 0.5) >= bx0_pct - 0.02
        and (o["x_pct"] + o["w_pct"] * 0.5) <= bx1_pct + 0.02
        and (o["y_pct"] + o["h_pct"] * 0.5) >= by0_pct - 0.02
        and (o["y_pct"] + o["h_pct"] * 0.5) <= by1_pct + 0.02
    ]
    margem_pct = 0.14
    fill_texto = 0.0
    if textos_dentro:
        tx0 = min(o["x_pct"] for o in textos_dentro)
        tx1 = max(o["x_pct"] + o["w_pct"] for o in textos_dentro)
        margem_pct = round(max(0.05, min(0.32, ((tx0 - bx0_pct) + (bx1_pct - tx1)) * 0.5 / max(0.05, bw / w))), 3)
        fill_texto = round(min(0.92, (tx1 - tx0) / max(0.05, bw / w)), 3)

    aspecto = rw / max(1.0, rh)
    if cy_pct < 0.34 and area / area_img > 0.015:
        tipo = "placa_titulo_3d"
    elif cy_pct > 0.80:
        tipo = "pilula_rodape"
    elif 0.72 <= aspecto <= 1.38 and cx_pct < 0.25 or cx_pct > 0.75:
        tipo = "adorno_3d"
    elif aspecto >= 1.55:
        tipo = "pilula_beneficio"
    else:
        tipo = "selo_ou_tag"

    return {
        "tipo_forma": tipo,
        "rect_pct": [round(bx0_pct, 4), round(by0_pct, 4), round(bw / w, 4), round(bh / h, 4)],
        "cx_pct": round(cx_pct, 4),
        "cy_pct": round(cy_pct, 4),
        "aspecto": round(aspecto, 2),
        "angulo_exato_deg": ang,
        "radii_ratio": radii_ratio,
        "cor_hex": cor_hex,
        "borda_px_rel": borda_px_rel,
        "tem_borda": tem_borda,
        "tem_sombra": tem_sombra,
        "intensidade_especular": especular,
        "textura": textura,
        "margem_texto_pct": margem_pct,
        "fill_ratio_texto": fill_texto,
        "nitidez_lap": round(_nitidez_laplaciana(gray[by : by + bh, bx : bx + bw]), 1),
        "textos_internos": [t["texto"] for t in textos_dentro],
    }


def _detectar_elementos_forma_e_3d(
    arr_rgb: np.ndarray,
    bg_rgb: np.ndarray,
    ocr_itens: list[dict[str, Any]],
) -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    gray = cv2.cvtColor(arr_rgb, cv2.COLOR_RGB2GRAY)
    dist_bg = np.linalg.norm(arr_rgb.astype(np.float32) - bg_rgb.astype(np.float32), axis=2)
    masc_colorida = (dist_bg > 26.0).astype(np.uint8) * 255
    kernel = cv2.getStructuringElement(cv2.MORPH_ELLIPSE, (5, 5))
    masc_limpa = cv2.morphologyEx(masc_colorida, cv2.MORPH_CLOSE, kernel)

    contornos, _ = cv2.findContours(masc_limpa, cv2.RETR_EXTERNAL, cv2.CHAIN_APPROX_SIMPLE)
    pilulas: list[dict[str, Any]] = []
    adornos: list[dict[str, Any]] = []
    nitidez_max = max([_nitidez_laplaciana(gray)] + [1.0])

    candidatos: list[dict[str, Any]] = []
    for cnt in contornos:
        info = _analisar_contorno_forma(cnt, arr_rgb, gray, bg_rgb, ocr_itens)
        if info is not None:
            candidatos.append(info)
            nitidez_max = max(nitidez_max, float(info["nitidez_lap"]))

    for idx, c in enumerate(sorted(candidatos, key=lambda it: (it["cy_pct"], it["cx_pct"]))):
        rel_sharp = float(c["nitidez_lap"]) / max(1.0, nitidez_max)
        blur_dof = round(max(0.0, (1.0 - min(1.0, rel_sharp)) * 6.5), 2)
        prof_z = "fundo" if blur_dof >= 3.2 else ("plano_medio" if blur_dof >= 1.4 else "frente")
        c["blur_profundidade_px"] = blur_dof
        c["profundidade_z"] = prof_z
        c["descricao_prosa"] = (
            f"{c['tipo_forma'].replace('_', ' ').capitalize()} em ({c['cx_pct']:.2f}, {c['cy_pct']:.2f}) "
            f"com inclinacao {c['angulo_exato_deg']:+.1f} deg, textura {c['textura']}, "
            f"specular {c['intensidade_especular']:.2f}, profundidade {prof_z} "
            f"(blur {blur_dof:.1f}px) e {'com sombra projetada' if c['tem_sombra'] else 'sombra suave'}."
        )
        if c["tipo_forma"] in ("adorno_3d", "placa_titulo_3d"):
            c["id"] = f"adorno_3d_{idx + 1:02d}"
            adornos.append(c)
        else:
            c["id"] = f"forma_{idx + 1:02d}"
            pilulas.append(c)
    return pilulas, adornos


def extrair_dna_nano_referencia(
    img_path: str | Path,
    papel: str = "capa",
    ocr_itens: list[dict[str, Any]] | None = None,
    masc_fg: np.ndarray | None = None,
) -> dict[str, Any]:
    """Extrai DNA estrutural, tipografico, geometrico e 3D em nivel nano de uma imagem."""
    p = Path(img_path)
    with Image.open(p) as im:
        w0, h0 = im.size
        trab_w = min(960, max(540, w0))
        trab_h = max(200, round(trab_w * h0 / max(1, w0)))
        im_trab = im.convert("RGB").resize((trab_w, trab_h), Image.Resampling.LANCZOS)
    arr_rgb = np.asarray(im_trab)
    borda = np.concatenate([arr_rgb[0, :], arr_rgb[-1, :], arr_rgb[:, 0], arr_rgb[:, -1]], axis=0)
    bg_rgb = np.median(borda, axis=0)

    itens_ocr = list(ocr_itens or [])
    tipografia = _analisar_tipografia_nano(arr_rgb, bg_rgb, itens_ocr)
    pilulas, adornos = _detectar_elementos_forma_e_3d(arr_rgb, bg_rgb, itens_ocr)

    # Estimativa global de luz via centroide de iluminacao nas areas claras
    gray = cv2.cvtColor(arr_rgb, cv2.COLOR_RGB2GRAY)
    y_idx, x_idx = np.where(gray > np.percentile(gray, 82))
    if x_idx.size > 0:
        dx = float(np.mean(x_idx) / max(1, trab_w) - 0.5)
        dy = float(np.mean(y_idx) / max(1, trab_h) - 0.5)
        ang_luz = round(float(math.degrees(math.atan2(-dy, dx))), 1)
    else:
        ang_luz = 45.0

    # Blocagem macro detectada (para capa vs promo)
    blocos_texto_dir = [t for t in tipografia if t["x_pct"] >= 0.45 and 0.34 <= t["y_pct"] <= 0.78]
    hierarquia_editorial = (
        "lead_maior_mais_corpo_menor"
        if len(blocos_texto_dir) >= 2
        else ("oferta_vertical" if any(t["zona"] == "oferta" for t in tipografia) else "slogan_lateral")
    )

    return {
        "esquema": "legoloop-conexao-artes/dna-nano/v2",
        "papel": papel,
        "referencia": p.name,
        "dimensoes_origem": [w0, h0],
        "iluminacao_global": {
            "vetor_luz_deg": ang_luz,
            "cor_fundo_hex": _rgb_para_hex(bg_rgb),
            "tem_profundidade_dof": any(a["blur_profundidade_px"] > 1.2 for a in adornos),
        },
        "tipografia_nano": tipografia,
        "pilulas_formas_nano": pilulas,
        "adornos_3d_nano": adornos,
        "hierarquia_editorial": hierarquia_editorial,
        "resumo_metricas": {
            "total_blocos_texto": len(tipografia),
            "total_pilulas_formas": len(pilulas),
            "total_adornos_3d": len(adornos),
            "maior_fonte_rel": max((t["font_size_rel"] for t in tipografia), default=0.06),
            "peso_predominante": max((t["font_weight_est"] for t in tipografia), default=700),
        },
    }


def medir_zona_rotulo_produto(png_path: str | Path) -> dict[str, Any]:
    """Detecta faixas horizontais contendo rotulo/nome impresso no recorte PNG do produto.

    Evita que pilulas de beneficio ou tags sobreponham marcas impressas (ex: MASTER FLEX).
    """
    p = Path(png_path)
    with Image.open(p) as im:
        rgba = im.convert("RGBA")
        w0, h0 = rgba.size
        rw = min(360, max(120, w0))
        rh = max(120, round(rw * h0 / max(1, w0)))
        peq = rgba.resize((rw, rh), Image.BILINEAR)
    arr = np.asarray(peq)
    alfa = arr[:, :, 3]
    solido = alfa > 180
    ys, xs = np.where(solido)
    if ys.size < 40:
        return {
            "arquivo": p.name,
            "bbox_alfa_pct": [0.1, 0.1, 0.9, 0.9],
            "zonas_rotulo_pct": [],
            "banda_segura_topo_pct": [0.0, 0.18],
            "altura_segura_pilula_y_rel": 0.18,
        }

    x0, x1 = int(xs.min()), int(xs.max())
    y0, y1 = int(ys.min()), int(ys.max())
    gray = cv2.cvtColor(arr[:, :, :3], cv2.COLOR_RGB2GRAY)

    # Erode silhouette slightly to ignore outside cutout border edge
    erod = cv2.erode(solido.astype(np.uint8), np.ones((7, 7), np.uint8), iterations=1) > 0
    gx = cv2.Sobel(gray, cv2.CV_32F, 1, 0, ksize=3)
    gy = cv2.Sobel(gray, cv2.CV_32F, 0, 1, ksize=3)
    mag = np.sqrt(gx * gx + gy * gy) * erod

    # Divide produto em 8 faixas verticais dentro do bbox real e mede densidade de letras/rotulo
    bh = max(8, y1 - y0)
    bw = max(8, x1 - x0)
    faixas = 8
    densidades: list[tuple[int, float, float, float]] = []
    for i in range(faixas):
        fy0 = y0 + int(i * bh / faixas)
        fy1 = y0 + int((i + 1) * bh / faixas)
        sub_mag = mag[fy0:fy1, x0:x1]
        sub_erod = erod[fy0:fy1, x0:x1]
        cov = max(1, int(sub_erod.sum()))
        score = float((sub_mag > 42.0).sum()) / cov
        densidades.append((i, round(fy0 / rh, 3), round(fy1 / rh, 3), round(score, 4)))

    limiar = max(0.055, float(np.percentile([d[3] for d in densidades], 65)))
    zonas_proibidas: list[list[float]] = []
    for _, fy0_p, fy1_p, sc in densidades:
        if sc >= limiar:
            if zonas_proibidas and abs(zonas_proibidas[-1][3] - fy0_p) < 0.03:
                zonas_proibidas[-1][3] = fy1_p
            else:
                zonas_proibidas.append([round(x0 / rw, 3), fy0_p, round(x1 / rw, 3), fy1_p])

    # Banda segura logo acima do produto ou no topo sem rotulo denso
    primeira_zona_y0 = min((z[1] for z in zonas_proibidas), default=round(y0 / rh + 0.12, 3))
    topo_bbox_pct = round(y0 / rh, 3)
    return {
        "arquivo": p.name,
        "bbox_alfa_pct": [round(x0 / rw, 3), topo_bbox_pct, round(x1 / rw, 3), round(y1 / rh, 3)],
        "zonas_rotulo_pct": zonas_proibidas,
        "banda_segura_topo_pct": [0.0, max(0.08, round(min(primeira_zona_y0, topo_bbox_pct + 0.08), 3))],
        "altura_segura_pilula_y_rel": round(max(0.06, primeira_zona_y0 - 0.04), 3),
        "densidade_por_faixa": [{"faixa": f, "y0": a, "y1": b, "densidade": s} for f, a, b, s in densidades],
    }
