#!/usr/bin/env python3
"""Posiciona SFX no frame, ajusta o ganho pela voz e exporta o mix (WAV 48 kHz).

Uso:
  mixar_sfx.py <plano.json> <voz.wav> <saida_mix.wav> [--sons <pasta>] [--fps 30]

O plano tem a lista `itens`: id, evento, camada, arquivo, categoria, frame,
ganho_db (abaixo da voz, -18 a -12) e pitch_st (variacao em semitons, opcional).
O pico do som cai no frame do evento (whoosh alinha o pico, nao o inicio).
Saidas: <saida_mix>.wav (voz + SFX) e <saida_mix>_sfx.wav (so SFX).
Sai com codigo 1 se houver ERRO.
"""

from __future__ import annotations

import argparse
import json
import sys
import wave
from fractions import Fraction
from pathlib import Path

import numpy as np
from scipy.signal import resample_poly

SR = 48000


def ler_wav(path: Path) -> np.ndarray:
    """Le WAV PCM16 e devolve array float (n, canais)."""
    with wave.open(str(path), "rb") as wf:
        if wf.getframerate() != SR:
            raise ValueError(f"{path.name}: taxa {wf.getframerate()} diferente de {SR}")
        if wf.getsampwidth() != 2:
            raise ValueError(f"{path.name}: precisa ser PCM 16 bits")
        ch = wf.getnchannels()
        raw = np.frombuffer(wf.readframes(wf.getnframes()), dtype=np.int16)
    return (raw.astype(np.float64) / 32768.0).reshape(-1, ch)


def gravar_wav(path: Path, estereo: np.ndarray) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    pcm = (np.clip(estereo, -1.0, 1.0) * 32767.0).astype(np.int16)
    with wave.open(str(path), "wb") as wf:
        wf.setnchannels(2)
        wf.setsampwidth(2)
        wf.setframerate(SR)
        wf.writeframes(pcm.tobytes())


def db(x: float) -> float:
    return 20.0 * np.log10(max(x, 1e-9))


def rms_ativo_voz(voz: np.ndarray) -> float:
    """RMS (dBFS) so das janelas de 30 ms com fala (acima de -50 dBFS)."""
    mono = voz.mean(axis=1)
    jan = int(SR * 0.03)
    n = len(mono) // jan
    blocos = mono[: n * jan].reshape(n, jan)
    r = np.sqrt((blocos**2).mean(axis=1))
    ativos = r[r > 10 ** (-50 / 20)]
    if len(ativos) == 0:
        raise ValueError("voz sem trecho ativo")
    return db(float(np.sqrt((ativos**2).mean())))


def variar(x: np.ndarray, pitch_st: float) -> np.ndarray:
    if abs(pitch_st) < 1e-6:
        return x
    r = Fraction(2 ** (pitch_st / 12)).limit_denominator(200)
    return resample_poly(x, r.denominator, r.numerator)


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("plano")
    ap.add_argument("voz")
    ap.add_argument("saida")
    ap.add_argument("--sons", default=str(Path(__file__).resolve().parent.parent / "sons"))
    ap.add_argument("--fps", type=float, default=30.0)
    a = ap.parse_args()

    plano = json.loads(Path(a.plano).read_text(encoding="utf-8-sig"))
    itens = plano["itens"]
    voz = ler_wav(Path(a.voz))
    if voz.shape[1] == 1:
        voz = np.repeat(voz, 2, axis=1)
    voz_rms = rms_ativo_voz(voz)
    total = max(len(voz), int(plano.get("total_f", 0) / a.fps * SR))
    bus = np.zeros((total, 2))
    erros, avisos = 0, 0
    vistos: dict[tuple, int] = {}
    por_cat: list[tuple[int, str, str]] = []
    fade_cauda = int(SR / a.fps)
    fade_ini = int(SR * 0.003)
    print(f"voz: RMS ativo {voz_rms:.1f} dBFS, {len(voz) / SR:.2f} s")
    print("id frame t(s) arquivo pitch ganho(dB) RMS(dBFS) pico(dBFS)")
    for it in sorted(itens, key=lambda i: i["frame"]):
        g = float(it["ganho_db"])
        if not -18.0 <= g <= -12.0:
            print(f"ERRO {it['id']}: ganho {g} dB fora de -18..-12")
            erros += 1
            continue
        p = Path(a.sons) / it["categoria"] / it["arquivo"]
        if not p.exists():
            print(f"ERRO {it['id']}: arquivo {p} nao existe")
            erros += 1
            continue
        x = ler_wav(p)[:, 0]
        pit = float(it.get("pitch_st", 0))
        x = variar(x, pit)
        idx_pico = int(np.argmax(np.abs(x)))
        rms = float(np.sqrt((x**2).mean()))
        k = 10 ** ((voz_rms + g - db(rms)) / 20)
        x = x * k
        n = len(x)
        fi = min(fade_ini, n // 4)
        fc = min(fade_cauda, n // 2)
        x[:fi] *= np.linspace(0, 1, fi)
        x[-fc:] *= np.linspace(1, 0, fc)
        ini = int(round(it["frame"] / a.fps * SR)) - idx_pico
        if ini < 0:
            ini = 0
        fim = min(ini + n, total)
        bus[ini:fim, 0] += x[: fim - ini]
        bus[ini:fim, 1] += x[: fim - ini]
        chave = (it["arquivo"], round(pit, 2))
        if chave in vistos and (it["frame"] - vistos[chave]) / a.fps < 20:
            print(f"AVISO {it['id']}: {it['arquivo']} (pitch {pit}) repete em menos de 20 s")
            avisos += 1
        vistos[chave] = it["frame"]
        for f2, c2, i2 in por_cat:
            if c2 == it["categoria"] and abs(f2 - it["frame"]) < 3:
                print(f"ERRO {it['id']}: mesma categoria que {i2} no mesmo instante")
                erros += 1
        por_cat.append((it["frame"], it["categoria"], it["id"]))
        print(
            f"{it['id']} {it['frame']} {it['frame'] / a.fps:.2f} {it['arquivo']} {pit:+.0f} {g:.0f} "
            f"{db(float(np.sqrt((x**2).mean()))):.1f} {db(float(np.abs(x).max())):.1f}"
        )
    mix = bus.copy()
    mix[: len(voz)] += voz
    pico = float(np.abs(mix).max())
    teto = 10 ** (-1.0 / 20)
    if pico > teto:
        s = teto / pico
        mix *= s
        print(f"AVISO: mix acima de -1 dBTP, reduzido {db(s):.2f} dB")
        avisos += 1
    saida = Path(a.saida)
    gravar_wav(saida, mix)
    gravar_wav(saida.with_name(saida.stem + "_sfx.wav"), bus)
    print(f"mix: pico {db(float(np.abs(mix).max())):.1f} dBFS | {len(itens)} sons | {avisos} avisos | {erros} erros")
    return 1 if erros else 0


if __name__ == "__main__":
    sys.exit(main())
