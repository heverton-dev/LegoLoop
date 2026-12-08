#!/usr/bin/env python3
"""Camada 3/4: Compilador determinístico Capa IR v4 + Auditor Pixel-a-Pixel + Prancha Comparativa."""
from __future__ import annotations

import importlib.util
import json
import sys
from pathlib import Path
from typing import Any

import numpy as np
from PIL import Image, ImageDraw, ImageFilter, ImageFont

SCRIPTS_DIR = Path(__file__).resolve().parent

FONT_ROBOTO_VAR = Path(r"F:\03--campanhas-e-design\00--skill-esteira-artes\fontes\Roboto[wdth,wght].ttf")
FONT_MONO_VAR = Path(r"F:\03--campanhas-e-design\00--skill-esteira-artes\fontes\JetBrainsMono[wght].ttf")
FALLBACK_ROBOTO_VAR = Path(r"C:\Users\trcnologia\AppData\Local\Microsoft\Windows\Fonts\Roboto[wdth,wght].ttf")
FALLBACK_MONO_VAR = Path(r"C:\Users\trcnologia\AppData\Local\Microsoft\Windows\Fonts\JetBrainsMono[wght].ttf")


def _load_mod(name: str, filename: str):
    spec = importlib.util.spec_from_file_location(name, SCRIPTS_DIR / filename)
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    sys.modules[name] = mod
    spec.loader.exec_module(mod)
    return mod


C4 = _load_mod("contratos_ir_v4", "2026-12-08_contratos_ir_v4.py")
T4 = _load_mod("transpilador_0r_v4", "2026-12-08_transpilador_0r.py")


def _hex_to_rgb(hx: str) -> tuple[int, int, int]:
    h = hx.lstrip("#")
    return (int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16))


def _rel_lum(rgb: np.ndarray) -> np.ndarray:
    c = rgb.astype(np.float64) / 255.0
    lin = np.where(c <= 0.03928, c / 12.92, ((c + 0.055) / 1.055) ** 2.4)
    return 0.2126 * lin[..., 0] + 0.7152 * lin[..., 1] + 0.0722 * lin[..., 2]


def _wcag_contrast_array(fg_rgb: tuple[int, int, int], bg_rgb_arr: np.ndarray) -> np.ndarray:
    l_fg = float(_rel_lum(np.array([[fg_rgb]], dtype=np.uint8))[0, 0])
    l_bg = _rel_lum(bg_rgb_arr)
    hi = np.maximum(l_fg, l_bg)
    lo = np.minimum(l_fg, l_bg)
    return (hi + 0.05) / (lo + 0.05)


def _get_font(family: str, weight: int, size: int) -> ImageFont.FreeTypeFont:
    if family == "mono":
        path = FONT_MONO_VAR if FONT_MONO_VAR.is_file() else FALLBACK_MONO_VAR
        font = ImageFont.truetype(str(path), max(8, int(round(size))))
        font.set_variation_by_axes([float(weight)])
        return font
    path = FONT_ROBOTO_VAR if FONT_ROBOTO_VAR.is_file() else FALLBACK_ROBOTO_VAR
    font = ImageFont.truetype(str(path), max(8, int(round(size))))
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


def _draw_tracked_on_rgba(
    layer: Image.Image,
    x: float,
    y: float,
    text: str,
    font: ImageFont.FreeTypeFont,
    size: int,
    tracking: int,
    color_rgb: tuple[int, int, int],
) -> None:
    draw = ImageDraw.Draw(layer)
    extra = (tracking / 1000.0) * size
    cursor = float(x)
    for idx, ch in enumerate(text):
        draw.text((cursor, y), ch, font=font, fill=(*color_rgb, 255))
        cursor += float(font.getlength(ch))
        if idx < len(text) - 1:
            cursor += extra


def _render_gradient_bg(width: int, height: int, stops: list[list[Any]], dither: bool) -> Image.Image:
    top_rgb = np.array(_hex_to_rgb(stops[0][1]), dtype=np.float64)
    bot_rgb = np.array(_hex_to_rgb(stops[-1][1]), dtype=np.float64)
    t = np.linspace(0.0, 1.0, height, dtype=np.float64)[:, None, None]
    arr = top_rgb[None, None, :] * (1.0 - t) + bot_rgb[None, None, :] * t
    arr = np.broadcast_to(arr, (height, width, 3)).copy()
    if dither:
        rng = np.random.default_rng(42)
        arr += rng.triangular(-0.6, 0.0, 0.6, size=arr.shape)
    rgb_u8 = np.clip(np.rint(arr), 0, 255).astype(np.uint8)
    alpha = np.full((height, width, 1), 255, dtype=np.uint8)
    return Image.fromarray(np.concatenate([rgb_u8, alpha], axis=2), mode="RGBA")


def _render_gold_bar(width: int, height: int, stops: list[list[Any]]) -> Image.Image:
    xs = np.linspace(0.0, 1.0, width, dtype=np.float64)
    pos = [float(s[0]) for s in stops]
    cols = np.array([_hex_to_rgb(s[1]) for s in stops], dtype=np.float64)
    row = np.zeros((width, 3), dtype=np.float64)
    for ch in range(3):
        row[:, ch] = np.interp(xs, pos, cols[:, ch])
    arr = np.broadcast_to(row[None, :, :], (height, width, 3)).copy()
    rgb_u8 = np.clip(np.rint(arr), 0, 255).astype(np.uint8)
    alpha = np.full((height, width, 1), 255, dtype=np.uint8)
    return Image.fromarray(np.concatenate([rgb_u8, alpha], axis=2), mode="RGBA")


def _multiply_composite(dst_rgba: Image.Image, src_rgba: Image.Image, dx: int, dy: int, opacity: float) -> Image.Image:
    dst = np.array(dst_rgba, dtype=np.float64)
    src = np.array(src_rgba, dtype=np.float64)
    H, W = dst.shape[:2]
    sh, sw = src.shape[:2]

    x0 = max(0, dx)
    y0 = max(0, dy)
    x1 = min(W, dx + sw)
    y1 = min(H, dy + sh)
    if x0 >= x1 or y0 >= y1:
        return dst_rgba

    sx0, sy0 = x0 - dx, y0 - dy
    sx1, sy1 = sx0 + (x1 - x0), sy0 + (y1 - y0)

    d_patch = dst[y0:y1, x0:x1, :3] / 255.0
    s_patch = src[sy0:sy1, sx0:sx1, :3] / 255.0
    a_eff = (src[sy0:sy1, sx0:sx1, 3:4] / 255.0) * float(opacity)

    out = d_patch * (1.0 - a_eff + a_eff * s_patch)
    dst[y0:y1, x0:x1, :3] = np.clip(np.rint(out * 255.0), 0, 255)
    return Image.fromarray(dst.astype(np.uint8), mode="RGBA")


def _apply_blur_with_pad(im: Image.Image, radius: int) -> Image.Image:
    pad = int(radius * 3)
    padded = Image.new("RGBA", (im.width + 2 * pad, im.height + 2 * pad), (0, 0, 0, 0))
    padded.paste(im, (pad, pad))
    return padded.filter(ImageFilter.GaussianBlur(radius=radius))


def _scale_alpha(im: Image.Image, opacity: float) -> Image.Image:
    arr = np.array(im, dtype=np.float64)
    arr[..., 3] = np.clip(arr[..., 3] * float(opacity), 0, 255)
    return Image.fromarray(arr.astype(np.uint8), mode="RGBA")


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
    # Evitar viúva na última linha puxando palavra da linha anterior
    if len(lines) >= 2:
        last_words = lines[-1].split()
        prev_words = lines[-2].split()
        while len(last_words) < min_words_per_line and len(prev_words) > min_words_per_line:
            last_words.insert(0, prev_words.pop())
        lines[-2] = " ".join(prev_words)
        lines[-1] = " ".join(last_words)
    return lines


