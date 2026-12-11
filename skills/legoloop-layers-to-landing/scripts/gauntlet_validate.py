#!/usr/bin/env python3
"""Gauntlet Gate Deterministico (DAG v5) para legoloop-layers-to-landing.
Uso: python3 scripts/gauntlet_validate.py /caminho/para/vps_build
"""
import json
import os
import sys


def hex_to_lum(h: str) -> float:
    h = h.lstrip("#")
    rgb = [int(h[i : i + 2], 16) / 255.0 for i in (0, 2, 4)]
    lin = [c / 12.92 if c <= 0.03928 else ((c + 0.055) / 1.055) ** 2.4 for c in rgb]
    return 0.2126 * lin[0] + 0.7152 * lin[1] + 0.0722 * lin[2]


def contrast(c1: str, c2: str) -> float:
    l1, l2 = hex_to_lum(c1), hex_to_lum(c2)
    hi, lo = max(l1, l2), min(l1, l2)
    return (hi + 0.05) / (lo + 0.05)


def gravar_saida(caminho: str, codigo: int, errors: list) -> None:
    """Grava o resultado em JSON quando o chamador pede --saida (gate do no n06)."""
    if not caminho:
        return
    pasta = os.path.dirname(caminho)
    if pasta:
        os.makedirs(pasta, exist_ok=True)
    with open(caminho, "w", encoding="utf-8") as f:
        json.dump({"exit_code": codigo, "errors": errors}, f, ensure_ascii=False)


def main() -> int:
    args = sys.argv[1:]
    saida = ""
    if "--saida" in args:
        i = args.index("--saida")
        if i + 1 >= len(args):
            print("Uso: python3 gauntlet_validate.py <build_dir> [--saida arquivo.json]")
            return 2
        saida = args[i + 1]
        del args[i : i + 2]
    if len(args) < 1:
        print("Uso: python3 gauntlet_validate.py <build_dir> [--saida arquivo.json]")
        return 2
    root = args[0]
    errors = []

    # 1. Docker Swarm gate
    stack_path = os.path.join(root, "docker-stack.yml")
    if not os.path.exists(stack_path):
        errors.append("[ANDON] docker-stack.yml ausente na pasta de build")
    else:
        stack_txt = open(stack_path, encoding="utf-8").read()
        if "network_conexao" not in stack_txt:
            errors.append("[ANDON] docker-stack.yml nao declara network_conexao")
        if "letsencryptresolver" not in stack_txt:
            errors.append("[ANDON] docker-stack.yml sem letsencryptresolver")
    if os.path.exists(os.path.join(root, "docker-compose.yml")):
        errors.append("[ANDON] docker-compose.yml legado presente (use apenas docker-stack.yml)")

    # 2. site-config.json & WCAG AAA gate
    cfg_path = os.path.join(root, "web/site-config.json")
    if not os.path.exists(cfg_path):
        errors.append("[ANDON] web/site-config.json ausente")
    else:
        cfg_raw = open(cfg_path, encoding="utf-8").read()
        if "\u2014" in cfg_raw or "\u2013" in cfg_raw:
            errors.append("[ANDON] Travessao encontrado em web/site-config.json")
        cfg = json.loads(cfg_raw)
        t = cfg.get("theme", {})
        checks = [
            ("textPrimary/bgCanvas", t.get("textPrimary"), t.get("bgCanvas")),
            ("textBody/bgElevated", t.get("textBody"), t.get("bgElevated")),
            ("textMuted/bgElevated", t.get("textMuted"), t.get("bgElevated")),
            ("gold/bgElevated", t.get("gold"), t.get("bgElevated")),
        ]
        for label, fg, bg in checks:
            if fg and bg:
                cr = contrast(fg, bg)
                if cr < 7.0:
                    errors.append(f"[ANDON] WCAG AAA falhou em {label}: {cr:.2f}:1 (< 7.0:1)")

    # 3. Frontend zero-dash gate
    for html_rel in ("web/index.html", "web/admin.html"):
        p = os.path.join(root, html_rel)
        if not os.path.exists(p):
            errors.append(f"[ANDON] {html_rel} ausente")
        else:
            txt = open(p, encoding="utf-8").read()
            if "\u2014" in txt or "\u2013" in txt:
                errors.append(f"[ANDON] Travessao literal encontrado em {html_rel}")

    # 4. Go backend static checks
    for go_rel in ("main.go", "mcp.go"):
        p = os.path.join(root, go_rel)
        if not os.path.exists(p):
            errors.append(f"[ANDON] {go_rel} ausente")
        else:
            txt = open(p, encoding="utf-8").read()
            if "io.MaxBytesReader" in txt:
                errors.append(f"[ANDON] {go_rel} usa io.MaxBytesReader (use http.MaxBytesReader)")

    if errors:
        print("GAUNTLET FAILED:")
        for e in errors:
            print("  -", e)
        gravar_saida(saida, 1, errors)
        return 1

    gravar_saida(saida, 0, [])
    print("GAUNTLET PASSED: 0 erros (DAG v5 + WCAG AAA + Swarm + MCP validados).")
    return 0


if __name__ == "__main__":
    sys.exit(main())
