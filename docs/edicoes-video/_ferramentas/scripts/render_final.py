#!/usr/bin/env python3
"""Junta o video da camera com o mix de audio e gera o MP4 de revisao ou o final.

Uso:
  render_final.py <pasta_video> --rascunho|--final --video <mp4> --audio <wav> --nome <Nome> --versao v01

- rascunho: 720p, preset veryfast. Saida em Renders/<nome>_rascunho_<versao>.mp4
- final: 1080p, libx264 crf 17, yuv420p, +faststart. Saida em Renders/<nome>_final_<versao>.mp4
Audio: loudnorm em duas passagens para -14 LUFS e -1 dBTP, AAC 48 kHz.
Nunca sobrescreve uma versao existente.
"""

from __future__ import annotations

import argparse
import json
import re
import subprocess
import sys
from pathlib import Path

ALVO_LUFS = -14.0
ALVO_TP = -1.0
ALVO_LRA = 11.0


def rodar(cmd: list[str], timeout: int) -> subprocess.CompletedProcess:
    return subprocess.run(cmd, capture_output=True, text=True, timeout=timeout, stdin=subprocess.DEVNULL)


def medir(audio: Path) -> dict:
    filtro = f"loudnorm=I={ALVO_LUFS}:TP={ALVO_TP}:LRA={ALVO_LRA}:print_format=json"
    r = rodar(["ffmpeg", "-hide_banner", "-nostats", "-i", str(audio), "-af", filtro, "-f", "null", "-"], 300)
    m = re.search(r"\{[^{}]*\"input_i\"[^{}]*\}", r.stderr, re.S)
    if not m:
        raise RuntimeError("loudnorm nao devolveu medidas:\n" + r.stderr[-800:])
    return json.loads(m.group(0))


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("pasta")
    g = ap.add_mutually_exclusive_group(required=True)
    g.add_argument("--rascunho", action="store_true")
    g.add_argument("--final", action="store_true")
    ap.add_argument("--video", required=True)
    ap.add_argument("--audio", required=True)
    ap.add_argument("--nome", required=True)
    ap.add_argument("--versao", default="v01")
    a = ap.parse_args()

    pasta = Path(a.pasta)
    tipo = "rascunho" if a.rascunho else "final"
    saida = pasta / "Renders" / f"{a.nome}_{tipo}_{a.versao}.mp4"
    if saida.exists():
        print(f"ERRO: {saida} ja existe; use outra versao")
        return 1
    saida.parent.mkdir(parents=True, exist_ok=True)

    med = medir(Path(a.audio))
    print(f"medido: {med['input_i']} LUFS, pico {med['input_tp']} dBTP, LRA {med['input_lra']}")
    af = (
        f"loudnorm=I={ALVO_LUFS}:TP={ALVO_TP}:LRA={ALVO_LRA}"
        f":measured_I={med['input_i']}:measured_TP={med['input_tp']}"
        f":measured_LRA={med['input_lra']}:measured_thresh={med['input_thresh']}"
        f":offset={med['target_offset']}:linear=true,aresample=48000"
    )
    if a.rascunho:
        vf = ["-vf", "scale=1280:720:flags=lanczos,format=yuv420p", "-c:v", "libx264", "-preset", "veryfast", "-crf", "28", "-c:a", "aac", "-b:a", "128k"]
        limite = 900
    else:
        vf = ["-vf", "format=yuv420p", "-c:v", "libx264", "-preset", "slow", "-crf", "17", "-c:a", "aac", "-b:a", "256k"]
        limite = 1800
    cmd = [
        "ffmpeg", "-hide_banner", "-nostats", "-v", "error", "-i", a.video, "-i", a.audio,
        "-map", "0:v:0", "-map", "1:a:0", *vf, "-r", "30", "-af", af, "-ar", "48000",
        "-movflags", "+faststart", "-shortest", str(saida),
    ]
    r = rodar(cmd, limite)
    if r.returncode != 0 or not saida.exists():
        print("ERRO ffmpeg:\n" + r.stderr[-1200:])
        return 1
    print(f"OK: {saida} ({saida.stat().st_size / 1e6:.1f} MB)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
