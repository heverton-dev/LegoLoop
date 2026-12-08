#!/usr/bin/env python3
"""Exportador determinístico de SceneBlueprintIR para spec PhotoCraft JSON e PSD editável."""
from __future__ import annotations

import argparse
import importlib.util
import json
import subprocess
import sys
from pathlib import Path
from typing import Any

from fontTools.ttLib import TTFont
from PIL import Image, ImageFont

SCRIPTS_DIR = Path(__file__).resolve().parent
PHOTOCRAFT_CLI_DEFAULT = Path(r"C:\Program Files\ArtCraft\PhotoCraft\photocraft-cli.exe")
MONTAR_PSD_DESKTOP = Path(
    r"C:\Users\trcnologia\Desktop\LegoLoop\skills\legoloop-conexao-artes\scripts\2026-12-04_montar-psd.py"
)

FONT_ROBOTO_VAR = Path(r"F:\03--campanhas-e-design\00--skill-esteira-artes\fontes\Roboto[wdth,wght].ttf")
FONT_MONO_VAR = Path(r"F:\03--campanhas-e-design\00--skill-esteira-artes\fontes\JetBrainsMono[wght].ttf")
FALLBACK_ROBOTO_VAR = Path(r"C:\Users\trcnologia\AppData\Local\Microsoft\Windows\Fonts\Roboto[wdth,wght].ttf")
FALLBACK_MONO_VAR = Path(r"C:\Users\trcnologia\AppData\Local\Microsoft\Windows\Fonts\JetBrainsMono[wght].ttf")

_FONT_METRICS_CACHE: dict[str, tuple[int, int]] = {}


def _load_compilador_v4() -> Any:
    spec = importlib.util.spec_from_file_location(
        "compilador_ir_v4_export", SCRIPTS_DIR / "2026-12-08_compilador_ir_v4.py"
    )
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    sys.modules["compilador_ir_v4_export"] = mod
    spec.loader.exec_module(mod)
    return mod


def _font_path(family: str) -> Path:
    if family == "mono":
        return FONT_MONO_VAR if FONT_MONO_VAR.is_file() else FALLBACK_MONO_VAR
    return FONT_ROBOTO_VAR if FONT_ROBOTO_VAR.is_file() else FALLBACK_ROBOTO_VAR


def _cap_height_ratio(family: str) -> float:
    if family not in _FONT_METRICS_CACHE:
        tt = TTFont(str(_font_path(family)))
        upm = int(tt["head"].unitsPerEm)
        cap = int(tt["OS/2"].sCapHeight)
        _FONT_METRICS_CACHE[family] = (cap, upm)
    cap, upm = _FONT_METRICS_CACHE[family]
    return cap / float(upm)


def _pil_ascent(family: str, weight: int, size: int) -> float:
    path = _font_path(family)
    font = ImageFont.truetype(str(path), max(8, int(round(size))))
    if family == "mono":
        font.set_variation_by_axes([float(weight)])
    else:
        font.set_variation_by_axes([float(weight), 100.0])
    ascent, _ = font.getmetrics()
    return float(ascent)


def _get_pil_font(family: str, weight: int, size: int) -> ImageFont.FreeTypeFont:
    path = _font_path(family)
    font = ImageFont.truetype(str(path), max(8, int(round(size))))
    if family == "mono":
        font.set_variation_by_axes([float(weight)])
    else:
        font.set_variation_by_axes([float(weight), 100.0])
    return font


def _measure_tracked(text: str, font: ImageFont.FreeTypeFont, size: int, tracking: int) -> float:
    if not text:
        return 0.0
    extra = (tracking / 1000.0) * size
    total = 0.0
    for idx, ch in enumerate(text):
        total += float(font.getlength(ch))
        if idx < len(text) - 1:
            total += extra
    return total


