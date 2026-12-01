#!/usr/bin/env python3
"""Grava vídeo real (1920x1080 30fps) interagindo com o Studio Terminal local via Playwright."""

from __future__ import annotations

import argparse
import os
import shutil
import subprocess
import tempfile
import time
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright


def aguardar_health(url: str, timeout_s: float = 15.0) -> None:
    ini = time.time()
    while time.time() - ini < timeout_s:
        try:
            with urllib.request.urlopen(url, timeout=1.5) as resp:
                if resp.status < 500:
                    return
        except Exception:
            time.sleep(0.3)
    raise RuntimeError(f"Servidor não respondeu em {url}")


def mover_e_clicar(page, seletor: str, espera_ms: int = 900) -> bool:
    loc = page.locator(seletor).first
    if loc.count() == 0:
        return False
    box = loc.bounding_box()
    if box:
        cx = box["x"] + box["width"] / 2
        cy = box["y"] + box["height"] / 2
        page.mouse.move(cx, cy, steps=18)
        page.wait_for_timeout(180)
        page.mouse.click(cx, cy)
    else:
        loc.click()
    page.wait_for_timeout(espera_ms)
    return True


def main() -> None:
    parser = argparse.ArgumentParser(description="Grava demos em vídeo real do Studio Terminal.")
    parser.add_argument("--bin", required=True)
    parser.add_argument("--out-dir", required=True)
    parser.add_argument("--port", type=int, default=18082)
    args = parser.parse_args()

    bin_path = Path(args.bin).resolve()
    out_dir = Path(args.out_dir).resolve()
    out_dir.mkdir(parents=True, exist_ok=True)
    data_dir = bin_path.parent / "_data_video"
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

        with tempfile.TemporaryDirectory(prefix="pw_vid_") as td:
            with sync_playwright() as p:
                browser = p.chromium.launch(headless=True)

                # Demo 1: Macro BCB SGS (interagindo com series e Base 100)
                ctx1 = browser.new_context(
                    viewport={"width": 1920, "height": 1080},
                    color_scheme="light",
                    record_video_dir=td,
                    record_video_size={"width": 1920, "height": 1080},
                )
                page1 = ctx1.new_page()
                page1.goto(base_url, wait_until="networkidle", timeout=20000)
                page1.evaluate("document.documentElement.removeAttribute('data-theme'); localStorage.setItem('theme','light');")
                page1.wait_for_timeout(1200)
                page1.mouse.move(420, 260, steps=15)
                page1.wait_for_timeout(800)
                page1.mouse.move(960, 260, steps=18)
                page1.wait_for_timeout(800)
                # Troca serie B e ativa Base 100
                sel_b = page1.locator("#macroSeriesB").first
                if sel_b.count() > 0:
                    try:
                        sel_b.select_option("ipca")
                    except Exception:
                        pass
                page1.wait_for_timeout(1500)
                mover_e_clicar(page1, "#macroBase100Btn", 1600)
                page1.mouse.move(1100, 620, steps=22)
                page1.wait_for_timeout(1400)
                mover_e_clicar(page1, "#macroBase100Btn", 1400)
                page1.mouse.wheel(0, 280)
                page1.wait_for_timeout(1400)
                page1.mouse.wheel(0, -280)
                page1.wait_for_timeout(1200)
                vid1_path = Path(page1.video.path())
                ctx1.close()

                # Demo 2: Watchlists, Comparador e Relatorios
                ctx2 = browser.new_context(
                    viewport={"width": 1920, "height": 1080},
                    color_scheme="light",
                    record_video_dir=td,
                    record_video_size={"width": 1920, "height": 1080},
                )
                page2 = ctx2.new_page()
                page2.goto(base_url, wait_until="networkidle", timeout=20000)
                page2.evaluate("document.documentElement.removeAttribute('data-theme'); localStorage.setItem('theme','light');")
                page2.wait_for_timeout(600)
                mover_e_clicar(page2, "button.nav-tab[data-tab='ativos']", 2200)
                page2.mouse.move(620, 420, steps=20)
                page2.wait_for_timeout(1400)
                mover_e_clicar(page2, "button.nav-tab[data-tab='comparador']", 2200)
                page2.mouse.move(900, 520, steps=20)
                page2.wait_for_timeout(1600)
                mover_e_clicar(page2, "button.nav-tab[data-tab='radar']", 1800)
                mover_e_clicar(page2, "button.nav-tab[data-tab='relatorios']", 2200)
                page2.mouse.wheel(0, 220)
                page2.wait_for_timeout(1400)
                vid2_path = Path(page2.video.path())
                ctx2.close()
                browser.close()

            for src, dst_name in [(vid1_path, "demo_macro_bcb.mp4"), (vid2_path, "demo_watchlists_app.mp4")]:
                dst = out_dir / dst_name
                subprocess.run(
                    [
                        "ffmpeg", "-y", "-i", str(src),
                        "-r", "30", "-c:v", "libx264", "-pix_fmt", "yuv420p",
                        "-crf", "18", "-an", str(dst),
                    ],
                    check=True,
                    stdout=subprocess.DEVNULL,
                    stderr=subprocess.DEVNULL,
                )
                print(f"GRAVADO: {dst} ({dst.stat().st_size} bytes)", flush=True)
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()


if __name__ == "__main__":
    main()
