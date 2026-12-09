#!/usr/bin/env python3
"""Pipeline de Upscale, Contornos Poligonais e Ativos 3D via Google Flow (Chroma + rembg/despill).

Unifica três responsabilidades determinísticas para o Motor Autônomo 3.0:
1. Upscale pré-análise (>= 1200px) com realce bilateral/unsharp para OCR e bordas nítidas.
2. Segmentação de contorno poligonal real (rembg + cv2.findContours + approxPolyDP).
3. Recorte de ativos 3D gerados no Google Flow sobre fundo verde (#00FF00) com rembg +
   despill verde + indexação FTS5 em `biblioteca-design.sqlite` (`adornos-3d`).
"""

from __future__ import annotations

import hashlib
import importlib.util
import json
import sys
from pathlib import Path
from typing import Any

import cv2
import numpy as np
from PIL import Image

PASTA_SCRIPTS = Path(__file__).resolve().parent


def _carregar_comum():
    spec = importlib.util.spec_from_file_location("conexao_comum", PASTA_SCRIPTS / "2026-12-05_comum.py")
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    sys.modules["conexao_comum"] = mod
    spec.loader.exec_module(mod)
    return mod


def _obter_rembg():
    cache = getattr(sys, "_LEGOLOOP_FLOW_REMBG", None)
    if cache is False:
        return None
    if cache is not None:
        return cache
    try:
        import rembg  # type: ignore

        cache = (rembg, rembg.new_session("u2net"))
    except Exception:
        cache = False
    setattr(sys, "_LEGOLOOP_FLOW_REMBG", cache)
    return cache if cache is not False else None


def preparar_referencia_alta_definicao(
    img_path: str | Path,
    cache_dir: str | Path | None = None,
    largura_minima: int = 1200,
) -> Path:
    """Executa upscale Lanczos4 + realce suave de nitidez se a referência tiver baixa resolução."""
    src = Path(img_path)
    with Image.open(src) as im:
        rgb = im.convert("RGB")
        w0, h0 = rgb.size
        if w0 >= largura_minima:
            return src
        fator = max(2, int(np.ceil(largura_minima / max(1, w0))))
        w_up, h_up = w0 * fator, h0 * fator
        arr = np.asarray(rgb)

    up = cv2.resize(arr, (w_up, h_up), interpolation=cv2.INTER_LANCZOS4)
    # Unsharp mask limpo no canal L para recuperar legibilidade OCR sem halo excessivo
    lab = cv2.cvtColor(up, cv2.COLOR_RGB2LAB)
    l_ch, a_ch, b_ch = cv2.split(lab)
    clahe = cv2.createCLAHE(clipLimit=1.6, tileGridSize=(8, 8))
    l_eq = clahe.apply(l_ch)
    l_mix = cv2.addWeighted(l_ch, 0.72, l_eq, 0.28, 0)
    blur = cv2.GaussianBlur(l_mix, (0, 0), sigmaX=1.4)
    l_sharp = cv2.addWeighted(l_mix, 1.45, blur, -0.45, 0)
    final_rgb = cv2.cvtColor(cv2.merge([l_sharp, a_ch, b_ch]), cv2.COLOR_LAB2RGB)

    destino_dir = Path(cache_dir) if cache_dir else src.parent / "_upscale_cache"
    destino_dir.mkdir(parents=True, exist_ok=True)
    out = destino_dir / f"{src.stem}_up{w_up}x{h_up}.png"
    Image.fromarray(final_rgb).save(out, format="PNG")
    return out


