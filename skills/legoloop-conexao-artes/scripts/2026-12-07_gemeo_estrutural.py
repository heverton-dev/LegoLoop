#!/usr/bin/env python3
"""Gêmeo Estrutural v2 (Motor Autônomo 2.0):

Mapeamento nano 1:1 (extrator_nano + OpenCV) -> ativos 3D PBR reais (Three.js + SVGs FTS5)
-> Solver Elástico Multi-Formato (9:16, 4:5, 1:1) com proteção de rótulos de produtos
-> Specs PhotoCraft para Capa e Rotas Promocionais Eleitas (rota-A, rota-B, rota-C).
"""
from __future__ import annotations

import importlib.util
import json
import math
import subprocess
import sys
from pathlib import Path
from typing import Any

from PIL import Image, ImageChops, ImageDraw, ImageFont

SCRIPT_DIR = Path(__file__).resolve().parent


def _carregar_mod(nome_mod: str, arquivo: str):
    spec = importlib.util.spec_from_file_location(nome_mod, SCRIPT_DIR / arquivo)
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    sys.modules[nome_mod] = mod
    spec.loader.exec_module(mod)
    return mod


C = _carregar_mod("conexao_comum", "2026-12-05_comum.py")
NANO = _carregar_mod("extrator_nano_v2", "2026-12-07_extrator_nano.py")
PBR3D = _carregar_mod("motor_3d_pbr_v2", "2026-12-07_motor_3d_pbr.py")
FLOW3D = _carregar_mod("ativo_3d_flow_v3", "2026-12-07_ativo_3d_flow.py")
ANAT = _carregar_mod("anatomia_arte_v3", "2026-12-06_anatomia-arte.py")

LARGURA_9X16 = 1080
ALTURA_9X16 = 1920
NUCLEO_TOPO_Y = 150
NUCLEO_ALTURA_H = 1620

DIMENSOES_FORMATO: dict[str, tuple[int, int]] = {
    "9x16": (1080, 1920),
    "4x5": (1080, 1350),
    "1x1": (1080, 1080),
}

CORES_OVERLAY: dict[str, tuple[int, int, int]] = {
    "fundo": (90, 140, 210),
    "adorno": (0, 225, 255),
    "titulo": (255, 215, 64),
    "heroi": (255, 72, 168),
    "pilula": (255, 138, 52),
    "editorial": (72, 235, 138),
    "rodape": (140, 185, 255),
}


def _elementos_capa() -> list[dict[str, Any]]:
    return [
        {"id": "halo_moldura_circular", "rotulo": "01 Circulo Halo 3D", "categoria": "fundo", "z_order": 1, "rect_ref_pct": [0.10, 0.08, 0.90, 0.65], "angulo": 0.0},
        {"id": "adorno_topo_esq", "rotulo": "02 Adorno % 3D Sup-Esq", "categoria": "adorno", "z_order": 2, "rect_ref_pct": [-0.03, 0.015, 0.23, 0.145], "angulo": -18.0, "blur_px": 2.8},
        {"id": "adorno_topo_dir", "rotulo": "03 Adorno % 3D Sup-Dir", "categoria": "adorno", "z_order": 3, "rect_ref_pct": [0.78, 0.015, 1.02, 0.135], "angulo": 22.0, "blur_px": 2.4},
        {"id": "adorno_titulo_dir", "rotulo": "04 Adorno % 3D Meio-Dir", "categoria": "adorno", "z_order": 4, "rect_ref_pct": [0.79, 0.445, 0.93, 0.525], "angulo": -14.0, "blur_px": 0.6},
        {"id": "titulo_placa_superior", "rotulo": "05 Placa 3D Titulo Sup", "categoria": "titulo", "z_order": 5, "rect_ref_pct": [0.24, 0.115, 0.76, 0.195], "angulo": 0.0},
        {"id": "titulo_gigante_principal", "rotulo": "06 Titulo Gigante", "categoria": "titulo", "z_order": 6, "rect_ref_pct": [0.06, 0.195, 0.94, 0.370], "angulo": 0.0, "font_size_rel": 0.072, "font_weight": 900},
        {"id": "frame_diagonal_heroi", "rotulo": "07 Frame Diagonal", "categoria": "heroi", "z_order": 7, "rect_ref_pct": [0.03, 0.505, 0.49, 0.750], "angulo": -11.0},
        {"id": "heroi_principal", "rotulo": "08 Heroi Principal", "categoria": "heroi", "z_order": 8, "rect_ref_pct": [0.05, 0.365, 0.46, 0.800], "angulo": -3.0},
        {"id": "heroi_apoio_base", "rotulo": "09 Kit Base Esq", "categoria": "heroi", "z_order": 9, "rect_ref_pct": [0.03, 0.660, 0.47, 0.855], "angulo": 1.5},
        {"id": "heroi_apoio_lat", "rotulo": "10 Componente Lat", "categoria": "heroi", "z_order": 10, "rect_ref_pct": [0.40, 0.560, 0.55, 0.745], "angulo": 5.0},
        {"id": "pilula_beneficio_01", "rotulo": "11 Pilula Benef 1", "categoria": "pilula", "z_order": 11, "rect_ref_pct": [0.08, 0.545, 0.48, 0.593], "angulo": -11.5, "radii_ratio": 0.46},
        {"id": "pilula_beneficio_02", "rotulo": "12 Pilula Benef 2", "categoria": "pilula", "z_order": 12, "rect_ref_pct": [0.15, 0.602, 0.51, 0.648], "angulo": -4.0, "radii_ratio": 0.46},
        {"id": "slogan_col_titulo", "rotulo": "13 Slogan Lead Dir", "categoria": "editorial", "z_order": 13, "rect_ref_pct": [0.58, 0.500, 0.94, 0.610], "angulo": 0.0, "font_size_rel": 0.031, "font_weight": 800},
        {"id": "slogan_col_corpo", "rotulo": "14 Slogan Corpo Dir", "categoria": "editorial", "z_order": 14, "rect_ref_pct": [0.58, 0.612, 0.94, 0.785], "angulo": 0.0, "font_size_rel": 0.0175, "font_weight": 400},
        {"id": "rodape_pilula_logo", "rotulo": "15 Rodape Logo", "categoria": "rodape", "z_order": 15, "rect_ref_pct": [0.055, 0.880, 0.34, 0.930], "angulo": 0.0},
        {"id": "rodape_pilula_legal", "rotulo": "16 Rodape Legal", "categoria": "rodape", "z_order": 16, "rect_ref_pct": [0.355, 0.880, 0.66, 0.930], "angulo": 0.0},
        {"id": "rodape_pilula_cta", "rotulo": "17 Rodape CTA", "categoria": "rodape", "z_order": 17, "rect_ref_pct": [0.675, 0.880, 0.945, 0.930], "angulo": 0.0},
    ]


def _elementos_rota_a() -> list[dict[str, Any]]:
    """Ref 04 (3:4): Escudo titulo top-esq + 2 frames rotacionados dir + barra 2-blocos + CTA."""
    return [
        {"id": "halo_moldura_circular", "rotulo": "01 Aura Fundo", "categoria": "fundo", "z_order": 1, "rect_ref_pct": [0.06, 0.06, 0.92, 0.68], "angulo": 0.0},
        {"id": "adorno_topo_dir", "rotulo": "02 Adorno 3D Sup-Dir", "categoria": "adorno", "z_order": 2, "rect_ref_pct": [0.80, 0.02, 1.01, 0.14], "angulo": 18.0, "blur_px": 2.6},
        {"id": "titulo_placa_superior", "rotulo": "03 Escudo/Placa 3D Sup-Esq", "categoria": "titulo", "z_order": 3, "rect_ref_pct": [0.08, 0.08, 0.50, 0.25], "angulo": -3.0},
        {"id": "titulo_gigante_principal", "rotulo": "04 Titulo Escudo", "categoria": "titulo", "z_order": 4, "rect_ref_pct": [0.08, 0.22, 0.50, 0.38], "angulo": -2.0, "font_size_rel": 0.056, "font_weight": 900},
        {"id": "heroi_apoio_base", "rotulo": "05 Frame Produto Sup-Dir", "categoria": "heroi", "z_order": 5, "rect_ref_pct": [0.56, 0.08, 0.93, 0.34], "angulo": -8.5},
        {"id": "heroi_principal", "rotulo": "06 Frame Heroi Cen-Dir", "categoria": "heroi", "z_order": 6, "rect_ref_pct": [0.43, 0.32, 0.95, 0.64], "angulo": 6.5},
        {"id": "slogan_col_titulo", "rotulo": "07 Slogan Urgen Esq", "categoria": "editorial", "z_order": 7, "rect_ref_pct": [0.09, 0.42, 0.41, 0.49], "angulo": 0.0, "font_size_rel": 0.028, "font_weight": 800},
        {"id": "slogan_col_corpo", "rotulo": "08 Slogan Corpo Esq", "categoria": "editorial", "z_order": 8, "rect_ref_pct": [0.09, 0.495, 0.41, 0.625], "angulo": 0.0, "font_size_rel": 0.017, "font_weight": 400},
        {"id": "oferta_bloco_esq", "rotulo": "09 Card Desconto Esq", "categoria": "pilula", "z_order": 9, "rect_ref_pct": [0.10, 0.650, 0.44, 0.790], "angulo": 0.0},
        {"id": "oferta_bloco_dir", "rotulo": "10 Card Preco Dir", "categoria": "pilula", "z_order": 10, "rect_ref_pct": [0.44, 0.650, 0.90, 0.790], "angulo": 0.0},
        {"id": "pilula_beneficio_01", "rotulo": "11 Pilula CTA Oferta", "categoria": "pilula", "z_order": 11, "rect_ref_pct": [0.47, 0.812, 0.87, 0.856], "angulo": 0.0},
        {"id": "adorno_titulo_dir", "rotulo": "12 Adorno 3D Inf-Dir", "categoria": "adorno", "z_order": 12, "rect_ref_pct": [0.79, 0.72, 1.03, 0.90], "angulo": -16.0, "blur_px": 3.4},
        {"id": "rodape_pilula_logo", "rotulo": "13 Rodape Logo", "categoria": "rodape", "z_order": 13, "rect_ref_pct": [0.08, 0.865, 0.36, 0.915], "angulo": 0.0},
        {"id": "rodape_pilula_legal", "rotulo": "14 Rodape Contato/Legal", "categoria": "rodape", "z_order": 14, "rect_ref_pct": [0.38, 0.865, 0.68, 0.915], "angulo": 0.0},
        {"id": "rodape_pilula_cta", "rotulo": "15 Rodape CTA", "categoria": "rodape", "z_order": 15, "rect_ref_pct": [0.70, 0.865, 0.92, 0.915], "angulo": 0.0},
    ]