def _wrap_text_no_widows(
    text: str,
    font: ImageFont.FreeTypeFont,
    size: int,
    tracking: int,
    max_w: float,
    min_words_per_line: int = 3,
) -> list[str]:
    words = text.split()
    if not words:
        return []
    lines: list[str] = []
    cur: list[str] = []
    for w in words:
        cand = " ".join(cur + [w])
        if _measure_tracked(cand, font, size, tracking) <= max_w or not cur:
            cur.append(w)
        else:
            lines.append(" ".join(cur))
            cur = [w]
    if cur:
        lines.append(" ".join(cur))
    if len(lines) >= 2:
        last_words = lines[-1].split()
        prev_words = lines[-2].split()
        while len(last_words) < min_words_per_line and len(prev_words) > min_words_per_line:
            last_words.insert(0, prev_words.pop())
        lines[-2] = " ".join(prev_words)
        lines[-1] = " ".join(last_words)
    return lines


def _place_with_alpha_bbox(
    nome: str,
    img_path: str,
    vis_box: list[float],
) -> dict[str, Any]:
    """Calcula scale e center exatos compensando margem transparente (alpha_bbox)."""
    with Image.open(img_path) as im:
        orig_w, orig_h = im.size
        rgba = im.convert("RGBA")
        bbox = rgba.getchannel("A").getbbox() or (0, 0, orig_w, orig_h)
    ax0, ay0, ax1, ay1 = bbox
    aw = max(1, ax1 - ax0)
    ah = max(1, ay1 - ay0)
    x0, y0, x1, y1 = [float(v) for v in vis_box]
    scale_x = ((x1 - x0) / aw) * 100.0
    scale_y = ((y1 - y0) / ah) * 100.0

    offset_x = ((orig_w / 2.0) - (ax0 + aw / 2.0)) * (scale_x / 100.0)
    offset_y = ((orig_h / 2.0) - (ay0 + ah / 2.0)) * (scale_y / 100.0)
    center_x = ((x0 + x1) / 2.0) + offset_x
    center_y = ((y0 + y1) / 2.0) + offset_y

    entry: dict[str, Any] = {
        "nome": nome,
        "cmd": "file.placeEmbedded",
        "params": {
            "path": img_path,
            "scale": round(scale_x, 4),
            "fit": False,
            "smartObject": True,
            "center": [round(center_x, 2), round(center_y, 2)],
        },
    }
    if abs(scale_x - scale_y) > 0.2:
        entry["depois"] = [
            {
                "cmd": "edit.transform",
                "params": {
                    "scaleX": 100.0,
                    "scaleY": round((scale_y / scale_x) * 100.0, 4),
                    "reference": "center",
                },
            }
        ]
    return entry


def _place_fx_scaled(
    nome: str,
    img_path: str,
    center: list[float],
    target_w: float,
    target_h: float,
    blur_radius: int,
    opacity: float,
    blend: str | None = None,
) -> dict[str, Any]:
    """Posiciona luz ou sombra com escala X/Y exata, Gaussian Blur e blend."""
    with Image.open(img_path) as im:
        orig_w, orig_h = im.size
    scale_x = (target_w / max(1, orig_w)) * 100.0
    scale_y = (target_h / max(1, orig_h)) * 100.0

    depois: list[dict[str, Any]] = []
    if abs(scale_x - scale_y) > 0.2:
        depois.append(
            {
                "cmd": "edit.transform",
                "params": {
                    "scaleX": 100.0,
                    "scaleY": round((scale_y / scale_x) * 100.0, 4),
                    "reference": "center",
                },
            }
        )
    if blur_radius > 0:
        depois.append(
            {
                "cmd": "filter.blur.gaussianBlur",
                "params": {"radius": int(blur_radius)},
            }
        )
    props: dict[str, Any] = {"opacity": float(opacity)}
    if blend:
        props["blend"] = blend

    entry: dict[str, Any] = {
        "nome": nome,
        "cmd": "file.placeEmbedded",
        "params": {
            "path": img_path,
            "scale": round(scale_x, 4),
            "fit": False,
            "smartObject": True,
            "center": [round(float(center[0]), 2), round(float(center[1]), 2)],
        },
        "props": props,
    }
    if depois:
        entry["depois"] = depois
    return entry