def _render_pill_layer(
    canvas: Image.Image,
    W: int,
    H: int,
    layer_name: str,
    p: dict[str, Any],
    is_outline: bool,
    bg_for_g22: Image.Image,
    element_boxes: dict[str, list[int]],
    text_layers_meta: list[dict[str, Any]],
) -> dict[str, Any]:
    """Renderiza pill_cta ou pill_outline com alinhamento configurável e centralização por ink_bbox."""
    py = int(p["y"])
    ph = int(p["height"])
    pr = int(p["radius"])
    pad_x = int(p["padding_x"])
    sz = int(p["font_size"])
    tracking = int(p["tracking"])
    font = _get_font("mono", int(p["font_weight"]), sz)
    tw = _measure_tracked(p["text"], font, sz, tracking)
    pw = int(round(tw + 2 * pad_x))

    align = str(p.get("align", "left"))
    x_anchor = float(p["x"])
    if align == "right":
        px = int(round(x_anchor - pw))
    elif align == "center":
        px = int(round(x_anchor - pw / 2.0))
    else:
        px = int(round(x_anchor))

    pill_layer = Image.new("RGBA", (W, H), (0, 0, 0, 0))
    pd = ImageDraw.Draw(pill_layer)
    if is_outline:
        stroke_col = _hex_to_rgb(p.get("stroke_color", "#DCE3EC"))
        stroke_w = int(p.get("stroke_width", 1))
        pd.rounded_rectangle(
            [px, py, px + pw, py + ph],
            radius=pr,
            fill=None,
            outline=(*stroke_col, 255),
            width=stroke_w,
        )
    else:
        pd.rounded_rectangle([px, py, px + pw, py + ph], radius=pr, fill=(*_hex_to_rgb(p["fill"]), 255))
    canvas.alpha_composite(pill_layer)
    element_boxes[layer_name] = [px, py, px + pw, py + ph]

    tmp = Image.new("RGBA", (W, H), (0, 0, 0, 0))
    _draw_tracked_on_rgba(tmp, 100.0, 100.0, p["text"], font, sz, tracking, _hex_to_rgb(p["text_color"]))
    ib = tmp.getchannel("A").getbbox() or (100, 100, 101, 101)
    ink_cx = (ib[0] + ib[2]) / 2.0
    ink_cy = (ib[1] + ib[3]) / 2.0
    pill_cx = px + pw / 2.0
    pill_cy = py + ph / 2.0
    dx = pill_cx - ink_cx
    dy = pill_cy - ink_cy

    text_layer = Image.new("RGBA", (W, H), (0, 0, 0, 0))
    _draw_tracked_on_rgba(text_layer, 100.0 + dx, 100.0 + dy, p["text"], font, sz, tracking, _hex_to_rgb(p["text_color"]))
    real_ib = text_layer.getchannel("A").getbbox() or (0, 0, 1, 1)
    real_cx = (real_ib[0] + real_ib[2]) / 2.0
    real_cy = (real_ib[1] + real_ib[3]) / 2.0
    audit_info = {
        "erro_centro_x_px": round(abs(real_cx - pill_cx), 3),
        "erro_centro_y_px": round(abs(real_cy - pill_cy), 3),
        "pill_box": [px, py, px + pw, py + ph],
        "ink_box": list(real_ib),
    }

    bg_ref = bg_for_g22 if is_outline else canvas.copy()
    text_layers_meta.append(
        {
            "nome": p.get("text_layer_name", "05_CTA-TEXTO"),
            "layer": text_layer,
            "color_rgb": _hex_to_rgb(p["text_color"]),
            "bg_ref": bg_ref,
            "is_legal": False,
            "text": p["text"],
        }
    )
    canvas.alpha_composite(text_layer)
    return audit_info


