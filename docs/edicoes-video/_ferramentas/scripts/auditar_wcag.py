#!/usr/bin/env python3
"""Auditoria determinística WCAG AAA (>= 7:1) para motion graphics nos modos Light e Dark."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path


def hex_to_rgb(h: str) -> tuple[float, float, float]:
    h = h.strip().lstrip("#")
    if len(h) == 3:
        h = "".join(c * 2 for c in h)
    r, g, b = int(h[0:2], 16) / 255.0, int(h[2:4], 16) / 255.0, int(h[4:6], 16) / 255.0
    return r, g, b


def canal_linear(c: float) -> float:
    return c / 12.92 if c <= 0.03928 else ((c + 0.055) / 1.055) ** 2.4


def luminancia(hex_cor: str) -> float:
    r, g, b = hex_to_rgb(hex_cor)
    return 0.2126 * canal_linear(r) + 0.7152 * canal_linear(g) + 0.0722 * canal_linear(b)


def razao_contraste(fg: str, bg: str) -> float:
    l1 = luminancia(fg)
    l2 = luminancia(bg)
    hi, lo = max(l1, l2), min(l1, l2)
    return (hi + 0.05) / (lo + 0.05)


def auditar_pares(pares: list[dict], piso_aaa: float = 7.0) -> tuple[bool, list[dict]]:
    resultados = []
    ok_geral = True
    for p in pares:
        fg = p["fg"]
        bg = p["bg"]
        minimo = float(p.get("min", piso_aaa))
        ratio = round(razao_contraste(fg, bg), 2)
        passou = ratio >= minimo
        if not passou:
            ok_geral = False
        resultados.append({
            "modo": p.get("modo", "light"),
            "elemento": p["elemento"],
            "fg": fg,
            "bg": bg,
            "contraste": ratio,
            "minimo": minimo,
            "status": "AAA_OK" if passou else "FALHOU",
        })
    return ok_geral, resultados


def main() -> None:
    parser = argparse.ArgumentParser(description="Audita contraste WCAG AAA (Light e Dark) de um manifesto JSON.")
    parser.add_argument("manifesto", help="Arquivo JSON com lista de pares {modo, elemento, fg, bg, min}")
    parser.add_argument("--json", action="store_true", dest="as_json", help="Saída JSON")
    args = parser.parse_args()

    dados = json.loads(Path(args.manifesto).read_text(encoding="utf-8"))
    pares = dados.get("pares", [])
    ok, res = auditar_pares(pares)
    if args.as_json:
        print(json.dumps({"ok": ok, "resultados": res}, ensure_ascii=False, indent=2))
    else:
        for r in res:
            print(f"[{r['status']}] ({r['modo']}) {r['elemento']}: {r['fg']} sobre {r['bg']} = {r['contraste']}:1 (min {r['minimo']}:1)")
        print(f"RESUMO: {'APROVADO WCAG AAA' if ok else 'REPROVADO'} ({len(res)} pares)")
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