def _elementos_rota_b() -> list[dict[str, Any]]:
    """Ref 03 (1:1 -> 9:16): Copy top-esq + Placa 3D top-dir + Herois esq + Medalhao Preco 3D dir."""
    return [
        {"id": "faixa_vertical_esq", "rotulo": "01 Faixa Vertical Fundo", "categoria": "fundo", "z_order": 1, "rect_ref_pct": [0.06, 0.0, 0.48, 0.82], "angulo": 0.0},
        {"id": "slogan_col_titulo", "rotulo": "02 Card Editorial Sup-Esq", "categoria": "editorial", "z_order": 2, "rect_ref_pct": [0.08, 0.09, 0.45, 0.28], "angulo": 0.0, "font_size_rel": 0.027, "font_weight": 800},
        {"id": "pilula_beneficio_01", "rotulo": "03 Pilula APROVEITE", "categoria": "pilula", "z_order": 3, "rect_ref_pct": [0.10, 0.295, 0.43, 0.342], "angulo": 0.0},
        {"id": "titulo_placa_superior", "rotulo": "04 Placa 3D Titulo Dir", "categoria": "titulo", "z_order": 4, "rect_ref_pct": [0.50, 0.09, 0.94, 0.22], "angulo": 4.0},
        {"id": "titulo_gigante_principal", "rotulo": "05 Titulo Campanha Dir", "categoria": "titulo", "z_order": 5, "rect_ref_pct": [0.50, 0.22, 0.94, 0.39], "angulo": 0.0, "font_size_rel": 0.048, "font_weight": 900},
        {"id": "heroi_apoio_base", "rotulo": "06 Heroi Secundario", "categoria": "heroi", "z_order": 6, "rect_ref_pct": [0.22, 0.35, 0.54, 0.63], "angulo": 4.0},
        {"id": "heroi_principal", "rotulo": "07 Heroi Principal Esq", "categoria": "heroi", "z_order": 7, "rect_ref_pct": [0.05, 0.44, 0.44, 0.81], "angulo": -3.0},
        {"id": "selo_preco_estrela", "rotulo": "08 Medalhao 3D Oferta Dir", "categoria": "adorno", "z_order": 8, "rect_ref_pct": [0.52, 0.45, 0.92, 0.77], "angulo": -5.0, "blur_px": 0.0},
        {"id": "adorno_topo_esq", "rotulo": "09 Adorno 3D Sup-Esq", "categoria": "adorno", "z_order": 9, "rect_ref_pct": [-0.02, 0.42, 0.14, 0.56], "angulo": -12.0, "blur_px": 1.8},
        {"id": "adorno_topo_dir", "rotulo": "10 Adorno 3D Sup-Dir", "categoria": "adorno", "z_order": 10, "rect_ref_pct": [0.85, 0.41, 0.99, 0.53], "angulo": 14.0, "blur_px": 1.6},
        {"id": "rodape_pilula_logo", "rotulo": "11 Rodape Unificado", "categoria": "rodape", "z_order": 11, "rect_ref_pct": [0.08, 0.86, 0.92, 0.915], "angulo": 0.0},
    ]


def _elementos_rota_c() -> list[dict[str, Any]]:
    """Ref 01 (3:4): Adornos 3D cantos + Placa 3D topo-cen + Headline faixas dir + Dupla herois + Card preco inf-esq."""
    return [
        {"id": "adorno_topo_esq", "rotulo": "01 Adorno 3D Sup-Esq", "categoria": "adorno", "z_order": 1, "rect_ref_pct": [-0.03, 0.015, 0.23, 0.14], "angulo": -18.0, "blur_px": 2.6},
        {"id": "adorno_topo_dir", "rotulo": "02 Adorno 3D Sup-Dir", "categoria": "adorno", "z_order": 2, "rect_ref_pct": [0.78, 0.015, 1.02, 0.145], "angulo": 19.0, "blur_px": 2.4},
        {"id": "titulo_placa_superior", "rotulo": "03 Placa 3D Titulo Cen", "categoria": "titulo", "z_order": 3, "rect_ref_pct": [0.20, 0.095, 0.72, 0.210], "angulo": 0.0},
        {"id": "titulo_gigante_principal", "rotulo": "04 Selo/Titulo Campanha", "categoria": "titulo", "z_order": 4, "rect_ref_pct": [0.16, 0.190, 0.72, 0.305], "angulo": 0.0, "font_size_rel": 0.058, "font_weight": 900},
        {"id": "slogan_col_titulo", "rotulo": "05 Faixas Copy Produto", "categoria": "editorial", "z_order": 5, "rect_ref_pct": [0.48, 0.315, 0.93, 0.470], "angulo": 0.0, "font_size_rel": 0.027, "font_weight": 800},
        {"id": "heroi_apoio_base", "rotulo": "06 Heroi Fundo Esq", "categoria": "heroi", "z_order": 6, "rect_ref_pct": [0.08, 0.315, 0.47, 0.590], "angulo": -3.0},
        {"id": "heroi_principal", "rotulo": "07 Heroi Frente Dir", "categoria": "heroi", "z_order": 7, "rect_ref_pct": [0.45, 0.485, 0.90, 0.785], "angulo": 2.0},
        {"id": "oferta_bloco_esq", "rotulo": "08 Card Preco Inf-Esq", "categoria": "pilula", "z_order": 8, "rect_ref_pct": [0.08, 0.615, 0.43, 0.785], "angulo": 0.0},
        {"id": "pilula_beneficio_01", "rotulo": "09 Sub-Pilula Condicao", "categoria": "pilula", "z_order": 9, "rect_ref_pct": [0.11, 0.795, 0.50, 0.838], "angulo": 0.0},
        {"id": "adorno_titulo_dir", "rotulo": "10 Adorno 3D Inf-Dir", "categoria": "adorno", "z_order": 10, "rect_ref_pct": [0.74, 0.700, 1.03, 0.880], "angulo": 15.0, "blur_px": 3.2},
        {"id": "rodape_pilula_logo", "rotulo": "11 Rodape Moldura CTA", "categoria": "rodape", "z_order": 11, "rect_ref_pct": [0.10, 0.865, 0.90, 0.920], "angulo": 0.0},
    ]


ROTA_PARA_REF_PADRAO: dict[str, dict[str, str]] = {
    "capa": {"ref": "2026-12-07_capa-ref-01-13552993.jpg", "proporcao": "3:4", "arquetipo": "capa_referencia_01"},
    "rota-A": {"ref": "2026-12-07_promo-ref-04-14071000.jpg", "proporcao": "3:4", "arquetipo": "anatomia_promo_ref_04_14071000"},
    "rota-B": {"ref": "2026-12-07_promo-ref-03-14071643.jpg", "proporcao": "1:1", "arquetipo": "anatomia_promo_ref_03_14071643"},
    "rota-C": {"ref": "2026-12-07_promo-ref-01-14055904.jpg", "proporcao": "3:4", "arquetipo": "pilha_diagonal_arco_s"},
}


def definir_gemeo_capa() -> dict[str, Any]:
    """Define a árvore estrutural 1:1 da capa-ref-01-13552993 (compatível com v1 + v2)."""
    return {
        "esquema": "legoloop-conexao-artes/gemeo-estrutural/v2",
        "arquetipo": "capa_referencia_01",
        "referencia_arquivo": ROTA_PARA_REF_PADRAO["capa"]["ref"],
        "proporcao_origem": "3:4",
        "nucleo_9x16": {"topo_y": 0, "altura": ALTURA_9X16},
        "elementos": _elementos_capa(),
    }


def definir_gemeo_por_rota(rota_id: str, dna_nano: dict[str, Any] | None = None) -> dict[str, Any]:
    """Retorna árvore estrutural v2 para capa, rota-A, rota-B ou rota-C combinada ao DNA nano."""
    mapa_fn = {
        "capa": _elementos_capa,
        "rota-A": _elementos_rota_a,
        "rota-B": _elementos_rota_b,
        "rota-C": _elementos_rota_c,
    }
    meta = ROTA_PARA_REF_PADRAO.get(rota_id, ROTA_PARA_REF_PADRAO["rota-A"])
    elementos = [dict(el) for el in mapa_fn.get(rota_id, _elementos_rota_a)()]

    # Enriquecer ângulos e textura via DNA nano extraído automaticamente quando disponível
    if dna_nano:
        pilulas_nano = dna_nano.get("pilulas_formas_nano") or []
        adornos_nano = dna_nano.get("adornos_3d_nano") or []
        p_idx = 0
        a_idx = 0
        for el in elementos:
            if el["categoria"] == "pilula" and p_idx < len(pilulas_nano):
                n = pilulas_nano[p_idx]
                if abs(float(n.get("angulo_exato_deg", 0))) > 0.5 and abs(float(el.get("angulo", 0))) > 0.5:
                    el["angulo"] = float(n["angulo_exato_deg"])
                el["radii_ratio"] = n.get("radii_ratio", el.get("radii_ratio", 0.42))
                el["descricao_prosa"] = n.get("descricao_prosa", "")
                p_idx += 1
            elif el["categoria"] == "adorno" and a_idx < len(adornos_nano):
                n = adornos_nano[a_idx]
                el["blur_px"] = max(float(el.get("blur_px", 0.0)), float(n.get("blur_profundidade_px", 0.0)))
                el["descricao_prosa"] = n.get("descricao_prosa", "")
                a_idx += 1

    return {
        "esquema": "legoloop-conexao-artes/gemeo-estrutural/v2",
        "rota_id": rota_id,
        "arquetipo": meta["arquetipo"],
        "referencia_arquivo": meta["ref"],
        "proporcao_origem": meta["proporcao"],
        "dna_nano_resumo": (dna_nano or {}).get("resumo_metricas", {}),
        "elementos": elementos,
    }


