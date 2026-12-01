#!/usr/bin/env python3
"""Monta o MP4 rascunho do corte base (áudio da narração + fundo da marca + burn-in de revisão).

Uso:
  render_corte.py <cortes.json> <saida.mp4> [--cor 0xF8F9FA] [--res 1280x720] [--so N] [--sem-burn]

- Entrada: JSON gerado por `ajustar_bordas.py` (clipes em segundos do arquivo original).
- Áudio: atrim por clipe, crossfade de 2 frames entre cortes, fade de 1 frame nas pontas do vídeo.
- Burn-in (revisão no VLC): ID do segmento + tempo original no canto superior esquerdo,
  timecode corrente da saída no canto inferior direito.
- Nunca sobrescreve: se <saida.mp4> existir, o script para com erro.
- `--so N` renderiza apenas os N primeiros clipes (teste curto da primeira vez).
"""

from __future__ import annotations

import argparse
import json
import subprocess
import sys
from pathlib import Path

FONTE = "C\\:/Windows/Fonts/arial.ttf"


def main() -> int:
    ap = argparse.ArgumentParser(description="Renderiza o corte base em MP4 rascunho")
    ap.add_argument("cortes")
    ap.add_argument("saida")
    ap.add_argument("--cor", default="0xF8F9FA")
    ap.add_argument("--res", default="1280x720")
    ap.add_argument("--so", type=int, default=0)
    ap.add_argument("--sem-burn", action="store_true")
    a = ap.parse_args()

    saida = Path(a.saida)
    if saida.exists():
        print(f"ERRO: {saida} já existe; gere a próxima versão (_v02).", file=sys.stderr)
        return 2

    dados = json.loads(Path(a.cortes).read_text(encoding="utf-8"))
    fps = float(dados["fps"])
    audio = dados["audio"]
    clipes = dados["segmentos"][: a.so] if a.so else dados["segmentos"]
    xf = 2.0 / fps
    um = 1.0 / fps

    partes: list[str] = []
    inicios: list[float] = []
    t = 0.0
    for k, c in enumerate(clipes):
        dur = c["out_s"] - c["in_s"]
        cadeia = f"[0:a]atrim=start={c['in_s']}:end={c['out_s']},asetpts=PTS-STARTPTS"
        if k == 0:
            cadeia += f",afade=t=in:st=0:d={um:.5f}"
        if k == len(clipes) - 1:
            cadeia += f",afade=t=out:st={max(0.0, dur - um):.5f}:d={um:.5f}"
        partes.append(f"{cadeia}[a{k}]")
        inicios.append(t)
        t += dur - xf
    total = t + xf

    ultimo = "a0"
    for k in range(1, len(clipes)):
        novo = f"x{k}"
        partes.append(f"[{ultimo}][a{k}]acrossfade=d={xf:.5f}:c1=tri:c2=tri[{novo}]")
        ultimo = novo
    partes.append(f"[{ultimo}]anull[aout]")

    largura, altura = a.res.split("x")
    video = f"color=c={a.cor}:s={a.res}:r={fps:g}:d={total:.4f}[bg0]"
    if a.sem_burn:
        video += ";[bg0]null[vout]"
    else:
        tam = max(16, int(int(altura) * 0.035))
        estilo = f"fontfile='{FONTE}':fontcolor=0x4B5563:fontsize={tam}"
        filtros = []
        for k, c in enumerate(clipes):
            ini = inicios[k]
            fim = inicios[k + 1] if k + 1 < len(clipes) else total
            txt = f"{c['id']}  orig {c['fala_ini']:.2f} s"
            filtros.append(
                f"drawtext={estilo}:text='{txt}':x=24:y=18:enable='between(t,{ini:.4f},{fim:.4f})'"
            )
        filtros.append(f"drawtext={estilo}:text='%{{pts\\:hms}}':x=w-tw-24:y=h-th-18")
        video += ";[bg0]" + ",".join(filtros) + "[vout]"

    grafo = ";\n".join(partes) + ";\n" + video + "\n"
    script = saida.with_suffix(".filtro.txt")
    saida.parent.mkdir(parents=True, exist_ok=True)
    script.write_text(grafo, encoding="utf-8")

    cmd = [
        "ffmpeg", "-hide_banner", "-nostats", "-loglevel", "error", "-i", audio,
        "-filter_complex_script", str(script), "-map", "[vout]", "-map", "[aout]",
        "-c:v", "libx264", "-preset", "veryfast", "-crf", "28", "-pix_fmt", "yuv420p",
        "-c:a", "aac", "-b:a", "192k", "-ar", "48000", "-t", f"{total:.4f}", "-y", str(saida),
    ]
    r = subprocess.run(cmd, capture_output=True, text=True, timeout=600, stdin=subprocess.DEVNULL)
    if r.returncode != 0:
        print(r.stderr[-2000:], file=sys.stderr)
        return r.returncode
    print(f"OK: {saida} | {len(clipes)} clipes | {total:.2f} s | {saida.stat().st_size / 1e6:.2f} MB")
    return 0


if __name__ == "__main__":
    sys.exit(main())
