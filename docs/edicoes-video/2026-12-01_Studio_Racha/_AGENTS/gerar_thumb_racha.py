#!/usr/bin/env python3
"""Gera thumbnail 1280x720 do Studio Racha via HTML/CSS Flexbox + Playwright (WCAG AAA)."""

from __future__ import annotations

import argparse
import base64
from pathlib import Path

from playwright.sync_api import sync_playwright


def montar_html(logo_b64: str, shot_b64: str) -> str:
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
    color: #7C2D12;
    line-height: 1;
  }}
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
    border: 1px solid #94A3B8;
    background: #FFFFFF;
    box-shadow: 0 12px 26px rgba(9,9,11,0.12);
    overflow: hidden;
    flex-shrink: 0;
  }}
  .app-icon-wrap img {{
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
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
    color: #7C2D12;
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
        <span class="badge-cat">FINANÇAS</span>
      </div>

      <div class="hero-block">
        <div class="app-lockup">
          <div class="app-icon-wrap">
            <img src="data:image/png;base64,{logo_b64}" alt="Studio Racha"/>
          </div>
          <div class="app-titles">
            <span class="t-studio">Studio</span>
            <span class="t-app">Racha</span>
          </div>
        </div>

        <div class="subtitle">
          Divida Contas em Grupo com<br/>
          <strong>Transferências Mínimas e Pix.</strong>
        </div>

        <div class="pills">
          <span class="pill" style="background:#96A0F8">PIX EMVCO</span>
          <span class="pill" style="background:#5EEAD4">WHATSAPP</span>
          <span class="pill" style="background:#FCD34D">PWA + GO</span>
        </div>
      </div>

      <div class="url-pill">studio-racha.hevertonperes.org</div>
    </div>

    <div class="col-right">
      <div class="monitor">
        <div class="monitor-screen">
          <img src="data:image/png;base64,{shot_b64}" alt="Studio Racha"/>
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
    parser.add_argument("--logo", required=True)
    parser.add_argument("--screenshot", required=True)
    parser.add_argument("--out", required=True)
    args = parser.parse_args()

    logo_b64 = base64.b64encode(Path(args.logo).read_bytes()).decode("ascii")
    shot_b64 = base64.b64encode(Path(args.screenshot).read_bytes()).decode("ascii")
    html = montar_html(logo_b64, shot_b64)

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


if __name__ == "__main__":
    main()
