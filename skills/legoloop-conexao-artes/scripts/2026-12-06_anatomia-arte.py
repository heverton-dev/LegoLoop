#!/usr/bin/env python3
"""Engenharia reversa visual/OCR da Anatomia da Arte, sombra colada alfa,
normalização 9:16 (com 4:5 e 1:1), planta em blocos e catalogação FTS5.
"""
from __future__ import annotations

import importlib.util
import json
import math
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


def _cor_fundo_dominante(arr: np.ndarray) -> np.ndarray:
    borda = np.concatenate([arr[0, :, :], arr[-1, :, :], arr[:, 0, :], arr[:, -1, :]], axis=0)
    return np.median(borda, axis=0)


def _tentar_ocr(img_path: Path) -> list[dict[str, Any]]:
    try:
        from rapidocr_onnxruntime import RapidOCR  # type: ignore
    except Exception:
        return []
    res, _ = RapidOCR()(str(img_path))
    if not res:
        return []
    with Image.open(img_path) as im:
        w, h = im.size
    blocos: list[dict[str, Any]] = []
    for box, txt, score in res:
        xs = [p[0] for p in box]
        ys = [p[1] for p in box]
        blocos.append({
            "texto": str(txt),
            "score": float(score),
            "x_pct": round(min(xs) / max(1, w), 3),
            "y_pct": round(min(ys) / max(1, h), 3),
            "w_pct": round((max(xs) - min(xs)) / max(1, w), 3),
            "h_pct": round((max(ys) - min(ys)) / max(1, h), 3),
        })
    return blocos