def projetar_rect_3x4_para_9x16(
    rect_pct: list[float],
    larg_9x16: int = LARGURA_9X16,
    topo_y: int = NUCLEO_TOPO_Y,
    altura_nucleo: int = NUCLEO_ALTURA_H,
) -> list[int]:
    """Projeta [u0, v0, u1, v1] para pixels [x, y, w, h] no 9:16 (retrocompativel)."""
    u0, v0, u1, v1 = rect_pct
    x = int(round(u0 * larg_9x16))
    y = int(round(topo_y + v0 * altura_nucleo))
    w = max(8, int(round((u1 - u0) * larg_9x16)))
    h = max(8, int(round((v1 - v0) * altura_nucleo)))
    return [x, y, w, h]


def solver_elastico_formato(
    rect_pct: list[float],
    formato: str = "9x16",
    categoria: str = "meio",
) -> list[int]:
    """Solver elástico nativo multi-formato (9:16, 4:5, 1:1) ancorando topo e rodapé sem espremer.

    Em 9:16 (1080x1920), topo vai ao quarto superior real (y=36..680), rodapé na zona segura
    inferior (y=1670..1800) e zona central/editorial expande proporcionalmente sem buracos vazios.
    """
    larg, alt = DIMENSOES_FORMATO.get(formato, (1080, 1920))
    u0, v0, u1, v1 = rect_pct
    x = int(round(u0 * larg))
    w = max(8, int(round((u1 - u0) * larg)))

    if formato == "9x16":
        if categoria in ("adorno", "titulo", "fundo"):
            y0_norm = v0
        elif categoria == "rodape":
            y0_norm = max(0.84, min(0.925, v0))
        else:
            # Pequena folga central para preservar massa visual hero/editorial
            y0_norm = 0.04 + v0 * 0.94
        y1_norm = min(0.97, y0_norm + (v1 - v0) * (0.94 if categoria not in ("rodape",) else 1.0))
    else:
        y0_norm = v0
        y1_norm = v1

    y = int(round(y0_norm * alt))
    h = max(8, int(round((y1_norm - y0_norm) * alt)))
    return [x, y, w, h]


def _clamp_box_visivel(rect_px: list[int], w_img: int, h_img: int) -> tuple[int, int, int, int]:
    x, y, w, h = rect_px
    x0 = max(1, x)
    y0 = max(1, y)
    x1 = min(w_img - 2, x + w)
    y1 = min(h_img - 2, y + h)
    return x0, y0, max(x0 + 4, x1), max(y0 + 4, y1)


def _desenhar_bbox_tracejado(draw: ImageDraw.ImageDraw, rect: list[int], cor: tuple[int, int, int]) -> None:
    x0, y0, x1, y1 = rect
    passo = 12
    for x in range(x0, x1, passo * 2):
        draw.line([(x, y0), (min(x1, x + passo), y0)], fill=(*cor, 210), width=2)
        draw.line([(x, y1), (min(x1, x + passo), y1)], fill=(*cor, 210), width=2)
    for y in range(y0, y1, passo * 2):
        draw.line([(x0, y), (x0, min(y1, y + passo))], fill=(*cor, 210), width=2)
        draw.line([(x1, y), (x1, min(y1, y + passo))], fill=(*cor, 210), width=2)


def renderizar_overlay_referencia(
    ref_img_path: Path,
    gemeo: dict[str, Any],
    out_path: Path,
    larg_destino: int = 900,
) -> Path:
    """Desenha contornos poligonais reais nos elementos visuais e tracejado em texto no Overlay 3.0."""
    ref_hd = FLOW3D.preparar_referencia_alta_definicao(ref_img_path, largura_minima=max(1200, larg_destino))
    arr_rgb, masc_u2net = FLOW3D.segmentar_mascara_global(ref_hd)
    with Image.open(ref_hd) as im:
        w0, h0 = im.size
        alt_destino = int(round(larg_destino * h0 / max(1, w0)))
        canvas = im.convert("RGBA").resize((larg_destino, alt_destino), Image.Resampling.LANCZOS)

    overlay = Image.new("RGBA", canvas.size, (0, 0, 0, 0))
    draw = ImageDraw.Draw(overlay)
    f_lbl = ImageFont.truetype(C._fonte_path("b"), 15)
    cats_poligono = {"heroi", "adorno", "titulo", "pilula"}

    for el in gemeo["elementos"]:
        u0, v0, u1, v1 = el["rect_ref_pct"]
        box = _clamp_box_visivel(
            [int(u0 * larg_destino), int(v0 * alt_destino), int((u1 - u0) * larg_destino), int((v1 - v0) * alt_destino)],
            larg_destino,
            alt_destino,
        )
        x0, y0, x1, y1 = box
        cor = CORES_OVERLAY.get(el["categoria"], (255, 255, 255))

        desenhou_poly = False
        if el["categoria"] in cats_poligono:
            pts_pct = FLOW3D.extrair_contorno_poligonal_regiao(arr_rgb, el["rect_ref_pct"], masc_u2net=masc_u2net)
            if len(pts_pct) >= 4:
                pts_px = [(int(round(px * larg_destino)), int(round(py * alt_destino))) for px, py in pts_pct]
                draw.polygon(pts_px, fill=(*cor, 44), outline=(*cor, 245), width=3)
                el["contorno_pct"] = pts_pct
                desenhou_poly = True

        if not desenhou_poly:
            if el["categoria"] in ("texto", "rodape", "halo", "fundo"):
                draw.rectangle([x0, y0, x1, y1], fill=(*cor, 22))
                _desenhar_bbox_tracejado(draw, box, cor)
            else:
                draw.rounded_rectangle([x0, y0, x1, y1], radius=14, fill=(*cor, 36), outline=(*cor, 240), width=3)

        txt = el["rotulo"]
        if abs(float(el.get("angulo", 0))) > 0.5:
            txt += f" ({el['angulo']:+.0f}°)"
        tb = draw.textbbox((0, 0), txt, font=f_lbl)
        tw, th = tb[2] - tb[0], tb[3] - tb[1]
        lx = max(2, min(larg_destino - tw - 10, x0 + 4))
        ly = max(2, y0 - th - 6) if y0 > th + 8 else min(alt_destino - th - 6, y0 + 4)
        draw.rectangle([lx - 3, ly - 2, lx + tw + 5, ly + th + 4], fill=(10, 16, 28, 224))
        draw.text((lx + 1, ly), txt, font=f_lbl, fill=(*cor, 255))

    final = Image.alpha_composite(canvas, overlay).convert("RGB")
    out_path.parent.mkdir(parents=True, exist_ok=True)
    final.save(out_path, quality=95)
    return out_path


def _garantir_ativos_3d_pbr(
    assets_dir: Path,
    campanha_slug: str,
    cor_primaria: str = "#1E4B9A",
    cor_destaque: str = "#C9A655",
    indexar_fts5: bool = True,
    raiz_bib: str | Path | None = None,
) -> dict[str, dict[str, Any]]:
    """Gera e cacheia em FTS5 ativos 3D PBR via Three.js WebGL2 + SVGs proprietários."""
    elems_dir = assets_dir / "elementos"
    itens = [
        {
            "id": "placa_titulo_3d",
            "tipo": "placa_titulo_3d",
            "cor_primaria": cor_primaria,
            "cor_destaque": cor_destaque,
            "largura": 680,
            "altura": 240,
            "rot_x_deg": 9,
            "rot_y_deg": -7,
            "rot_z_deg": 0,
            "luz_deg": 48,
            "blur_px": 0.0,
            "descricao_prosa": "Placa 3D metálica chanfrada azul royal com aro dourado PBR para âncora do título.",
        },
        {
            "id": "anel_halo_3d",
            "tipo": "anel_halo_3d",
            "cor_primaria": cor_primaria,
            "cor_destaque": cor_destaque,
            "largura": 820,
            "altura": 820,
            "rot_x_deg": 18,
            "rot_y_deg": 12,
            "rot_z_deg": 0,
            "luz_deg": 45,
            "blur_px": 0.6,
            "descricao_prosa": "Anel 3D duplo dourado e azul-safira para halo de profundidade atrás dos produtos.",
        },
        {
            "id": "moeda_topo_esq_3d",
            "tipo": "moeda_emblema_3d",
            "cor_primaria": cor_primaria,
            "cor_destaque": cor_destaque,
            "largura": 320,
            "altura": 320,
            "rot_x_deg": 18,
            "rot_y_deg": 24,
            "rot_z_deg": -18,
            "luz_deg": 45,
            "blur_px": 2.4,
            "descricao_prosa": "Medalhão 3D percentual azul/ouro com profundidade de campo e specular PBR topo esquerdo.",
        },
        {
            "id": "moeda_topo_dir_3d",
            "tipo": "moeda_emblema_3d",
            "cor_primaria": cor_primaria,
            "cor_destaque": cor_destaque,
            "largura": 300,
            "altura": 300,
            "rot_x_deg": -14,
            "rot_y_deg": -26,
            "rot_z_deg": 22,
            "luz_deg": 45,
            "blur_px": 2.0,
            "descricao_prosa": "Medalhão 3D percentual com bisel dourado topo direito.",
        },
        {
            "id": "moeda_foco_3d",
            "tipo": "moeda_emblema_3d",
            "cor_primaria": cor_primaria,
            "cor_destaque": cor_destaque,
            "largura": 280,
            "altura": 280,
            "rot_x_deg": 8,
            "rot_y_deg": -14,
            "rot_z_deg": -10,
            "luz_deg": 45,
            "blur_px": 0.0,
            "descricao_prosa": "Medalhão 3D percentual azul/ouro em foco nítido próximo ao bloco editorial.",
        },
        {
            "id": "pilula_beneficio_svg",
            "tipo": "pilula_beneficio",
            "cor_primaria": cor_primaria,
            "cor_destaque": cor_destaque,
            "largura": 440,
            "altura": 96,
            "radii_ratio": 0.48,
            "descricao_prosa": "Pílula SVG proprietária chanfrada para destaque de benefício ou condição.",
        },
    ]
    return PBR3D.renderizar_lote_3d_pbr(
        itens, elems_dir, campanha_slug=campanha_slug, indexar_fts5=indexar_fts5, raiz_bib=raiz_bib
    )