def _export_text_2runs(
    nome: str,
    p: dict[str, Any],
    pos_texto: list[dict[str, Any]],
) -> dict[str, Any]:
    """Converte camada text_2runs para type.create + pos_texto com \\r."""
    sz = int(p["size"])
    leading = int(p["leading"])
    tracking = int(p.get("tracking", 0))
    align = str(p.get("align", "left"))
    max_w = float(p.get("max_w", 888.0 * 0.92))
    min_words = int(p.get("min_words_per_line", 3))
    runs = p["runs"]

    base_weight = int(runs[0]["weight"])
    base_color = str(runs[0]["color"])
    ascent_px = _pil_ascent("roboto", base_weight, sz)
    y_baseline = round(float(p["y"]) + ascent_px, 2)

    if len(runs) == 1 and "\n" not in runs[0]["text"]:
        font = _get_pil_font("roboto", base_weight, sz)
        wrapped = _wrap_text_no_widows(
            runs[0]["text"], font, sz, tracking, max_w, min_words_per_line=min_words
        )
        full_text = "\r".join(wrapped)
    else:
        full_text = "".join(r["text"] for r in runs).replace("\n", "\r")
        if len(runs) > 1:
            run_styles: list[dict[str, Any]] = [
                {
                    "range": [0, len(full_text)],
                    "weight": base_weight,
                    "color": base_color,
                }
            ]
            cursor = 0
            for r in runs:
                txt_r = r["text"].replace("\n", "\r")
                r_len = len(txt_r)
                w_r = int(r["weight"])
                c_r = str(r["color"])
                if w_r != base_weight or c_r.upper() != base_color.upper():
                    run_styles.append(
                        {
                            "range": [cursor, cursor + r_len],
                            "weight": w_r,
                            "color": c_r,
                        }
                    )
                cursor += r_len
            pos_texto.append({"camada": nome, "runs": run_styles})

    return {
        "nome": nome,
        "cmd": "type.create",
        "params": {
            "x": float(p["x"]),
            "y": y_baseline,
            "text": full_text,
            "name": nome,
            "align": align,
            "font": "Roboto",
            "weight": base_weight,
            "size": sz,
            "color": base_color,
            "tracking": tracking,
            "leading": leading,
        },
    }


def _export_pill_pair(
    nome: str,
    p: dict[str, Any],
    is_outline: bool,
) -> list[dict[str, Any]]:
    """Converte pill_cta ou pill_outline em shape.create + type.create centralizado."""
    py = float(p["y"])
    ph = float(p["height"])
    pr = float(p["radius"])
    pad_x = float(p["padding_x"])
    sz = int(p["font_size"])
    tracking = int(p["tracking"])
    weight = int(p["font_weight"])
    text = str(p["text"])

    font = _get_pil_font("mono", weight, sz)
    tw = _measure_tracked(text, font, sz, tracking)
    pw = round(tw + 2.0 * pad_x, 2)

    align = str(p.get("align", "left"))
    x_anchor = float(p["x"])
    if align == "right":
        px = round(x_anchor - pw, 2)
    elif align == "center":
        px = round(x_anchor - pw / 2.0, 2)
    else:
        px = round(x_anchor, 2)

    if is_outline:
        shape_params: dict[str, Any] = {
            "kind": "roundedRect",
            "rect": [px, py, pw, ph],
            "radii": pr,
            "fill": None,
            "stroke": {
                "width": int(p.get("stroke_width", 1)),
                "color": str(p.get("stroke_color", "#DCE3EC")),
                "align": "inside",
            },
            "name": nome,
        }
    else:
        shape_params = {
            "kind": "roundedRect",
            "rect": [px, py, pw, ph],
            "radii": pr,
            "fill": str(p["fill"]),
            "name": nome,
        }

    cap_h = sz * _cap_height_ratio("mono")
    pill_cx = round(px + pw / 2.0, 2)
    pill_cy = py + ph / 2.0
    y_baseline = round(pill_cy + cap_h / 2.0, 2)
    text_name = str(p.get("text_layer_name", "05_CTA-TEXTO"))

    return [
        {"nome": nome, "cmd": "shape.create", "params": shape_params},
        {
            "nome": text_name,
            "cmd": "type.create",
            "params": {
                "x": pill_cx,
                "y": y_baseline,
                "text": text,
                "name": text_name,
                "align": "center",
                "font": "JetBrains Mono",
                "weight": weight,
                "size": sz,
                "color": str(p["text_color"]),
                "tracking": tracking,
            },
        },
    ]