def _analisar_luz_sombra_px(arr: np.ndarray, masc_fg: np.ndarray) -> dict[str, Any]:
    lum = 0.2126 * arr[:, :, 0] + 0.7152 * arr[:, :, 1] + 0.0722 * arr[:, :, 2]
    h, w = lum.shape
    medias = np.zeros((3, 3))
    for r in range(3):
        for c in range(3):
            y0, y1 = r * h // 3, (r + 1) * h // 3
            x0, x1 = c * w // 3, (c + 1) * w // 3
            medias[r, c] = float(np.mean(lum[y0:y1, x0:x1]))
    idx_max = np.unravel_index(int(np.argmax(medias)), medias.shape)
    nomes_q = [
        ["topo_esquerdo", "topo_centro", "topo_direito"],
        ["centro_esquerdo", "centro", "centro_direito"],
        ["base_esquerdo", "base_centro", "base_direito"],
    ]
    gx = float(np.mean(lum[:, w // 2 :]) - np.mean(lum[:, : w // 2]))
    gy = float(np.mean(lum[h // 2 :, :]) - np.mean(lum[: h // 2, :]))
    ang = round(math.degrees(math.atan2(-gy, -gx)) % 360, 1)
    sobreposicao = float(np.mean(masc_fg[int(h * 0.25) : int(h * 0.85), : int(w * 0.65)])) > 0.12
    return {
        "quadrante_hotspot": nomes_q[idx_max[0]][idx_max[1]],
        "vetor_luz_graus": ang,
        "tipo_sombra": "oclusao_colada_alfa" if sobreposicao else "contato_solo",
        "blur_sombra_px": 18 if sobreposicao else 26,
        "opacidade_sombra": 0.68 if sobreposicao else 0.45,
        "deslocamento_sombra_px": [-10, 14] if gx >= 0 else [10, 14],
    }


def _analisar_massa_herois_px(masc_fg: np.ndarray) -> dict[str, Any]:
    h, w = masc_fg.shape
    faixas = [(0.26, 0.50), (0.48, 0.70), (0.66, 0.88)]
    planos: list[dict[str, Any]] = []
    xs_c: list[float] = []
    for idx, (f0, f1) in enumerate(faixas):
        sub = masc_fg[int(h * f0) : int(h * f1), : int(w * 0.68)]
        ys, xs = np.where(sub)
        if xs.size < max(12, sub.size * 0.02):
            continue
        cx_pct = round(float(np.mean(xs)) / max(1, w), 3)
        cy_pct = round(float(f0 + (np.mean(ys) / max(1, sub.shape[0])) * (f1 - f0)), 3)
        xs_c.append(cx_pct)
        escala = round(1.0 - idx * 0.13, 2)
        ang = -6.0 if idx % 2 == 0 else 7.0
        planos.append({"plano": idx + 1, "cx_pct": cx_pct, "cy_pct": cy_pct, "escala_rel": escala, "angulo": ang, "opacidade": round(1.0 - idx * 0.08, 2)})

    em_arco = len(planos) >= 2 and (max(xs_c) - min(xs_c) >= 0.03 or len(planos) == 3)
    disposicao = "pilha_diagonal_arco_s" if em_arco else "hero_central"
    if not planos:
        planos = [{"plano": 1, "cx_pct": 0.5, "cy_pct": 0.48, "escala_rel": 1.0, "angulo": 0.0, "opacidade": 1.0}]
    return {"disposicao": disposicao, "qtd_planos": len(planos), "planos": planos}


def _detectar_blobs_ui(arr: np.ndarray, masc_fg: np.ndarray, ocr: list[dict[str, Any]]) -> dict[str, Any]:
    h, w = masc_fg.shape
    topo = masc_fg[: int(h * 0.27), int(w * 0.15) : int(w * 0.85)]
    linhas_ativas = np.mean(topo, axis=1) > 0.08
    transicoes = int(np.sum(np.abs(np.diff(linhas_ativas.astype(int)))))
    titulo_3n = transicoes >= 2 or len([b for b in ocr if b["y_pct"] < 0.28]) >= 2 or float(np.mean(topo)) > 0.18

    dir_inf = arr[int(h * 0.44) : int(h * 0.86), int(w * 0.56) : int(w * 0.96)]
    bg_rgb = _cor_fundo_dominante(arr)
    dist_dir = np.linalg.norm(dir_inf.astype(float) - bg_rgb.astype(float), axis=2)
    tem_oferta_dir = float(np.mean(dist_dir > 28)) > 0.05
    borda_dir = float(np.mean(dist_dir[:, 0] > 28) + np.mean(dist_dir[:, -1] > 28))
    oferta_aberta = tem_oferta_dir and borda_dir < 0.8

    rodape = masc_fg[int(h * 0.88) : int(h * 0.98), int(w * 0.18) : int(w * 0.82)]
    tem_pilula = float(np.mean(rodape)) > 0.12

    borda_lat = arr[: int(h * 0.65), int(w * 0.72) :]
    ondas_fundo = float(np.mean(np.linalg.norm(borda_lat.astype(float) - bg_rgb.astype(float), axis=2) > 15)) > 0.15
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


def normalizar_para_formatos(anat: dict[str, Any]) -> dict[str, dict[str, Any]]:
    planos = anat["herois"]["planos"]
    herois_9x16 = [{"cx": round(p["cx_pct"] * 1080), "cy": round(680 + idx * 215), "larg_w": round(450 * p["escala_rel"]), "angulo": p["angulo"], "opacidade": p["opacidade"]} for idx, p in enumerate(planos)]
    herois_4x5 = [{"cx": round(p["cx_pct"] * 1080), "cy": round(520 + idx * 165), "larg_w": round(400 * p["escala_rel"]), "angulo": p["angulo"], "opacidade": p["opacidade"]} for idx, p in enumerate(planos)]
    herois_1x1 = [{"cx": round(p["cx_pct"] * 1080), "cy": round(410 + idx * 140), "larg_w": round(360 * p["escala_rel"]), "angulo": p["angulo"], "opacidade": p["opacidade"]} for idx, p in enumerate(planos)]
    return {
        "9x16": {"largura": 1080, "altura": 1920, "logo": [540, 125, 260], "titulo": [96, 235, 984, 465], "herois": herois_9x16, "oferta": [610, 960, 1000, 1410], "cta": [220, 1615, 860, 1690], "legal": [96, 1745, 984, 1875]},
        "4x5": {"largura": 1080, "altura": 1350, "logo": [165, 65, 210], "titulo": [96, 120, 984, 330], "herois": herois_4x5, "oferta": [600, 560, 995, 980], "cta": [240, 1140, 840, 1210], "legal": [96, 1245, 984, 1320]},
        "1x1": {"largura": 1080, "altura": 1080, "logo": [145, 58, 185], "titulo": [96, 95, 984, 275], "herois": herois_1x1, "oferta": [600, 460, 995, 840], "cta": [250, 950, 830, 1018], "legal": [96, 1030, 984, 1062]},
    }


def analisar_anatomia_referencia(img_path: str | Path, arquetipo_id: str | None = None) -> dict[str, Any]:
    p = Path(img_path)
    with Image.open(p) as im:
        w0, h0 = im.size
        im_red = im.convert("RGB").resize((270, max(120, round(270 * h0 / max(1, w0)))), Image.BILINEAR)
    arr = np.asarray(im_red)
    bg_rgb = _cor_fundo_dominante(arr)
    masc_fg = np.linalg.norm(arr.astype(float) - bg_rgb.astype(float), axis=2) > 28.0
    ocr = _tentar_ocr(p)
    luz = _analisar_luz_sombra_px(arr, masc_fg)
    herois = _analisar_massa_herois_px(masc_fg)
    ui = _detectar_blobs_ui(arr, masc_fg, ocr)
    comps = _identificar_componentes_novos(ui, luz)
    aid = arquetipo_id or (herois["disposicao"] if herois["disposicao"] != "hero_central" else f"anatomia_{p.stem[:18].replace('-', '_')}")
    anat: dict[str, Any] = {
        "esquema": "legoloop-conexao-artes/anatomia/v1",
        "arquetipo_id": aid,
        "referencia": p.name,
        "dimensoes_origem": [w0, h0],
        "ocr_blocos_qtd": len(ocr),
        "herois": herois,
        "luz_sombra": luz,
        "ui_detectada": ui,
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


def gerar_planta_anatomia(anat: dict[str, Any], out_png: str | Path) -> Path:
    fmt = anat["formatos"]["9x16"]
    W, H = fmt["largura"], fmt["altura"]
    im = Image.new("RGB", (W, H), (14, 21, 34))
    dr = ImageDraw.Draw(im)
    f_tit = ImageFont.truetype(C._fonte_path("r"), 26)
    f_lbl = ImageFont.truetype(C._fonte_path("m"), 18)
    dr.rectangle([0, 0, W, 9], fill=(201, 166, 85))
    dr.rectangle([0, H - 19, W, H], fill=(201, 166, 85))
    dr.text((96, 36), f"Anatomia da Arte • {anat['arquetipo_id']} (9:16)", font=f_tit, fill=(255, 255, 255))

    lx, ly, lw = fmt["logo"]
    dr.rectangle([lx - lw // 2, ly - 32, lx + lw // 2, ly + 32], outline=(56, 189, 248), width=3)
    dr.text((lx - 90, ly - 10), "LOGO OBRIGATORIO", font=f_lbl, fill=(56, 189, 248))

    blocos = [
        ("BLOCO TIPOGRAFICO (3 NIVEIS + FILETE)", fmt["titulo"], (34, 197, 94)),
        (f"OFERTA VERTICAL • {anat['luz_sombra']['tipo_sombra']}", fmt["oferta"], (217, 188, 110)),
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
        dr.text((h_p["cx"] - hw + 10, h_p["cy"] - 10), f"PLANO {idx+1} ({h_p['angulo']}°)", font=f_lbl, fill=(147, 197, 253))
    out = Path(out_png)
    out.parent.mkdir(parents=True, exist_ok=True)
    im.save(out)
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
            metadados={"arquetipo_id": aid, "formatos": list(anat["formatos"].keys()), "luz_sombra": anat["luz_sombra"]},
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


def executar_etapa_anatomia(proj: Path, raiz_bib: str | Path | None = None) -> dict[str, Any]:
    data = C.resolver_data_projeto(proj)
    brief_p = proj / "00-briefing" / "briefing.json"
    briefing = json.loads(brief_p.read_text(encoding="utf-8")) if brief_p.is_file() else {"campanha": proj.name}
    camp = str(briefing.get("campanha", proj.name))
    conceito_dir = proj / "02-conceito"
    conceito_dir.mkdir(parents=True, exist_ok=True)
    ref_dir = proj / "00-briefing" / "referencias"
    exts = {".jpg", ".jpeg", ".png", ".webp"}
    refs = sorted(p for p in ref_dir.iterdir() if p.is_file() and p.suffix.lower() in exts) if ref_dir.is_dir() else []

    anatomias, plantas, comps_novos, inv_reuso = [], [], [], []
    for idx, rf in enumerate(refs[:3]):
        aid = "pilha_diagonal_arco_s" if idx == 0 else None
        anat = analisar_anatomia_referencia(rf, arquetipo_id=aid)
        planta = conceito_dir / f"{data}_anatomia-{anat['arquetipo_id']}-planta.png"
        gerar_planta_anatomia(anat, planta)
        (conceito_dir / f"{data}_anatomia-{anat['arquetipo_id']}.json").write_text(json.dumps(anat, ensure_ascii=False, indent=2), encoding="utf-8")
        catalogar_anatomia_no_inventario(anat, planta, camp, raiz_bib=raiz_bib)
        anatomias.append(anat)
        plantas.append(str(planta.relative_to(proj)).replace("\\", "/"))
        comps_novos.extend(anat["componentes_novos"])
    if not refs:
        inv_reuso = C.buscar_biblioteca_fts5("anatomia OR composicoes", limite=8, raiz_bib=raiz_bib)

    rotas_p = [a["arquetipo_id"] for a in anatomias] + [x["nome"] for x in inv_reuso] + ["split_assimetrico", "destaque_lateral", "combo_modular"]
    rotas_plan = [{"rota": f"rota-{chr(65 + i)}", "arquetipo": rotas_p[i]} for i in range(3)]
    resumo = {
        "esquema": "legoloop-conexao-artes/anatomia-h2a/v1",
        "status": "aguardando_h2a",
        "data": data,
        "plantas": plantas,
        "anatomias": anatomias,
        "componentes_novos": comps_novos,
        "inventario_reutilizado": inv_reuso,
        "rotas_planejadas": rotas_plan,
    }
    out_p = conceito_dir / "anatomia-aprovada.json"
    out_p.write_text(json.dumps(resumo, ensure_ascii=False, indent=2), encoding="utf-8")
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
        "aguardando_h2a",
        "Validar plantas em 02-conceito/anatomia-aprovada.json (Stop-Gate H2a) e seguir para n03_conceito.",
        artefatos={"anatomia_aprovada": "02-conceito/anatomia-aprovada.json"},
    )
    print(json.dumps({"ok": True, "plantas": len(resumo["plantas"]), "rotas": len(resumo["rotas_planejadas"])}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
