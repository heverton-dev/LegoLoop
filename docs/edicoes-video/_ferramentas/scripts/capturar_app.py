#!/usr/bin/env python3
"""Sobe um aplicativo web local temporariamente e captura telas reais em 1920x1080 via Playwright."""

from __future__ import annotations

import argparse
import os
import subprocess
import sys
import time
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright


def aguardar_health(url: str, timeout_s: float = 15.0) -> None:
    inicio = time.time()
    while time.time() - inicio < timeout_s:
        try:
            with urllib.request.urlopen(url, timeout=1.5) as resp:
                if resp.status < 500:
                    return
        except Exception:
            time.sleep(0.3)
    raise RuntimeError(f"Servidor não respondeu em {url} após {timeout_s}s")


def main() -> None:
    parser = argparse.ArgumentParser(description="Captura telas 1920x1080 de um app Studio local.")
    parser.add_argument("--bin", required=True, help="Caminho do executável do app")
    parser.add_argument("--out-dir", required=True, help="Pasta Assets/ de saída")
    parser.add_argument("--port", type=int, default=18080, help="Porta local temporária")
    parser.add_argument("--tabs", default="macro:mo02_macro_bcb.png,ativos:mo03_watchlists.png,comparador:mo03_comparador.png,relatorios:mo03_relatorios.png", help="Lista tab:arquivo.png separada por vírgula")
    args = parser.parse_args()

    bin_path = Path(args.bin).resolve()
    out_dir = Path(args.out_dir).resolve()
    out_dir.mkdir(parents=True, exist_ok=True)
    data_dir = bin_path.parent / "_data_tmp"
    data_dir.mkdir(parents=True, exist_ok=True)

    env = os.environ.copy()
    env["PORT"] = str(args.port)
    env["DATA_DIR"] = str(data_dir)
    env["ADMIN_USER"] = ""
    env["ADMIN_PASS"] = ""

    proc = subprocess.Popen(
        [str(bin_path)],
        cwd=str(bin_path.parent),
        env=env,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    try:
        base_url = f"http://127.0.0.1:{args.port}"
        aguardar_health(f"{base_url}/health")

        pares = [p.split(":", 1) for p in args.tabs.split(",") if ":" in p]
        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            context = browser.new_context(
                viewport={"width": 1920, "height": 1080},
                device_scale_factor=1,
                color_scheme="light",
            )
            page = context.new_page()
            page.goto(base_url, wait_until="networkidle", timeout=20000)
            # Garante tema claro caso o app salve preferencia em data-theme
            page.evaluate("document.documentElement.removeAttribute('data-theme'); localStorage.setItem('theme','light');")
            page.wait_for_timeout(1200)

            for tab, nome_arq in pares:
                btn = page.locator(f"button.nav-tab[data-tab='{tab}']").first
                if btn.count() > 0:
                    btn.click()
                    page.wait_for_timeout(1200)
                destino = out_dir / nome_arq
                page.screenshot(path=str(destino), full_page=False)
                print(f"CAPTURADO: {destino} ({destino.stat().st_size} bytes)", flush=True)

            browser.close()
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()


if __name__ == "__main__":
    main()
