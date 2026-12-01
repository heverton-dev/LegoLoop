#!/usr/bin/env python3
"""Gera arquivo .srt sincronizado a partir de _AGENTS/transcricao/palavras.json (+ offset de vinheta)."""

from __future__ import annotations

import argparse
import json
from pathlib import Path


def fmt_srt(seg: float) -> str:
    ms_total = max(0, int(round(seg * 1000)))
    h = ms_total // 3_600_000
    m = (ms_total % 3_600_000) // 60_000
    s = (ms_total % 60_000) // 1000
    ms = ms_total % 1000
    return f"{h:02d}:{m:02d}:{s:02d},{ms:03d}"


def main() -> None:
    parser = argparse.ArgumentParser(description="Exporta legenda .srt a partir do palavras.json do WhisperX.")
    parser.add_argument("pasta", help="Pasta do projeto de vídeo")
    parser.add_argument("--offset", type=float, default=1.8, help="Duração da vinheta inicial em segundos")
    parser.add_argument("--out", required=True, help="Caminho de saída do .srt")
    args = parser.parse_args()

    pasta = Path(args.pasta)
    src = pasta / "_AGENTS" / "transcricao" / "palavras.json"
    dados = json.loads(src.read_text(encoding="utf-8"))

    blocos: list[str] = []
    idx = 0
    for seg in dados.get("segments", []):
        palavras = [w for w in seg.get("words", []) if "start" in w and "end" in w]
        if not palavras:
            ini = float(seg.get("start", 0)) + args.offset
            fim = float(seg.get("end", 0)) + args.offset
            txt = str(seg.get("text", "")).strip()
            if txt:
                idx += 1
                blocos.append(f"{idx}\n{fmt_srt(ini)} --> {fmt_srt(fim)}\n{txt}\n")
            continue

        # Quebra em linhas curtas de até 9 palavras para leitura limpa
        for i in range(0, len(palavras), 9):
            fatia = palavras[i : i + 9]
            ini = float(fatia[0]["start"]) + args.offset
            fim = float(fatia[-1]["end"]) + args.offset
            txt = " ".join(str(w["word"]).strip() for w in fatia)
            idx += 1
            blocos.append(f"{idx}\n{fmt_srt(ini)} --> {fmt_srt(fim)}\n{txt}\n")

    out = Path(args.out)
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text("\n".join(blocos), encoding="utf-8")
    print(f"OK: {idx} legendas -> {out}")


if __name__ == "__main__":
    main()
