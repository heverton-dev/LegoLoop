#!/usr/bin/env python3
"""Captura telas reais do app em viewport Tablet (820x1180) e Celular (390x844) via Playwright."""

from __future__ import annotations

import argparse
import os
import subprocess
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


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--bin", required=True)
    parser.add_argument("--out-dir", required=True)
    parser.add_argument("--port", type=int, default=18083)
    args = parser.parse_args()

    bin_path = Path(args.bin).resolve()
    out_dir = Path(args.out_dir).resolve()
    out_dir.mkdir(parents=True, exist_ok=True)
    data_dir = bin_path.parent / "_data_devices"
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
        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            # Tablet (820x1180)
            ctx_tab = browser.new_context(viewport={"width": 820, "height": 1180}, device_scale_factor=2, color_scheme="light")
            pt = ctx_tab.new_page()
            pt.goto(base_url, wait_until="networkidle", timeout=20000)
            pt.evaluate("document.documentElement.removeAttribute('data-theme'); localStorage.setItem('theme','light');")
            pt.wait_for_timeout(1200)
            btn_a = pt.locator("button[data-tab='ativos']").first
            if btn_a.count() > 0:
                btn_a.click()
                pt.wait_for_timeout(1000)
            pt.screenshot(path=str(out_dir / "mo03_tablet.png"))
            ctx_tab.close()

            # Celular (390x844)
            ctx_mob = browser.new_context(viewport={"width": 390, "height": 844}, device_scale_factor=2, color_scheme="light")
            pm = ctx_mob.new_page()
            pm.goto(base_url, wait_until="networkidle", timeout=20000)
            pm.evaluate("document.documentElement.removeAttribute('data-theme'); localStorage.setItem('theme','light');")
            pm.wait_for_timeout(1200)
            pm.screenshot(path=str(out_dir / "mo03_mobile.png"))
            ctx_mob.close()
            browser.close()
        print("OK: mo03_tablet.png e mo03_mobile.png capturados.")
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()


if __name__ == "__main__":
    main()
