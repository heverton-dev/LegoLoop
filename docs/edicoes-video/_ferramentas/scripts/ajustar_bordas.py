#!/usr/bin/env python3
"""Ajusta as bordas dos segmentos pela energia real do áudio e converte para frames inteiros.

Uso:
  ajustar_bordas.py <audio.wav> <segmentos.json> <saida.json> [--fps 30] [--ruido -40]
                    [--min-sil 0.30] [--folga-in 0.08]

Entrada (segmentos.json):
  {"segmentos": [{"id": "s001", "ini": 0.15, "fim": 5.76, "pausa_apos": 0.20, "nota": ""}]}
  `ini` e `fim` vêm da transcrição (relógio do arquivo original). `pausa_apos` é a pausa final
  desejada entre este clipe e o próximo (perfil: 0,15-0,25 s; 0,35 s na virada de cena).

Regras:
  - borda de início = fim do último silêncio longo que termina até 0,25 s depois de `ini`;
  - borda de fim = início do primeiro silêncio longo que começa 0,20 s antes de `fim` ou depois;
  - folga de entrada antes da fala e folga de saída calculada para fechar `pausa_apos`,
    já compensando o crossfade de 2 frames do render;
  - tempos convertidos para frames inteiros na taxa real; tudo no relógio do original.
"""

from __future__ import annotations

import argparse
import json
import re
import subprocess
import sys
from pathlib import Path


def duracao_audio(audio: str) -> float:
    r = subprocess.run(
        ["ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "default=nw=1:nk=1", audio],
        capture_output=True, text=True, timeout=30, stdin=subprocess.DEVNULL,
    )
    return float(r.stdout.strip())


def detectar_silencios(audio: str, ruido_db: float, min_s: float, dur_total: float) -> list[tuple[float, float]]:
    r = subprocess.run(
        ["ffmpeg", "-hide_banner", "-nostats", "-i", audio, "-af",
         f"silencedetect=noise={ruido_db}dB:d=0.1", "-f", "null", "-"],
        capture_output=True, text=True, timeout=120, stdin=subprocess.DEVNULL,
    )
    inicio = None
    pares: list[tuple[float, float]] = []
    for linha in r.stderr.splitlines():
        m1 = re.search(r"silence_start:\s*(-?[\d.]+)", linha)
        m2 = re.search(r"silence_end:\s*([\d.]+)", linha)
        if m1:
            inicio = max(0.0, float(m1.group(1)))
        elif m2 and inicio is not None:
            pares.append((inicio, float(m2.group(1))))
            inicio = None
    if inicio is not None:
        pares.append((inicio, dur_total))
    return [(a, b) for a, b in pares if b - a >= min_s]


def quadros(t: float, fps: float) -> int:
    return int(round(t * fps))


def main() -> int:
    ap = argparse.ArgumentParser(description="Ajusta bordas de cortes pela energia do áudio")
    ap.add_argument("audio")
    ap.add_argument("segmentos")
    ap.add_argument("saida")
    ap.add_argument("--fps", type=float, default=30.0)
    ap.add_argument("--ruido", type=float, default=-40.0)
    ap.add_argument("--min-sil", type=float, default=0.30)
    ap.add_argument("--folga-in", type=float, default=0.08)
    a = ap.parse_args()

    spec = json.loads(Path(a.segmentos).read_text(encoding="utf-8"))
    dur = duracao_audio(a.audio)
    sils = detectar_silencios(a.audio, a.ruido, a.min_sil, dur)
    xf = 2.0 / a.fps
    avisos: list[str] = []
    clipes = []

    for seg in spec["segmentos"]:
        ini, fim = float(seg["ini"]), float(seg["fim"])
        cand_i = [b for (_, b) in sils if b <= ini + 0.25]
        fala_ini = max(cand_i) if cand_i and max(cand_i) > ini - 1.0 else ini
        cand_f = [s for (s, _) in sils if s >= fim - 0.20]
        fala_fim = min(cand_f) if cand_f else dur
        if abs(fala_fim - fim) > 0.5:
            avisos.append(f"{seg['id']}: fim ajustado de {fim:.3f} para {fala_fim:.3f} pela energia")
        pausa = float(seg.get("pausa_apos", 0.20))
        folga_out = max(0.05, pausa + xf - a.folga_in)
        t_in = max(0.0, fala_ini - a.folga_in)
        t_out = min(dur, fala_fim + folga_out)
        clipes.append({
            "id": seg["id"],
            "in_s": round(quadros(t_in, a.fps) / a.fps, 4),
            "out_s": round(quadros(t_out, a.fps) / a.fps, 4),
            "in_f": quadros(t_in, a.fps),
            "out_f": quadros(t_out, a.fps),
            "fala_ini": round(fala_ini, 3),
            "fala_fim": round(fala_fim, 3),
            "pausa_apos": pausa,
            "nota": seg.get("nota", ""),
        })

    for k in range(len(clipes) - 1):
        if clipes[k]["out_s"] > clipes[k + 1]["fala_ini"] - 0.02:
            avisos.append(f"{clipes[k]['id']}: a saída invade a fala de {clipes[k + 1]['id']}")

    total = sum(c["out_s"] - c["in_s"] for c in clipes) - xf * (len(clipes) - 1)
    saida = {
        "fps": a.fps,
        "audio": a.audio,
        "duracao_origem_s": round(dur, 3),
        "silencios_longos": len(sils),
        "segmentos": clipes,
        "duracao_saida_s": round(total, 3),
        "avisos": avisos,
    }
    Path(a.saida).write_text(json.dumps(saida, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"OK: {len(clipes)} clipes, {dur:.2f}s -> {total:.2f}s, {len(avisos)} aviso(s)")
    for w in avisos:
        print("AVISO:", w)
    return 0


if __name__ == "__main__":
    sys.exit(main())
