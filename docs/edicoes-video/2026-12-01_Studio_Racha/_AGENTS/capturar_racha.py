#!/usr/bin/env python3
"""Sobe studio-racha.exe localmente, cria dados realistas e captura screenshots Light 2x para o vídeo."""

from __future__ import annotations

import json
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


def instalar_rota_js(ctx, engine_js: str) -> None:
    ctx.route(
        "**/vendor/racha-engine.js*",
        lambda route: route.fulfill(
            status=200,
            content_type="application/javascript; charset=utf-8",
            body=engine_js,
        ),
    )


def main() -> None:
    raiz = Path(__file__).resolve().parent.parent
    bin_path = raiz / "_AGENTS" / "app_tmp" / "studio-racha.exe"
    engine_js = (raiz / "_AGENTS" / "app_tmp" / "web" / "vendor" / "racha-engine.js").read_text(encoding="utf-8")
    data_dir = raiz / "_AGENTS" / "app_tmp" / "_data_cap"
    assets_dir = raiz / "Assets"
    data_dir.mkdir(parents=True, exist_ok=True)
    assets_dir.mkdir(parents=True, exist_ok=True)

    port = 18089
    env = os.environ.copy()
    env["PORT"] = str(port)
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
        base_url = f"http://127.0.0.1:{port}"
        aguardar_health(f"{base_url}/health")

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            ctx = browser.new_context(viewport={"width": 1440, "height": 900}, device_scale_factor=2, color_scheme="light")
            instalar_rota_js(ctx, engine_js)
            page = ctx.new_page()
            page.goto(base_url, wait_until="networkidle", timeout=20000)

            reg = page.request.post(f"{base_url}/api/auth/register", data=json.dumps({
                "username": "heverton",
                "displayName": "Heverton",
                "password": "StudioRacha2026!",
            }), headers={"Content-Type": "application/json"})
            if reg.status >= 400:
                page.request.post(f"{base_url}/api/auth/login", data=json.dumps({
                    "username": "heverton",
                    "password": "StudioRacha2026!",
                }), headers={"Content-Type": "application/json"})

            resp_list = page.request.get(f"{base_url}/api/rachas")
            rachas_exist = resp_list.json().get("rachas", []) if resp_list.ok else []
            if rachas_exist:
                racha_id = rachas_exist[0]["id"]
                token = rachas_exist[0].get("shareToken", "")
            else:
                participantes = [
                    {"id": "p1", "name": "Ana", "whatsapp": "5511999991111", "pixKeyType": "email", "pixKey": "ana@exemplo.org", "city": "Sao Paulo"},
                    {"id": "p2", "name": "Bruno", "whatsapp": "5511999992222", "pixKeyType": "email", "pixKey": "bruno@exemplo.org", "city": "Sao Paulo"},
                    {"id": "p3", "name": "Carlos", "whatsapp": "5511999993333", "pixKeyType": "email", "pixKey": "carlos@exemplo.org", "city": "Sao Paulo"},
                    {"id": "p4", "name": "Dani", "whatsapp": "5511999994444", "pixKeyType": "email", "pixKey": "dani@exemplo.org", "city": "Sao Paulo"},
                ]
                splits_all = {"p1": 1, "p2": 1, "p3": 1, "p4": 1}
                despesas = [
                    {"id": "e1", "title": "Carnes e Pão de Alho", "category": "Alimentação", "date": "2026-12-01", "amountCents": 28000, "paidBy": "p1", "splitMode": "equal", "splits": splits_all, "notes": "Açougue central"},
                    {"id": "e2", "title": "Bebidas e Gelo", "category": "Bebidas", "date": "2026-12-01", "amountCents": 16000, "paidBy": "p2", "splitMode": "equal", "splits": splits_all, "notes": ""},
                    {"id": "e3", "title": "Carvão e Temperos", "category": "Mercado", "date": "2026-12-01", "amountCents": 6000, "paidBy": "p3", "splitMode": "equal", "splits": splits_all, "notes": ""},
                    {"id": "e4", "title": "Sobremesa e Frutas", "category": "Alimentação", "date": "2026-12-01", "amountCents": 10000, "paidBy": "p1", "splitMode": "equal", "splits": splits_all, "notes": ""},
                ]
                resp_r = page.request.post(f"{base_url}/api/rachas", data=json.dumps({
                    "title": "Churrasco da Firma",
                    "category": "Churrasco",
                    "eventDate": "2026-12-01",
                    "notes": "Acerto automático via Pix",
                    "participants": participantes,
                    "expenses": despesas,
                }), headers={"Content-Type": "application/json"})
                racha = resp_r.json()
                racha_id = racha.get("id") or racha.get("racha", {}).get("id")
                resp_sh = page.request.post(f"{base_url}/api/rachas/{racha_id}/share", data=json.dumps({
                    "enabled": True,
                    "allowGuestExpenses": False,
                }), headers={"Content-Type": "application/json"})
                share_data = resp_sh.json()
                token = share_data.get("shareToken") or share_data.get("racha", {}).get("shareToken", "")

            page.goto(base_url, wait_until="networkidle", timeout=20000)
            page.evaluate("localStorage.setItem('theme', 'light'); document.documentElement.setAttribute('data-theme', 'light');")
            page.wait_for_timeout(1200)

            page.screenshot(path=str(assets_dir / "mo04_desktop.png"))

            btn_abrir = page.locator("button:has-text('Abrir')").first
            if btn_abrir.count() > 0:
                btn_abrir.click()
                page.wait_for_timeout(1200)

            page.screenshot(path=str(assets_dir / "mo02_tela_despesas.png"))

            qr_btn = page.locator("[data-qr-transfer]").first
            if qr_btn.count() > 0 and qr_btn.is_visible():
                qr_btn.click()
                page.wait_for_timeout(1000)
            page.screenshot(path=str(assets_dir / "mo03_tela_pix_whatsapp.png"))
            ctx.close()

            pub_url = f"{base_url}/r/{token}" if token else base_url
            ctx_tab = browser.new_context(viewport={"width": 820, "height": 1180}, device_scale_factor=2, color_scheme="light")
            instalar_rota_js(ctx_tab, engine_js)
            pt = ctx_tab.new_page()
            pt.goto(pub_url, wait_until="networkidle", timeout=20000)
            pt.evaluate("localStorage.setItem('theme', 'light'); document.documentElement.setAttribute('data-theme', 'light');")
            pt.wait_for_timeout(1200)
            pt.screenshot(path=str(assets_dir / "mo04_tablet.png"))
            ctx_tab.close()

            ctx_mob = browser.new_context(viewport={"width": 390, "height": 844}, device_scale_factor=2, color_scheme="light")
            instalar_rota_js(ctx_mob, engine_js)
            pm = ctx_mob.new_page()
            pm.goto(pub_url, wait_until="networkidle", timeout=20000)
            pm.evaluate("localStorage.setItem('theme', 'light'); document.documentElement.setAttribute('data-theme', 'light');")
            pm.wait_for_timeout(1200)
            pm.screenshot(path=str(assets_dir / "mo03_link_publico.png"))
            pm.screenshot(path=str(assets_dir / "mo04_mobile.png"))
            ctx_mob.close()
            browser.close()
            print(f"OK: capturas salvas em {assets_dir} | racha_id={racha_id} | token={token}")
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except Exception:
            proc.kill()


if __name__ == "__main__":
    main()
