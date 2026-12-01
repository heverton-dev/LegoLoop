#!/usr/bin/env python3
"""Gera biblioteca inicial de SFX táteis/editoriais (48 kHz WAV) para legoloop-light."""

from __future__ import annotations

import json
import wave
from pathlib import Path

import numpy as np

SR = 48000


def salvar_wav(path: Path, samples: np.ndarray) -> dict:
    path.parent.mkdir(parents=True, exist_ok=True)
    s = np.clip(samples, -0.95, 0.95)
    # Fade 1 frame (~0.015s) nas pontas para zero estalo
    fade = min(int(SR * 0.004), len(s) // 4)
    if fade > 0:
        s[:fade] *= np.linspace(0, 1, fade)
        s[-fade:] *= np.linspace(1, 0, fade)
    pcm = (s * 32767.0).astype(np.int16)
    with wave.open(str(path), "wb") as wf:
        wf.setnchannels(1)
        wf.setsampwidth(2)
        wf.setframerate(SR)
        wf.writeframes(pcm.tobytes())
    pico_idx = int(np.argmax(np.abs(s)))
    return {
        "arquivo": path.name,
        "categoria": path.parent.name,
        "duracao_s": round(len(s) / SR, 3),
        "tempo_pico_s": round(pico_idx / SR, 3),
    }


def gerar_clique_modular(freq_hz: float, dur_s: float = 0.085) -> np.ndarray:
    t = np.linspace(0, dur_s, int(SR * dur_s), endpoint=False)
    env = np.exp(-t * 58.0)
    tom = np.sin(2 * np.pi * freq_hz * t) * 0.65 + np.sin(2 * np.pi * freq_hz * 2.02 * t) * 0.25
    transiente = np.random.default_rng(int(freq_hz)).normal(0, 1, len(t)) * np.exp(-t * 280.0) * 0.35
    return (tom * env + transiente) * 0.72


def gerar_trava_45() -> np.ndarray:
    dur_s = 0.22
    t = np.linspace(0, dur_s, int(SR * dur_s), endpoint=False)
    # Clique firme + acorde suave de confirmação
    env_click = np.exp(-t * 42.0)
    env_body = np.exp(-t * 14.0)
    click = np.sin(2 * np.pi * 1120 * t) * env_click * 0.5
    body = (np.sin(2 * np.pi * 523.25 * t) * 0.45 + np.sin(2 * np.pi * 783.99 * t) * 0.30) * env_body
    sub = np.sin(2 * np.pi * 110 * t) * np.exp(-t * 26.0) * 0.45
    return (click + body + sub) * 0.78


def gerar_whoosh(dur_s: float = 0.42, f_ini: float = 220.0, f_pico: float = 1100.0) -> np.ndarray:
    n = int(SR * dur_s)
    t = np.linspace(0, dur_s, n, endpoint=False)
    # Envelope assimétrico: pico em 65%
    pico = dur_s * 0.65
    env = np.where(t < pico, (t / pico) ** 1.8, np.exp(-(t - pico) * 14.0))
    rng = np.random.default_rng(42)
    ruido = rng.normal(0, 1, n)
    # Filtro passa-baixa simples com média móvel para textura de ar limpa
    kernel = np.hanning(31)
    kernel /= kernel.sum()
    ar = np.convolve(ruido, kernel, mode="same")
    sweep_f = f_ini + (f_pico - f_ini) * (t / dur_s)
    fase = 2 * np.pi * np.cumsum(sweep_f) / SR
    tom_ar = np.sin(fase) * 0.14
    return (ar * 0.7 + tom_ar) * env * 0.65


def gerar_pop(freq: float = 680.0, dur_s: float = 0.095) -> np.ndarray:
    t = np.linspace(0, dur_s, int(SR * dur_s), endpoint=False)
    f = freq * (1.0 + 0.55 * np.exp(-t * 45.0))
    fase = 2 * np.pi * np.cumsum(f) / SR
    env = np.exp(-t * 38.0)
    return np.sin(fase) * env * 0.72


def gerar_ding(dur_s: float = 0.48) -> np.ndarray:
    t = np.linspace(0, dur_s, int(SR * dur_s), endpoint=False)
    env = np.exp(-t * 8.5)
    return (np.sin(2 * np.pi * 880 * t) * 0.5 + np.sin(2 * np.pi * 1318.5 * t) * 0.35) * env * 0.55


def main() -> None:
    base = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\docs\edicoes-video\_ferramentas\sons")
    indice = []
    indice.append(salvar_wav(base / "clique" / "bloco_01.wav", gerar_clique_modular(520.0)))
    indice.append(salvar_wav(base / "clique" / "bloco_02.wav", gerar_clique_modular(620.0)))
    indice.append(salvar_wav(base / "clique" / "bloco_03.wav", gerar_clique_modular(740.0)))
    indice.append(salvar_wav(base / "impacto" / "trava_45.wav", gerar_trava_45()))
    indice.append(salvar_wav(base / "whoosh" / "whoosh_editorial.wav", gerar_whoosh(0.40, 200.0, 980.0)))
    indice.append(salvar_wav(base / "whoosh" / "whoosh_rapido.wav", gerar_whoosh(0.28, 320.0, 1450.0)))
    indice.append(salvar_wav(base / "pop" / "pop_card.wav", gerar_pop(640.0)))
    indice.append(salvar_wav(base / "pop" / "pop_tag.wav", gerar_pop(840.0)))
    indice.append(salvar_wav(base / "ding" / "confirm_suave.wav", gerar_ding()))

    idx_path = base / "indice.json"
    idx_path.write_text(json.dumps(indice, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"OK: {len(indice)} SFX gerados e indexados em {idx_path}")


if __name__ == "__main__":
    main()