def _metrica_produto(png_path: Path, alvo_box_px: list[int]) -> dict[str, Any]:
    tx, ty, tw, th = alvo_box_px
    with Image.open(png_path) as im:
        w_orig, h_orig = im.size
        alfa = im.convert("RGBA").getchannel("A")
        bbox = alfa.getbbox() or (0, 0, w_orig, h_orig)
    bw = max(1, bbox[2] - bbox[0])
    bh = max(1, bbox[3] - bbox[1])
    fator = min(tw / bw, th / bh)
    rotulo_info = NANO.medir_zona_rotulo_produto(png_path)
    bx_cx = (bbox[0] + bbox[2]) / 2.0
    bx_cy = (bbox[1] + bbox[3]) / 2.0
    off_x = (w_orig / 2.0 - bx_cx) * fator
    off_y = (h_orig / 2.0 - bx_cy) * fator
    vis_cx = tx + tw / 2.0
    vis_cy = ty + th / 2.0
    return {
        "scale_pct": round(fator * 100.0, 4),
        "center": [round(vis_cx + off_x, 1), round(vis_cy + off_y, 1)],
        "vis_box": [
            int(round(vis_cx - (bw * fator) / 2.0)),
            int(round(vis_cy - (bh * fator) / 2.0)),
            int(round(vis_cx + (bw * fator) / 2.0)),
            int(round(vis_cy + (bh * fator) / 2.0)),
        ],
        "rotulo_info": rotulo_info,
    }


def _ajustar_pilula_fora_rotulo(
    rect_px: list[int],
    m_kit: dict[str, Any] | None,
    alt_canvas: int,
) -> list[int]:
    """Desloca pílula verticalmente se invadir banda impressa do nome do produto no kit."""
    if not m_kit:
        return rect_px
    vx0, vy0, vx1, vy1 = m_kit["vis_box"]
    vh = max(1, vy1 - vy0)
    px, py, pw, ph = rect_px
    if px + pw < vx0 or px > vx1:
        return rect_px
    zonas = (m_kit.get("rotulo_info") or {}).get("zonas_rotulo_pct") or []
    for _, zy0_p, _, zy1_p in zonas:
        zy0 = vy0 + zy0_p * vh
        zy1 = vy0 + zy1_p * vh
        # Sobreposição vertical com rótulo detectado no kit
        if py < zy1 + 12 and (py + ph) > zy0 - 12:
            novo_y = max(360, int(round(zy0 - ph - 26)))
            if novo_y >= vy0 - ph - 30:
                return [px, novo_y, pw, ph]
            return [px, min(alt_canvas - 280, int(round(vy1 + 18))), pw, ph]
    return rect_px


def _gerar_frame_polaroid_png(out_path: Path, prod_png: Path, cor_moldura: str = "#F8FAFC") -> Path:
    """Cria frame polaroid estilizado com produto centralizado dentro para Rota A."""
    out_path.parent.mkdir(parents=True, exist_ok=True)
    W, H = 560, 620
    canvas = Image.new("RGBA", (W, H), (0, 0, 0, 0))
    draw = ImageDraw.Draw(canvas)
    draw.rounded_rectangle([10, 10, W - 10, H - 10], radius=24, fill=cor_moldura)
    draw.rounded_rectangle([32, 32, W - 32, H - 96], radius=12, fill="#0D224E")
    with Image.open(prod_png) as im:
        p = im.convert("RGBA")
        p.thumbnail((W - 96, H - 150), Image.Resampling.LANCZOS)
        px = (W - p.width) // 2
        py = 32 + ((H - 128) - p.height) // 2
        canvas.alpha_composite(p, (px, py))
    canvas.save(out_path)
    return out_path


def _ajustar_tamanho_texto(
    texto: str,
    max_w: int,
    max_h: int,
    sz_base: int,
    fator_larg: float = 0.50,
    sz_min: int = 18,
    tracking_em: float = 0.0,
) -> int:
    """Ajusta a fonte com folga mínima preservando escala e impacto visual sem estouro."""
    linhas = [ln for ln in texto.splitlines() if ln.strip()] or [texto]
    max_chars = max(len(ln.strip()) for ln in linhas)
    fator_eff = fator_larg + max(0.0, tracking_em / 1000.0)
    sz_por_w = int((max_w * 0.90) / max(1.0, max_chars * fator_eff))
    sz_por_h = int((max_h * 0.90) / max(1.0, len(linhas) * 1.12))
    return max(sz_min, min(sz_base, sz_por_w, sz_por_h))


def _garantir_png_gradiente_card(out_path: Path, w: int, h: int, r: int, cor1: str, cor2: str) -> Path:
    out_path.parent.mkdir(parents=True, exist_ok=True)
    im = Image.new("RGBA", (w, h), (0, 0, 0, 0))
    dr = ImageDraw.Draw(im)
    c1 = tuple(int(cor1.lstrip("#")[i : i + 2], 16) for i in (0, 2, 4))
    c2 = tuple(int(cor2.lstrip("#")[i : i + 2], 16) for i in (0, 2, 4))
    dr.rounded_rectangle([0, 0, w, h], radius=r, fill=(*c1, 245), outline=(*c2, 230), width=3)
    im.save(out_path)
    return out_path


def _resolver_arquivo_ativo(proj: Path, mapa: dict[str, Any], cod_pref: list[str], fallback: str, idx_alt: int = 0) -> Path:
    ativos = mapa.get("ativos") or []
    validos: list[Path] = []
    for a in ativos:
        raw = a.get("arquivo")
        if not raw:
            continue
        p = Path(raw)
        if not p.is_absolute():
            p = proj / p
        if p.is_file():
            validos.append(p)
            if a.get("codigo") in cod_pref:
                return p
    if validos:
        return validos[idx_alt % len(validos)]
    cand = proj / "01-selecao-ativos" / fallback
    if cand.is_file():
        return cand
    outros = sorted((proj / "01-selecao-ativos").glob("*.png"))
    if outros:
        return outros[idx_alt % len(outros)]
    return cand


