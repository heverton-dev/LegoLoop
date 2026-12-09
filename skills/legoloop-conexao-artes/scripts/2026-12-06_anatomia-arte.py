#!/usr/bin/env python3
"""Engenharia reversa visual/OCR da Anatomia da Arte (RapidOCR + rembg + OpenCV),
sombra colada alfa, normalização 9:16 (com 4:5 e 1:1), mapa de luz, comparativo P4 · Anatomia e FTS5.
"""
from __future__ import annotations

import importlib.util
import json
import math
import re
import sys
from pathlib import Path
from typing import Any

import numpy as np
from PIL import Image, ImageDraw, ImageFilter, ImageFont

SCRIPT_DIR = Path(__file__).resolve().parent


def _carregar_comum():
    spec = importlib.util.spec_from_file_location("comum_esteira", SCRIPT_DIR / "2026-12-05_comum.py")
    mod = importlib.util.module_from_spec(spec)
    assert spec and spec.loader
    spec.loader.exec_module(mod)
    return mod


C = _carregar_comum()


def _carregar_extrator_nano():
    spec = importlib.util.spec_from_file_location("extrator_nano_v2", SCRIPT_DIR / "2026-12-07_extrator_nano.py")
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    sys.modules["extrator_nano_v2"] = mod
    spec.loader.exec_module(mod)
    return mod


def _carregar_flow3d():
    spec = importlib.util.spec_from_file_location("ativo_3d_flow", SCRIPT_DIR / "2026-12-07_ativo_3d_flow.py")
    if not spec or not spec.loader:
        return None
    mod = importlib.util.module_from_spec(spec)
    sys.modules["ativo_3d_flow"] = mod
    spec.loader.exec_module(mod)
    return mod


NANO = _carregar_extrator_nano()
FLOW3D = _carregar_flow3d()


def _motores_disponiveis() -> dict[str, bool]:
    return {
        "opencv": importlib.util.find_spec("cv2") is not None,
        "rembg": importlib.util.find_spec("rembg") is not None,
        "rapidocr": importlib.util.find_spec("rapidocr_onnxruntime") is not None,
    }


def _obter_ocr():
    cache = getattr(sys, "_LEGOLOOP_ANATOMIA_OCR", None)
    if cache is False:
        return None
    if cache is not None:
        return cache
    try:
        from rapidocr_onnxruntime import RapidOCR  # type: ignore
        cache = RapidOCR()
    except Exception:
        cache = False
    setattr(sys, "_LEGOLOOP_ANATOMIA_OCR", cache)
    return cache if cache is not False else None


def _obter_rembg_sessao():
    cache = getattr(sys, "_LEGOLOOP_ANATOMIA_REMBG", None)
    if cache is False:
        return None
    if cache is not None:
        return cache
    try:
        import rembg  # type: ignore
        cache = (rembg, rembg.new_session("u2net"))
    except Exception:
        cache = False
    setattr(sys, "_LEGOLOOP_ANATOMIA_REMBG", cache)
    return cache if cache is not False else None


def _rgb_para_hex(rgb: tuple[int, int, int] | list[int] | np.ndarray) -> str:
    r, g, b = (max(0, min(255, int(round(float(c))))) for c in rgb[:3])
    return f"#{r:02X}{g:02X}{b:02X}"


def _cor_fundo_dominante(arr: np.ndarray) -> np.ndarray:
    borda = np.concatenate([arr[0, :, :], arr[-1, :, :], arr[:, 0, :], arr[:, -1, :]], axis=0)
    return np.median(borda, axis=0)


def _classificar_zona_ocr(x_pct: float, y_pct: float, w_pct: float) -> str:
    if y_pct < 0.31:
        return "titulo"
    if y_pct >= 0.87:
        return "legal"
    if y_pct >= 0.76 and w_pct <= 0.68:
        return "cta"
    if 0.34 <= y_pct < 0.78:
        return "oferta"
    return "apoio"


def _extrair_ocr(img_path: Path, w0: int, h0: int) -> list[dict[str, Any]]:
    motor = _obter_ocr()
    if motor is None:
        return []
    try:
        res, _ = motor(str(img_path))
    except Exception:
        return []
    if not res:
        return []
    blocos: list[dict[str, Any]] = []
    for box, txt, score in res:
        xs = [float(p[0]) for p in box]
        ys = [float(p[1]) for p in box]
        x_pct = round(min(xs) / max(1, w0), 3)
        y_pct = round(min(ys) / max(1, h0), 3)
        w_pct = round((max(xs) - min(xs)) / max(1, w0), 3)
        h_pct = round((max(ys) - min(ys)) / max(1, h0), 3)
        blocos.append({
            "texto": str(txt),
            "score": round(float(score), 3),
            "x_pct": x_pct,
            "y_pct": y_pct,
            "w_pct": w_pct,
            "h_pct": h_pct,
            "zona": _classificar_zona_ocr(x_pct, y_pct, w_pct),
        })
    return blocos


def _mascara_textos(shape_hw: tuple[int, int], ocr: list[dict[str, Any]], pad_pct: float = 0.015) -> np.ndarray:
    h, w = shape_hw
    masc = np.zeros((h, w), dtype=bool)
    for b in ocr:
        x0 = max(0, int((b["x_pct"] - pad_pct) * w))
        y0 = max(0, int((b["y_pct"] - pad_pct) * h))
        x1 = min(w, int((b["x_pct"] + b["w_pct"] + pad_pct) * w))
        y1 = min(h, int((b["y_pct"] + b["h_pct"] + pad_pct) * h))
        if x1 > x0 and y1 > y0:
            masc[y0:y1, x0:x1] = True
    return masc


