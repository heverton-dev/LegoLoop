#!/usr/bin/env python3
"""Converte a transcrição para o tempo da sequência de cortes.

Uso:
  fala_sequencia.py <cortes.json> <palavras.json> [--abertura 0.0]

- `cortes.json`: saída de `ajustar_bordas.py` (chave `segmentos`).
- `palavras.json`: saída de `transcrever_whisperx.py` (chave `segments`).
- `--abertura`: segundos somados ao início (ex.: 1.8 da vinheta) para a linha do tempo final.

Imprime, por segmento: ID, início e fim da sequência (s e frames), início e fim da fala e o texto.
Mesma conversão de frames inteiros do `render_corte.py` (crossfade de 2 frames entre cortes).
"""

from __future__ import annotations

import argparse
import json
from pathlib import Path


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("cortes")
    ap.add_argument("palavras")
    ap.add_argument("--abertura", type=float, default=0.0)
    a = ap.parse_args()

    c = json.loads(Path(a.cortes).read_text(encoding="utf-8"))
    p = json.loads(Path(a.palavras).read_text(encoding="utf-8"))
    fps = float(c["fps"])
    xf = 2.0 / fps
    frases = p.get("segments", [])
    t = a.abertura
    for seg in c["segmentos"]:
        dur = seg["out_s"] - seg["in_s"]
        ini, fim = t, t + dur
        f_ini = ini + (seg["fala_ini"] - seg["in_s"])
        f_fim = ini + (seg["fala_fim"] - seg["in_s"])
        textos = [
            fr["text"].strip()
            for fr in frases
            if seg["fala_ini"] - 0.15 <= fr["start"] <= seg["fala_fim"]
        ]
        texto = " | ".join(textos) if textos else "(sem texto no palavras.json)"
        print(
            f"{seg['id']} seq {ini:6.2f}-{fim:6.2f} s ({round(ini * fps):4d}-{round(fim * fps):4d} f) "
            f"fala {f_ini:6.2f}-{f_fim:6.2f} s :: {texto}"
        )
        t = fim - xf
    print(f"TOTAL {t + xf:.2f} s ({round((t + xf) * fps)} f) com abertura {a.abertura:.2f} s")


if __name__ == "__main__":
    main()
