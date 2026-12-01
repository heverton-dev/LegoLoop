#!/usr/bin/env python3
"""Gera thumbnail 1280x720 pixel-perfect via HTML/CSS Flexbox + Playwright (alinhamento exato e WCAG AAA)."""

from __future__ import annotations

import argparse
import base64
import io
from pathlib import Path

from PIL import Image
from playwright.sync_api import sync_playwright


def montar_html(shot_b64: str, cfg: dict) -> str:
    return f"""<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="UTF-8"/>
<style>
  @import url('https://fonts.googleapis.com/css2?family=Inter:wght@300;400;600;700;900&family=JetBrains+Mono:wght@600;700&display=swap');
  * {{ box-sizing: border-box; margin: 0; padding: 0; }}
  html, body {{
    width: 1280px;
    height: 720px;
    overflow: hidden;
    font-family: 'Inter', 'Segoe UI', sans-serif;
    background-color: #F8F9FA;
    background-image:
      linear-gradient(to right, rgba(228,228,231,0.65) 1px, transparent 1px),
      linear-gradient(to bottom, rgba(228,228,231,0.65) 1px, transparent 1px);
    background-size: 40px 40px;
    color: #09090B;
  }}
  .canvas {{
    width: 1280px;
    height: 720px;
    padding: 52px 58px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 44px;
  }}
  .col-left {{
    width: 530px;
    height: 100%;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
  }}
  /* 1. Barra superior: Logo Studio Apps + wordmark + badge FINANÇAS perfeitamente centrados */
  .top-bar {{
    display: flex;
    align-items: center;
    gap: 14px;
  }}
  .suite-name {{
    font-size: 24px;
    line-height: 1;
    display: flex;
    align-items: baseline;
    gap: 6px;
    color: #09090B;
  }}
  .badge-cat {{
    display: inline-flex;
    align-items: center;
    justify-content: center;
    height: 34px;
    padding: 0 16px;
    border-radius: 999px;
    background: #FFFFFF;
    border: 1.5px solid #94A3B8;
    font-family: 'JetBrains Mono', monospace;
    font-size: 14px;
    font-weight: 700;
    letter-spacing: 0.05em;
    color: #312E81;
    line-height: 1;
  }}

  /* 2. Bloco central: Lockup Logo App + Studio Terminal + Subtítulo + Pílulas */
  .hero-block {{
    display: flex;
    flex-direction: column;
    gap: 24px;
  }}
  .app-lockup {{
    display: flex;
    align-items: center;
    gap: 20px;
  }}
  .app-icon-wrap {{
    width: 112px;
    height: 112px;
    border-radius: 26px;
    border: 1.5px solid #94A3B8;
    background: #E2E8F0;
    box-shadow: 0 12px 26px rgba(9,9,11,0.12);
    overflow: hidden;
    flex-shrink: 0;
  }}
  .app-titles {{
    display: flex;
    flex-direction: column;
    justify-content: center;
    line-height: 0.96;
    letter-spacing: -0.03em;
  }}
  .t-studio {{ font-size: 62px; font-weight: 900; color: #09090B; }}
  .t-app {{ font-size: 62px; font-weight: 300; color: #09090B; letter-spacing: -0.02em; }}

  .subtitle {{
    font-size: 29px;
    font-weight: 700;
    line-height: 1.24;
    letter-spacing: -0.02em;
    color: #3F3F46;
  }}
  .subtitle strong {{
    color: #312E81;
    font-weight: 800;
  }}

  .pills {{
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: nowrap;
  }}
  .pill {{
    display: inline-flex;
    align-items: center;
    justify-content: center;
    height: 44px;
    padding: 0 18px;
    border-radius: 10px;
    border: 2px solid #09090B;
    font-family: 'JetBrains Mono', monospace;
    font-size: 15px;
    font-weight: 700;
    color: #09090B;
    line-height: 1;
    white-space: nowrap;
  }}

  /* 3. Rodapé: Pílula de URL perfeitamente centralizada */
  .url-pill {{
    display: inline-flex;
    align-items: center;
    justify-content: center;
    align-self: flex-start;
    height: 48px;
    padding: 0 22px;
    border-radius: 12px;
    background: #09090B;
    color: #FAFAFA;
    font-family: 'JetBrains Mono', monospace;
    font-size: 16px;
    font-weight: 700;
    letter-spacing: 0.01em;
    line-height: 1;
  }}

  /* Coluna direita: Mockup de Computador centralizado verticalmente */
  .col-right {{
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
  }}
  .monitor {{
    width: 100%;
    background: #18181B;
    border-radius: 20px;
    padding: 12px;
    box-shadow: 0 24px 56px rgba(9,9,11,0.18);
  }}
  .monitor-screen {{
    width: 100%;
    aspect-ratio: 16 / 10;
    border-radius: 10px;
    overflow: hidden;
    background: #FFFFFF;
  }}
  .monitor-screen img {{
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: top center;
    display: block;
  }}
  .stand-neck {{ width: 104px; height: 24px; background: #D4D4D8; }}
  .stand-base {{ width: 224px; height: 9px; background: #A1A1AA; border-radius: 99px; }}
</style>
</head>
<body>
  <div class="canvas">
    <div class="col-left">
      <div class="top-bar">
        <svg width="44" height="44" viewBox="0 0 128 128">
          <rect x="4" y="4" width="120" height="120" rx="28" fill="#09090B"/>
          <rect x="24" y="30" width="34" height="34" rx="2" fill="#96A0F8"/>
          <rect x="24" y="69" width="34" height="34" rx="2" fill="#5EEAD4"/>
          <rect x="63" y="69" width="34" height="34" rx="2" fill="#FCD34D"/>
          <rect x="69" y="25" width="31" height="31" rx="2" fill="#FDA4AF" transform="rotate(45 84.5 40.5)"/>
        </svg>
        <div class="suite-name">
          <span style="font-weight:900;letter-spacing:-0.03em">Studio</span>
          <span style="font-weight:300;letter-spacing:-0.02em">Apps</span>
        </div>
        <span class="badge-cat">{cfg['categoria']}</span>
      </div>

      <div class="hero-block">
        <div class="app-lockup">
          <div class="app-icon-wrap">
            {cfg['icone']}
          </div>
          <div class="app-titles">
            <span class="t-studio">Studio</span>
            <span class="t-app">{cfg['app']}</span>
          </div>
        </div>

        <div class="subtitle">
          {cfg['sub1']}<br/>
          <strong>{cfg['sub2']}</strong>
        </div>

        <div class="pills">
          {cfg['pilulas']}
        </div>
      </div>

      <div class="url-pill">{cfg['url']}</div>
    </div>

    <div class="col-right">
      <div class="monitor">
        <div class="monitor-screen">
          <img src="data:image/png;base64,{shot_b64}" alt="Studio {cfg['app']}"/>
        </div>
      </div>
      <div class="stand-neck"></div>
      <div class="stand-base"></div>
    </div>
  </div>
</body>
</html>"""


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--screenshot", required=True)
    parser.add_argument("--out", required=True)
    parser.add_argument("--preview-html", default="")
    parser.add_argument("--app", default="Terminal", help="Nome do app sem 'Studio'")
    parser.add_argument("--categoria", default="FINANÇAS")
    parser.add_argument("--sub1", default="Juros, Inflação e")
    parser.add_argument("--sub2", default="Watchlists em 1 lugar.")
    parser.add_argument("--pilulas", default="BCB SGS,MCP IA,MULTIPLATAFORMA", help="Três rótulos separados por vírgula")
    parser.add_argument("--url", default="studio-terminal.hevertonperes.org")
    parser.add_argument("--icone-svg", default="", help="Arquivo SVG do ícone do app (padrão: ícone do Terminal)")
    parser.add_argument("--recorte", default="", help="x,y,largura,altura da captura; use proporção 16:10 para preencher o monitor")
    args = parser.parse_args()

    cores = ["#96A0F8", "#5EEAD4", "#FCD34D"]
    pil = [p.strip() for p in args.pilulas.split(",")]
    if args.icone_svg:
        icone = Path(args.icone_svg).read_text(encoding="utf-8-sig").replace('width="64" height="64"', 'width="112" height="112"', 1)
    else:
        icone = (
            '<svg viewBox="0 0 64 64" width="112" height="112"><rect width="64" height="64" rx="16" fill="#E2E8F0"/>'
            '<g fill="none" stroke="#18181B" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round">'
            '<rect x="12" y="14" width="40" height="36" rx="5"/><line x1="12" y1="23" x2="52" y2="23"/>'
            '<line x1="23" y1="29" x2="23" y2="44"/><rect x="20.5" y="32" width="5" height="8" rx="1"/>'
            '<line x1="32" y1="27" x2="32" y2="43"/><rect x="29.5" y="30" width="5" height="9" rx="1"/>'
            '<line x1="41" y1="26" x2="41" y2="41"/><rect x="38.5" y="28" width="5" height="7" rx="1"/></g></svg>'
        )
    cfg = {
        "app": args.app,
        "categoria": args.categoria,
        "sub1": args.sub1,
        "sub2": args.sub2,
        "pilulas": "".join(f'<span class="pill" style="background:{cores[i % 3]}">{t}</span>' for i, t in enumerate(pil)),
        "url": args.url,
        "icone": icone,
    }

    shot_bytes = Path(args.screenshot).read_bytes()
    if args.recorte:
        x, y, w, h = (int(v) for v in args.recorte.split(","))
        buf_c = io.BytesIO()
        Image.open(io.BytesIO(shot_bytes)).convert("RGB").crop((x, y, x + w, y + h)).save(buf_c, format="PNG")
        shot_bytes = buf_c.getvalue()
    shot_b64 = base64.b64encode(shot_bytes).decode("ascii")
    html = montar_html(shot_b64, cfg)

    out = Path(args.out)
    out.parent.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        page = browser.new_page(viewport={"width": 1280, "height": 720}, device_scale_factor=1)
        page.set_content(html, wait_until="networkidle")
        page.wait_for_timeout(400)
        page.screenshot(path=str(out))
        browser.close()

    print(f"OK: thumbnail 1280x720 -> {out}")
    if args.preview_html:
        im = Image.open(out).convert("RGB")
        im.thumbnail((960, 540))
        buf = io.BytesIO()
        im.save(buf, format="PNG")
        b64 = base64.b64encode(buf.getvalue()).decode("ascii")
        prev_html = (
            '<!DOCTYPE html><html lang="pt-BR"><head><meta charset="UTF-8"/></head>'
            '<body style="margin:0;padding:12px;background:var(--background,#f8f9fa);font-family:Inter,sans-serif">'
            f'<img src="data:image/png;base64,{b64}" style="width:100%;height:auto;border-radius:10px;border:1px solid #e4e4e7;display:block"/>'
            "</body></html>"
        )
        Path(args.preview_html).write_text(prev_html, encoding="utf-8")
        print(f"PREVIEW_HTML: {args.preview_html}")


if __name__ == "__main__":
    main()