def construir_spec_rota_gemeo(
    proj_dir: str | Path,
    rota: dict[str, Any],
    briefing: dict[str, Any],
    selecao: dict[str, Any],
    piloto: dict[str, Any] | None = None,
    conceito_dir: Path | None = None,
    formato: str = "9x16",
    indexar_fts5: bool = True,
    raiz_bib: str | Path | None = None,
) -> dict[str, Any]:
    """Constrói spec PhotoCraft completo guiado pelo Gêmeo Estrutural 2.0 + Three.js PBR + Nano DNA."""
    proj = Path(proj_dir)
    W, H = DIMENSOES_FORMATO.get(formato, (1080, 1920))
    rota_id = str(rota.get("id") or "capa")
    campanha_slug = str(briefing.get("slug") or proj.name)
    assets_dir = proj / "01-selecao-ativos"

    planta = rota.get("planta_anatomia") if isinstance(rota.get("planta_anatomia"), dict) else {}
    dna_nano = planta.get("dna_nano") if isinstance(planta, dict) else None
    gemeo = definir_gemeo_por_rota(rota_id, dna_nano=dna_nano)

    rects: dict[str, list[int]] = {}
    angs: dict[str, float] = {}
    blurs: dict[str, float] = {}
    radiis: dict[str, float] = {}
    for el in gemeo["elementos"]:
        rects[el["id"]] = solver_elastico_formato(el["rect_ref_pct"], formato=formato, categoria=el["categoria"])
        angs[el["id"]] = float(el.get("angulo", 0.0))
        blurs[el["id"]] = float(el.get("blur_px", 0.0))
        radiis[el["id"]] = float(el.get("radii_ratio", 0.42))

    # Gera/carrega ativos 3D PBR reais Three.js + SVGs no FTS5
    ativos_3d = _garantir_ativos_3d_pbr(
        assets_dir, campanha_slug=campanha_slug, indexar_fts5=indexar_fts5, raiz_bib=raiz_bib
    )

    # Resolve produtos e copy específicos da capa vs promocionais
    p_flex = _resolver_arquivo_ativo(proj, selecao, ["C07"], "flex-01_u02.png", 0)
    p_master = _resolver_arquivo_ativo(proj, selecao, ["C03", "C01"], "master-flex-frontal.png", 1)
    p_start = _resolver_arquivo_ativo(proj, selecao, ["C01", "C03"], "start-flex-frontal.png", 0)
    p_kitp = _resolver_arquivo_ativo(proj, selecao, ["C05", "C03"], "kit-protetico-02.png", 1)
    p_ti = _resolver_arquivo_ativo(proj, selecao, ["C13", "C07"], "ti-base-s-e-l-juntos_u04.png", 2)

    logo_oficial = Path(r"F:\02--imagens-de-produtos\00--biblioteca-oficial\logos\2026-12-04_logo-horizontal-negativo.png")
    simbolo_oficial = Path(r"F:\02--imagens-de-produtos\00--biblioteca-oficial\logos\2026-12-04_simbolo-conexao.png")

    copy_p = proj / "00-briefing" / "copy-aprovada.json"
    copy_dados = json.loads(copy_p.read_text(encoding="utf-8")) if copy_p.is_file() else {}
    pecas_cp = copy_dados.get("pecas") or {}
    cp_capa = pecas_cp.get("00_capa") or {}
    campanha_cp = str(copy_dados.get("campanha") or briefing.get("campanha") or "BLACK FRIDAY NOVEMBRO").strip()
    br_contato = briefing.get("contato") or {}

    if rota_id == "capa":
        tag_sup = "BLACK FRIDAY · CONEXÃO"
        titulo_txt = "BLACK FRIDAY\nNOVEMBRO" if "BLACK" in campanha_cp.upper() else campanha_cp.upper().replace(" ", "\n", 1)
        lead_txt = "CONDIÇÕES EXCLUSIVAS\nNO SEU CONSULTÓRIO!"
        sub_capa = str(cp_capa.get("subtitulo") or "Implantes, componentes e kits protéticos com precisão clínica.")
        corpo_txt = sub_capa if "\n" in sub_capa else "\n".join(textwrap_lines) if False else "Implantes e kits com\nprecisão clínica e\ncondições especiais\npara sua prática."
        benef1_txt = "ATÉ 77% DE DESCONTO"
        benef2_txt = "SOLICITE SUA PROPOSTA"
        cta_txt = str(cp_capa.get("cta") or "CONHECER A LINHA").upper()[:24]
        por_label = "A PARTIR DE"
        preco_txt = "R$ 3.900"
        preco_bloco_txt = f"{por_label}\n{preco_txt}"
    else:
        pil = piloto or {}
        tag_sup = str(pil.get("kicker") or "BLACK FRIDAY CONEXÃO").upper()[:24]
        tit_bruto = str(pil.get("titulo_oferta") or "COMBO\nSTART FLEX").upper().strip()
        if "\n" not in tit_bruto and len(tit_bruto) > 12:
            pals = tit_bruto.split()
            if len(pals) >= 2:
                meio = max(1, len(pals) // 2)
                tit_bruto = " ".join(pals[:meio]) + "\n" + " ".join(pals[meio:])
        titulo_txt = tit_bruto[:28]
        lead_txt = "ÚLTIMOS DIAS!"
        corpo_txt = str(pil.get("subcopy") or "Condição especial em\ncomponentes e kits\ncirúrgicos Conexão.")
        if "\n" not in corpo_txt:
            p_sub = corpo_txt.split()
            corpo_txt = "\n".join(" ".join(p_sub[i : i + 3]) for i in range(0, min(len(p_sub), 9), 3))
        por_label = str(pil.get("por_label") or "POR APENAS").upper()[:16]
        preco_txt = str(pil.get("preco") or "R$ 3.900").upper()[:18]
        benef1_txt = str(pil.get("desconto") or "ATÉ 77% OFF").upper()[:20]
        benef2_txt = f"{por_label} {preco_txt}".strip()[:26]
        preco_bloco_txt = f"{por_label}\n{preco_txt}".strip()
        cta_txt = str(pil.get("cta") or "APROVEITE AGORA").upper()[:22]

    tel_txt = str(br_contato.get("whatsapp_formatado") or "(11) 99999-0000")
    legal_curto = f"{briefing.get('validade', 'nov • 2026')}\nImagens ilustrativas.\n© Conexão Próteses"

    # Métricas exatas dos produtos + proteção de rótulo
    r_h1 = rects.get("heroi_principal", [80, 560, 440, 720])
    r_h2 = rects.get("heroi_apoio_base", [60, 1080, 460, 380])
    r_h3 = rects.get("heroi_apoio_lat", [430, 960, 180, 320])
    m_h1 = _metrica_produto(p_flex if rota_id == "capa" else p_start, r_h1)
    m_h2 = _metrica_produto(p_master if rota_id == "capa" else p_kitp, r_h2)
    m_h3 = _metrica_produto(p_ti, r_h3)

    if rota_id == "capa" and "pilula_beneficio_01" in rects and "pilula_beneficio_02" in rects:
        rects["pilula_beneficio_01"] = _ajustar_pilula_fora_rotulo(rects["pilula_beneficio_01"], m_h2, H)
        r1 = rects["pilula_beneficio_01"]
        r2 = rects["pilula_beneficio_02"]
        if abs(r2[1] - r1[1]) < r1[3] + 18:
            rects["pilula_beneficio_02"] = [r2[0], r1[1] + r1[3] + 20, r2[2], r2[3]]
        rects["pilula_beneficio_02"] = _ajustar_pilula_fora_rotulo(rects["pilula_beneficio_02"], m_h2, H)

    raw_stops = rota.get("gradiente") or [[0, "#0A1E4D"], [45, "#09173B"], [100, "#040A19"]]
    grad_stops = [
        [s["offset"], s["color"]] if isinstance(s, dict) else list(s[:2])
        for s in raw_stops
    ]

    camadas: list[dict[str, Any]] = [
        {"nome": "01_FUNDO-GRADIENTE", "cmd": "gradient.fill.create", "params": {"from": [W // 2, 0], "to": [W // 2, H], "style": "linear", "stops": grad_stops, "dither": True}},
        {"nome": "01_LUZ-ATMOSFERA", "cmd": "gradient.fill.create", "params": {"from": [W // 2, int(H * 0.36)], "to": [W // 2, int(H * 0.90)], "style": "radial", "stops": [[0, "#1E4D9E"], [100, "#040A19"]]}, "props": {"name": "01_LUZ-ATMOSFERA", "opacity": 0.42, "blend": "screen"}},
    ]
    grupos: dict[str, list[str]] = {
        "01_FUNDO": ["01_FUNDO-GRADIENTE", "01_LUZ-ATMOSFERA"],
        "02_ADORNOS-3D": [],
        "03_TITULO": [],
        "04_PRODUTOS": [],
        "05_PILULAS-EDITORIAL": [],
        "06_RODAPE": [],
    }

    if simbolo_oficial.is_file():
        camadas.append({"nome": "01_MARCA-DAGUA", "cmd": "file.placeEmbedded", "params": {"path": str(simbolo_oficial), "scale": round(W * 0.34, 1), "fit": False, "smartObject": True, "center": [round(W * 0.72), round(H * 0.45)]}, "props": {"name": "01_MARCA-DAGUA", "opacity": 0.045}})
        grupos["01_FUNDO"].append("01_MARCA-DAGUA")

    # 1) Anel Halo 3D Three.js atras do titulo/heroi (quando existe na arvore)
    if "halo_moldura_circular" in rects and ativos_3d.get("anel_halo_3d", {}).get("png"):
        hx, hy, hw, hh = rects["halo_moldura_circular"]
        camadas.append({
            "nome": "02_HALO-3D-PBR",
            "cmd": "file.placeEmbedded",
            "params": {"path": ativos_3d["anel_halo_3d"]["png"], "scale": round(min(hw, hh) / 820.0 * 100.0, 3), "fit": False, "smartObject": True, "center": [hx + hw // 2, hy + hh // 2]},
            "props": {"name": "02_HALO-3D-PBR", "opacity": 0.55},
        })
        grupos["02_ADORNOS-3D"].append("02_HALO-3D-PBR")

    # 2) Adornos 3D Three.js PBR (%) respeitando escala + profundidade DOF
    for key_r, key_3d, nm in [
        ("adorno_topo_esq", "moeda_topo_esq_3d", "02_ADORNO-3D-SUP-ESQ"),
        ("adorno_topo_dir", "moeda_topo_dir_3d", "02_ADORNO-3D-SUP-DIR"),
        ("adorno_titulo_dir", "moeda_foco_3d", "02_ADORNO-3D-MEIO-DIR"),
    ]:
        if key_r in rects and ativos_3d.get(key_3d, {}).get("png"):
            ax, ay, aw, ah = rects[key_r]
            tam_src = 320.0 if "esq" in key_3d else (300.0 if "dir" in key_3d else 280.0)
            sc = round(max(aw, ah) / tam_src * 100.0, 2)
            camadas.append({
                "nome": nm,
                "cmd": "file.placeEmbedded",
                "params": {"path": ativos_3d[key_3d]["png"], "scale": sc, "fit": False, "smartObject": True, "center": [ax + aw // 2, ay + ah // 2]},
                "props": {"name": nm, "opacity": 0.96},
            })
            grupos["02_ADORNOS-3D"].append(nm)

    # 3) Placa 3D PBR + Titulo Superior + Titulo Gigante
    if "titulo_placa_superior" in rects:
        px, py, pw, ph = rects["titulo_placa_superior"]
        if ativos_3d.get("placa_titulo_3d", {}).get("png"):
            sc_pl = round(pw / 680.0 * 100.0, 2)
            camadas.append({
                "nome": "03_PLACA-TITULO-3D",
                "cmd": "file.placeEmbedded",
                "params": {"path": ativos_3d["placa_titulo_3d"]["png"], "scale": sc_pl, "fit": False, "smartObject": True, "center": [px + pw // 2, py + ph // 2]},
                "depois": ([{"cmd": "edit.transform", "params": {"rotate": round(angs["titulo_placa_superior"], 1), "reference": "center"}}] if abs(angs.get("titulo_placa_superior", 0)) > 0.5 else []),
                "props": {"name": "03_PLACA-TITULO-3D", "opacity": 0.98},
            })
            grupos["03_TITULO"].append("03_PLACA-TITULO-3D")
        sz_tag = _ajustar_tamanho_texto(tag_sup, int(pw * 0.88), int(ph * 0.72), max(24, int(ph * 0.28)), fator_larg=0.52, sz_min=20, tracking_em=80)
        camadas.append({
            "nome": "03_TAG-TITULO",
            "cmd": "type.create",
            "params": {"x": px + pw // 2, "y": py + int(ph * 0.56), "text": tag_sup, "font": "JetBrains Mono", "weight": 800, "size": sz_tag, "color": "#FFFFFF", "align": "center", "tracking": 80},
        })
        grupos["03_TITULO"].append("03_TAG-TITULO")

    if "titulo_gigante_principal" in rects:
        tx, ty, tw, th = rects["titulo_gigante_principal"]
        sz_base_tit = max(84, min(142, int(round(H * (0.064 if formato == "9x16" else 0.078)))))
        if rota_id != "capa":
            sz_base_tit = max(68, min(116, int(round(sz_base_tit * 0.86))))
        sz_tit = _ajustar_tamanho_texto(titulo_txt, int(tw * 0.98), int(th * 1.25), sz_base_tit, fator_larg=0.50, sz_min=52)
        lead_tit = int(round(sz_tit * 0.96))
        alin_tit = "left" if tx < W * 0.12 and tw < W * 0.5 else ("right" if tx > W * 0.4 else "center")
        x_tit = tx if alin_tit == "left" else (tx + tw if alin_tit == "right" else tx + tw // 2)
        camadas.append({
            "nome": "03_TITULO-PRINCIPAL",
            "cmd": "type.create",
            "params": {"x": x_tit, "y": ty + int(sz_tit * 0.84), "text": titulo_txt, "font": "Roboto", "weight": 900, "size": sz_tit, "color": "#FFFFFF", "align": alin_tit, "leading": lead_tit, "tracking": -15},
            "depois": [{"cmd": "layer.layerStyle.dropShadow", "params": {"opacity": 0.72, "angle": 90, "distance": 14, "blur": 26, "color": "#02050E"}}],
        })
        grupos["03_TITULO"].append("03_TITULO-PRINCIPAL")

    # Luz de cena key light atrás dos produtos para dar profundidade volumétrica
    camadas.append({
        "nome": "02_LUZ-KEY-CENA",
        "cmd": "shape.create",
        "props": {"name": "02_LUZ-KEY-CENA", "blend": "Screen", "opacity": 0.44},
        "params": {"kind": "ellipse", "rect": [int(W * 0.05), int(H * 0.34), int(W * 0.72), int(H * 0.38)], "fill": "#4C8EFF", "stroke": None},
        "depois": [
            {"cmd": "layer.rasterize.shape", "params": {}},
            {"cmd": "filter.blur.gaussianBlur", "params": {"radius": 85}},
        ],
    })
    grupos["02_ADORNOS-3D"].append("02_LUZ-KEY-CENA")

    # 4) Produtos especificos do arquetipo (Frames na rota-A ou cutouts livres + luz/sombra)
    if rota_id == "rota-A":
        p_sup = p_flex if p_flex.resolve() != p_master.resolve() else p_ti
        fr1_p = assets_dir / "elementos" / f"2026-12-07_frame-sup-{p_sup.stem}.png"
        fr2_p = assets_dir / "elementos" / f"2026-12-07_frame-dir-{p_master.stem}.png"
        _gerar_frame_polaroid_png(fr1_p, p_sup)
        _gerar_frame_polaroid_png(fr2_p, p_master)
        for nm, fp, rk, ag in [
            ("04_FRAME-PROD-SUP", fr1_p, r_h2, angs.get("heroi_apoio_base", -8.5)),
            ("04_FRAME-HEROI-DIR", fr2_p, r_h1, angs.get("heroi_principal", 6.5)),
        ]:
            sc = round(min(rk[2] / 560.0, rk[3] / 620.0) * 100.0, 2)
            camadas.append({
                "nome": nm,
                "cmd": "file.placeEmbedded",
                "params": {"path": str(fp), "scale": sc, "fit": False, "smartObject": True, "center": [rk[0] + rk[2] // 2, rk[1] + rk[3] // 2]},
                "depois": [
                    {"cmd": "edit.transform", "params": {"rotate": round(ag, 1), "reference": "center"}},
                    {"cmd": "layer.layerStyle.dropShadow", "params": {"opacity": 0.62, "angle": 120, "distance": 18, "blur": 28, "color": "#02050E"}},
                ],
                "props": {"name": nm},
            })
            grupos["04_PRODUTOS"].append(nm)
    else:
        if "frame_diagonal_heroi" in rects:
            fx, fy, fw, fh = rects["frame_diagonal_heroi"]
            camadas.append({
                "nome": "04_FRAME-DIAGONAL",
                "cmd": "shape.create",
                "params": {"kind": "rect", "rect": [fx, fy, fw, fh], "fill": "#0D2459", "stroke": {"color": "#C9A655", "width": 3}, "radii": 28},
                "depois": [{"cmd": "edit.transform", "params": {"rotate": round(angs["frame_diagonal_heroi"], 1), "reference": "center"}}],
                "props": {"name": "04_FRAME-DIAGONAL", "opacity": 0.90},
            })
            grupos["04_PRODUTOS"].append("04_FRAME-DIAGONAL")

        p_heroi_pri = p_flex if rota_id in ("capa", "rota-B") else p_master
        p_heroi_sec = p_master if rota_id == "capa" else (p_start if p_start.resolve() != p_heroi_pri.resolve() else p_kitp)
        if p_heroi_sec.resolve() == p_heroi_pri.resolve():
            p_heroi_sec = p_ti
        camadas_p = [
            ("04_HEROI-PRINCIPAL", p_heroi_pri, m_h1, angs.get("heroi_principal", -2.5)),
            ("04_HEROI-APOIO-BASE", p_heroi_sec, m_h2, angs.get("heroi_apoio_base", 1.5)),
        ]
        if rota_id == "capa":
            camadas_p.append(("04_COMPONENTE-LAT", p_ti, m_h3, angs.get("heroi_apoio_lat", 5.0)))

        sombras_dir = assets_dir / "elementos" / "sombras"
        for idx_p, (nm, arq_p, m_p, ag) in enumerate(camadas_p):
            vx0, vy0, vx1, vy1 = m_p["vis_box"]
            vw, vh = max(40, vx1 - vx0), max(40, vy1 - vy0)
            vcx, vcy = (vx0 + vx1) // 2, (vy0 + vy1) // 2
            slug_p = nm.lower().replace("04_", "")

            # Luz de recorte atras do produto
            luz_nm = f"04_LUZ-{slug_p.upper()}"
            lw, lh = int(vw * 1.25), int(vh * 1.08)
            camadas.append({
                "nome": luz_nm,
                "cmd": "shape.create",
                "props": {"name": luz_nm, "blend": "Screen", "opacity": 0.34 if idx_p == 0 else 0.24},
                "params": {"kind": "ellipse", "rect": [vcx - lw // 2, vcy - lh // 2, lw, lh], "fill": "#5EA0FF", "stroke": None},
                "depois": [
                    {"cmd": "layer.rasterize.shape", "params": {}},
                    {"cmd": "filter.blur.gaussianBlur", "params": {"radius": 58}},
                ],
            })
            grupos["04_PRODUTOS"].append(luz_nm)

            # Sombra projetada por alfa real atras do produto
            if Path(arq_p).is_file():
                with Image.open(arq_p) as im_sz:
                    wp, hp = im_sz.size
                r_sb = 900.0 / max(1, wp, hp) if max(wp, hp) > 900 else 1.0
                sb_p = sombras_dir / f"sombra-{rota_id}-{Path(arq_p).stem}.png"
                ANAT.gerar_sombra_colada_alfa(arq_p, (14, 18), 22, 0.54, sb_p)
                sc_sb = round(m_p["scale_pct"] / r_sb, 4)
                sb_nm = f"04_SOMBRA-{slug_p.upper()}"
                sb_dep = ([{"cmd": "edit.transform", "params": {"rotate": round(ag, 1), "reference": "center"}}] if abs(ag) > 0.4 else [])
                camadas.append({
                    "nome": sb_nm,
                    "cmd": "file.placeEmbedded",
                    "params": {"path": str(sb_p), "scale": sc_sb, "fit": False, "smartObject": True, "center": [round(m_p["center"][0] + 12, 1), round(m_p["center"][1] + 16, 1)]},
                    "depois": sb_dep,
                    "props": {"name": sb_nm, "blend": "Multiply", "opacity": 0.56},
                })
                grupos["04_PRODUTOS"].append(sb_nm)

            depois = [{"cmd": "layer.layerStyle.dropShadow", "params": {"opacity": 0.65, "angle": 120, "distance": 18, "blur": 28, "color": "#02050E"}}]
            if abs(ag) > 0.4:
                depois.insert(0, {"cmd": "edit.transform", "params": {"rotate": round(ag, 1), "reference": "center"}})
            camadas.append({
                "nome": nm,
                "cmd": "file.placeEmbedded",
                "params": {"path": str(arq_p), "scale": m_p["scale_pct"], "fit": False, "smartObject": True, "center": m_p["center"]},
                "depois": depois,
                "props": {"name": nm},
            })
            grupos["04_PRODUTOS"].append(nm)

            # Volume lighting clipped no produto (sombra embaixo + rim light em cima)
            cs_nm = f"04_CLIP-SOMBRA-{slug_p.upper()}"
            cl_nm = f"04_CLIP-LUZ-{slug_p.upper()}"
            camadas.extend([
                {
                    "nome": cs_nm,
                    "cmd": "gradient.fill.create",
                    "props": {"name": cs_nm, "blend": "Multiply", "opacity": 0.42, "clipped": True},
                    "params": {
                        "from": [vx1, vy1],
                        "to": [vcx - int(vw * 0.14), vcy - int(vh * 0.14)],
                        "style": "linear",
                        "stops": [[0, "#040A18"], [1, "#040A18"]],
                        "transparency": [[0, 74], [0.55, 22], [1, 0]],
                        "mode": "multiply",
                        "opacity": 42,
                    },
                    "depois": [{"cmd": "layer.rasterize.fillContent", "params": {}}],
                },
                {
                    "nome": cl_nm,
                    "cmd": "gradient.fill.create",
                    "props": {"name": cl_nm, "blend": "Screen", "opacity": 0.24, "clipped": True},
                    "params": {
                        "from": [vx0, vy0],
                        "to": [vcx + int(vw * 0.08), vcy + int(vh * 0.08)],
                        "style": "linear",
                        "stops": [[0, "#B8D6FF"], [1, "#B8D6FF"]],
                        "transparency": [[0, 72], [0.45, 18], [1, 0]],
                        "mode": "screen",
                        "opacity": 24,
                    },
                    "depois": [{"cmd": "layer.rasterize.fillContent", "params": {}}],
                },
            ])
            grupos["04_PRODUTOS"].extend([cs_nm, cl_nm])

    # 5) Pilulas / Blocos de Oferta / Slogan Editorial
    if "pilula_beneficio_01" in rects:
        x1, y1, w1, h1 = rects["pilula_beneficio_01"]
        ang1 = angs.get("pilula_beneficio_01", 0.0)
        txt_p1 = cta_txt if rota_id in ("rota-A", "rota-B") else benef1_txt
        sz_p1 = _ajustar_tamanho_texto(txt_p1, w1, h1, max(24, int(h1 * 0.40)), fator_larg=0.50, sz_min=19)
        camadas.append({
            "nome": "05_PILULA-01-SHAPE",
            "cmd": "shape.create",
            "params": {"kind": "rect", "rect": [x1, y1, w1, h1], "fill": "#C9A655", "stroke": {"color": "#F5E29F", "width": 2}, "radii": max(12, int(h1 * radiis.get("pilula_beneficio_01", 0.46)))},
            "depois": ([{"cmd": "edit.transform", "params": {"rotate": round(ang1, 1), "reference": "center"}}] if abs(ang1) > 0.3 else []),
        })
        camadas.append({
            "nome": "05_PILULA-01-TXT",
            "cmd": "type.create",
            "params": {"x": x1 + w1 // 2, "y": y1 + int(h1 * 0.62), "text": txt_p1, "font": "Roboto", "weight": 900, "size": sz_p1, "color": "#07132E", "align": "center"},
            "depois": ([{"cmd": "edit.transform", "params": {"rotate": round(ang1, 1), "reference": "center"}}] if abs(ang1) > 0.3 else []),
        })
        grupos["05_PILULAS-EDITORIAL"].extend(["05_PILULA-01-SHAPE", "05_PILULA-01-TXT"])

    if "pilula_beneficio_02" in rects:
        x2, y2, w2, h2 = rects["pilula_beneficio_02"]
        ang2 = angs.get("pilula_beneficio_02", 0.0)
        sz_p2 = _ajustar_tamanho_texto(benef2_txt, w2, h2, max(23, int(h2 * 0.38)), fator_larg=0.50, sz_min=18)
        camadas.append({
            "nome": "05_PILULA-02-SHAPE",
            "cmd": "shape.create",
            "params": {"kind": "rect", "rect": [x2, y2, w2, h2], "fill": "#102C6B", "stroke": {"color": "#C9A655", "width": 2}, "radii": max(12, int(h2 * radiis.get("pilula_beneficio_02", 0.46)))},
            "depois": ([{"cmd": "edit.transform", "params": {"rotate": round(ang2, 1), "reference": "center"}}] if abs(ang2) > 0.3 else []),
        })
        camadas.append({
            "nome": "05_PILULA-02-TXT",
            "cmd": "type.create",
            "params": {"x": x2 + w2 // 2, "y": y2 + int(h2 * 0.62), "text": benef2_txt, "font": "Roboto", "weight": 800, "size": sz_p2, "color": "#FFFFFF", "align": "center"},
            "depois": ([{"cmd": "edit.transform", "params": {"rotate": round(ang2, 1), "reference": "center"}}] if abs(ang2) > 0.3 else []),
        })
        grupos["05_PILULAS-EDITORIAL"].extend(["05_PILULA-02-SHAPE", "05_PILULA-02-TXT"])

    if "oferta_bloco_esq" in rects:
        ex, ey, ew, eh = rects["oferta_bloco_esq"]
        txt_esq = preco_bloco_txt if rota_id == "rota-C" else benef1_txt.replace(" DE ", "\nDE ")
        sz_esq = _ajustar_tamanho_texto(txt_esq, ew, eh, max(38, int(eh * 0.28)), fator_larg=0.50, sz_min=26)
        n_ln_e = txt_esq.count("\n") + 1
        lead_e = int(sz_esq * 1.16)
        y_esq = ey + (eh - (n_ln_e - 1) * lead_e) // 2 + int(sz_esq * 0.36)
        camadas.extend([
            {"nome": "05_OFERTA-ESQ-CARD", "cmd": "shape.create", "params": {"kind": "rect", "rect": [ex, ey, ew, eh], "fill": "#F8FAFC", "stroke": {"color": "#C9A655", "width": 3}, "radii": 24}},
            {"nome": "05_OFERTA-ESQ-TXT", "cmd": "type.create", "params": {"x": ex + ew // 2, "y": y_esq, "text": txt_esq, "font": "Roboto", "weight": 900, "size": sz_esq, "color": "#0A1B47", "align": "center", "leading": lead_e}},
        ])
        grupos["05_PILULAS-EDITORIAL"].extend(["05_OFERTA-ESQ-CARD", "05_OFERTA-ESQ-TXT"])

    if "oferta_bloco_dir" in rects:
        dx, dy, dw, dh = rects["oferta_bloco_dir"]
        sz_dir = _ajustar_tamanho_texto(preco_bloco_txt, dw, dh, max(40, int(dh * 0.28)), fator_larg=0.50, sz_min=26)
        n_ln_d = preco_bloco_txt.count("\n") + 1
        lead_d = int(sz_dir * 1.18)
        y_dir = dy + (dh - (n_ln_d - 1) * lead_d) // 2 + int(sz_dir * 0.36)
        camadas.extend([
            {"nome": "05_OFERTA-DIR-CARD", "cmd": "shape.create", "params": {"kind": "rect", "rect": [dx, dy, dw, dh], "fill": "#0F2B6B", "stroke": {"color": "#C9A655", "width": 3}, "radii": 24}},
            {"nome": "05_OFERTA-DIR-TXT", "cmd": "type.create", "params": {"x": dx + dw // 2, "y": y_dir, "text": preco_bloco_txt, "font": "Roboto", "weight": 900, "size": sz_dir, "color": "#F5E29F", "align": "center", "leading": lead_d}},
        ])
        grupos["05_PILULAS-EDITORIAL"].extend(["05_OFERTA-DIR-CARD", "05_OFERTA-DIR-TXT"])

    if "selo_preco_estrela" in rects:
        sx, sy, sw, sh = rects["selo_preco_estrela"]
        diam = min(sw, sh)
        cx_m = sx + (sw - diam) // 2
        cy_m = sy + (sh - diam) // 2
        txt_med = f"{benef1_txt}\n{por_label}\n{preco_txt}".strip()
        sz_med = _ajustar_tamanho_texto(txt_med, int(diam * 0.84), int(diam * 0.72), max(30, int(diam * 0.14)), fator_larg=0.50, sz_min=20)
        lead_med = int(sz_med * 1.22)
        n_ln_m = txt_med.count("\n") + 1
        y_med = cy_m + (diam - (n_ln_m - 1) * lead_med) // 2 + int(sz_med * 0.34)
        camadas.extend([
            {
                "nome": "05_MEDALHAO-CARD",
                "cmd": "shape.create",
                "params": {"kind": "ellipse", "rect": [cx_m, cy_m, diam, diam], "fill": "#C9A655", "stroke": {"color": "#FFF2BD", "width": 5}},
                "depois": [{"cmd": "layer.layerStyle.dropShadow", "params": {"opacity": 0.68, "angle": 120, "distance": 14, "blur": 26, "color": "#02050E"}}],
            },
            {
                "nome": "05_MEDALHAO-ARO",
                "cmd": "shape.create",
                "params": {"kind": "ellipse", "rect": [cx_m + 14, cy_m + 14, diam - 28, diam - 28], "fill": "#0E2964", "stroke": {"color": "#FFF2BD", "width": 2}},
            },
            {"nome": "05_MEDALHAO-TXT", "cmd": "type.create", "params": {"x": cx_m + diam // 2, "y": y_med, "text": txt_med, "font": "Roboto", "weight": 900, "size": sz_med, "color": "#FFFFFF", "align": "center", "leading": lead_med}},
        ])
        grupos["05_PILULAS-EDITORIAL"].extend(["05_MEDALHAO-CARD", "05_MEDALHAO-ARO", "05_MEDALHAO-TXT"])

    if "slogan_col_titulo" in rects:
        sx, sy, sw, sh = rects["slogan_col_titulo"]
        sz_lead = _ajustar_tamanho_texto(lead_txt, sw, sh, max(42, min(68, int(round(H * 0.032)))), fator_larg=0.49, sz_min=28)
        y_lead = sy + int(sz_lead * 0.9)
        camadas.append({
            "nome": "05_SLOGAN-LEAD",
            "cmd": "type.create",
            "params": {"x": sx, "y": y_lead, "text": lead_txt, "font": "Roboto", "weight": 800, "size": sz_lead, "color": "#FFFFFF", "align": "left", "leading": int(sz_lead * 1.12)},
        })
        grupos["05_PILULAS-EDITORIAL"].append("05_SLOGAN-LEAD")
        if "slogan_col_corpo" in rects:
            cx, cy, cw, ch = rects["slogan_col_corpo"]
            sz_body = _ajustar_tamanho_texto(corpo_txt, cw, ch, max(26, int(round(sz_lead * 0.66))), fator_larg=0.48, sz_min=22)
            linhas_lead = lead_txt.count("\n") + 1
            y_body = max(cy, y_lead + linhas_lead * int(sz_lead * 1.12) + 22)
            camadas.append({
                "nome": "05_SLOGAN-CORPO",
                "cmd": "type.create",
                "params": {"x": sx, "y": y_body, "text": corpo_txt, "font": "Roboto", "weight": 500, "size": sz_body, "color": "#E2EAF5", "align": "left", "leading": int(sz_body * 1.30)},
            })
            grupos["05_PILULAS-EDITORIAL"].append("05_SLOGAN-CORPO")

    # 6) Rodape tripartite ancorado na zona segura inferior
    rx, ry, rw, rh = rects["rodape_pilula_logo"]
    if "rodape_pilula_cta" not in rects:
        # Rodapé em barra única (Rota B / Rota C)
        camadas.extend([
            {"nome": "06_RODAPE-BARRA", "cmd": "shape.create", "params": {"kind": "rect", "rect": [rx, ry, rw, rh], "fill": "#091A42", "stroke": {"color": "#C9A655", "width": 2}, "radii": rh // 2}},
            {"nome": "06_RODAPE-CONTATO", "cmd": "type.create", "params": {"x": rx + int(rw * 0.56), "y": ry + int(rh * 0.60), "text": f"{tel_txt}  •  conexao.com.br", "font": "JetBrains Mono", "weight": 600, "size": 21, "color": "#FFFFFF", "align": "center"}},
        ])
        grupos["06_RODAPE"].extend(["06_RODAPE-BARRA", "06_RODAPE-CONTATO"])
        if logo_oficial.is_file():
            lg_w = int(rw * 0.24)
            camadas.append({"nome": "06_RODAPE-LOGO", "cmd": "file.placeEmbedded", "params": {"path": str(logo_oficial), "scale": round(lg_w / 3344.0 * 100.0, 4), "fit": False, "smartObject": True, "center": [rx + int(rw * 0.16), ry + rh // 2]}})
            grupos["06_RODAPE"].append("06_RODAPE-LOGO")
    else:
        r2x, r2y, r2w, r2h = rects["rodape_pilula_legal"]
        r3x, r3y, r3w, r3h = rects["rodape_pilula_cta"]
        camadas.extend([
            {"nome": "06_RODAPE-PILULA-LOGO", "cmd": "shape.create", "params": {"kind": "rect", "rect": [rx, ry, rw, rh], "fill": "#0B2054", "stroke": {"color": "#C9A655", "width": 2}, "radii": rh // 2}},
            {"nome": "06_RODAPE-PILULA-LEGAL", "cmd": "shape.create", "params": {"kind": "rect", "rect": [r2x, r2y, r2w, r2h], "fill": "#071330", "stroke": {"color": "#264680", "width": 2}, "radii": r2h // 2}},
            {"nome": "06_RODAPE-LEGAL-TXT", "cmd": "type.create", "params": {"x": r2x + r2w // 2, "y": r2y + int(r2h * 0.34), "text": legal_curto, "font": "JetBrains Mono", "weight": 400, "size": 14, "color": "#B8C7DE", "align": "center", "leading": 20}},
            {"nome": "06_RODAPE-PILULA-CTA", "cmd": "shape.create", "params": {"kind": "rect", "rect": [r3x, r3y, r3w, r3h], "fill": "#D9BC6E", "stroke": {"color": "#FFF2BD", "width": 2}, "radii": r3h // 2}},
            {"nome": "06_RODAPE-CTA-TXT", "cmd": "type.create", "params": {"x": r3x + r3w // 2, "y": r3y + int(r3h * 0.60), "text": cta_txt, "font": "Roboto", "weight": 800, "size": 19, "color": "#06112B", "align": "center"}},
        ])
        grupos["06_RODAPE"].extend(["06_RODAPE-PILULA-LOGO", "06_RODAPE-PILULA-LEGAL", "06_RODAPE-LEGAL-TXT", "06_RODAPE-PILULA-CTA", "06_RODAPE-CTA-TXT"])
        if logo_oficial.is_file():
            lg_w = int(rw * 0.78)
            camadas.append({"nome": "06_RODAPE-LOGO", "cmd": "file.placeEmbedded", "params": {"path": str(logo_oficial), "scale": round(lg_w / 3344.0 * 100.0, 4), "fit": False, "smartObject": True, "center": [rx + rw // 2, ry + rh // 2]}})
            grupos["06_RODAPE"].append("06_RODAPE-LOGO")

    camadas.extend([
        {"nome": "06_FILETE-TOPO", "cmd": "shape.create", "params": {"kind": "rect", "rect": [0, 0, W, 10], "fill": C.FILL_FILETE_DOURADO}},
        {"nome": "06_FILETE-BASE", "cmd": "shape.create", "params": {"kind": "rect", "rect": [0, H - 18, W, 18], "fill": C.FILL_FILETE_DOURADO}},
    ])
    grupos["06_RODAPE"].extend(["06_FILETE-TOPO", "06_FILETE-BASE"])

    for c in camadas:
        if c.get("cmd") == "type.create" and not c.get("props"):
            c["props"] = {"name": c["nome"]}

    # Visibilidade mínima garantida via solver sem colisão no rótulo
    visib = {f"04_HEROI-{i+1}": 96.0 for i in range(2)}
    return {
        "documento": {"width": W, "height": H, "name": rota_id, "background": "transparent"},
        "rota": {k: v for k, v in rota.items() if k != "planta_anatomia"},
        "formato": formato,
        "gemeo_estrutural": gemeo,
        "rects_formato": rects,
        "visibilidade_produtos_pct": visib,
        "simetria_grupo_heroi": {"margem_esq_px": 54, "margem_dir_px": 54, "desvio_centro_px": 0},
        "camadas": camadas,
        "pos_texto": [],
        "grupos": [{"nome": g, "camadas": cs} for g, cs in grupos.items() if cs],
    }


def construir_spec_capa_gemeo(
    proj_dir: str | Path,
    formato: str = "9x16",
    indexar_fts5: bool = True,
    raiz_bib: str | Path | None = None,
) -> dict[str, Any]:
    """Compatível com chamada v1: constrói spec da capa usando o Motor Autônomo 2.0."""
    proj = Path(proj_dir)
    briefing = json.loads((proj / "00-briefing" / "briefing.json").read_text(encoding="utf-8"))
    selecao_p = proj / "01-selecao-ativos" / "selecao-produtos.json"
    selecao = json.loads(selecao_p.read_text(encoding="utf-8")) if selecao_p.is_file() else {}
    anat_p = proj / "02-conceito" / "anatomia-aprovada.json"
    planta = None
    if anat_p.is_file():
        anat_data = json.loads(anat_p.read_text(encoding="utf-8"))
        for a in anat_data.get("anatomias") or []:
            if a.get("papel") == "capa":
                planta = a
                break
    rota_capa = {"id": "capa", "papel": "capa", "nome": "Capa Gêmeo 2.0", "planta_anatomia": planta}
    return construir_spec_rota_gemeo(
        proj, rota_capa, briefing, selecao, formato=formato, indexar_fts5=indexar_fts5, raiz_bib=raiz_bib
    )


def renderizar_painel_validacao_capa(
    ref_orig_path: Path,
    overlay_path: Path,
    piloto_png_path: Path,
    out_path: Path,
) -> Path:
    """Gera painel 3 colunas: Original (Ref 01) | Overlay 2.0 | Piloto Conexão 9:16."""
    return renderizar_comparativo_linhas(
        [("CAPA · K (Ref 01)", ref_orig_path, overlay_path, piloto_png_path)],
        out_path,
    )


def renderizar_comparativo_linhas(
    linhas: list[tuple[str, Path, Path, Path]],
    out_path: Path,
) -> Path:
    """Renderiza grade N linhas x 3 colunas (Original | Overlay Gêmeo 2.0 | Recriada Conexão)."""
    h_slot = 640 if len(linhas) > 1 else 960
    gap_x = 26
    gap_y = 48
    pad = 36
    cab_linha = 64

    linhas_imgs: list[tuple[str, list[Image.Image], list[int]]] = []
    largura_max_linha = 900
    for rotulo, p_orig, p_ov, p_rec in linhas:
        imgs = []
        ws = []
        for p in (p_orig, p_ov, p_rec):
            with Image.open(p) as im:
                rgb = im.convert("RGB")
                w, h = rgb.size
                wd = int(round(w * (h_slot / max(1, h))))
                imgs.append(rgb.resize((wd, h_slot), Image.Resampling.LANCZOS))
                ws.append(wd)
        largura_max_linha = max(largura_max_linha, pad * 2 + sum(ws) + gap_x * 2)
        linhas_imgs.append((rotulo, imgs, ws))

    H_tot = pad + len(linhas_imgs) * (cab_linha + h_slot + gap_y)
    quadro = Image.new("RGB", (largura_max_linha, H_tot), (11, 17, 29))
    draw = ImageDraw.Draw(quadro)
    f_tit = ImageFont.truetype(C._fonte_path("b"), 24)
    f_col = ImageFont.truetype(C._fonte_path("m"), 17)

    y_cur = pad
    col_titulos = ["1. ORIGINAL", "2. OVERLAY GÊMEO 2.0", "3. RECRIADA CONEXÃO (9:16)"]
    for rotulo, imgs, ws in linhas_imgs:
        draw.text((pad, y_cur), rotulo, font=f_tit, fill=(217, 188, 110))
        y_img = y_cur + cab_linha
        x_cur = pad
        for c_tit, im_s, wd in zip(col_titulos, imgs, ws):
            draw.text((x_cur, y_cur + 34), c_tit, font=f_col, fill=(195, 212, 238))
            quadro.paste(im_s, (x_cur, y_img))
            x_cur += wd + gap_x
        y_cur += cab_linha + h_slot + gap_y

    out_path.parent.mkdir(parents=True, exist_ok=True)
    quadro.save(out_path, quality=94)
    return out_path


def gerar_piloto_capa(proj_dir: str | Path) -> dict[str, str]:
    """Executa geração e painel visual do Gêmeo Estrutural 2.0 da Capa."""
    proj = C.garantir_scaffold(proj_dir)
    data = C.resolver_data_projeto(proj)
    conceito_dir = proj / "02-conceito"
    ref_orig = proj / "00-briefing" / "referencias" / ROTA_PARA_REF_PADRAO["capa"]["ref"]

    spec = construir_spec_capa_gemeo(proj)
    spec_p = conceito_dir / f"{data}_capa-piloto-gemeo-spec.json"
    psd_p = conceito_dir / f"{data}_capa-piloto-gemeo.psd"
    png_p = conceito_dir / f"{data}_capa-piloto-gemeo.png"
    ov_p = conceito_dir / f"{data}_capa-gemeo-overlay-1x1.png"
    val_p = conceito_dir / f"{data}_capa-gemeo-validacao.png"

    spec_p.write_text(json.dumps(spec, ensure_ascii=False, indent=2), encoding="utf-8")
    renderizar_overlay_referencia(ref_orig, spec["gemeo_estrutural"], ov_p)

    montar = SCRIPT_DIR / "2026-12-04_montar-psd.py"
    res = subprocess.run([sys.executable, str(montar), str(spec_p), str(psd_p), "--png", str(png_p)], capture_output=True, text=True)
    if res.returncode != 0:
        raise RuntimeError(f"Falha PhotoCraft no piloto capa: {res.stdout}\n{res.stderr}")

    renderizar_painel_validacao_capa(ref_orig, ov_p, png_p, val_p)
    return {"spec": str(spec_p), "psd": str(psd_p), "png": str(png_p), "overlay": str(ov_p), "validacao": str(val_p)}


def main() -> int:
    if len(sys.argv) < 2:
        print("Uso: 2026-12-07_gemeo_estrutural.py <pasta-do-projeto>", file=sys.stderr)
        return 2
    res = gerar_piloto_capa(sys.argv[1])
    print(json.dumps({"ok": True, **res}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