def blueprint_to_photocraft_spec(blueprint: dict[str, Any] | Any) -> dict[str, Any]:
    """Converte SceneBlueprintIR (objeto ou dict) para spec JSON do PhotoCraft."""
    bp = blueprint.to_dict() if hasattr(blueprint, "to_dict") else dict(blueprint)
    doc = dict(bp["documento"])
    W = int(doc["width"])
    H = int(doc["height"])

    camadas_sorted = sorted(bp["camadas"], key=lambda c: int(c["z_order"]))
    camadas_out: list[dict[str, Any]] = []
    pos_texto: list[dict[str, Any]] = []
    legal_group_layers: list[str] = []

    for c in camadas_sorted:
        nome = str(c["nome"])
        tipo = str(c["tipo"])
        p = c["params"]

        if tipo == "gradient_bg":
            camadas_out.append(
                {
                    "nome": nome,
                    "cmd": "gradient.fill.create",
                    "params": {
                        "from": [W // 2, 0],
                        "to": [W // 2, H],
                        "style": "linear",
                        "stops": p["stops"],
                        "dither": bool(p.get("dither", True)),
                    },
                }
            )
        elif tipo == "watermark":
            camadas_out.append(
                {
                    "nome": nome,
                    "cmd": "file.placeEmbedded",
                    "params": {
                        "path": str(p["path"]),
                        "scale": float(p["scale_pct"]),
                        "fit": False,
                        "smartObject": True,
                        "center": [float(p["center"][0]), float(p["center"][1])],
                    },
                    "depois": [
                        {
                            "cmd": "edit.transform",
                            "params": {
                                "rotate": float(p["rotate_deg"]),
                                "reference": "center",
                            },
                        }
                    ],
                    "props": {"opacity": float(p["opacity"])},
                }
            )
        elif tipo == "grain":
            with Image.open(p["path"]) as gr:
                gw, gh = gr.size
            scale_pct = 100.0 if (gw >= W and gh >= H) else round(max(W / gw, H / gh) * 100.0, 4)
            camadas_out.append(
                {
                    "nome": nome,
                    "cmd": "file.placeEmbedded",
                    "params": {
                        "path": str(p["path"]),
                        "scale": scale_pct,
                        "fit": False,
                        "smartObject": True,
                        "center": [W / 2.0, H / 2.0],
                    },
                }
            )
        elif tipo == "light_fx":
            camadas_out.append(
                _place_fx_scaled(
                    nome=nome,
                    img_path=str(p["path"]),
                    center=p["center"],
                    target_w=float(p["width"]),
                    target_h=float(p.get("height", p["width"])),
                    blur_radius=int(p["blur_radius"]),
                    opacity=float(p["opacity"]),
                )
            )
        elif tipo == "shadow_contact":
            camadas_out.append(
                _place_fx_scaled(
                    nome=nome,
                    img_path=str(p["path"]),
                    center=p["center"],
                    target_w=float(p["width"]),
                    target_h=float(p["height"]),
                    blur_radius=int(p["blur_radius"]),
                    opacity=float(p["opacity"]),
                    blend=str(p.get("blend", "Multiply")),
                )
            )
        elif tipo == "product":
            camadas_out.append(_place_with_alpha_bbox(nome, str(p["path"]), p["vis_box"]))
        elif tipo == "logo":
            lx, ly = float(p["x"]), float(p["y"])
            lw, lh = float(p["width"]), float(p["height"])
            camadas_out.append(_place_with_alpha_bbox(nome, str(p["path"]), [lx, ly, lx + lw, ly + lh]))
        elif tipo == "text_mono":
            sz = int(p["size"])
            cap_h = sz * _cap_height_ratio("mono")
            if "y_center" in p:
                y_base = round(float(p["y_center"]) + cap_h / 2.0, 2)
            else:
                y_base = round(float(p["y_top"]) + cap_h, 2)
            camadas_out.append(
                {
                    "nome": nome,
                    "cmd": "type.create",
                    "params": {
                        "x": float(p["x"]),
                        "y": y_base,
                        "text": str(p["text"]),
                        "name": nome,
                        "align": str(p.get("align", "left")),
                        "font": "JetBrains Mono",
                        "weight": int(p["weight"]),
                        "size": sz,
                        "color": str(p["color"]),
                        "tracking": int(p.get("tracking", 0)),
                    },
                }
            )
        elif tipo == "text_2runs":
            camadas_out.append(_export_text_2runs(nome, p, pos_texto))
        elif tipo == "pill_cta":
            camadas_out.extend(_export_pill_pair(nome, p, is_outline=False))
        elif tipo == "pill_outline":
            camadas_out.extend(_export_pill_pair(nome, p, is_outline=True))
        elif tipo == "card_surface":
            cx, cy, cw, ch = [float(v) for v in p["rect"]]
            card_params: dict[str, Any] = {
                "kind": "roundedRect",
                "rect": [cx, cy, cw, ch],
                "radii": float(p.get("radius", 16)),
                "fill": str(p["fill"]),
                "name": nome,
            }
            if p.get("stroke_color"):
                card_params["stroke"] = {
                    "width": int(p.get("stroke_width", 1)),
                    "color": str(p["stroke_color"]),
                    "align": "inside",
                }
            camadas_out.append({"nome": nome, "cmd": "shape.create", "params": card_params})
        elif tipo == "text_legal":
            sz = int(p["size"])
            w = int(p["weight"])
            y_base = round(float(p["y"]) + _pil_ascent("roboto", w, sz), 2)
            camadas_out.append(
                {
                    "nome": nome,
                    "cmd": "type.create",
                    "params": {
                        "x": float(p["x"]),
                        "y": y_base,
                        "text": str(p["text"]),
                        "name": nome,
                        "align": str(p.get("align", "center")),
                        "font": "Roboto",
                        "weight": w,
                        "size": sz,
                        "color": str(p["color"]),
                        "tracking": 0,
                        "italic": bool(p.get("italic", False)),
                    },
                }
            )
            legal_group_layers.append(nome)
        elif tipo == "text_legal_composite":
            sz = int(p["size"])
            col = str(p["color"])
            f_data = _get_pil_font("roboto", 400, sz)
            f_copy = _get_pil_font("roboto", 300, sz)
            sep_gap = 18.0
            w_data = float(f_data.getlength(p["data_text"]))
            w_copy = float(f_copy.getlength(p["copy_text"]))
            total_w = w_data + sep_gap + w_copy
            x_start = float(p["x_center"]) - total_w / 2.0
            y_base = round(float(p["y"]) + _pil_ascent("roboto", 400, sz), 2)

            camadas_out.append(
                {
                    "nome": "08_LEGAL-DATA",
                    "cmd": "type.create",
                    "params": {
                        "x": round(x_start + w_data, 2),
                        "y": y_base,
                        "text": str(p["data_text"]),
                        "name": "08_LEGAL-DATA",
                        "align": "right",
                        "font": "Roboto",
                        "weight": 400,
                        "size": sz,
                        "color": col,
                        "tracking": 0,
                    },
                }
            )
            camadas_out.append(
                {
                    "nome": "08_LEGAL-COPYRIGHT",
                    "cmd": "type.create",
                    "params": {
                        "x": round(x_start + w_data + sep_gap, 2),
                        "y": y_base,
                        "text": str(p["copy_text"]),
                        "name": "08_LEGAL-COPYRIGHT",
                        "align": "left",
                        "font": "Roboto",
                        "weight": 300,
                        "size": sz,
                        "color": col,
                        "tracking": 0,
                        "italic": True,
                    },
                }
            )
            pos_texto.append(
                {
                    "camada": "08_LEGAL-COPYRIGHT",
                    "runs": [{"italic": True, "weight": 300}],
                }
            )
            legal_group_layers.extend(["08_LEGAL-DATA", "08_LEGAL-COPYRIGHT"])
        elif tipo == "gold_bar":
            camadas_out.append(
                {
                    "nome": nome,
                    "cmd": "shape.create",
                    "params": {
                        "kind": "rect",
                        "rect": p["rect"],
                        "fill": {
                            "gradient": {
                                "stops": p["stops"],
                                "angle": int(p.get("angle", 0)),
                                "style": "linear",
                            }
                        },
                        "name": nome,
                    },
                }
            )

    spec_out: dict[str, Any] = {
        "peca": f"{bp.get('peca', 'capa')} · {bp.get('formato', '')} · {W}×{H}",
        "documento": doc,
        "camadas": camadas_out,
    }
    if pos_texto:
        spec_out["pos_texto"] = pos_texto
    if legal_group_layers:
        spec_out["grupos"] = [{"nome": "08_LEGAL", "camadas": legal_group_layers}]
    return spec_out


def exportar_blueprint_para_psd(
    blueprint_path: Path,
    spec_out: Path,
    psd_out: Path,
    png_preview_out: Path | None = None,
    montar_psd_script: Path = MONTAR_PSD_DESKTOP,
    photocraft_cli: Path = PHOTOCRAFT_CLI_DEFAULT,
) -> dict[str, Any]:
    """Gera spec JSON, monta o .psd via montar-psd.py e opcionalmente converte prévia PNG."""
    bp = json.loads(blueprint_path.read_text(encoding="utf-8"))
    spec = blueprint_to_photocraft_spec(bp)
    spec_out.parent.mkdir(parents=True, exist_ok=True)
    spec_out.write_text(json.dumps(spec, ensure_ascii=False, indent=2), encoding="utf-8")

    cmd = [
        sys.executable,
        str(montar_psd_script),
        str(spec_out),
        str(psd_out),
        "--cli",
        str(photocraft_cli),
    ]
    if png_preview_out is not None:
        cmd += ["--png", str(png_preview_out)]

    proc = subprocess.run(cmd, capture_output=True, text=True)
    if proc.returncode != 0:
        raise RuntimeError(
            f"Falha ao montar PSD ({proc.returncode}): {proc.stdout}\n{proc.stderr}"
        )
    return {
        "spec": str(spec_out),
        "psd": str(psd_out),
        "png": str(png_preview_out) if png_preview_out else None,
        "stdout": proc.stdout.strip(),
    }


def main() -> int:
    ap = argparse.ArgumentParser(description="Exporta SceneBlueprintIR para PSD editável via PhotoCraft.")
    ap.add_argument(
        "--dir",
        type=Path,
        default=Path(
            r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v7"
        ),
        help="Pasta capa-ir-v7 (ou capa-ir-v6) contendo os blueprints 3x4 e 9x16.",
    )
    ap.add_argument(
        "--version",
        type=str,
        default=None,
        help="Versão do arquivo de saída (ex: v7 ou v6). Se omitido, infere pelo nome da pasta.",
    )
    args = ap.parse_args()
    out_dir: Path = args.dir
    if (out_dir / "03_scene_blueprint_rota_a_3x4.ir.json").is_file():
        ver = args.version or "v1"
        jobs = [
            (
                out_dir / "03_scene_blueprint_rota_a_3x4.ir.json",
                out_dir / "04_spec_photocraft_3x4.json",
                out_dir / f"04_rota_a_{ver}_nativo_3x4.psd",
                out_dir / "04_psd_preview_3x4.png",
            ),
            (
                out_dir / "03_scene_blueprint_rota_a_9x16.ir.json",
                out_dir / "05_spec_photocraft_9x16.json",
                out_dir / f"05_rota_a_{ver}_story_9x16.psd",
                out_dir / "05_psd_preview_9x16.png",
            ),
        ]
    else:
        ver = args.version or ("v6" if "v6" in out_dir.name.lower() else "v7")
        jobs = [
            (
                out_dir / "03_scene_blueprint_capa_3x4.ir.json",
                out_dir / "04_spec_photocraft_3x4.json",
                out_dir / f"04_capa_{ver}_nativo_3x4.psd",
                out_dir / "04_psd_preview_3x4.png",
            ),
            (
                out_dir / "03_scene_blueprint_capa_9x16.ir.json",
                out_dir / "05_spec_photocraft_9x16.json",
                out_dir / f"05_capa_{ver}_story_9x16.psd",
                out_dir / "05_psd_preview_9x16.png",
            ),
        ]
    for bp_p, sp_p, psd_p, png_p in jobs:
        res = exportar_blueprint_para_psd(bp_p, sp_p, psd_p, png_p)
        print(res["stdout"], "|", psd_p.name)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