def extrair_contorno_poligonal_regiao(
    arr_rgb: np.ndarray,
    rect_pct: list[float],
    masc_u2net: np.ndarray | None = None,
    max_pontos: int = 36,
) -> list[list[float]]:
    """Extrai polígono real normalizado [u, v] do elemento dentro da caixa normalizada."""
    h, w = arr_rgb.shape[:2]
    u0, v0, u1, v1 = rect_pct
    x0 = max(0, int(round(u0 * w)))
    y0 = max(0, int(round(v0 * h)))
    x1 = min(w, int(round(u1 * w)))
    y1 = min(h, int(round(v1 * h)))
    if x1 - x0 < 14 or y1 - y0 < 14:
        return []

    roi = arr_rgb[y0:y1, x0:x1]
    rh, rw = roi.shape[:2]
    masc = None
    if masc_u2net is not None:
        sub_m = masc_u2net[y0:y1, x0:x1].astype(np.uint8) * 255
        frac = float(np.mean(sub_m > 127))
        if 0.08 <= frac <= 0.88:
            masc = sub_m

    if masc is None:
        # Contraste local em LAB frente à borda do próprio bloco (robusto para selos, placas e objetos 3D)
        borda = np.concatenate([roi[0, :], roi[-1, :], roi[:, 0], roi[:, -1]], axis=0)
        bg = np.median(borda.astype(np.float32), axis=0)
        diff = np.linalg.norm(roi.astype(np.float32) - bg, axis=2)
        lim = max(22.0, float(np.percentile(diff, 38)))
        masc = ((diff >= lim).astype(np.uint8)) * 255

    k = np.ones((3, 3), np.uint8)
    masc = cv2.morphologyEx(masc, cv2.MORPH_CLOSE, k, iterations=2)
    masc = cv2.morphologyEx(masc, cv2.MORPH_OPEN, k, iterations=1)
    cnts, _ = cv2.findContours(masc, cv2.RETR_EXTERNAL, cv2.CHAIN_APPROX_SIMPLE)
    if not cnts:
        return []
    maior = max(cnts, key=cv2.contourArea)
    area_roi = float(max(1, rw * rh))
    if cv2.contourArea(maior) < area_roi * 0.06:
        return []

    eps = 0.014 * cv2.arcLength(maior, True)
    approx = cv2.approxPolyDP(maior, eps, True)
    if len(approx) > max_pontos:
        passo = max(1, len(approx) // max_pontos)
        approx = approx[::passo]
    pts = [
        [round((x0 + float(pt[0][0])) / max(1, w), 4), round((y0 + float(pt[0][1])) / max(1, h), 4)]
        for pt in approx
    ]
    return pts if len(pts) >= 4 else []


def segmentar_mascara_global(img_path: str | Path) -> tuple[np.ndarray, np.ndarray]:
    """Carrega imagem em alta definição e retorna (arr_rgb, mascara_booleana_u2net)."""
    with Image.open(img_path) as im:
        rgb = im.convert("RGB")
        arr = np.asarray(rgb)
    rb = _obter_rembg()
    masc = np.zeros(arr.shape[:2], dtype=bool)
    if rb is not None:
        try:
            rembg_mod, sess = rb
            m_im = rembg_mod.remove(rgb, session=sess, only_mask=True)
            masc = np.asarray(m_im.resize((arr.shape[1], arr.shape[0]), Image.BILINEAR)) > 110
        except Exception:
            pass
    return arr, masc


def despill_verde_avancado(rgba_img: Image.Image) -> Image.Image:
    """Remove fundo verde chroma (#00FF00) e neutraliza halo esverdeado mantendo borda suave."""
    arr = np.asarray(rgba_img.convert("RGBA")).astype(np.float32)
    r, g, b, a = arr[..., 0], arr[..., 1], arr[..., 2], arr[..., 3]
    mx_rb = np.maximum(r, b)
    gd = g - mx_rb

    # Remove pixel fortemente verde e aplica feather proporcional na transicao
    arr[..., 3] = np.where(gd > 68.0, 0.0, np.where(gd > 26.0, a * np.clip(1.0 - (gd - 26.0) / 42.0, 0.0, 1.0), a))
    # Despill de cor para zerar contaminacao verde na quina de vidro/metal
    arr[..., 1] = np.where(gd > 4.0, np.minimum(g, mx_rb + gd * 0.18), g)
    out = Image.fromarray(np.clip(arr, 0, 255).astype(np.uint8), "RGBA")

    # Erode minimo de 1px apenas onde houver transparencia parcial para limpar serrilhado
    arr_f = np.asarray(out)
    alfa_u8 = arr_f[:, :, 3]
    if int((alfa_u8 > 20).sum()) > 100:
        suave = cv2.GaussianBlur(alfa_u8, (3, 3), 0.6)
        arr_f = arr_f.copy()
        arr_f[:, :, 3] = np.where(alfa_u8 < 245, np.minimum(alfa_u8, suave), alfa_u8)
        out = Image.fromarray(arr_f, "RGBA")
    return out


def recortar_chroma_flow_png(
    entrada_path: str | Path,
    saida_png: str | Path,
    largura_max: int = 960,
    campanha_slug: str = "global",
    categoria_id: str = "adorno_3d",
    descricao: str = "",
    indexar_fts5: bool = True,
    raiz_bib: str | Path | None = None,
) -> Path:
    """Recorta ativo 3D gerado no Google Flow via rembg + despill verde e cataloga no FTS5."""
    src = Path(entrada_path)
    out = Path(saida_png)
    out.parent.mkdir(parents=True, exist_ok=True)

    with Image.open(src) as im:
        rgba = im.convert("RGBA")

    rb = _obter_rembg()
    if rb is not None:
        rembg_mod, sess = rb
        rgba = rembg_mod.remove(rgba, session=sess)
    rec = despill_verde_avancado(rgba)

    alfa = rec.getchannel("A")
    bb = alfa.point(lambda v: 255 if v > 18 else 0).getbbox()
    if bb:
        rec = rec.crop(bb)
    if max(rec.size) > largura_max:
        rec.thumbnail((largura_max, largura_max), Image.Resampling.LANCZOS)
    rec.save(out, format="PNG")

    if indexar_fts5:
        C = _carregar_comum()
        C.promover_componente_fts5(
            categoria="adornos-3d",
            nome=out.stem,
            arquivo_origem=out,
            campanha_origem=campanha_slug,
            descricao=descricao or out.stem,
            metadados={
                "origem": "google_flow_chroma_rembg",
                "categoria_id": categoria_id,
                "largura": rec.width,
                "altura": rec.height,
                "despill_verde": True,
            },
            raiz_bib=raiz_bib,
        )
    return out


def especificar_lote_flow_3d(
    assets_dir: str | Path,
    cor_primaria: str = "#1E4B9A",
    cor_destaque: str = "#C9A655",
) -> dict[str, Any]:
    """Gera manifesto com prompts chroma #00FF00 para Google Flow e mapeia recortes prontos."""
    raiz = Path(assets_dir) / "flow-3d"
    brutos = raiz / "brutos"
    recortados = raiz / "recortados"
    brutos.mkdir(parents=True, exist_ok=True)
    recortados.mkdir(parents=True, exist_ok=True)

    especs = [
        {
            "id": "moeda_topo_esq_3d",
            "titulo": "flow_3d_moeda_percent_royal",
            "aspect_ratio": "1:1",
            "prompt": (
                f"Isolated 3D sculpted glossy ceramic and brushed gold emblem icon of a percentage coin, "
                f"deep royal sapphire blue ({cor_primaria}) glazed center with thick beveled metallic gold rim ({cor_destaque}), "
                f"raised pure white embossed '%' symbol with soft studio rim reflections and drop highlights, "
                f"tilted 20 degrees dynamically, centered, solid pure flat chromakey green background #00FF00, "
                f"no cast shadow on background, ultra sharp Octane 3D product render"
            ),
        },
        {
            "id": "placa_titulo_3d",
            "titulo": "flow_3d_placa_curva_titulo",
            "aspect_ratio": "16:9",
            "prompt": (
                f"Isolated 3D curved luxury retail header banner plaque ribbon, deep navy sapphire blue glossy body ({cor_primaria}) "
                f"with thick beveled brushed champagne gold border frame ({cor_destaque}), clean blank empty face with NO text and NO letters, "
                f"studio top-left specular highlight, centered, solid pure flat chromakey green background #00FF00, "
                f"no shadows on green background, ultra crisp Octane 3D render"
            ),
        },
        {
            "id": "selo_medalhao_3d",
            "titulo": "flow_3d_medalhao_oferta_ouro",
            "aspect_ratio": "1:1",
            "prompt": (
                f"Isolated 3D thick brushed champagne gold circular badge emblem ({cor_destaque}) with satin royal blue inner ring ({cor_primaria}), "
                f"blank clean empty face with NO text and NO numbers, luxury dental campaign commercial 3D seal, "
                f"studio bevel highlights, centered, solid pure flat chromakey green background #00FF00, no background shadow"
            ),
        },
        {
            "id": "anel_halo_3d",
            "titulo": "flow_3d_anel_halo_orbital",
            "aspect_ratio": "1:1",
            "prompt": (
                f"Isolated 3D double orbital torus ring halo, sleek metallic gold ring ({cor_destaque}) interlocked with thin glowing royal blue glass ring ({cor_primaria}), "
                f"tilted in 3D space, centered, solid pure flat chromakey green background #00FF00, ultra sharp Octane studio render"
            ),
        },
    ]

    ativos_prontos: dict[str, str] = {}
    for item in especs:
        aid = item["id"]
        rec_p = recortados / f"{aid}.png"
        # Auto-recorte automatico se o arquivo bruto do Flow tiver chegado na pasta brutos/
        if not rec_p.is_file():
            for ext in (".png", ".jpg", ".jpeg", ".webp"):
                cand = brutos / f"{aid}{ext}"
                if cand.is_file():
                    recortar_chroma_flow_png(cand, rec_p, categoria_id=aid, descricao=item["prompt"][:120], indexar_fts5=False)
                    break
        # Copia ou usa variantes de moeda se existir moeda principal
        if not rec_p.is_file() and aid in ("moeda_topo_dir_3d", "moeda_foco_3d"):
            base_m = recortados / "moeda_topo_esq_3d.png"
            if base_m.is_file():
                rec_p = base_m
        if rec_p.is_file():
            ativos_prontos[aid] = str(rec_p)

    # Espelha moedas adicionais caso moeda principal esteja pronta
    if "moeda_topo_esq_3d" in ativos_prontos:
        ativos_prontos.setdefault("moeda_topo_dir_3d", ativos_prontos["moeda_topo_esq_3d"])
        ativos_prontos.setdefault("moeda_foco_3d", ativos_prontos["moeda_topo_esq_3d"])

    manifesto = {
        "esquema": "legoloop-conexao-artes/flow-3d/v1",
        "brutos_dir": str(brutos),
        "recortados_dir": str(recortados),
        "prompts": especs,
        "ativos_recortados": ativos_prontos,
    }
    (raiz / "lote-prompts-flow.json").write_text(json.dumps(manifesto, ensure_ascii=False, indent=2), encoding="utf-8")
    return manifesto