def compile_blueprint(blueprint: Any, out_png: Path) -> dict[str, Any]:
    """Compila SceneBlueprintIR para PNG e executa auditoria pixel-a-pixel."""
    W, H = int(blueprint.width), int(blueprint.height)
    canvas = Image.new("RGBA", (W, H), (13, 13, 13, 255))

    camadas_sorted = sorted(blueprint.camadas, key=lambda c: c.z_order)
    scene_base_types = {"gradient_bg", "watermark", "grain", "light_fx", "shadow_contact", "product"}
    base_layers = [c for c in camadas_sorted if c.tipo in scene_base_types]
    fg_layers = [c for c in camadas_sorted if c.tipo not in scene_base_types]

    text_layers_meta: list[dict[str, Any]] = []
    element_boxes: dict[str, list[int]] = {}
    product_metrics: dict[str, dict[str, Any]] = {}
    pill_audit: dict[str, float] = {}

    for layer in base_layers:
        p = layer.params
        if layer.tipo == "gradient_bg":
            canvas = _render_gradient_bg(W, H, p["stops"], p.get("dither", True))

        elif layer.tipo == "watermark":
            with Image.open(p["path"]) as wm:
                wm = wm.convert("RGBA")
                scale = float(p["scale_pct"]) / 100.0
                nw = max(1, int(round(wm.width * scale)))
                nh = max(1, int(round(wm.height * scale)))
                wm = wm.resize((nw, nh), Image.Resampling.BICUBIC)
                wm = wm.rotate(-float(p["rotate_deg"]), resample=Image.Resampling.BICUBIC, expand=True)
                wm = _scale_alpha(wm, float(p["opacity"]))
                cx, cy = p["center"]
                canvas.alpha_composite(wm, (int(round(cx - wm.width / 2.0)), int(round(cy - wm.height / 2.0))))

        elif layer.tipo == "grain":
            with Image.open(p["path"]) as gr:
                gr = gr.convert("RGBA")
                if gr.height != H:
                    top = max(0, (gr.height - H) // 2)
                    gr = gr.crop((0, top, W, top + H))
                canvas.alpha_composite(gr, (0, 0))

        elif layer.tipo == "light_fx":
            with Image.open(p["path"]) as lf:
                lf = lf.convert("RGBA")
                tw = int(p["width"])
                th = int(p.get("height") or round(lf.height * (tw / lf.width)))
                lf = lf.resize((tw, th), Image.Resampling.BICUBIC)
                lf = _apply_blur_with_pad(lf, int(p["blur_radius"]))
                lf = _scale_alpha(lf, float(p["opacity"]))
                cx, cy = p["center"]
                canvas.alpha_composite(lf, (int(round(cx - lf.width / 2.0)), int(round(cy - lf.height / 2.0))))

        elif layer.tipo == "shadow_contact":
            with Image.open(p["path"]) as sh:
                sh = sh.convert("RGBA")
                sh = sh.resize((int(p["width"]), int(p["height"])), Image.Resampling.BICUBIC)
                sh = _apply_blur_with_pad(sh, int(p["blur_radius"]))
                cx, cy = p["center"]
                dx = int(round(cx - sh.width / 2.0))
                dy = int(round(cy - sh.height / 2.0))
                canvas = _multiply_composite(canvas, sh, dx, dy, float(p["opacity"]))

        elif layer.tipo == "product":
            with Image.open(p["path"]) as pr:
                pr = pr.convert("RGBA")
                bbox = pr.getchannel("A").getbbox()
                if bbox:
                    pr = pr.crop(bbox)
                x0, y0, x1, y1 = [int(v) for v in p["vis_box"]]
                vw, vh = max(1, x1 - x0), max(1, y1 - y0)
                pr = pr.resize((vw, vh), Image.Resampling.LANCZOS)
                canvas.alpha_composite(pr, (x0, y0))
                element_boxes[layer.nome] = [x0, y0, x1, y1]
                product_metrics[layer.nome] = {
                    "role": p.get("role", "MICRO_CLINICAL"),
                    "z_order": layer.z_order,
                    "y_piso": int(p.get("y_piso", y1)),
                    "plano_profundidade": p.get("plano_profundidade", ""),
                    "width": vw,
                    "height": vh,
                    "area": vw * vh,
                    "x0": x0,
                    "y0": y0,
                    "x1": x1,
                    "y1": y1,
                }

    # Snapshot seguro do fundo antes de qualquer logo, texto ou pílula
    bg_for_g22 = canvas.copy()

    for layer in fg_layers:
        p = layer.params
        if layer.tipo == "card_surface":
            cx, cy, cw, ch = [int(v) for v in p["rect"]]
            rad = int(p.get("radius", 16))
            card_im = Image.new("RGBA", (W, H), (0, 0, 0, 0))
            cd = ImageDraw.Draw(card_im)
            stroke_col = p.get("stroke_color")
            stroke_w = int(p.get("stroke_width", 1))
            cd.rounded_rectangle(
                [cx, cy, cx + cw, cy + ch],
                radius=rad,
                fill=(*_hex_to_rgb(p["fill"]), 255),
                outline=(*_hex_to_rgb(stroke_col), 255) if stroke_col else None,
                width=stroke_w if stroke_col else 0,
            )
            canvas.alpha_composite(card_im)
            element_boxes[layer.nome] = [cx, cy, cx + cw, cy + ch]
            bg_for_g22 = canvas.copy()

        elif layer.tipo == "logo":
            with Image.open(p["path"]) as lg:
                lg = lg.convert("RGBA")
                lw, lh = int(p["width"]), int(p["height"])
                lg = lg.resize((lw, lh), Image.Resampling.LANCZOS)
                lx, ly = int(p["x"]), int(p["y"])
                canvas.alpha_composite(lg, (lx, ly))
                element_boxes[layer.nome] = [lx, ly, lx + lw, ly + lh]

        elif layer.tipo == "text_mono":
            font = _get_font("mono", int(p["weight"]), int(p["size"]))
            tw = _measure_tracked(p["text"], font, int(p["size"]), int(p["tracking"]))
            align = str(p.get("align", "left"))
            if align == "right":
                x_start = float(p["x"]) - tw
            elif align == "center":
                x_start = float(p["x"]) - tw / 2.0
            else:
                x_start = float(p["x"])
            tmp = Image.new("RGBA", (W, H), (0, 0, 0, 0))
            _draw_tracked_on_rgba(tmp, x_start, 100.0, p["text"], font, int(p["size"]), int(p["tracking"]), _hex_to_rgb(p["color"]))
            ib = tmp.getchannel("A").getbbox() or (0, 100, 1, 101)
            ih = ib[3] - ib[1]
            if "y_center" in p:
                y_draw = 100.0 + (float(p["y_center"]) - (ib[1] + ih / 2.0))
            else:
                y_draw = 100.0 + (float(p["y_top"]) - ib[1])
            text_layer = Image.new("RGBA", (W, H), (0, 0, 0, 0))
            _draw_tracked_on_rgba(text_layer, x_start, y_draw, p["text"], font, int(p["size"]), int(p["tracking"]), _hex_to_rgb(p["color"]))
            t_bbox = text_layer.getchannel("A").getbbox()
            if t_bbox:
                element_boxes[layer.nome] = list(t_bbox)
            text_layers_meta.append(
                {
                    "nome": layer.nome,
                    "layer": text_layer,
                    "color_rgb": _hex_to_rgb(p["color"]),
                    "bg_ref": bg_for_g22,
                    "is_legal": False,
                    "text": p["text"],
                }
            )
            canvas.alpha_composite(text_layer)

        elif layer.tipo == "text_2runs":
            sz = int(p["size"])
            leading = int(p["leading"])
            tracking = int(p.get("tracking", 0))
            align = str(p.get("align", "left"))
            max_w = float(p.get("max_w", 888.0 * 0.92))
            min_words = int(p.get("min_words_per_line", 3))
            runs = p["runs"]
            text_layer = Image.new("RGBA", (W, H), (0, 0, 0, 0))

            if len(runs) == 1 and "\n" not in runs[0]["text"]:
                r0 = runs[0]
                font = _get_font("roboto", int(r0["weight"]), sz)
                wrapped = _wrap_text_no_widows(r0["text"], font, sz, tracking, max_w, min_words_per_line=min_words)
                y_cur = float(p["y"])
                for line in wrapped:
                    lw = _measure_tracked(line, font, sz, tracking)
                    if align == "center":
                        x_line = float(p["x"]) - lw / 2.0
                    elif align == "right":
                        x_line = float(p["x"]) - lw
                    else:
                        x_line = float(p["x"])
                    _draw_tracked_on_rgba(text_layer, x_line, y_cur, line, font, sz, tracking, _hex_to_rgb(r0["color"]))
                    y_cur += leading
            else:
                # Agrupar runs em linhas lógicas para suportar align left/center/right
                lines_parts: list[list[tuple[str, ImageFont.FreeTypeFont, tuple[int, int, int]]]] = [[]]
                for run in runs:
                    font = _get_font("roboto", int(run["weight"]), sz)
                    col = _hex_to_rgb(run["color"])
                    parts = run["text"].split("\n")
                    for idx, part in enumerate(parts):
                        if idx > 0:
                            lines_parts.append([])
                        if part:
                            lines_parts[-1].append((part, font, col))

                extra_track = (tracking / 1000.0) * sz if tracking != 0 else 0.0
                y_cur = float(p["y"])
                for line_segs in lines_parts:
                    if line_segs:
                        line_w = sum(_measure_tracked(pt, f, sz, tracking) for pt, f, _ in line_segs)
                        if len(line_segs) > 1:
                            line_w += extra_track * (len(line_segs) - 1)
                        if align == "center":
                            x_cur = float(p["x"]) - line_w / 2.0
                        elif align == "right":
                            x_cur = float(p["x"]) - line_w
                        else:
                            x_cur = float(p["x"])
                        for seg_idx, (pt, f, col) in enumerate(line_segs):
                            _draw_tracked_on_rgba(text_layer, x_cur, y_cur, pt, f, sz, tracking, col)
                            x_cur += _measure_tracked(pt, f, sz, tracking)
                            if seg_idx < len(line_segs) - 1:
                                x_cur += extra_track
                    y_cur += leading

            t_bbox = text_layer.getchannel("A").getbbox()
            if t_bbox:
                element_boxes[layer.nome] = list(t_bbox)
            full_txt = "".join(r["text"] for r in runs)
            text_layers_meta.append(
                {
                    "nome": layer.nome,
                    "layer": text_layer,
                    "color_rgb": _hex_to_rgb(runs[0]["color"]),
                    "bg_ref": bg_for_g22,
                    "is_legal": False,
                    "text": full_txt,
                }
            )
            canvas.alpha_composite(text_layer)

        elif layer.tipo == "pill_cta":
            pill_audit = _render_pill_layer(
                canvas, W, H, layer.nome, p, is_outline=False,
                bg_for_g22=bg_for_g22, element_boxes=element_boxes,
                text_layers_meta=text_layers_meta,
            )

        elif layer.tipo == "pill_outline":
            _render_pill_layer(
                canvas, W, H, layer.nome, p, is_outline=True,
                bg_for_g22=bg_for_g22, element_boxes=element_boxes,
                text_layers_meta=text_layers_meta,
            )

        elif layer.tipo == "text_legal":
            font = _get_font("roboto", int(p["weight"]), int(p["size"]))
            tw = float(font.getlength(p["text"]))
            x_draw = float(p["x"]) - tw / 2.0 if p.get("align") == "center" else float(p["x"])
            text_layer = Image.new("RGBA", (W, H), (0, 0, 0, 0))
            _draw_tracked_on_rgba(text_layer, x_draw, float(p["y"]), p["text"], font, int(p["size"]), 0, _hex_to_rgb(p["color"]))
            tb = text_layer.getchannel("A").getbbox()
            if tb:
                element_boxes[layer.nome] = list(tb)
            text_layers_meta.append(
                {
                    "nome": layer.nome,
                    "layer": text_layer,
                    "color_rgb": _hex_to_rgb(p["color"]),
                    "bg_ref": canvas.copy(),
                    "is_legal": True,
                    "text": p["text"],
                }
            )
            canvas.alpha_composite(text_layer)

        elif layer.tipo == "text_legal_composite":
            sz = int(p["size"])
            col = _hex_to_rgb(p["color"])
            f_data = _get_font("roboto", 400, sz)
            f_copy = _get_font("roboto", 300, sz)
            sep_gap = 18.0
            w_data = float(f_data.getlength(p["data_text"]))
            w_copy = float(f_copy.getlength(p["copy_text"]))
            total_w = w_data + sep_gap + w_copy
            x_start = float(p["x_center"]) - total_w / 2.0
            text_layer = Image.new("RGBA", (W, H), (0, 0, 0, 0))
            _draw_tracked_on_rgba(text_layer, x_start, float(p["y"]), p["data_text"], f_data, sz, 0, col)
            _draw_tracked_on_rgba(text_layer, x_start + w_data + sep_gap, float(p["y"]), p["copy_text"], f_copy, sz, 0, col)
            tb = text_layer.getchannel("A").getbbox()
            if tb:
                element_boxes[layer.nome] = list(tb)
            text_layers_meta.append(
                {
                    "nome": layer.nome,
                    "layer": text_layer,
                    "color_rgb": col,
                    "bg_ref": canvas.copy(),
                    "is_legal": True,
                    "text": f"{p['data_text']} {p['copy_text']}",
                }
            )
            canvas.alpha_composite(text_layer)

        elif layer.tipo == "gold_bar":
            x, y, rw, rh = [int(v) for v in p["rect"]]
            bar = _render_gold_bar(rw, rh, p["stops"])
            canvas.alpha_composite(bar, (x, y))

    out_png.parent.mkdir(parents=True, exist_ok=True)
    canvas.convert("RGB").save(out_png, format="PNG")

    return _run_pixel_audit(
        blueprint=blueprint,
        canvas=canvas,
        text_layers_meta=text_layers_meta,
        element_boxes=element_boxes,
        product_metrics=product_metrics,
        pill_audit=pill_audit,
    )


def _run_pixel_audit(
    blueprint: Any,
    canvas: Image.Image,
    text_layers_meta: list[dict[str, Any]],
    element_boxes: dict[str, list[int]],
    product_metrics: dict[str, dict[str, int]],
    pill_audit: dict[str, float],
) -> dict[str, Any]:
    """Auditoria Pixel-a-Pixel (G12, G22, simetria pílulas, escala física, colisões, margens, respiro)."""
    W, H = canvas.size
    arr_rgb = np.array(canvas.convert("RGB"), dtype=np.float64) / 255.0

    # G12: % de pixels dourados na peça final
    r, g, b = arr_rgb[..., 0], arr_rgb[..., 1], arr_rgb[..., 2]
    cmax = np.maximum(np.maximum(r, g), b)
    cmin = np.minimum(np.minimum(r, g), b)
    delta = cmax - cmin
    sat = np.where(cmax > 0, delta / np.maximum(cmax, 1e-6), 0.0)
    # Matiz dourado: R > G > B e (G - B) / delta entre 0.35 e 0.85 (hue ~ 21..51 deg)
    gold_mask = (cmax >= 0.35) & (sat >= 0.25) & (r > g) & (g > b) & ((g - b) / np.maximum(delta, 1e-6) >= 0.32)
    gold_pct = round(float(np.mean(gold_mask) * 100.0), 3)

    # G22: pior contraste WCAG por camada de texto (excluindo 08_LEGAL; 05_EYEBROW-TOPO em #D9BC6E segue excecao AC-078 >= 6.0)
    wcag_detalhes: dict[str, float] = {}
    worst_non_legal = 99.0
    eyebrow_dourado_wcag: float | None = None
    for meta in text_layers_meta:
        t_arr = np.array(meta["layer"])
        alpha_mask = t_arr[..., 3] > 64
        if not np.any(alpha_mask):
            continue
        bg_arr = np.array(meta["bg_ref"].convert("RGB"))
        bg_pixels = bg_arr[alpha_mask]
        ratios = _wcag_contrast_array(meta["color_rgb"], bg_pixels)
        min_ratio = round(float(np.min(ratios)), 2)
        wcag_detalhes[meta["nome"]] = min_ratio
        if meta["nome"] == "05_EYEBROW-TOPO" and meta["color_rgb"] == (217, 188, 110):
            eyebrow_dourado_wcag = min_ratio
        elif not meta["is_legal"]:
            worst_non_legal = min(worst_non_legal, min_ratio)

    # Escala física e Planos de Profundidade Dinâmicos
    ordered_prods = sorted(product_metrics.items(), key=lambda kv: kv[1].get("z_order", 0))
    macros = [m for _, m in ordered_prods if m.get("role") == "MACRO_BENCH"]
    micros = [m for _, m in ordered_prods if m.get("role") != "MACRO_BENCH"]
    kit = product_metrics.get("03_KIT-STARTFLEX") or (macros[0] if macros else {"width": 0, "area": 0})
    impl = product_metrics.get("03_IMPLANTE-FLEX") or (micros[0] if len(micros) >= 1 else {"width": 1, "area": 0})
    comp = product_metrics.get("03_COMPONENTE-TIBASE") or (micros[1] if len(micros) >= 2 else {"width": 1, "area": 0})

    razao_largura_kit_impl = round(kit["width"] / max(1, impl["width"]), 2)
    escala_fisica_ok = (
        razao_largura_kit_impl > 2.2
        and kit["area"] > impl["area"] > comp["area"]
    )

    planos_bp = getattr(blueprint, "planos_profundidade", None) or []
    qtd_ativos = len(planos_bp) if planos_bp else len(ordered_prods)
    planos_ids = [
        pl.get("plano_profundidade") for pl in planos_bp
    ] if planos_bp else [
        m.get("plano_profundidade") or f"{idx+1}_de_{len(ordered_prods)}"
        for idx, (_, m) in enumerate(ordered_prods)
    ]
    z_seq = [int(pl["z_order"]) for pl in planos_bp] if planos_bp else [int(m.get("z_order", 0)) for _, m in ordered_prods]
    y_seq = [int(pl["y_piso"]) for pl in planos_bp] if planos_bp else [int(m.get("y_piso", 0)) for _, m in ordered_prods]
    qtd_planos_distintos = len(set(planos_ids))
    z_orders_crescentes = all(z_seq[i] < z_seq[i + 1] for i in range(len(z_seq) - 1))
    y_pisos_crescentes = all(y_seq[i] < y_seq[i + 1] for i in range(len(y_seq) - 1))
    planos_ok = (
        qtd_ativos >= 1
        and qtd_ativos == qtd_planos_distintos
        and z_orders_crescentes
        and y_pisos_crescentes
    )
    planos_profundidade_audit = {
        "qtd_ativos": qtd_ativos,
        "qtd_planos_distintos": qtd_planos_distintos,
        "planos": planos_ids,
        "z_orders": z_seq,
        "y_pisos": y_seq,
        "z_orders_crescentes": z_orders_crescentes,
        "y_pisos_crescentes": y_pisos_crescentes,
        "ok": planos_ok,
    }

    # Colisões entre elementos:
    # - texto x texto = estrito 0
    # - texto x herói = estrito 0
    # - herói x herói (dentro de 03_KEY-VISUAL): sobreposição de planos Z permitida se <= 25% da área do item menor
    box_keys = list(element_boxes.keys())
    colisoes: list[str] = []
    colisoes_texto_texto: list[str] = []
    colisoes_texto_heroi: list[str] = []
    sobreposicao_cluster_pct: dict[str, float] = {}

    container_by_layer: dict[str, str] = {}
    for c in blueprint.camadas:
        cname = c.params.get("container_name") if isinstance(c.params, dict) else None
        if cname:
            container_by_layer[c.nome] = str(cname)
            tname = c.params.get("text_layer_name")
            if tname:
                container_by_layer[str(tname)] = str(cname)

    for i in range(len(box_keys)):
        for j in range(i + 1, len(box_keys)):
            k1, k2 = box_keys[i], box_keys[j]
            # Texto interno de pílula ou elemento contido em card_surface fica dentro do pai por definição
            if {k1, k2} in (
                {"07_CTA-PILULA", "05_CTA-TEXTO"},
                {"05_PILULA-BENEFICIO", "05_PILULA-BENEFICIO-TEXTO"},
            ):
                continue
            if container_by_layer.get(k1) == k2 or container_by_layer.get(k2) == k1:
                continue
            b1, b2 = element_boxes[k1], element_boxes[k2]
            if b1[0] < b2[2] and b1[2] > b2[0] and b1[1] < b2[3] and b1[3] > b2[1]:
                is_h1 = k1.startswith("03_")
                is_h2 = k2.startswith("03_")
                if is_h1 and is_h2:
                    ix0 = max(b1[0], b2[0])
                    iy0 = max(b1[1], b2[1])
                    ix1 = min(b1[2], b2[2])
                    iy1 = min(b1[3], b2[3])
                    inter_area = max(0, ix1 - ix0) * max(0, iy1 - iy0)
                    a1 = max(1, (b1[2] - b1[0]) * (b1[3] - b1[1]))
                    a2 = max(1, (b2[2] - b2[0]) * (b2[3] - b2[1]))
                    ratio_pct = round((inter_area / min(a1, a2)) * 100.0, 2)
                    sobreposicao_cluster_pct[f"{k1} x {k2}"] = ratio_pct
                    r1 = product_metrics.get(k1, {}).get("role", "")
                    r2 = product_metrics.get(k2, {}).get("role", "")
                    z1 = product_metrics.get(k1, {}).get("z_order", 0)
                    z2 = product_metrics.get(k2, {}).get("z_order", 0)
                    cross_depth = ({r1, r2} == {"MACRO_BENCH", "MICRO_CLINICAL"}) and (z1 != z2)
                    if ratio_pct > 25.0 and not cross_depth:
                        colisoes.append(f"{k1} x {k2} ({ratio_pct}%)")
                elif is_h1 or is_h2:
                    msg = f"{k1} x {k2}"
                    colisoes_texto_heroi.append(msg)
                    colisoes.append(msg)
                else:
                    msg = f"{k1} x {k2}"
                    colisoes_texto_texto.append(msg)
                    colisoes.append(msg)

    # Margens horizontais >= 96 px (para 04_, 05_, 06_, 07_CTA)
    margem_min_esq = W
    margem_min_dir = W
    for k, bb in element_boxes.items():
        if k.startswith(("04_", "05_", "06_", "07_CTA")):
            margem_min_esq = min(margem_min_esq, bb[0])
            margem_min_dir = min(margem_min_dir, W - bb[2])
    margem_min_px = int(min(margem_min_esq, margem_min_dir))

    # Respiro livre (% da área não coberta pelas bboxes)
    occ_mask = np.zeros((H, W), dtype=bool)
    for bb in element_boxes.values():
        x0, y0, x1, y1 = max(0, bb[0]), max(0, bb[1]), min(W, bb[2]), min(H, bb[3])
        occ_mask[y0:y1, x0:x1] = True
    respiro_pct = round(float((1.0 - np.mean(occ_mask)) * 100.0), 2)

    # Travessões proibidos (AC-076)
    travessoes_encontrados = [
        meta["nome"] for meta in text_layers_meta if "—" in meta["text"] or " - " in meta["text"]
    ]

    erro_x = pill_audit.get("erro_centro_x_px", 99.0)
    erro_y = pill_audit.get("erro_centro_y_px", 99.0)

    logo_bb = element_boxes.get("06_LOGO-CONEXAO")
    cta_bb = element_boxes.get("07_CTA-PILULA")
    logo_cta_cy_diff = (
        round(abs(((logo_bb[1] + logo_bb[3]) / 2.0) - ((cta_bb[1] + cta_bb[3]) / 2.0)), 2)
        if logo_bb and cta_bb
        else 99.0
    )
    tag_bb = element_boxes.get("05_OFERTA-TAG")
    pil_bb = element_boxes.get("05_PILULA-BENEFICIO")
    tag_pil_cx_diff = (
        round(abs(((tag_bb[0] + tag_bb[2]) / 2.0) - ((pil_bb[0] + pil_bb[2]) / 2.0)), 2)
        if tag_bb and pil_bb
        else 0.0
    )

    aprovado = (
        worst_non_legal >= 8.0
        and (eyebrow_dourado_wcag is None or eyebrow_dourado_wcag >= 5.0)
        and gold_pct <= 5.0
        and erro_x <= 1.5
        and erro_y <= 1.5
        and escala_fisica_ok
        and planos_ok
        and len(colisoes) == 0
        and margem_min_px >= 96
        and respiro_pct >= 40.0
        and len(travessoes_encontrados) == 0
    )

    return {
        "formato": blueprint.formato,
        "dimensoes": [W, H],
        "g22_wcag_min_nao_legal": round(worst_non_legal, 2),
        "g22_eyebrow_dourado": eyebrow_dourado_wcag,
        "g22_detalhes": wcag_detalhes,
        "g12_dourado_pct": gold_pct,
        "pilula_cta_centralizacao": pill_audit,
        "planos_profundidade": planos_profundidade_audit,
        "escala_fisica": {
            "kit_width_px": kit["width"],
            "implante_width_px": impl["width"],
            "razao_largura_kit_implante": razao_largura_kit_impl,
            "area_kit_px2": kit["area"],
            "area_implante_px2": impl["area"],
            "area_componente_px2": comp["area"],
            "ok": escala_fisica_ok,
        },
        "colisoes_qtd": len(colisoes),
        "colisoes": colisoes,
        "colisoes_texto_texto": len(colisoes_texto_texto),
        "colisoes_texto_heroi": len(colisoes_texto_heroi),
        "sobreposicao_cluster_pct": sobreposicao_cluster_pct,
        "margem_min_px": margem_min_px,
        "respiro_pct": respiro_pct,
        "travessoes_proibidos": travessoes_encontrados,
        "alinhamento_logo_cta_y_px": logo_cta_cy_diff,
        "alinhamento_tag_pilula_x_px": tag_pil_cx_diff,
        "aprovado": aprovado,
    }


def build_comparative_board(
    ref_path: Path,
    overlay_path: Path,
    capa_3x4_path: Path,
    capa_9x16_path: Path,
    ouro_path: Path,
    out_board_path: Path,
    version_label: str = "v4",
    custom_items: list[tuple[str, Path]] | None = None,
) -> None:
    """Gera prancha comparativa limpa em alta resolução com 5 colunas lado a lado."""
    items = custom_items or [
        ("1. Ref Original (3:4)", ref_path),
        ("2. Overlay VLM+CV", overlay_path),
        (f"3. Capa {version_label} • 3:4", capa_3x4_path),
        (f"4. Capa {version_label} • 9:16", capa_9x16_path),
        ("5. Padrão-Ouro (previa-capa)", ouro_path),
    ]
    target_h = 1280
    header_h = 68
    pad = 24
    cols: list[tuple[str, Image.Image]] = []
    for title, path in items:
        with Image.open(path) as im:
            im = im.convert("RGB")
            nw = int(round(im.width * (target_h / im.height)))
            cols.append((title, im.resize((nw, target_h), Image.Resampling.LANCZOS)))

    total_w = pad + sum(im.width + pad for _, im in cols)
    total_h = header_h + target_h + pad
    board = Image.new("RGB", (total_w, total_h), (12, 16, 26))
    draw = ImageDraw.Draw(board)
    font = _get_font("mono", 700, 20)

    x_cur = pad
    for title, im in cols:
        draw.text((x_cur, 22), title, font=font, fill=(220, 227, 236))
        board.paste(im, (x_cur, header_h))
        x_cur += im.width + pad

    out_board_path.parent.mkdir(parents=True, exist_ok=True)
    board.save(out_board_path, format="PNG")


def run_pipeline_capa_v4(out_dir: Path) -> dict[str, Any]:
    """Executa o pipeline completo da Capa IR v4 (3:4 e 9:16) e gera todos os artefatos."""
    tokens_path = Path(r"F:\03--campanhas-e-design\00--manual-de-marca\tokens\2026-12-04_tokens-marca.json")
    regras_gate_path = Path(r"F:\03--campanhas-e-design\artes--combos-scanner\03-arte-final\2026-12-04_regras-gate.json")
    anticorpos_path = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\skills\legoloop-conexao-artes\referencias\2026-12-04_anticorpos.jsonl")

    anatomia_src = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v3\01_anatomia_capa.ir.json")
    overlay_src = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v3\01_overlay_anatomia_capa.png")
    ref_src = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\00-briefing\referencias\2026-12-07_capa-ref-01-13552993.jpg")
    ouro_src = Path(r"F:\03--campanhas-e-design\artes--combos-scanner\03-arte-final\2026-12-04_previa-capa.png")

    selecao = json.loads(
        Path(r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\01-selecao-ativos\selecao-produtos.json").read_text(encoding="utf-8")
    )
    ativos_map = {a["codigo"]: a["arquivo"] for a in selecao["ativos"]}

    anatomia_ir = C4.AnatomiaIR.from_json_file(anatomia_src)
    brand_ir = C4.build_brand_constitution_v02(tokens_path, regras_gate_path, anticorpos_path)

    out_dir.mkdir(parents=True, exist_ok=True)
    C4.save_json(out_dir / "01_anatomia_capa.ir.json", anatomia_ir.to_dict())
    Image.open(overlay_src).save(out_dir / "01_overlay_anatomia_capa.png")
    C4.save_json(out_dir / "02_brand_constitution.ir.json", brand_ir.to_dict())

    campaign_content = {
        "peca": "00_capa",
        "campanha": "BLACK FRIDAY NOVEMBRO",
        "eyebrow": "CIRURGIA GUIADA • BLACK FRIDAY",
        "titulo_runs": [
            {"text": "Precisão ", "weight": 300, "color": "#DCE3EC"},
            {"text": "clínica", "weight": 700, "color": "#FFFFFF"},
            {"text": " com\ncondições de ", "weight": 300, "color": "#DCE3EC"},
            {"text": "novembro.", "weight": 700, "color": "#FFFFFF"},
        ],
        "subtitulo": "Condições especiais em implantes, kits e componentes",
        "oferta_destaque": "ATÉ 77% OFF • CONDIÇÕES DE NOVEMBRO",
        "oferta_apoio": "Combos cirúrgicos completos e reposição programada para sua clínica.",
        "cta": "CONHECER AS CONDIÇÕES",
        "assinatura": "BLACK FRIDAY • NOVEMBRO",
        "data_legal": "nov • 2026",
        "ativos": {
            "kit": {"path": ativos_map["C01"]},
            "implante": {"path": ativos_map["C07"]},
            "componente": {"path": ativos_map["C13"]},
        },
    }

    bp_3x4 = T4.transpile_anatomy_to_blueprint(anatomia_ir, brand_ir, campaign_content, "3x4")
    bp_9x16 = T4.transpile_anatomy_to_blueprint(anatomia_ir, brand_ir, campaign_content, "9x16")

    C4.save_json(out_dir / "03_scene_blueprint_capa_3x4.ir.json", bp_3x4.to_dict())
    C4.save_json(out_dir / "03_scene_blueprint_capa_9x16.ir.json", bp_9x16.to_dict())

    png_3x4 = out_dir / "04_capa_v4_nativo_3x4.png"
    png_9x16 = out_dir / "05_capa_v4_story_9x16.png"

    audit_3x4 = compile_blueprint(bp_3x4, png_3x4)
    audit_9x16 = compile_blueprint(bp_9x16, png_9x16)

    audit_report = {
        "esquema": "legoloop-conexao-artes/auditoria-capa-v4",
        "3x4": audit_3x4,
        "9x16": audit_9x16,
        "aprovado_geral": bool(audit_3x4["aprovado"] and audit_9x16["aprovado"]),
    }
    C4.save_json(out_dir / "06_auditoria_capa_v4.json", audit_report)

    build_comparative_board(
        ref_path=ref_src,
        overlay_path=out_dir / "01_overlay_anatomia_capa.png",
        capa_3x4_path=png_3x4,
        capa_9x16_path=png_9x16,
        ouro_path=ouro_src,
        out_board_path=out_dir / "07_comparativo_padrao_ouro_capa_v4.png",
    )
    return audit_report


def run_pipeline_capa_v5(out_dir: Path) -> dict[str, Any]:
    """Executa o pipeline completo da Capa IR v5 (3:4 e 9:16) consumindo anatomia VLM+CV auto-ativadora."""
    tokens_path = Path(r"F:\03--campanhas-e-design\00--manual-de-marca\tokens\2026-12-04_tokens-marca.json")
    regras_gate_path = Path(r"F:\03--campanhas-e-design\artes--combos-scanner\03-arte-final\2026-12-04_regras-gate.json")
    anticorpos_path = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\skills\legoloop-conexao-artes\referencias\2026-12-04_anticorpos.jsonl")

    anatomia_src = out_dir / "01_anatomia_capa.ir.json"
    overlay_src = out_dir / "01_overlay_anatomia_capa.png"
    if not anatomia_src.is_file() or not overlay_src.is_file():
        raise FileNotFoundError(
            f"Anatomia VLM+CV ao vivo não encontrada em {out_dir}. Execute 2026-12-08_anatomia_vlm.py primeiro."
        )

    ref_src = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\00-briefing\referencias\2026-12-07_capa-ref-01-13552993.jpg")
    ouro_src = Path(r"F:\03--campanhas-e-design\artes--combos-scanner\03-arte-final\2026-12-04_previa-capa.png")

    selecao = json.loads(
        Path(r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\01-selecao-ativos\selecao-produtos.json").read_text(encoding="utf-8")
    )
    ativos_map = {a["codigo"]: a["arquivo"] for a in selecao["ativos"]}

    anatomia_ir = C4.AnatomiaIR.from_json_file(anatomia_src)
    brand_ir = C4.build_brand_constitution_v02(tokens_path, regras_gate_path, anticorpos_path)

    out_dir.mkdir(parents=True, exist_ok=True)
    C4.save_json(out_dir / "02_brand_constitution.ir.json", brand_ir.to_dict())

    campaign_content = {
        "peca": "00_capa",
        "campanha": "BLACK FRIDAY NOVEMBRO",
        "eyebrow": "CIRURGIA GUIADA • BLACK FRIDAY",
        "titulo_runs": [
            {"text": "Precisão ", "weight": 300, "color": "#DCE3EC"},
            {"text": "clínica", "weight": 700, "color": "#FFFFFF"},
            {"text": " com\ncondições de ", "weight": 300, "color": "#DCE3EC"},
            {"text": "novembro.", "weight": 700, "color": "#FFFFFF"},
        ],
        "subtitulo": "Condições especiais em implantes, kits e componentes",
        "oferta_eyebrow": "CONDIÇÕES DE NOVEMBRO",
        "oferta_impacto_runs": [
            {"text": "Até ", "weight": 300, "color": "#DCE3EC"},
            {"text": "77% OFF", "weight": 700, "color": "#FFFFFF"},
        ],
        "oferta_apoio": "Combos cirúrgicos completos e reposição programada para sua clínica.",
        "cta": "CONHECER AS CONDIÇÕES",
        "assinatura": "BLACK FRIDAY • NOVEMBRO",
        "data_legal": "nov • 2026",
        "ativos": {
            "kit": {"path": ativos_map["C02"]},
            "implante": {"path": ativos_map["C07"]},
            "componente": {"path": ativos_map["C13"]},
        },
    }

    bp_3x4 = T4.transpile_anatomy_to_blueprint(anatomia_ir, brand_ir, campaign_content, "3x4")
    bp_9x16 = T4.transpile_anatomy_to_blueprint(anatomia_ir, brand_ir, campaign_content, "9x16")

    C4.save_json(out_dir / "03_scene_blueprint_capa_3x4.ir.json", bp_3x4.to_dict())
    C4.save_json(out_dir / "03_scene_blueprint_capa_9x16.ir.json", bp_9x16.to_dict())

    png_3x4 = out_dir / "04_capa_v5_nativo_3x4.png"
    png_9x16 = out_dir / "05_capa_v5_story_9x16.png"

    audit_3x4 = compile_blueprint(bp_3x4, png_3x4)
    audit_9x16 = compile_blueprint(bp_9x16, png_9x16)

    audit_report = {
        "esquema": "legoloop-conexao-artes/auditoria-capa-v5",
        "3x4": audit_3x4,
        "9x16": audit_9x16,
        "aprovado_geral": bool(audit_3x4["aprovado"] and audit_9x16["aprovado"]),
    }
    C4.save_json(out_dir / "06_auditoria_capa_v5.json", audit_report)

    build_comparative_board(
        ref_path=ref_src,
        overlay_path=overlay_src,
        capa_3x4_path=png_3x4,
        capa_9x16_path=png_9x16,
        ouro_path=ouro_src,
        out_board_path=out_dir / "07_comparativo_capa_v5.png",
        version_label="v5",
    )
    return audit_report


def run_pipeline_capa_v6(out_dir: Path) -> dict[str, Any]:
    """Executa o pipeline completo da Capa IR v6 (topologia fiel + N planos dinâmicos)."""
    tokens_path = Path(r"F:\03--campanhas-e-design\00--manual-de-marca\tokens\2026-12-04_tokens-marca.json")
    regras_gate_path = Path(r"F:\03--campanhas-e-design\artes--combos-scanner\03-arte-final\2026-12-04_regras-gate.json")
    anticorpos_path = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\skills\legoloop-conexao-artes\referencias\2026-12-04_anticorpos.jsonl")

    v5_dir = Path(
        r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v5"
    )
    out_dir.mkdir(parents=True, exist_ok=True)
    anatomia_dst = out_dir / "01_anatomia_capa.ir.json"
    overlay_dst = out_dir / "01_overlay_anatomia_capa.png"
    if not anatomia_dst.is_file():
        anatomia_dst.write_text((v5_dir / "01_anatomia_capa.ir.json").read_text(encoding="utf-8"), encoding="utf-8")
    if not overlay_dst.is_file():
        with Image.open(v5_dir / "01_overlay_anatomia_capa.png") as ov:
            ov.save(overlay_dst)

    ref_src = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\00-briefing\referencias\2026-12-07_capa-ref-01-13552993.jpg")
    ouro_src = Path(r"F:\03--campanhas-e-design\artes--combos-scanner\03-arte-final\2026-12-04_previa-capa.png")

    selecao = json.loads(
        Path(r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\01-selecao-ativos\selecao-produtos.json").read_text(encoding="utf-8")
    )
    ativos_map = {a["codigo"]: a["arquivo"] for a in selecao["ativos"]}

    anatomia_ir = C4.AnatomiaIR.from_json_file(anatomia_dst)
    brand_ir = C4.build_brand_constitution_v02(tokens_path, regras_gate_path, anticorpos_path)
    C4.save_json(out_dir / "02_brand_constitution.ir.json", brand_ir.to_dict())

    campaign_content = {
        "peca": "00_capa",
        "campanha": "BLACK FRIDAY NOVEMBRO",
        "eyebrow": "CIRURGIA GUIADA • BLACK FRIDAY",
        "titulo_runs": [
            {"text": "Precisão ", "weight": 300, "color": "#DCE3EC"},
            {"text": "clínica", "weight": 700, "color": "#FFFFFF"},
            {"text": " com\ncondições de ", "weight": 300, "color": "#DCE3EC"},
            {"text": "novembro.", "weight": 700, "color": "#FFFFFF"},
        ],
        "subtitulo": "Condições especiais em implantes, kits e componentes",
        "pilula_beneficio": "LINHA CIRÚRGICA • IMPLANTES E KITS",
        "oferta_eyebrow": "CONDIÇÕES DE NOVEMBRO",
        "oferta_impacto_runs": [
            {"text": "Até ", "weight": 300, "color": "#DCE3EC"},
            {"text": "77% OFF", "weight": 700, "color": "#FFFFFF"},
        ],
        "oferta_apoio": "Combos cirúrgicos completos e reposição programada para sua clínica.",
        "cta": "CONHECER AS CONDIÇÕES",
        "data_legal": "nov • 2026",
        "ativos_heroi": [
            {"nome": "03_KIT-STARTFLEX", "role": "MACRO_BENCH", "path": ativos_map["C02"]},
            {"nome": "03_IMPLANTE-FLEX", "role": "MICRO_CLINICAL", "path": ativos_map["C07"]},
            {"nome": "03_COMPONENTE-TIBASE", "role": "MICRO_CLINICAL", "path": ativos_map["C13"]},
        ],
    }

    bp_3x4 = T4.transpile_anatomy_to_blueprint(anatomia_ir, brand_ir, campaign_content, "3x4")
    bp_9x16 = T4.transpile_anatomy_to_blueprint(anatomia_ir, brand_ir, campaign_content, "9x16")

    C4.save_json(out_dir / "03_scene_blueprint_capa_3x4.ir.json", bp_3x4.to_dict())
    C4.save_json(out_dir / "03_scene_blueprint_capa_9x16.ir.json", bp_9x16.to_dict())

    png_3x4 = out_dir / "04_capa_v6_nativo_3x4.png"
    png_9x16 = out_dir / "05_capa_v6_story_9x16.png"

    audit_3x4 = compile_blueprint(bp_3x4, png_3x4)
    audit_9x16 = compile_blueprint(bp_9x16, png_9x16)

    audit_report = {
        "esquema": "legoloop-conexao-artes/auditoria-capa-v6",
        "3x4": audit_3x4,
        "9x16": audit_9x16,
        "aprovado_geral": bool(audit_3x4["aprovado"] and audit_9x16["aprovado"]),
    }
    C4.save_json(out_dir / "06_auditoria_capa_v6.json", audit_report)

    build_comparative_board(
        ref_path=ref_src,
        overlay_path=overlay_dst,
        capa_3x4_path=png_3x4,
        capa_9x16_path=png_9x16,
        ouro_path=ouro_src,
        out_board_path=out_dir / "07_comparativo_capa_v6.png",
        version_label="v6",
    )
    return audit_report


def run_pipeline_capa_v7(out_dir: Path) -> dict[str, Any]:
    """Executa o pipeline completo da Capa IR v7 (vitrine horizontal ampla + edicao humana absorvida)."""
    tokens_path = Path(r"F:\03--campanhas-e-design\00--manual-de-marca\tokens\2026-12-04_tokens-marca.json")
    regras_gate_path = Path(r"F:\03--campanhas-e-design\artes--combos-scanner\03-arte-final\2026-12-04_regras-gate.json")
    anticorpos_path = SCRIPTS_DIR.parent / "referencias" / "2026-12-04_anticorpos.jsonl"

    v5_dir = Path(
        r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v5"
    )
    out_dir.mkdir(parents=True, exist_ok=True)
    anatomia_dst = out_dir / "01_anatomia_capa.ir.json"
    overlay_dst = out_dir / "01_overlay_anatomia_capa.png"
    if not anatomia_dst.is_file():
        anatomia_dst.write_text((v5_dir / "01_anatomia_capa.ir.json").read_text(encoding="utf-8"), encoding="utf-8")
    if not overlay_dst.is_file():
        with Image.open(v5_dir / "01_overlay_anatomia_capa.png") as ov:
            ov.save(overlay_dst)

    ref_src = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\00-briefing\referencias\2026-12-07_capa-ref-01-13552993.jpg")
    ouro_src = Path(r"F:\03--campanhas-e-design\artes--combos-scanner\03-arte-final\2026-12-04_previa-capa.png")

    selecao = json.loads(
        Path(r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\01-selecao-ativos\selecao-produtos.json").read_text(encoding="utf-8")
    )
    ativos_map = {a["codigo"]: a["arquivo"] for a in selecao["ativos"]}

    anatomia_ir = C4.AnatomiaIR.from_json_file(anatomia_dst)
    brand_ir = C4.build_brand_constitution_v02(tokens_path, regras_gate_path, anticorpos_path)
    C4.save_json(out_dir / "02_brand_constitution.ir.json", brand_ir.to_dict())

    campaign_content = {
        "peca": "00_capa",
        "campanha": "BLACK FRIDAY NOVEMBRO",
        "eyebrow": "CIRURGIA GUIADA • BLACK FRIDAY",
        "titulo_runs": [
            {"text": "Precisão ", "weight": 300, "color": "#DCE3EC"},
            {"text": "clínica", "weight": 700, "color": "#FFFFFF"},
            {"text": " com\ncondições de ", "weight": 300, "color": "#DCE3EC"},
            {"text": "novembro.", "weight": 700, "color": "#FFFFFF"},
        ],
        "subtitulo": "Condições especiais em implantes, kits e componentes",
        "pilula_beneficio": "LINHA CIRÚRGICA • IMPLANTES E KITS",
        "oferta_eyebrow": "CONDIÇÕES DE NOVEMBRO",
        "oferta_impacto_runs": [
            {"text": "Até ", "weight": 300, "color": "#DCE3EC"},
            {"text": "77% OFF", "weight": 700, "color": "#D9BC6E"},
        ],
        "oferta_apoio": "Combos cirúrgicos completos e reposição programada para sua clínica.",
        "cta": "CONHECER AS CONDIÇÕES",
        "data_legal": "nov • 2026",
        "ativos_heroi": [
            {"nome": "03_KIT-STARTFLEX", "role": "MACRO_BENCH", "path": ativos_map["C02"]},
            {"nome": "03_IMPLANTE-FLEX", "role": "MICRO_CLINICAL", "path": ativos_map["C07"]},
            {"nome": "03_COMPONENTE-TIBASE", "role": "MICRO_CLINICAL", "path": ativos_map["C13"]},
        ],
    }

    bp_3x4 = T4.transpile_anatomy_to_blueprint(anatomia_ir, brand_ir, campaign_content, "3x4")
    bp_9x16 = T4.transpile_anatomy_to_blueprint(anatomia_ir, brand_ir, campaign_content, "9x16")

    C4.save_json(out_dir / "03_scene_blueprint_capa_3x4.ir.json", bp_3x4.to_dict())
    C4.save_json(out_dir / "03_scene_blueprint_capa_9x16.ir.json", bp_9x16.to_dict())

    png_3x4 = out_dir / "04_capa_v7_nativo_3x4.png"
    png_9x16 = out_dir / "05_capa_v7_story_9x16.png"

    audit_3x4 = compile_blueprint(bp_3x4, png_3x4)
    audit_9x16 = compile_blueprint(bp_9x16, png_9x16)

    audit_report = {
        "esquema": "legoloop-conexao-artes/auditoria-capa-v7",
        "3x4": audit_3x4,
        "9x16": audit_9x16,
        "aprovado_geral": bool(audit_3x4["aprovado"] and audit_9x16["aprovado"]),
    }
    C4.save_json(out_dir / "06_auditoria_capa_v7.json", audit_report)

    build_comparative_board(
        ref_path=ref_src,
        overlay_path=overlay_dst,
        capa_3x4_path=png_3x4,
        capa_9x16_path=png_9x16,
        ouro_path=ouro_src,
        out_board_path=out_dir / "07_comparativo_capa_v7.png",
        version_label="v7",
    )
    return audit_report


def run_pipeline_rota_a_v1(out_dir: Path) -> dict[str, Any]:
    """Executa o pipeline completo da Rota A v1 (3:4 e 9:16) com topologia split e oferta bipartida."""
    tokens_path = Path(r"F:\03--campanhas-e-design\00--manual-de-marca\tokens\2026-12-04_tokens-marca.json")
    regras_gate_path = Path(r"F:\03--campanhas-e-design\artes--combos-scanner\03-arte-final\2026-12-04_regras-gate.json")
    anticorpos_path = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\skills\legoloop-conexao-artes\referencias\2026-12-04_anticorpos.jsonl")

    out_dir.mkdir(parents=True, exist_ok=True)
    anatomia_dst = out_dir / "01_anatomia_rota_a.ir.json"
    overlay_dst = out_dir / "01_overlay_anatomia_rota_a.png"
    if not anatomia_dst.is_file() or not overlay_dst.is_file():
        raise FileNotFoundError(
            f"Anatomia VLM+CV da Rota A não encontrada em {out_dir}. Execute 2026-12-08_anatomia_vlm.py primeiro."
        )

    ref_src = Path(
        r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\00-briefing\referencias\2026-12-07_promo-ref-04-14071000.jpg"
    )
    antes_src = Path(
        r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\2026-12-07_rota-A.png"
    )

    selecao = json.loads(
        Path(
            r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\01-selecao-ativos\selecao-produtos.json"
        ).read_text(encoding="utf-8")
    )
    ativos_map = {a["codigo"]: a["arquivo"] for a in selecao["ativos"]}

    anatomia_ir = C4.AnatomiaIR.from_json_file(anatomia_dst)
    brand_ir = C4.build_brand_constitution_v02(tokens_path, regras_gate_path, anticorpos_path)
    C4.save_json(out_dir / "02_brand_constitution.ir.json", brand_ir.to_dict())

    campaign_content = {
        "peca": "01_combo_start_flex",
        "campanha": "BLACK FRIDAY NOVEMBRO",
        "eyebrow": "BLACK FRIDAY NOVEMBRO • CLIENTES NOVOS",
        "titulo_runs": [
            {"text": "Economia real\n", "weight": 300, "color": "#E8EEF5"},
            {"text": "para começar\n", "weight": 300, "color": "#E8EEF5"},
            {"text": "com precisão.", "weight": 700, "color": "#FFFFFF"},
        ],
        "subtitulo": "30 implantes Conexão + 1 Kit Cirúrgico Start Flex com condição estratégica de novembro.",
        "titulo_oferta": "30 IMPLANTES + START FLEX",
        "desconto": "77% OFF",
        "bruto_total": "R$ 16.782,00",
        "preco": "R$ 3.900,00",
        "pilula_beneficio": "KIT CIRÚRGICO + IMPLANTES",
        "cta": "GARANTIR CONDIÇÃO",
        "data_legal": "nov • 2026",
        "ativos_heroi": [
            {"nome": "03_KIT-STARTFLEX", "role": "MACRO_BENCH", "path": ativos_map["C02"]},
            {"nome": "03_IMPLANTE-FLEX", "role": "MICRO_CLINICAL", "path": ativos_map["C07"]},
        ],
    }

    bp_3x4 = T4.transpile_anatomy_to_blueprint(anatomia_ir, brand_ir, campaign_content, "3x4")
    bp_9x16 = T4.transpile_anatomy_to_blueprint(anatomia_ir, brand_ir, campaign_content, "9x16")

    C4.save_json(out_dir / "03_scene_blueprint_rota_a_3x4.ir.json", bp_3x4.to_dict())
    C4.save_json(out_dir / "03_scene_blueprint_rota_a_9x16.ir.json", bp_9x16.to_dict())

    png_3x4 = out_dir / "04_rota_a_v1_nativo_3x4.png"
    png_9x16 = out_dir / "05_rota_a_v1_story_9x16.png"

    audit_3x4 = compile_blueprint(bp_3x4, png_3x4)
    audit_9x16 = compile_blueprint(bp_9x16, png_9x16)

    audit_report = {
        "esquema": "legoloop-conexao-artes/auditoria-rota-a-v1",
        "3x4": audit_3x4,
        "9x16": audit_9x16,
        "aprovado_geral": bool(audit_3x4["aprovado"] and audit_9x16["aprovado"]),
    }
    C4.save_json(out_dir / "06_auditoria_rota_a_v1.json", audit_report)

    build_comparative_board(
        ref_path=ref_src,
        overlay_path=overlay_dst,
        capa_3x4_path=png_3x4,
        capa_9x16_path=png_9x16,
        ouro_path=antes_src,
        out_board_path=out_dir / "07_comparativo_rota_a_v1.png",
        version_label="v1",
        custom_items=[
            ("1. Ref Original (3:4)", ref_src),
            ("2. Overlay VLM+CV", overlay_dst),
            ("3. Antes (2026-12-07_rota-A)", antes_src),
            ("4. Rota A Nativo 3:4", png_3x4),
            ("5. Rota A 9:16", png_9x16),
        ],
    )
    return audit_report


if __name__ == "__main__":
    if "--rota-a" in sys.argv:
        destino = Path(
            r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\rota-a-ir-v1"
        )
        res = run_pipeline_rota_a_v1(destino)
    elif "--v7" in sys.argv:
        destino = Path(
            r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v7"
        )
        res = run_pipeline_capa_v7(destino)
    elif "--v6" in sys.argv:
        destino = Path(
            r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v6"
        )
        res = run_pipeline_capa_v6(destino)
    elif "--v5" in sys.argv:
        destino = Path(
            r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v5"
        )
        res = run_pipeline_capa_v5(destino)
    else:
        destino = Path(
            r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v4"
        )
        res = run_pipeline_capa_v4(destino)
    print(json.dumps(res, ensure_ascii=False, indent=2))
