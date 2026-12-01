#!/usr/bin/env python3
"""Captura telas reais do Studio Ponto com dados 100% ficticios (Playwright, Python do sistema).

Uso: capturar_ponto.py --bin <studio-ponto.exe> --out-dir <Assets> --work-dir <pasta de dados temporaria>

Seguranca: o admin sobe com senha aleatoria (nunca a padrao do codigo); a conta de demonstracao
recebe cookie por API, entao a tela de login nunca aparece. Cada captura confere que o texto da
pagina nao contem a senha padrao nem o usuario admin. O processo do app e encerrado no fim.
"""

from __future__ import annotations

import argparse
import json
import os
import secrets
import shutil
import subprocess
import sys
import time
import urllib.request
from datetime import date, datetime, timedelta, timezone
from pathlib import Path

from playwright.sync_api import sync_playwright

BRT = timezone(timedelta(hours=-3))
ADMIN_USER = "demo_admin_" + secrets.token_hex(3)
ADMIN_PASS = secrets.token_urlsafe(14)
DEMO_USER = "marina.duarte"
DEMO_PASS = secrets.token_urlsafe(12)
FORBIDDEN = ["admin123", ADMIN_USER, ADMIN_PASS, DEMO_PASS]


def aguardar_health(url: str, limite: float = 20.0) -> None:
    t0 = time.time()
    while time.time() - t0 < limite:
        try:
            with urllib.request.urlopen(url, timeout=1.5) as r:
                if r.status < 500:
                    return
        except Exception:
            time.sleep(0.3)
    raise RuntimeError(f"Servidor nao respondeu em {url}")


def hhmm(minutos: int) -> str:
    minutos %= 1440
    return f"{minutos // 60:02d}:{minutos % 60:02d}"


def semear_mes(ctx, base: str, ano: int, mes: int) -> int:
    dev_in = [0, 2, -3, 5, 1, -1, 4, -2, 3, 0]
    dev_out = [0, 4, -5, 0, 9, 0, -3, 52, 0, 6, 0, -8, 75, 0, 3]
    n = 0
    for d in range(1, 32):
        try:
            dia = date(ano, mes, d)
        except ValueError:
            break
        iso = dia.isoformat()
        body = None
        if dia.weekday() < 5 and d != 20:
            if d in (10, 17, 24):
                body = {"date": iso, "inTime": "13:00", "breakStart": "17:00", "breakEnd": "18:00", "outTime": "23:40", "dayType": "normal", "note": "Turno estendido"}
            elif d == 18:
                body = {"date": iso, "inTime": "08:03", "breakStart": "12:01", "breakEnd": "13:02", "outTime": "", "dayType": "normal", "note": ""}
            else:
                i = n
                ent = 8 * 60 + dev_in[i % len(dev_in)]
                bs = 12 * 60 + (i % 3)
                be = bs + 60
                sai = ent + 60 + 528 + dev_out[i % len(dev_out)]
                body = {"date": iso, "inTime": hhmm(ent), "breakStart": hhmm(bs), "breakEnd": hhmm(be), "outTime": hhmm(sai), "dayType": "normal", "note": ""}
        elif dia.weekday() == 6 and d == 15:
            body = {"date": iso, "inTime": "09:00", "breakStart": "", "breakEnd": "", "outTime": "13:00", "dayType": "sunday_holiday", "note": "Plantao"}
        if body is None:
            continue
        r = ctx.request.post(f"{base}/api/punches", data=body)
        if not r.ok:
            raise RuntimeError(f"punch {iso}: {r.status}")
        n += 1
    return n


