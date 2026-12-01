#!/usr/bin/env python3
"""Gera .srt a partir do texto aprovado do roteiro e dos tempos da fala na sequencia.

Uso: gerar_srt_roteiro.py <legendas.json> --out <saida.srt>

A entrada tem `itens` com id, ini, fim (s, tempo da sequencia com a vinheta) e texto.
Usa o texto do roteiro, nao o do ASR, para acertar termos como SHA-256 e Studio Ponto.
Legenda longa quebra em cues de ate 84 caracteres; cada cue quebra em linhas de ate 42.
O tempo de cada parte e proporcional ao numero de caracteres.
"""

from __future__ import annotations

import argparse
import json
import textwrap
from pathlib import Path

MAX_CUE = 84
MAX_LINHA = 42


def fmt(seg: float) -> str:
    ms = max(0, int(round(seg * 1000)))
    return f"{ms // 3600000:02d}:{ms % 3600000 // 60000:02d}:{ms % 60000 // 1000:02d},{ms % 1000:03d}"


def partir(texto: str) -> list[str]:
    if len(texto) <= MAX_CUE:
        return [texto]
    meio = len(texto) // 2
    cand = [i for i, c in enumerate(texto) if c in ", "]
    corte = min(cand, key=lambda i: abs(i - meio))
    esq, dir_ = texto[: corte + 1].strip(), texto[corte + 1 :].strip()
    return partir(esq) + partir(dir_)


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("legendas")
    ap.add_argument("--out", required=True)
    a = ap.parse_args()
    itens = json.loads(Path(a.legendas).read_text(encoding="utf-8-sig"))["itens"]
    blocos: list[str] = []
    for it in itens:
        partes = partir(it["texto"])
        total = sum(len(p) for p in partes)
        t = float(it["ini"])
        dur = float(it["fim"]) - t
        for p in partes:
            fim = t + dur * len(p) / total
            linhas = textwrap.wrap(p, MAX_LINHA)
            blocos.append(f"{len(blocos) + 1}\n{fmt(t)} --> {fmt(fim)}\n" + "\n".join(linhas) + "\n")
            t = fim
    out = Path(a.out)
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text("\n".join(blocos), encoding="utf-8")
    print(f"OK: {len(blocos)} legendas -> {out}")


if __name__ == "__main__":
    main()
