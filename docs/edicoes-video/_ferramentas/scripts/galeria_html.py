#!/usr/bin/env python3
"""Gera galeria HTML autocontida (< 512 KB) com thumbnails das capturas em Assets/."""

from __future__ import annotations

import argparse
import base64
import io
from pathlib import Path

from PIL import Image


def main() -> None:
    parser = argparse.ArgumentParser(description="Gera galeria HTML autocontida de imagens.")
    parser.add_argument("--assets-dir", required=True)
    parser.add_argument("--out-html", required=True)
    parser.add_argument("--titulo", default="Galeria de Assets")
    args = parser.parse_args()

    assets = Path(args.assets_dir)
    itens = [
        ("mo02_macro_bcb.png", "mo02 • Macro BCB SGS (Selic, CDI, IPCA)"),
        ("mo03_watchlists.png", "mo03 • Ativos & Watchlists"),
        ("mo03_comparador.png", "mo03 • Comparador de Múltiplos"),
        ("mo03_relatorios.png", "mo03 • Relatórios & Tese de Pesquisa"),
    ]
    cards = []
    for fn, titulo in itens:
        p = assets / fn
        if not p.exists():
            continue
        im = Image.open(p).convert("RGB")
        im.thumbnail((760, 428))
        buf = io.BytesIO()
        im.save(buf, format="JPEG", quality=80)
        b64 = base64.b64encode(buf.getvalue()).decode("ascii")
        cards.append(
            f'<div class="card"><div class="cap"><span class="badge">{fn}</span>'
            f'<span>{titulo}</span></div><img src="data:image/jpeg;base64,{b64}" alt="{titulo}"/></div>'
        )

    html = (
        '<!DOCTYPE html><html lang="pt-BR"><head><meta charset="UTF-8"/><style>'
        "*{box-sizing:border-box;margin:0;padding:0}"
        "body{font-family:var(--font-sans,Inter,system-ui,sans-serif);background:var(--background,#f8f9fa);"
        "color:var(--foreground,#09090b);padding:14px}"
        ".head{margin-bottom:12px}.title{font-size:15px;font-weight:700}"
        ".sub{font-size:12px;color:var(--muted-foreground,#3f3f46)}"
        ".grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(320px,1fr));gap:12px}"
        ".card{background:var(--card,#fff);border:1px solid var(--border,#e4e4e7);border-radius:10px;overflow:hidden}"
        ".cap{display:flex;align-items:center;gap:8px;padding:8px 10px;font-size:12px;font-weight:600;"
        "border-bottom:1px solid var(--border,#e4e4e7)}"
        ".badge{background:#09090B;color:#FAFAFA;font-family:var(--font-mono,monospace);font-size:10px;"
        "padding:2px 6px;border-radius:5px}"
        "img{display:block;width:100%;height:auto}"
        "</style></head><body>"
        f'<div class="head"><div class="title">{args.titulo}</div>'
        f'<div class="sub">Capturas reais 1920x1080 salvas em {assets.name}/</div></div>'
        f'<div class="grid">{"".join(cards)}</div></body></html>'
    )
    out = Path(args.out_html)
    out.write_text(html, encoding="utf-8")
    print(f"OK: {out} ({out.stat().st_size} bytes)")


if __name__ == "__main__":
    main()