def novo_ctx(browser, base: str, vp: tuple[int, int], escala: float, movel: bool, escuro: bool, logar: bool = True):
    ctx = browser.new_context(
        viewport={"width": vp[0], "height": vp[1]},
        device_scale_factor=escala,
        is_mobile=movel,
        has_touch=movel,
        locale="pt-BR",
        timezone_id="America/Sao_Paulo",
        color_scheme="dark" if escuro else "light",
    )
    tema = "dark" if escuro else "light"
    ctx.add_init_script(f"try{{localStorage.setItem('studio_ponto_theme','{tema}')}}catch(e){{}}")
    if logar:
        r = ctx.request.post(f"{base}/api/auth/login", data={"username": DEMO_USER, "password": DEMO_PASS})
        if not r.ok:
            raise RuntimeError(f"login demo falhou: {r.status}")
    return ctx


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--bin", required=True)
    ap.add_argument("--out-dir", required=True)
    ap.add_argument("--work-dir", required=True)
    ap.add_argument("--port", type=int, default=18090)
    a = ap.parse_args()

    exe = Path(a.bin).resolve()
    out = Path(a.out_dir).resolve()
    work = Path(a.work_dir).resolve()
    out.mkdir(parents=True, exist_ok=True)
    if work.exists():
        shutil.rmtree(work)
    work.mkdir(parents=True)

    hoje = datetime.now(BRT).date()
    prev = (hoje.replace(day=1) - timedelta(days=1))
    ym_prev = f"{prev.year}-{prev.month:02d}"
    base = f"http://127.0.0.1:{a.port}"
    feitos: list[dict] = []

    env = os.environ.copy()
    env.update({"PORT": str(a.port), "DATA_DIR": str(work), "ADMIN_USER": ADMIN_USER, "ADMIN_PASS": ADMIN_PASS,
                "KF_LAUNCHER_URL": "", "KF_SSO_SECRET": ""})
    proc = subprocess.Popen([str(exe)], cwd=str(exe.parent), env=env, stdin=subprocess.DEVNULL,
                            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
                            creationflags=getattr(subprocess, "CREATE_NO_WINDOW", 0))
    try:
        aguardar_health(f"{base}/health")
        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)

            def shot(page, nome: str, item: str, nota: str = "") -> None:
                page.wait_for_timeout(700)
                txt = page.inner_text("body")
                for f in FORBIDDEN:
                    if f and f in txt:
                        raise RuntimeError(f"texto proibido na tela em {nome}")
                dest = out / nome
                page.screenshot(path=str(dest))
                tam = dest.stat().st_size
                feitos.append({"item": item, "arquivo": nome, "bytes": tam, "nota": nota})
                print(f"OK {nome} {tam} bytes")

            # Conta fictícia e configuração
            reg = browser.new_context(locale="pt-BR")
            r = reg.request.post(f"{base}/api/auth/register", data={"username": DEMO_USER, "password": DEMO_PASS, "displayName": "Marina Duarte"})
            if not r.ok:
                raise RuntimeError(f"cadastro demo falhou: {r.status}")
            cfg = {
                "workerName": "Marina Duarte", "workerRole": "Analista Administrativa", "employerName": "Estudio Exemplo Ltda",
                "regime": "5x2", "dailyMinutesTarget": 528, "hourlyRate": 38.5,
                "overtimeMultiplier50": 1.5, "overtimeMultiplier100": 2.0, "nightBonusPct": 20,
                "nightReductionEnabled": True, "roundingMode": "clt_art58", "roundingMinutes": 5, "initialBankMinutes": 0,
            }
            if not reg.request.put(f"{base}/api/config", data=cfg).ok:
                raise RuntimeError("config falhou")
            n = semear_mes(reg, base, prev.year, prev.month)
            print(f"semeados {n} dias em {ym_prev}")
            reg.close()

            # Estados do botão principal (desktop claro)
            ctx = novo_ctx(browser, base, (1920, 1080), 1, False, False)
            page = ctx.new_page()
            estados = [
                (None, "08:01"),
                ({"inTime": "08:02"}, "08:03"),
                ({"inTime": "08:02", "breakStart": "12:05"}, "12:06"),
                ({"inTime": "08:02", "breakStart": "12:05", "breakEnd": "13:04"}, "13:05"),
                ({"inTime": "08:02", "breakStart": "12:05", "breakEnd": "13:04", "outTime": "17:41"}, "17:42"),
            ]
            rotulos: list[str] = []
            for k, (dados, hora) in enumerate(estados, start=1):
                if dados is not None:
                    corpo = {"date": hoje.isoformat(), "dayType": "normal", "breakStart": "", "breakEnd": "", "outTime": "", "note": ""}
                    corpo.update(dados)
                    if not ctx.request.post(f"{base}/api/punches", data=corpo).ok:
                        raise RuntimeError("punch de hoje falhou")
                h, m = hora.split(":")
                page.clock.set_fixed_time(datetime(hoje.year, hoje.month, hoje.day, int(h), int(m), 0, tzinfo=BRT))
                page.goto(base + "/")
                page.wait_for_selector("#btnTapPrimary", state="visible", timeout=15000)
                rot = page.inner_text("#btnTapLabel").strip()
                rotulos.append(rot)
                print(f"estado {k}: rotulo={rot!r} saida_direta_visivel={page.is_visible('#btnTapDirectOut')}")
                shot(page, f"mo05_bater_ponto_{k}.png", "mo05", rot)
                if k == 1:
                    shot(page, "mo04_bater_ponto.png", "mo04", rot)
                if k == 2:
                    shot(page, "mo06_saida_direta.png", "mo06", "botao Saida direta no estado apos a entrada")
                if k == 5:
                    shot(page, "mo07_kpis_painel.png", "mo07", "KPIs no fim do dia")
            if len(set(rotulos[:4])) != 4:
                raise RuntimeError(f"rotulos nao mudam entre os 4 primeiros estados: {rotulos}")

            # Escala & PDF
            page.click('[data-tab="scale"]')
            page.wait_for_selector("#cfgRegime", state="visible", timeout=10000)
            shot(page, "mo08_escala_pdf.png", "mo08,mo09,mo10,mo11", "aba Escala & PDF com regime, noturno e valor hora")

            # Espelho mensal
            page.click('[data-tab="mirror"]')
            page.wait_for_selector("#mirrorTbody", timeout=10000)
            page.fill("#mirrorMonthPicker", ym_prev)
            page.wait_for_selector("#mirrorTbody tr", timeout=10000)
            shot(page, "mo12_espelho_mensal.png", "mo12", f"mes {ym_prev}")
            lista = ctx.request.get(f"{base}/api/punches?ym={ym_prev}").json()["punches"]
            esq = [x for x in lista if x["date"].endswith("-18")]
            if esq:
                btn = page.locator(f'[data-edit-punch="{esq[0]["id"]}"]')
                btn.scroll_into_view_if_needed()
                btn.click()
                page.wait_for_selector("#modalPunch", state="visible", timeout=8000)
                shot(page, "mo12_modal_batida.png", "mo12", "edicao da batida esquecida")
                page.keyboard.press("Escape")
                page.wait_for_timeout(500)

            # Prévia do PDF
            page.click("#btnPreviewFilledPdf")
            page.wait_for_selector("#modalPdf", state="visible", timeout=10000)
            page.wait_for_timeout(1500)
            filho = page.evaluate("(() => { const b = document.getElementById('modalPdfBody'); return b && b.firstElementChild ? b.firstElementChild.tagName : 'vazio'; })()")
            print(f"modalPdfBody primeiro filho: {filho}")
            shot(page, "mo13_pdf_previa.png", "mo13", f"modal de previa, filho={filho}")
            page.keyboard.press("Escape")
            page.wait_for_timeout(500)

            # Link público
            page.click("#btnCreateShare")
            page.wait_for_timeout(800)
            if page.is_visible("#modalConfirm"):
                page.click("#btnConfirmOk")
                page.wait_for_timeout(800)
            shares = ctx.request.get(f"{base}/api/shares").json()["shares"]
            if not shares:
                raise RuntimeError("link publico nao foi criado")
            token = shares[0]["token"]
            shot(page, "mo14_link_criado_desktop.png", "mo14", "tela apos Gerar Link")
            ctx.close()

            mov = novo_ctx(browser, base, (390, 844), 2, True, False, logar=False)
            pub = mov.new_page()
            pub.goto(f"{base}/p/{token}")
            pub.wait_for_selector("#viewPublic", state="visible", timeout=15000)
            pub.wait_for_timeout(1200)
            shot(pub, "mo14_link_publico_mobile.png", "mo14", "/p/{token} no celular, sem login")
            mov.close()

            # Dispositivos e temas
            matriz = [("desktop", (1920, 1080), 1, False), ("tablet", (820, 1180), 2, True), ("mobile", (390, 844), 2, True)]
            for nome, vp, esc, movel in matriz:
                for escuro in (False, True):
                    c = novo_ctx(browser, base, vp, esc, movel, escuro)
                    pg = c.new_page()
                    pg.clock.set_fixed_time(datetime(hoje.year, hoje.month, hoje.day, 17, 42, 0, tzinfo=BRT))
                    pg.goto(base + "/")
                    pg.wait_for_selector("#btnTapPrimary", state="visible", timeout=15000)
                    tema = pg.evaluate("document.documentElement.getAttribute('data-theme') || 'light'")
                    esperado = "dark" if escuro else "light"
                    if tema != esperado:
                        raise RuntimeError(f"tema {tema} != {esperado} em {nome}")
                    shot(pg, f"mo15_{nome}_{'escuro' if escuro else 'claro'}.png", "mo15", f"{nome} {esperado}")
                    c.close()
            browser.close()
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=8)
        except subprocess.TimeoutExpired:
            proc.kill()
    (out.parent / "_AGENTS" / "assets_capturas.json").write_text(json.dumps({"mes_espelho": ym_prev, "capturas": feitos}, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"FIM: {len(feitos)} capturas")
    return 0


if __name__ == "__main__":
    sys.exit(main())