def _extrair_paleta(arr_rgb: np.ndarray, masc_fg: np.ndarray) -> dict[str, Any]:
    bg_hex = _rgb_para_hex(_cor_fundo_dominante(arr_rgb))
    bg_pixels = arr_rgb[~masc_fg]
    amostra = bg_pixels if bg_pixels.shape[0] >= 256 else arr_rgb.reshape(-1, 3)
    passo = max(1, amostra.shape[0] // 8000)
    pts = amostra[::passo].astype(np.float32)

    cores_rgb: list[tuple[np.ndarray, float]] = []
    if _motores_disponiveis()["opencv"] and pts.shape[0] >= 16:
        import cv2  # type: ignore
        cv2.setRNGSeed(42)
        k = min(4, pts.shape[0])
        crit = (cv2.TERM_CRITERIA_EPS + cv2.TERM_CRITERIA_MAX_ITER, 15, 1.0)
        _, labels, centers = cv2.kmeans(pts, k, None, crit, 3, cv2.KMEANS_PP_CENTERS)
        conts = np.bincount(labels.flatten(), minlength=k)
        tot = float(max(1, conts.sum()))
        for idx in np.argsort(-conts):
            cores_rgb.append((centers[idx], float(conts[idx] / tot)))
    else:
        im_q = Image.fromarray(arr_rgb).quantize(colors=4).convert("RGB")
        hist = im_q.getcolors(maxcolors=256) or [(1, tuple(int(v) for v in _cor_fundo_dominante(arr_rgb)))]
        tot = float(sum(c[0] for c in hist))
        for cnt, col in sorted(hist, key=lambda x: -x[0])[:4]:
            cores_rgb.append((np.array(col, dtype=float), cnt / max(1.0, tot)))

    cores_hex = [_rgb_para_hex(c) for c, _ in cores_rgb]
    if bg_hex not in cores_hex and cores_hex:
        bg_hex = cores_hex[0]
    acento = max(
        (c for c, _ in cores_rgb),
        key=lambda c: float(np.max(c) - np.min(c)) + 0.15 * float(np.mean(c)),
        default=_cor_fundo_dominante(arr_rgb),
    )
    return {
        "fundo_hex": bg_hex,
        "secundaria_hex": cores_hex[1] if len(cores_hex) > 1 else bg_hex,
        "acento_hex": _rgb_para_hex(acento),
        "cores_hex": cores_hex[:4],
    }


def _segmentar_foreground(im_trab: Image.Image, arr_rgb: np.ndarray, masc_texto: np.ndarray) -> np.ndarray:
    h, w = arr_rgb.shape[:2]
    bg_rgb = _cor_fundo_dominante(arr_rgb)
    masc_cor = np.linalg.norm(arr_rgb.astype(float) - bg_rgb.astype(float), axis=2) > 28.0
    masc_rembg = np.zeros((h, w), dtype=bool)
    rb = _obter_rembg_sessao()
    if rb is not None:
        try:
            rembg_mod, sess = rb
            m_im = rembg_mod.remove(im_trab, session=sess, only_mask=True)
            m_arr = np.asarray(m_im.resize((w, h), Image.BILINEAR))
            masc_rembg = m_arr > 120
        except Exception:
            masc_rembg = np.zeros((h, w), dtype=bool)

    frac_rb = float(np.mean(masc_rembg))
    masc_bruta = masc_rembg if frac_rb >= 0.025 else masc_cor
    masc_herois = masc_bruta & (~masc_texto)
    if float(np.mean(masc_herois)) < 0.015:
        masc_herois = (masc_cor | masc_rembg) & (~masc_texto)

    if _motores_disponiveis()["opencv"]:
        import cv2  # type: ignore
        k3 = np.ones((3, 3), np.uint8)
        m_u8 = (masc_herois.astype(np.uint8)) * 255
        m_u8 = cv2.morphologyEx(m_u8, cv2.MORPH_OPEN, k3)
        m_u8 = cv2.morphologyEx(m_u8, cv2.MORPH_CLOSE, k3)
        masc_herois = m_u8 > 127
    return masc_herois


def _calcular_luminancia(arr_rgb: np.ndarray) -> np.ndarray:
    if _motores_disponiveis()["opencv"]:
        import cv2  # type: ignore
        lab = cv2.cvtColor(arr_rgb, cv2.COLOR_RGB2LAB)
        lum = cv2.GaussianBlur(lab[:, :, 0].astype(np.float32), (21, 21), 0)
        return lum * (100.0 / 255.0)
    return 0.2126 * arr_rgb[:, :, 0] + 0.7152 * arr_rgb[:, :, 1] + 0.0722 * arr_rgb[:, :, 2]


def _analisar_luz_sombra_px(arr_rgb: np.ndarray, masc_herois: np.ndarray) -> dict[str, Any]:
    lum = _calcular_luminancia(arr_rgb)
    h, w = lum.shape
    medias = np.zeros((3, 3))
    for r in range(3):
        for c in range(3):
            medias[r, c] = float(np.mean(lum[r * h // 3 : (r + 1) * h // 3, c * w // 3 : (c + 1) * w // 3]))
    idx_max = np.unravel_index(int(np.argmax(medias)), medias.shape)
    nomes_q = [
        ["topo_esquerdo", "topo_centro", "topo_direito"],
        ["centro_esquerdo", "centro", "centro_direito"],
        ["base_esquerdo", "base_centro", "base_direito"],
    ]
    pk_y, pk_x = np.unravel_index(int(np.argmax(lum)), lum.shape)
    gx = float(np.mean(lum[:, w // 2 :]) - np.mean(lum[:, : w // 2]))
    gy = float(np.mean(lum[h // 2 :, :]) - np.mean(lum[: h // 2, :]))
    ang = round(math.degrees(math.atan2(-gy, -gx)) % 360, 1)

    sobreposicao = float(np.mean(masc_herois[int(h * 0.22) : int(h * 0.88), : int(w * 0.70)])) > 0.10
    dx = -10 if gx >= 0 else 10
    dy = 14 if gy <= 0 else -10
    rim_score = round(float(np.std(lum)), 2)
    return {
        "quadrante_hotspot": nomes_q[idx_max[0]][idx_max[1]],
        "hotspot_xy_pct": [round(float(pk_x) / max(1, w), 3), round(float(pk_y) / max(1, h), 3)],
        "vetor_luz_graus": ang,
        "rim_light": rim_score > 12.0,
        "rim_contraste": rim_score,
        "tipo_sombra": "oclusao_colada_alfa" if sobreposicao else "contato_solo",
        "blur_sombra_px": 18 if sobreposicao else 26,
        "opacidade_sombra": 0.68 if sobreposicao else 0.45,
        "deslocamento_sombra_px": [dx, dy],
    }


def _angulo_contorno(sub_masc: np.ndarray, idx: int) -> float:
    if _motores_disponiveis()["opencv"]:
        import cv2  # type: ignore
        pts = np.column_stack(np.where(sub_masc > 0))
        if pts.shape[0] >= 25:
            rect = cv2.minAreaRect(pts[:, ::-1].astype(np.float32))
            rw, rh = rect[1]
            ang = float(rect[2])
            if rw < rh:
                ang = ang + 90.0 if ang < -45.0 else ang - 90.0
            ang = max(-18.0, min(18.0, round(ang * 0.35, 1)))
            if abs(ang) >= 1.2:
                return ang
    return -6.0 if idx % 2 == 0 else 7.0


def _classificar_semantica_planos(
    planos: list[dict[str, Any]],
    ocr: list[dict[str, Any]] | None = None,
) -> dict[str, int]:
    """Rotula cada plano como produto_heroi, selo_ou_emblema ou adorno_secundario com base em escala e geometria."""
    if not planos:
        return {"produtos": 0, "adornos": 0, "selos": 0}
    max_area = max(float(p.get("area_pct", 0.01)) for p in planos)
    ocr_ofe = [b for b in (ocr or []) if b.get("zona") in ("oferta", "titulo")]
    resumo = {"produtos": 0, "adornos": 0, "selos": 0}

    def _score_heroi(p: dict[str, Any]) -> float:
        na = float(p.get("area_pct", 0.01)) / max(1e-4, max_area)
        centro_y = 1.0 - min(1.0, abs(float(p.get("cy_pct", 0.5)) - 0.5) * 1.4)
        centro_x = 1.0 - min(1.0, abs(float(p.get("cx_pct", 0.5)) - 0.5) * 0.8)
        return 0.65 * na + 0.25 * centro_y + 0.10 * centro_x

    melhor_idx = max(range(len(planos)), key=lambda i: _score_heroi(planos[i]))
    for idx, p in enumerate(planos):
        area = float(p.get("area_pct", 0.05))
        larg = float(p.get("larg_pct", 0.25))
        rel_area = area / max(1e-4, max_area)
        cx, cy = float(p.get("cx_pct", 0.5)), float(p.get("cy_pct", 0.5))
        periferico = cx < 0.24 or cx > 0.76 or cy < 0.27 or cy > 0.78
        perto_texto = any(abs(cx - (b["x_pct"] + b["w_pct"] * 0.5)) < 0.22 and abs(cy - (b["y_pct"] + b["h_pct"] * 0.5)) < 0.20 for b in ocr_ofe)

        if idx == melhor_idx or (rel_area >= 0.48 and not periferico):
            papel = "produto_heroi"
            conf = min(0.96, 0.74 + 0.20 * rel_area)
            resumo["produtos"] += 1
        elif (area < 0.035 or larg < 0.22) and (periferico or perto_texto):
            papel = "selo_ou_emblema"
            conf = min(0.90, 0.68 + (0.14 if perto_texto else 0.08))
            resumo["selos"] += 1
        else:
            papel = "adorno_secundario"
            conf = min(0.88, 0.66 + (0.12 if periferico else 0.04))
            resumo["adornos"] += 1
        p["papel_semantico"] = papel
        p["confianca_semantica"] = round(float(conf), 2)
    return resumo


def _segmentar_planos_herois(
    masc_herois: np.ndarray,
    ocr: list[dict[str, Any]] | None = None,
) -> dict[str, Any]:
    h, w = masc_herois.shape
    planos: list[dict[str, Any]] = []
    y_off = int(h * 0.22)
    zona = masc_herois[y_off : int(h * 0.88), :]
    area_img = max(1, h * w)

    if _motores_disponiveis()["opencv"]:
        import cv2  # type: ignore
        num, labels, stats, _ = cv2.connectedComponentsWithStats(zona.astype(np.uint8), connectivity=8)
        comps = []
        area_min = max(30, int(zona.size * 0.008))
        for cid in range(1, num):
            x, y, bw, bh, area = (int(v) for v in stats[cid])
            if area < area_min:
                continue
            comps.append((cid, x, y, bw, bh, area))
        comps.sort(key=lambda c: c[2])
        if 1 <= len(comps) <= 5:
            max_w = max(c[3] for c in comps)
            for idx, (cid, x, y, bw, bh, area) in enumerate(comps[:4]):
                sub = (labels == cid).astype(np.uint8)
                x0_p = round(x / max(1, w), 3)
                y0_p = round((y_off + y) / max(1, h), 3)
                x1_p = round((x + bw) / max(1, w), 3)
                y1_p = round((y_off + y + bh) / max(1, h), 3)
                planos.append({
                    "plano": idx + 1,
                    "cx_pct": round((x + bw * 0.5) / max(1, w), 3),
                    "cy_pct": round((y_off + y + bh * 0.5) / max(1, h), 3),
                    "larg_pct": round(bw / max(1, w), 3),
                    "bbox_pct": [x0_p, y0_p, x1_p, y1_p],
                    "area_pct": round(area / area_img, 4),
                    "escala_rel": round(max(0.55, min(1.15, bw / max(1.0, max_w))), 2),
                    "angulo": _angulo_contorno(sub, idx),
                    "opacidade": round(1.0 - idx * 0.07, 2),
                })

    if not planos:
        faixas = [(0.24, 0.48), (0.46, 0.68), (0.65, 0.88)]
        for f0, f1 in faixas:
            sub = masc_herois[int(h * f0) : int(h * f1), :]
            ys, xs = np.where(sub)
            if xs.size < max(12, sub.size * 0.02):
                continue
            x0_p = round(float(np.min(xs)) / max(1, w), 3)
            x1_p = round(float(np.max(xs)) / max(1, w), 3)
            y0_p = round(float(f0 + (float(np.min(ys)) / max(1, sub.shape[0])) * (f1 - f0)), 3)
            y1_p = round(float(f0 + (float(np.max(ys)) / max(1, sub.shape[0])) * (f1 - f0)), 3)
            planos.append({
                "plano": len(planos) + 1,
                "cx_pct": round(float(np.mean(xs)) / max(1, w), 3),
                "cy_pct": round(float(f0 + (np.mean(ys) / max(1, sub.shape[0])) * (f1 - f0)), 3),
                "larg_pct": round(float(np.max(xs) - np.min(xs)) / max(1, w), 3),
                "bbox_pct": [x0_p, y0_p, x1_p, y1_p],
                "area_pct": round(float(xs.size) / area_img, 4),
                "escala_rel": round(1.0 - len(planos) * 0.12, 2),
                "angulo": _angulo_contorno(sub, len(planos)),
                "opacidade": round(1.0 - len(planos) * 0.07, 2),
            })

    if not planos:
        planos = [{
            "plano": 1, "cx_pct": 0.5, "cy_pct": 0.48, "larg_pct": 0.42,
            "bbox_pct": [0.29, 0.28, 0.71, 0.68], "area_pct": 0.168,
            "escala_rel": 1.0, "angulo": 0.0, "opacidade": 1.0,
        }]

    resumo_sem = _classificar_semantica_planos(planos, ocr=ocr)
    xs_c = [p["cx_pct"] for p in planos if p.get("papel_semantico") == "produto_heroi"] or [p["cx_pct"] for p in planos]
    em_arco = len(planos) >= 2 and (max(xs_c) - min(xs_c) >= 0.03 or len(planos) >= 3)
    disposicao = "pilha_diagonal_arco_s" if em_arco else "hero_central"
    return {"disposicao": disposicao, "qtd_planos": len(planos), "resumo_semantico": resumo_sem, "planos": planos}


def _intersecao_pct(a: tuple[float, float, float, float], b: tuple[float, float, float, float]) -> float:
    ix0, iy0 = max(a[0], b[0]), max(a[1], b[1])
    ix1, iy1 = min(a[2], b[2]), min(a[3], b[3])
    if ix1 <= ix0 or iy1 <= iy0:
        return 0.0
    inter = (ix1 - ix0) * (iy1 - iy0)
    area_min = max(1e-5, min((a[2] - a[0]) * (a[3] - a[1]), (b[2] - b[0]) * (b[3] - b[1])))
    return round(min(1.0, inter / area_min), 3)


def _relacao_direcional(orig: str, a: tuple[float, float, float, float], alvo: str, b: tuple[float, float, float, float]) -> dict[str, Any]:
    sobre = _intersecao_pct(a, b)
    dx = round(((a[0] + a[2]) - (b[0] + b[2])) * 0.5, 3)
    dy = round(((a[1] + a[3]) - (b[1] + b[3])) * 0.5, 3)
    if sobre >= 0.08:
        rel = "sobreposto_a"
    elif abs(dy) >= abs(dx):
        rel = "acima_de" if dy < 0 else "abaixo_de"
    else:
        rel = "a_esquerda_de" if dx < 0 else "a_direita_de"
    return {"origem": orig, "relacao": rel, "alvo": alvo, "sobreposicao_pct": round(sobre * 100, 1), "dx_pct": dx, "dy_pct": dy}


def _extrair_relacoes_espaciais(
    herois: dict[str, Any],
    ocr: list[dict[str, Any]],
    ui: dict[str, Any],
) -> dict[str, Any]:
    """Extrai grafo deterministico de relacoes espaciais, fluxo de leitura e zonas livres."""
    ancoras: list[tuple[str, tuple[float, float, float, float]]] = []
    for zona, padrao in (("titulo", (0.10, 0.06, 0.90, 0.22)), ("oferta", (0.54, 0.44, 0.92, 0.72)), ("cta", (0.20, 0.82, 0.80, 0.90))):
        if any(b.get("zona") == zona for b in ocr) or (zona == "oferta" and ui.get("oferta_aberta_sem_card")) or (zona == "cta" and ui.get("pilula_cta_rodape")):
            ancoras.append((zona, _caixa_zona_medida(ocr, zona, padrao)))

    planos_caixas: list[tuple[str, tuple[float, float, float, float]]] = []
    for idx, p in enumerate(herois.get("planos", [])):
        bb = p.get("bbox_pct") or [max(0.0, p["cx_pct"] - p["larg_pct"] * 0.5), max(0.0, p["cy_pct"] - 0.14), min(1.0, p["cx_pct"] + p["larg_pct"] * 0.5), min(1.0, p["cy_pct"] + 0.14)]
        tag = str(p.get("papel_semantico") or f"plano_{idx + 1}")
        planos_caixas.append((tag, (float(bb[0]), float(bb[1]), float(bb[2]), float(bb[3]))))

    heroi_princ = next((x for x in planos_caixas if x[0] == "produto_heroi"), planos_caixas[0])
    relacoes: list[dict[str, Any]] = []
    for nome_z, box_z in ancoras:
        relacoes.append(_relacao_direcional(nome_z, box_z, heroi_princ[0], heroi_princ[1]))
    for item_p in planos_caixas:
        if item_p is heroi_princ:
            continue
        relacoes.append(_relacao_direcional(item_p[0], item_p[1], heroi_princ[0], heroi_princ[1]))

    todas = ancoras + planos_caixas
    ordenadas = sorted(todas, key=lambda item: ((item[1][1] + item[1][3]) * 0.5, (item[1][0] + item[1][2]) * 0.5))
    fluxo: list[str] = []
    for nome, _ in ordenadas:
        if nome not in fluxo:
            fluxo.append(nome)

    quadrantes = {
        "topo_esq": (0.04, 0.08, 0.46, 0.28),
        "topo_dir": (0.54, 0.08, 0.96, 0.28),
        "meio_esq": (0.04, 0.30, 0.46, 0.72),
        "meio_dir": (0.54, 0.30, 0.96, 0.72),
        "base_esq": (0.04, 0.74, 0.46, 0.92),
        "base_dir": (0.54, 0.74, 0.96, 0.92),
    }
    ocupadas = [box for _, box in todas]
    zonas_livres = [q for q, qb in quadrantes.items() if all(_intersecao_pct(qb, ob) < 0.08 for ob in ocupadas)]
    tem_sobre = any(r["sobreposicao_pct"] >= 8.0 for r in relacoes if r["alvo"] == heroi_princ[0])
    return {
        "composicao_semantica": "integrada_com_sobreposicao" if tem_sobre else "respiro_separado",
        "fluxo_leitura": fluxo,
        "zonas_livres": zonas_livres,
        "relacoes": relacoes[:10],
    }


def _detectar_blobs_ui(arr_rgb: np.ndarray, masc_cor: np.ndarray, ocr: list[dict[str, Any]]) -> dict[str, Any]:
    h, w = masc_cor.shape
    topo = masc_cor[: int(h * 0.28), int(w * 0.14) : int(w * 0.86)]
    transicoes = int(np.sum(np.abs(np.diff((np.mean(topo, axis=1) > 0.08).astype(int)))))
    ocr_topo = [b for b in ocr if b["zona"] == "titulo"]
    titulo_3n = transicoes >= 2 or len(ocr_topo) >= 2 or float(np.mean(topo)) > 0.16

    bg_rgb = _cor_fundo_dominante(arr_rgb)
    dir_inf = arr_rgb[int(h * 0.40) : int(h * 0.86), int(w * 0.54) : int(w * 0.96)]
    dist_dir = np.linalg.norm(dir_inf.astype(float) - bg_rgb.astype(float), axis=2)
    tem_oferta_dir = float(np.mean(dist_dir > 28)) > 0.04 or any(b["zona"] == "oferta" for b in ocr)
    borda_dir = float(np.mean(dist_dir[:, 0] > 28) + np.mean(dist_dir[:, -1] > 28))
    oferta_aberta = tem_oferta_dir and borda_dir < 0.8

    rodape = masc_cor[int(h * 0.84) : int(h * 0.98), int(w * 0.18) : int(w * 0.82)]
    tem_pilula = float(np.mean(rodape)) > 0.10 or any(b["zona"] == "cta" for b in ocr)

    borda_lat = arr_rgb[: int(h * 0.68), int(w * 0.72) :]
    ondas_fundo = float(np.mean(np.linalg.norm(borda_lat.astype(float) - bg_rgb.astype(float), axis=2) > 15)) > 0.12
    return {
        "titulo_3_niveis": bool(titulo_3n),
        "oferta_aberta_sem_card": bool(oferta_aberta),
        "pilula_cta_rodape": bool(tem_pilula),
        "ondas_organicas_fundo": bool(ondas_fundo),
    }


def _identificar_componentes_novos(ui: dict[str, Any], luz: dict[str, Any]) -> list[dict[str, Any]]:
    comps: list[dict[str, Any]] = []
    if ui["titulo_3_niveis"]:
        comps.append({"id": "bloco_titulo_3_niveis_filete", "categoria": "titulos", "descricao": "Bloco tipográfico 3 níveis (tag topo + impacto + leve sobreposto + filete)"})
    if ui["oferta_aberta_sem_card"]:
        comps.append({"id": "bloco_oferta_vertical_aberto", "categoria": "cards", "descricao": "Bloco aberto de oferta vertical sem card fechado (itens + desconto + preço gigante)"})
    if ui["pilula_cta_rodape"]:
        comps.append({"id": "pilula_cta_rodape", "categoria": "botoes", "descricao": "Pílula CTA inferior centralizada com domínio e condição"})
    if ui["ondas_organicas_fundo"]:
        comps.append({"id": "ondas_organicas_fundo", "categoria": "fundos", "descricao": "Formas orgânicas laterais sobre o gradiente da marca"})
    comps.append({"id": "sombra_oclusao_colada_alfa", "categoria": "luz-sombra", "descricao": f"Sombra {luz['tipo_sombra']} colada à silhueta alfa com blur {luz['blur_sombra_px']}px"})
    return comps


def _caixa_zona_medida(ocr: list[dict[str, Any]], zona: str, padrao_pct: tuple[float, float, float, float]) -> tuple[float, float, float, float]:
    itens = [b for b in ocr if b["zona"] == zona]
    if not itens:
        return padrao_pct
    x0 = max(0.06, min(b["x_pct"] for b in itens) - 0.02)
    y0 = max(0.08, min(b["y_pct"] for b in itens) - 0.015)
    x1 = min(0.94, max(b["x_pct"] + b["w_pct"] for b in itens) + 0.02)
    y1 = min(0.96, max(b["y_pct"] + b["h_pct"] for b in itens) + 0.015)
    if x1 - x0 < 0.20:
        x0, x1 = padrao_pct[0], padrao_pct[2]
    return (x0, y0, x1, y1)


def _escalar_box(box_pct: tuple[float, float, float, float], w: int, h: int, y_min_px: int, y_max_px: int) -> list[int]:
    x0 = max(72, round(box_pct[0] * w))
    x1 = min(w - 72, round(box_pct[2] * w))
    y0 = max(y_min_px, round(box_pct[1] * h))
    y1 = min(y_max_px, max(y0 + 70, round(box_pct[3] * h)))
    return [x0, y0, max(x0 + 180, x1), y1]


def normalizar_para_formatos(anat: dict[str, Any]) -> dict[str, dict[str, Any]]:
    planos = anat["herois"]["planos"]
    ocr = anat.get("ocr_blocos", [])
    tit_pct = _caixa_zona_medida(ocr, "titulo", (0.09, 0.12, 0.91, 0.24))
    ofe_pct = _caixa_zona_medida(ocr, "oferta", (0.56, 0.49, 0.93, 0.74))
    cta_pct = _caixa_zona_medida(ocr, "cta", (0.20, 0.84, 0.80, 0.89))

    def _montar(larg: int, alt: int, y_tit0: int, y_her0: int, passo_h: int, larg_base: int, logo_xyw: list[int]) -> dict[str, Any]:
        herois = []
        for idx, p in enumerate(planos):
            lw = round(larg_base * p["escala_rel"])
            hw = lw // 2
            cx = max(hw + 48, min(larg - hw - 48, round(p["cx_pct"] * larg)))
            herois.append({
                "cx": cx,
                "cy": max(y_her0, min(alt - 260, round(y_her0 + idx * passo_h))),
                "larg_w": lw,
                "angulo": p["angulo"],
                "opacidade": p["opacidade"],
            })
        topo_p0 = herois[0]["cy"] - int((herois[0]["larg_w"] // 2) * 0.72)
        y_tit_max = max(y_tit0 + 90, topo_p0 - 24)
        tit_box = _escalar_box(tit_pct, larg, alt, y_tit0, y_tit_max)
        tit_box[3] = min(tit_box[3], y_tit_max)
        ofe_box = _escalar_box(ofe_pct, larg, alt, int(alt * 0.42), int(alt * 0.80))
        if ofe_box[2] - ofe_box[0] < 320:
            ofe_box[2] = min(larg - 72, ofe_box[0] + 340)
        return {
            "largura": larg,
            "altura": alt,
            "logo": logo_xyw,
            "titulo": tit_box,
            "herois": herois,
            "oferta": ofe_box,
            "cta": _escalar_box(cta_pct, larg, alt, int(alt * 0.81), int(alt * 0.92)),
            "legal": [96, alt - 155 if alt >= 1600 else alt - 105, larg - 96, alt - 40],
        }

    return {
        "9x16": _montar(1080, 1920, 210, 740, 215, 430, [540, 125, 260]),
        "4x5": _montar(1080, 1350, 120, 565, 165, 385, [165, 65, 210]),
        "1x1": _montar(1080, 1080, 95, 445, 140, 345, [145, 58, 185]),
    }


def _slug_arquetipo_referencia(p: Path) -> str:
    sem_data = re.sub(r"^\d{4}-\d{2}-\d{2}_", "", p.stem)
    slug = re.sub(r"[^a-zA-Z0-9]+", "_", sem_data).strip("_").lower()
    return f"anatomia_{slug[:24]}" if slug else "anatomia_ref"


def analisar_anatomia_referencia(img_path: str | Path, arquetipo_id: str | None = None) -> dict[str, Any]:
    p = Path(img_path)
    p_analise = FLOW3D.preparar_referencia_alta_definicao(p, largura_minima=1200) if FLOW3D is not None else p
    with Image.open(p) as im_orig:
        w0, h0 = im_orig.size
    with Image.open(p_analise) as im:
        wa, ha = im.size
        trab_w = min(960, max(540, wa))
        trab_h = max(200, round(trab_w * ha / max(1, wa)))
        im_trab = im.convert("RGB").resize((trab_w, trab_h), Image.Resampling.LANCZOS)
    arr_rgb = np.asarray(im_trab)
    ocr = _extrair_ocr(p_analise, wa, ha)
    masc_texto = _mascara_textos(arr_rgb.shape[:2], ocr)
    masc_herois = _segmentar_foreground(im_trab, arr_rgb, masc_texto)
    bg_rgb = _cor_fundo_dominante(arr_rgb)
    masc_cor = np.linalg.norm(arr_rgb.astype(float) - bg_rgb.astype(float), axis=2) > 28.0

    paleta = _extrair_paleta(arr_rgb, masc_herois)
    luz = _analisar_luz_sombra_px(arr_rgb, masc_herois)
    herois = _segmentar_planos_herois(masc_herois, ocr=ocr)
    ui = _detectar_blobs_ui(arr_rgb, masc_cor, ocr)
    relacoes = _extrair_relacoes_espaciais(herois, ocr, ui)
    comps = _identificar_componentes_novos(ui, luz)
    aid = arquetipo_id or (herois["disposicao"] if herois["disposicao"] != "hero_central" else _slug_arquetipo_referencia(p))
    dna_nano = NANO.extrair_dna_nano_referencia(p_analise, papel=aid, ocr_itens=ocr, masc_fg=masc_herois)
    anat: dict[str, Any] = {
        "esquema": "legoloop-conexao-artes/anatomia/v1",
        "arquetipo_id": aid,
        "referencia": p.name,
        "dimensoes_origem": [w0, h0],
        "dimensoes_analise": [wa, ha],
        "motores": _motores_disponiveis(),
        "paleta": paleta,
        "ocr_blocos_qtd": len(ocr),
        "ocr_blocos": ocr,
        "herois": herois,
        "relacoes_espaciais": relacoes,
        "luz_sombra": luz,
        "ui_detectada": ui,
        "dna_nano": dna_nano,
        "componentes_novos": comps,
        "regras_marca": {
            "logo_obrigatorio": True,
            "faixas_douradas_assinatura": True,
            "design_system_marca": True,
            "regra_estetica_bullet": True,
        },
    }
    anat["formatos"] = normalizar_para_formatos(anat)
    return anat


def gerar_sombra_colada_alfa(ativo_png: str | Path, desloc_xy: tuple[int, int] | list[int], blur_px: int, opacidade: float, out_png: str | Path) -> Path:
    pad = max(12, int(blur_px * 2 + max(abs(desloc_xy[0]), abs(desloc_xy[1]))))
    with Image.open(ativo_png) as im:
        rgba = im.convert("RGBA")
        w, h = rgba.size
        if max(w, h) > 900:
            r = 900.0 / max(w, h)
            rgba = rgba.resize((max(1, round(w * r)), max(1, round(h * r))), Image.LANCZOS)
        alfa = rgba.getchannel("A")
    tela = Image.new("RGBA", (alfa.width + pad * 2, alfa.height + pad * 2), (2, 5, 14, 0))
    alfa_op = alfa.point(lambda v: int(v * max(0.05, min(1.0, opacidade))))
    silhueta = Image.new("RGBA", alfa.size, (2, 5, 14, 255))
    silhueta.putalpha(alfa_op)
    tela.paste(silhueta, (pad + int(desloc_xy[0]), pad + int(desloc_xy[1])))
    if blur_px > 0:
        tela = tela.filter(ImageFilter.GaussianBlur(radius=float(blur_px)))
    out = Path(out_png)
    out.parent.mkdir(parents=True, exist_ok=True)
    tela.save(out)
    return out


def _desenhar_filetes_gradiente(dr: ImageDraw.ImageDraw, larg: int, alt: int) -> None:
    paradas = [(168, 135, 58), (232, 212, 139), (168, 135, 58), (201, 166, 85)]
    faixas = 24
    passo = larg / faixas
    for i in range(faixas):
        t = i / max(1, faixas - 1) * (len(paradas) - 1)
        idx = min(len(paradas) - 2, int(t))
        f = t - idx
        c = tuple(int(paradas[idx][k] * (1 - f) + paradas[idx + 1][k] * f) for k in range(3))
        x0, x1 = round(i * passo), round((i + 1) * passo)
        dr.rectangle([x0, 0, x1, 9], fill=c)
        dr.rectangle([x0, alt - 19, x1, alt], fill=c)


def gerar_planta_anatomia(anat: dict[str, Any], out_png: str | Path) -> Path:
    fmt = anat["formatos"]["9x16"]
    W, H = fmt["largura"], fmt["altura"]
    im = Image.new("RGB", (W, H), (14, 21, 34))
    dr = ImageDraw.Draw(im)
    f_tit = ImageFont.truetype(C._fonte_path("r"), 26)
    f_lbl = ImageFont.truetype(C._fonte_path("m"), 18)
    _desenhar_filetes_gradiente(dr, W, H)
    dr.text((96, 36), f"Anatomia da Arte • {anat['arquetipo_id']} (9:16)", font=f_tit, fill=(255, 255, 255))

    cores = anat.get("paleta", {}).get("cores_hex", [])
    for idx, ch in enumerate(cores[:4]):
        bx = W - 260 + idx * 44
        dr.rectangle([bx, 34, bx + 36, 66], fill=ch, outline=(255, 255, 255), width=2)

    lx, ly, lw = fmt["logo"]
    dr.rectangle([lx - lw // 2, ly - 32, lx + lw // 2, ly + 32], outline=(56, 189, 248), width=3)
    dr.text((lx - 90, ly - 10), "LOGO OBRIGATORIO", font=f_lbl, fill=(56, 189, 248))

    blocos = [
        ("BLOCO TIPOGRAFICO (3 NIVEIS + FILETE)", fmt["titulo"], (34, 197, 94)),
        (f"OFERTA • {anat['luz_sombra']['tipo_sombra']}", fmt["oferta"], (217, 188, 110)),
        ("PILULA CTA RODAPE", fmt["cta"], (244, 180, 60)),
        ("RODAPE LEGAL • CONEXAO", fmt["legal"], (148, 163, 184)),
    ]
    for rotulo, box, cor in blocos:
        dr.rectangle(box, outline=cor, width=3)
        dr.text((box[0] + 12, box[1] + 10), rotulo, font=f_lbl, fill=cor)
    for idx, h_p in enumerate(fmt["herois"]):
        hw = h_p["larg_w"] // 2
        hh = int(hw * 0.72)
        dr.rectangle([h_p["cx"] - hw, h_p["cy"] - hh, h_p["cx"] + hw, h_p["cy"] + hh], outline=(59, 130, 246), width=3)
        p_orig = anat["herois"]["planos"][idx] if idx < len(anat["herois"]["planos"]) else {}
        papel_tag = {"produto_heroi": "PRODUTO", "adorno_secundario": "ADORNO", "selo_ou_emblema": "SELO"}.get(str(p_orig.get("papel_semantico", "")), "PLANO")
        dr.text((h_p["cx"] - hw + 10, h_p["cy"] - 10), f"PLANO {idx+1} · {papel_tag} ({h_p['angulo']}°)", font=f_lbl, fill=(147, 197, 253))
    out = Path(out_png)
    out.parent.mkdir(parents=True, exist_ok=True)
    im.save(out)
    return out


def gerar_mapa_luz_anatomia(anat: dict[str, Any], ref_path: str | Path, out_png: str | Path) -> Path:
    with Image.open(ref_path) as im:
        w, h = im.size
        trab_w = 540
        trab_h = max(320, round(trab_w * h / max(1, w)))
        rgb = np.asarray(im.convert("RGB").resize((trab_w, trab_h), Image.BILINEAR))

    lum = _calcular_luminancia(rgb)
    norm = np.clip((lum - float(np.min(lum))) / max(1.0, float(np.max(lum) - np.min(lum))) * 255.0, 0, 255).astype(np.uint8)
    if _motores_disponiveis()["opencv"]:
        import cv2  # type: ignore
        mapa_bgr = cv2.applyColorMap(norm, cv2.COLORMAP_INFERNO)
        mapa_rgb = cv2.cvtColor(mapa_bgr, cv2.COLOR_BGR2RGB)
    else:
        mapa_rgb = np.stack([norm, np.clip(norm * 0.65, 0, 255).astype(np.uint8), (255 - norm)], axis=2)

    out_im = Image.fromarray(mapa_rgb)
    dr = ImageDraw.Draw(out_im)
    f_lbl = ImageFont.truetype(C._fonte_path("m"), 16)
    hx, hy = anat["luz_sombra"].get("hotspot_xy_pct", [0.5, 0.25])
    px, py = round(hx * trab_w), round(hy * trab_h)
    dr.ellipse([px - 18, py - 18, px + 18, py + 18], outline=(255, 255, 255), width=3)
    ang_rad = math.radians(float(anat["luz_sombra"].get("vetor_luz_graus", 45.0)))
    dr.line([px, py, round(px + 90 * math.cos(ang_rad)), round(py - 90 * math.sin(ang_rad))], fill=(255, 230, 110), width=4)
    dr.rectangle([0, 0, trab_w, 34], fill=(10, 15, 25))
    dr.text((12, 8), f"MAPA LUZ CIELAB • {anat['luz_sombra']['quadrante_hotspot']} • {anat['luz_sombra']['vetor_luz_graus']}°", font=f_lbl, fill=(255, 255, 255))
    out = Path(out_png)
    out.parent.mkdir(parents=True, exist_ok=True)
    out_im.save(out)
    return out


def gerar_comparativo_h2a(
    anat: dict[str, Any],
    ref_path: str | Path,
    planta_png: str | Path,
    mapa_png: str | Path,
    out_png: str | Path,
) -> Path:
    col_w, col_h = 540, 960
    tela = Image.new("RGB", (col_w * 3 + 48, col_h + 110), (12, 18, 30))
    dr = ImageDraw.Draw(tela)
    f_tit = ImageFont.truetype(C._fonte_path("r"), 22)
    f_lbl = ImageFont.truetype(C._fonte_path("m"), 15)

    with Image.open(ref_path) as im_ref:
        r_im = im_ref.convert("RGB")
        rw, rh = r_im.size
        nh = min(col_h, max(200, round(col_w * rh / max(1, rw))))
        r_red = r_im.resize((col_w, nh), Image.LANCZOS)
    r_dr = ImageDraw.Draw(r_red)
    for b in anat.get("ocr_blocos", []):
        r_dr.rectangle([round(b["x_pct"] * col_w), round(b["y_pct"] * nh), round((b["x_pct"] + b["w_pct"]) * col_w), round((b["y_pct"] + b["h_pct"]) * nh)], outline=(34, 197, 94), width=2)
    cores_sem = {"produto_heroi": (56, 189, 248), "adorno_secundario": (251, 146, 60), "selo_ou_emblema": (192, 132, 252)}
    tags_sem = {"produto_heroi": "PROD", "adorno_secundario": "ADORNO", "selo_ou_emblema": "SELO"}
    for p_h in anat["herois"]["planos"]:
        papel_s = str(p_h.get("papel_semantico", "produto_heroi"))
        cor_s = cores_sem.get(papel_s, (56, 189, 248))
        bb = p_h.get("bbox_pct")
        if bb and len(bb) == 4:
            r_dr.rectangle([round(bb[0] * col_w), round(bb[1] * nh), round(bb[2] * col_w), round(bb[3] * nh)], outline=cor_s, width=2)
            r_dr.text((round(bb[0] * col_w) + 4, max(2, round(bb[1] * nh) + 2)), tags_sem.get(papel_s, "P"), font=f_lbl, fill=cor_s)
        cx, cy = round(p_h["cx_pct"] * col_w), round(p_h["cy_pct"] * nh)
        r_dr.ellipse([cx - 12, cy - 12, cx + 12, cy + 12], outline=cor_s, width=3)

    with Image.open(mapa_png) as m_im, Image.open(planta_png) as p_im:
        m_red = m_im.convert("RGB").resize((col_w, nh), Image.LANCZOS)
        p_red = p_im.convert("RGB").resize((col_w, col_h), Image.LANCZOS)

    y_off_ref = 72 + (col_h - nh) // 2
    tela.paste(r_red, (12, y_off_ref))
    tela.paste(m_red, (24 + col_w, y_off_ref))
    tela.paste(p_red, (36 + col_w * 2, 72))

    titulos = ["1. REFERENCIA (OCR + PLANOS)", "2. MAPA LUZ & VETOR", "3. PLANTA MESTRE 9:16"]
    for i, t in enumerate(titulos):
        dr.text((16 + i * (col_w + 12), 24), t, font=f_tit, fill=(232, 212, 139))
    mot = anat.get("motores", {})
    rel_qtd = len(anat.get("relacoes_espaciais", {}).get("relacoes", []))
    sem = anat["herois"].get("resumo_semantico", {})
    dr.text((16, col_h + 82), f"Motores: OCR={mot.get('rapidocr')} • rembg={mot.get('rembg')} • cv2={mot.get('opencv')} | OCR={anat.get('ocr_blocos_qtd', 0)} | Planos={anat['herois']['qtd_planos']} (P={sem.get('produtos',0)} A={sem.get('adornos',0)} S={sem.get('selos',0)}) | Rel={rel_qtd} | Paleta={', '.join(anat.get('paleta', {}).get('cores_hex', []))}", font=f_lbl, fill=(203, 213, 225))
    out = Path(out_png)
    out.parent.mkdir(parents=True, exist_ok=True)
    tela.save(out)
    return out


def catalogar_anatomia_no_inventario(
    anat: dict[str, Any],
    planta_png: str | Path,
    campanha: str,
    raiz_bib: str | Path | None = None,
) -> list[dict[str, Any]]:
    promovidos: list[dict[str, Any]] = []
    aid = anat["arquetipo_id"]
    promovidos.append(
        C.promover_componente_fts5(
            "composicoes",
            f"Anatomia • {aid}",
            planta_png,
            campanha,
            descricao=f"Arquétipo anatomia {aid} ({anat['herois']['disposicao']}, sombra {anat['luz_sombra']['tipo_sombra']})",
            metadados={
                "arquetipo_id": aid,
                "formatos": list(anat["formatos"].keys()),
                "planta_formatos": anat["formatos"],
                "ui_detectada": anat.get("ui_detectada", {}),
                "relacoes_espaciais": anat.get("relacoes_espaciais", {}),
                "luz_sombra": anat["luz_sombra"],
                "paleta": anat.get("paleta", {}),
            },
            raiz_bib=raiz_bib,
        )
    )
    for comp in anat.get("componentes_novos", []):
        if comp["categoria"] not in C.CATEGORIAS_BIB:
            continue
        promovidos.append(
            C.promover_componente_fts5(
                comp["categoria"],
                comp["id"],
                planta_png,
                campanha,
                descricao=f"Anatomia componente {comp['id']} • {comp['descricao']}",
                metadados={"componente_id": comp["id"], "arquetipo_origem": aid},
                raiz_bib=raiz_bib,
            )
        )
    return promovidos


def _assinatura_estrutural(anat: dict[str, Any]) -> tuple[str, str, int, bool, bool]:
    planos = anat["herois"]["planos"]
    cx_med = sum(p["cx_pct"] for p in planos) / max(1, len(planos))
    lado = "esquerda" if cx_med < 0.43 else ("direita" if cx_med > 0.57 else "centro")
    ui = anat.get("ui_detectada", {})
    return (
        str(anat["herois"]["disposicao"]),
        lado,
        min(3, len(planos)),
        bool(ui.get("oferta_aberta_sem_card", False)),
        bool(ui.get("titulo_3_niveis", False)),
    )


def _pontuacao_riqueza_anatomia(anat: dict[str, Any]) -> float:
    return (
        len(anat.get("componentes_novos", [])) * 10.0
        + min(15, int(anat.get("ocr_blocos_qtd", 0)))
        + float(anat.get("luz_sombra", {}).get("rim_contraste", 0.0)) * 0.2
    )


def _selecionar_rotas_diversas(
    analises: list[tuple[Path, dict[str, Any]]],
    max_rotas: int = 3,
    preencher_ate_max: bool = True,
) -> tuple[list[tuple[Path, dict[str, Any]]], list[dict[str, Any]]]:
    clusters: dict[tuple[str, str, int, bool, bool], list[tuple[Path, dict[str, Any]]]] = {}
    for rf, anat in analises:
        sig = _assinatura_estrutural(anat)
        anat["assinatura_estrutural"] = "|".join(str(x) for x in sig)
        clusters.setdefault(sig, []).append((rf, anat))

    representantes = [max(grupo, key=lambda item: _pontuacao_riqueza_anatomia(item[1])) for grupo in clusters.values()]
    representantes.sort(key=lambda item: _pontuacao_riqueza_anatomia(item[1]), reverse=True)

    eleitas: list[tuple[Path, dict[str, Any]]] = []
    usados_nomes: set[str] = set()
    for rf, anat in representantes[:max_rotas]:
        eleitas.append((rf, anat))
        usados_nomes.add(rf.name)

    if preencher_ate_max and len(eleitas) < max_rotas:
        restantes = [(rf, anat) for rf, anat in analises if rf.name not in usados_nomes]
        while restantes and len(eleitas) < max_rotas:
            melhor = max(
                restantes,
                key=lambda item: min(
                    abs(item[1]["herois"]["planos"][0]["cx_pct"] - e[1]["herois"]["planos"][0]["cx_pct"])
                    + (0.15 if item[1]["paleta"]["fundo_hex"] != e[1]["paleta"]["fundo_hex"] else 0.0)
                    for e in eleitas
                ),
            )
            eleitas.append(melhor)
            usados_nomes.add(melhor[0].name)
            restantes.remove(melhor)

    resumo_triagem = [
        {
            "arquivo": rf.name,
            "arquetipo_id": anat["arquetipo_id"],
            "papel": anat.get("papel", "promocional"),
            "assinatura": anat["assinatura_estrutural"],
            "eleita": rf.name in usados_nomes,
            "planos": anat["herois"]["qtd_planos"],
            "ocr_blocos": anat["ocr_blocos_qtd"],
        }
        for rf, anat in analises
    ]
    return eleitas, resumo_triagem


ARQUETIPOS_CATALOGO_BASE = [
    "capa_heroica",
    "split_assimetrico",
    "destaque_lateral",
    "combo_modular",
    "tabela_faixas",
    "badge_economia",
    "grade_interfaces",
    "pilha_diagonal_arco_s",
]


def _coletar_referencias_com_papel(ref_dir: Path) -> list[tuple[Path, str]]:
    exts = {".jpg", ".jpeg", ".png", ".webp"}
    coleta: list[tuple[Path, str]] = []
    if not ref_dir.is_dir():
        return coleta
    ent_p = ref_dir.parent / "inputs-entrevista.json"
    ent = json.loads(ent_p.read_text(encoding="utf-8")) if ent_p.is_file() else {}
    capas_cfg = {Path(str(x.get("arquivo") if isinstance(x, dict) else x)).name.lower() for x in (ent.get("referencias_capa") or [])}
    promos_cfg = {Path(str(x.get("arquivo") if isinstance(x, dict) else x)).name.lower() for x in (ent.get("referencias_promocao") or [])}
    for pasta, papel_fixo in ((ref_dir / "capa", "capa"), (ref_dir / "promocionais", "promocional")):
        if pasta.is_dir():
            coleta.extend((p, papel_fixo) for p in sorted(pasta.iterdir()) if p.is_file() and p.suffix.lower() in exts)
    for p in sorted(ref_dir.iterdir()):
        if not p.is_file() or p.suffix.lower() not in exts:
            continue
        p_nm = p.name.lower()
        if p_nm in capas_cfg:
            papel = "capa"
        elif p_nm in promos_cfg:
            papel = "promocional"
        else:
            nm = p.stem.lower()
            papel = "capa" if ("capa" in nm or "cover" in nm) else "promocional"
        coleta.append((p, papel))
    return coleta


def _classificar_mecanica_oferta(reg: dict[str, Any]) -> tuple[str, list[str]]:
    faixas = reg.get("faixas") or []
    itens = reg.get("itens") or []
    if faixas:
        tem_qtd_desc = any(isinstance(f, dict) and ("desconto" in f or "qtd" in f) for f in faixas)
        if not tem_qtd_desc:
            return "grade_plataformas", ["grade_interfaces", "tabela_faixas", "combo_modular"]
        return "faixas_progressivas", ["tabela_faixas", "badge_economia", "pilha_diagonal_arco_s", "destaque_lateral"]
    if len(itens) >= 2:
        return "combo_itens", ["combo_modular", "split_assimetrico", "destaque_lateral", "pilha_diagonal_arco_s"]
    return "oferta_destaque", ["destaque_lateral", "split_assimetrico", "badge_economia"]


def _montar_cardapio_por_oferta(
    briefing: dict[str, Any],
    capa_eleita: tuple[Path, dict[str, Any]] | None,
    promos_analises: list[tuple[Path, dict[str, Any]]],
    promos_eleitas: list[tuple[Path, dict[str, Any]]],
) -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    cardapio_arq: list[dict[str, Any]] = []
    vistos: set[str] = set()
    for rf, anat in ([capa_eleita] if capa_eleita else []) + promos_eleitas + promos_analises:
        aid = anat["arquetipo_id"]
        if aid in vistos:
            continue
        vistos.add(aid)
        cardapio_arq.append({
            "arquetipo_id": aid,
            "origem": f"referencia:{rf.name}",
            "papel": anat.get("papel", "promocional"),
            "disposicao": anat["herois"]["disposicao"],
        })
    for aid in ARQUETIPOS_CATALOGO_BASE:
        if aid in vistos:
            continue
        vistos.add(aid)
        cardapio_arq.append({
            "arquetipo_id": aid,
            "origem": "catalogo_base",
            "papel": "capa" if aid == "capa_heroica" else "promocional",
            "disposicao": aid,
        })

    extras_promo = [a["arquetipo_id"] for _, a in promos_eleitas if a["arquetipo_id"] != "capa_heroica"]
    capa_id = capa_eleita[1]["arquetipo_id"] if capa_eleita else "capa_heroica"
    cardapio_ofertas: list[dict[str, Any]] = [
        {
            "codigo": "00_capa",
            "titulo": str(briefing.get("campanha") or "CAPA DA CAMPANHA"),
            "papel": "capa",
            "mecanica": "capa_campanha",
            "recomendado": capa_id,
            "alternativas": [c["arquetipo_id"] for c in cardapio_arq if c["arquetipo_id"] != capa_id][:4],
        }
    ]

    conteudo = (briefing.get("dados") or {}).get("conteudo") or {}
    anterior = capa_id
    if isinstance(conteudo, dict):
        for chave, val in conteudo.items():
            if not isinstance(val, list):
                continue
            for idx, reg in enumerate(val, 1):
                if not isinstance(reg, dict):
                    continue
                pid = str(reg.get("id") or f"{idx:02d}_{chave}")
                mecanica, base_pool = _classificar_mecanica_oferta(reg)
                pool = list(base_pool)
                if mecanica in ("combo_itens", "faixas_progressivas"):
                    for ex in reversed(extras_promo):
                        if ex not in pool:
                            pool.insert(1 if mecanica == "combo_itens" else 2, ex)
                recomendado = next((cand for cand in pool if cand != anterior), pool[0])
                anterior = recomendado
                alts_unicos: list[str] = []
                for cand in pool + [x["arquetipo_id"] for x in cardapio_arq]:
                    if cand != recomendado and cand not in alts_unicos:
                        alts_unicos.append(cand)
                cardapio_ofertas.append({
                    "codigo": pid,
                    "titulo": str(reg.get("titulo") or reg.get("nome") or pid),
                    "papel": "promocional",
                    "mecanica": mecanica,
                    "recomendado": recomendado,
                    "alternativas": alts_unicos[:4],
                })
    return cardapio_arq, cardapio_ofertas


def gerar_triagem_referencias_h2a(
    analises: list[tuple[Path, dict[str, Any]]],
    eleitas_nomes: set[str],
    out_png: str | Path,
    cardapio_ofertas: list[dict[str, Any]] | None = None,
) -> Path:
    cols = min(4, max(1, len(analises)))
    rows = max(1, math.ceil(len(analises) / cols))
    cw, ch = 360, 460
    ofertas_l = cardapio_ofertas or []
    alt_cardapio = (84 + len(ofertas_l) * 34) if ofertas_l else 0
    tela = Image.new("RGB", (cols * cw + 32, rows * ch + 96 + alt_cardapio), (12, 18, 30))
    dr = ImageDraw.Draw(tela)
    f_tit = ImageFont.truetype(C._fonte_path("r"), 22)
    f_lbl = ImageFont.truetype(C._fonte_path("m"), 14)

    qtd_capa = sum(1 for _, a in analises if a.get("papel") == "capa")
    qtd_promo = len(analises) - qtd_capa
    dr.text(
        (20, 20),
        f"TRIAGEM ESTRATIFICADA P4 · CAPA={qtd_capa} • PROMO={qtd_promo} • ELEITAS={len(eleitas_nomes)} • OFERTAS={len(ofertas_l)}",
        font=f_tit,
        fill=(232, 212, 139),
    )

    for idx, (rf, anat) in enumerate(analises):
        r, c = divmod(idx, cols)
        x0, y0 = 16 + c * cw, 76 + r * ch
        papel = str(anat.get("papel", "promocional"))
        eleita = rf.name in eleitas_nomes
        borda = (56, 189, 248) if (eleita and papel == "capa") else ((232, 212, 139) if eleita else (71, 85, 105))
        dr.rectangle([x0 + 6, y0 + 6, x0 + cw - 10, y0 + ch - 10], fill=(20, 29, 46), outline=borda, width=3 if eleita else 1)
        with Image.open(rf) as im:
            thumb = im.convert("RGB")
            thumb.thumbnail((cw - 36, ch - 120), Image.LANCZOS)
            tela.paste(thumb, (x0 + (cw - thumb.width) // 2, y0 + 44))
        status_txt = ("ELEITA CAPA" if eleita else "DEDUP CAPA") if papel == "capa" else ("ELEITA ROTA" if eleita else "DEDUP • FTS5")
        dr.text((x0 + 18, y0 + 16), f"{status_txt} • {rf.name[:22]}", font=f_lbl, fill=borda)
        dr.text((x0 + 18, y0 + ch - 58), f"{papel} • {anat['herois']['disposicao']} • p={anat['herois']['qtd_planos']} • ocr={anat['ocr_blocos_qtd']}", font=f_lbl, fill=(203, 213, 225))

    if ofertas_l:
        y_tab = 84 + rows * ch
        dr.rectangle([20, y_tab, cols * cw + 12, y_tab + alt_cardapio - 16], fill=(17, 25, 40), outline=(51, 65, 85), width=1)
        dr.text((34, y_tab + 14), "CARDAPIO DE ARQUETIPOS POR OFERTA (P4 · Anatomia)", font=f_tit, fill=(232, 212, 139))
        for i, item in enumerate(ofertas_l):
            yi = y_tab + 54 + i * 34
            cor_rec = (56, 189, 248) if item["papel"] == "capa" else (232, 212, 139)
            alts_s = ", ".join(item.get("alternativas", [])[:2])
            dr.text((34, yi), f"{item['codigo'][:22]:22s} | {item['mecanica'][:18]:18s} -> {item['recomendado']}", font=f_lbl, fill=cor_rec)
            dr.text((min(cols * cw - 340, 740), yi), f"Alt: {alts_s}", font=f_lbl, fill=(148, 163, 184))

    out = Path(out_png)
    out.parent.mkdir(parents=True, exist_ok=True)
    tela.save(out)
    return out


def executar_etapa_anatomia(
    proj: Path,
    raiz_bib: str | Path | None = None,
    gravar_h2a: bool = True,
    data_override: str | None = None,
) -> dict[str, Any]:
    data = data_override or C.resolver_data_projeto(proj)
    brief_p = proj / "00-briefing" / "briefing.json"
    briefing = json.loads(brief_p.read_text(encoding="utf-8")) if brief_p.is_file() else {"campanha": proj.name}
    camp = str(briefing.get("campanha", proj.name))
    conceito_dir = proj / "02-conceito"
    conceito_dir.mkdir(parents=True, exist_ok=True)
    ref_dir = proj / "00-briefing" / "referencias"
    refs_papel = _coletar_referencias_com_papel(ref_dir)
    refs = [rf for rf, _ in refs_papel]

    analises: list[tuple[Path, dict[str, Any]]] = []
    ids_usados: set[str] = set()
    primeira_promo = next((rf for rf, p in refs_papel if p == "promocional"), None)
    for rf, papel in refs_papel:
        aid = "pilha_diagonal_arco_s" if (papel == "promocional" and rf == primeira_promo and "pilha_diagonal_arco_s" not in ids_usados) else None
        anat = analisar_anatomia_referencia(rf, arquetipo_id=aid)
        anat["papel"] = papel
        base_id = anat["arquetipo_id"]
        if base_id in ids_usados:
            suf = re.sub(r"[^a-zA-Z0-9]+", "_", re.sub(r"^\d{4}-\d{2}-\d{2}_", "", rf.stem)).strip("_").lower()[:16] or "ref"
            cand_id = f"{base_id}_{suf}"
            idx_dup = 2
            while cand_id in ids_usados:
                cand_id = f"{base_id}_{suf}_{idx_dup}"
                idx_dup += 1
            base_id = cand_id
            anat["arquetipo_id"] = base_id
        ids_usados.add(base_id)
        analises.append((rf, anat))

    capas_analises = [(rf, anat) for rf, anat in analises if anat.get("papel") == "capa"]
    promos_analises = [(rf, anat) for rf, anat in analises if anat.get("papel") != "capa"]

    capas_eleitas, triagem_capas = _selecionar_rotas_diversas(capas_analises, max_rotas=1, preencher_ate_max=False) if capas_analises else ([], [])
    promos_eleitas, triagem_promos = _selecionar_rotas_diversas(promos_analises, max_rotas=3) if promos_analises else ([], [])

    triagem_por_arq = {t["arquivo"]: t for t in (triagem_capas + triagem_promos)}
    triagem_refs = [triagem_por_arq[rf.name] for rf, _ in analises]
    eleitas = capas_eleitas + promos_eleitas
    eleitas_nomes = {rf.name for rf, _ in eleitas}
    capa_eleita_par = capas_eleitas[0] if capas_eleitas else None
    cardapio_arq, cardapio_ofertas = _montar_cardapio_por_oferta(briefing, capa_eleita_par, promos_analises, promos_eleitas)

    assinaturas_catalogadas: set[str] = set()
    anatomias, plantas, mapas_luz, comparativos, comps_novos, inv_reuso = [], [], [], [], [], []

    anat_dir = conceito_dir / "anatomia"
    dir_plantas = anat_dir / "plantas"
    dir_mapas = anat_dir / "mapas-luz"
    dir_comp = anat_dir / "comparativos"
    dir_json = anat_dir / "json"
    for sub in (dir_plantas, dir_mapas, dir_comp, dir_json):
        sub.mkdir(parents=True, exist_ok=True)

    alvos = eleitas if eleitas else []
    for rf, anat in analises:
        papel_p = anat.get("papel", "promocional")
        sig = f"{papel_p}:{anat.get('assinatura_estrutural', anat['arquetipo_id'])}"
        eh_eleita = rf.name in eleitas_nomes
        if not eh_eleita and sig in assinaturas_catalogadas:
            continue
        assinaturas_catalogadas.add(sig)
        pref = "capa" if papel_p == "capa" else "promo"
        base = f"{data}_{pref}_{anat['arquetipo_id']}"
        planta = dir_plantas / f"{base}-planta.png"
        gerar_planta_anatomia(anat, planta)
        (dir_json / f"{base}.json").write_text(json.dumps(anat, ensure_ascii=False, indent=2), encoding="utf-8")
        catalogar_anatomia_no_inventario(anat, planta, camp, raiz_bib=raiz_bib)
        if eh_eleita:
            mapa = dir_mapas / f"{base}-mapa-luz.png"
            comp = dir_comp / f"{base}-comparativo-p4.png"
            gerar_mapa_luz_anatomia(anat, rf, mapa)
            gerar_comparativo_h2a(anat, rf, planta, mapa, comp)
            anatomias.append(anat)
            plantas.append(str(planta.relative_to(proj)).replace("\\", "/"))
            mapas_luz.append(str(mapa.relative_to(proj)).replace("\\", "/"))
            comparativos.append(str(comp.relative_to(proj)).replace("\\", "/"))
            comps_novos.extend(anat["componentes_novos"])

    triagem_rel = ""
    if analises:
        triagem_png = conceito_dir / f"{data}_anatomia-triagem-referencias-p4.png"
        gerar_triagem_referencias_h2a(analises, eleitas_nomes, triagem_png, cardapio_ofertas=cardapio_ofertas)
        triagem_rel = str(triagem_png.relative_to(proj)).replace("\\", "/")
    if not refs:
        inv_reuso = C.buscar_biblioteca_fts5("anatomia OR composicoes", limite=8, raiz_bib=raiz_bib)

    rotas_p = [a["arquetipo_id"] for _, a in promos_eleitas] + [x["nome"] for x in inv_reuso] + ["split_assimetrico", "destaque_lateral", "combo_modular"]
    rotas_plan = [{"rota": f"rota-{chr(65 + i)}", "arquetipo": rotas_p[i]} for i in range(3)]
    resumo = {
        "esquema": "legoloop-conexao-artes/anatomia-p4/v1",
        "status": "aguardando_p4",
        "data": data,
        "total_referencias": len(refs),
        "referencias_analisadas": len(analises),
        "capa_eleita": capa_eleita_par[0].name if capa_eleita_par else None,
        "promocionais_eleitas": [rf.name for rf, _ in promos_eleitas],
        "eleitas": [rf.name for rf, _ in alvos],
        "triagem_p4": triagem_rel,
        "triagem_referencias": triagem_refs,
        "cardapio_arquetipos": cardapio_arq,
        "cardapio_ofertas": cardapio_ofertas,
        "plantas": plantas,
        "mapas_luz": mapas_luz,
        "comparativos_p4": comparativos,
        "anatomias": anatomias,
        "componentes_novos": comps_novos,
        "inventario_reutilizado": inv_reuso,
        "rotas_planejadas": rotas_plan,
    }
    if gravar_h2a:
        (conceito_dir / "anatomia-aprovada.json").write_text(json.dumps(resumo, ensure_ascii=False, indent=2), encoding="utf-8")
    return resumo


def main() -> int:
    if len(sys.argv) < 2:
        print("Uso: 2026-12-06_anatomia-arte.py <pasta-do-projeto>", file=sys.stderr)
        return 2
    proj = C.garantir_scaffold(sys.argv[1])
    resumo = executar_etapa_anatomia(proj)
    C.rodar_leia_me(proj, resumo["data"])
    C.atualizar_memoria(
        proj,
        "n03a_anatomia_arte",
        "aguardando_p4",
        "Validar comparativos P4 · Anatomia e plantas em 02-conceito/anatomia-aprovada.json antes de seguir para n03_conceito.",
        artefatos={"anatomia_aprovada": "02-conceito/anatomia-aprovada.json"},
    )
    print(json.dumps({"ok": True, "plantas": len(resumo["plantas"]), "comparativos": len(resumo["comparativos_p4"]), "rotas": len(resumo["rotas_planejadas"])}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
