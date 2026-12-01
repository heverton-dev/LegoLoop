#!/usr/bin/env python3
"""Inventaria áudio/mídia, detecta silêncios e roda WhisperX na GPU (CUDA) com alinhamento por palavra."""

from __future__ import annotations

import argparse
import json
import os
import re
import subprocess
import sys
import tempfile
from pathlib import Path

import torch
import whisperx


def ffprobe_info(arquivo: Path) -> dict:
    cmd = [
        "ffprobe", "-v", "error", "-show_format", "-show_streams",
        "-of", "json", str(arquivo),
    ]
    out = subprocess.check_output(cmd, text=True, encoding="utf-8")
    raw = json.loads(out)
    dur = float(raw.get("format", {}).get("duration", 0.0))
    info = {"arquivo": str(arquivo), "duracao_s": round(dur, 3), "streams": []}
    for st in raw.get("streams", []):
        info["streams"].append({
            "tipo": st.get("codec_type"),
            "codec": st.get("codec_name"),
            "sample_rate": st.get("sample_rate"),
            "channels": st.get("channels"),
            "width": st.get("width"),
            "height": st.get("height"),
            "r_frame_rate": st.get("r_frame_rate"),
            "avg_frame_rate": st.get("avg_frame_rate"),
        })
    return info


def detectar_silencios(wav: Path, min_dur: float = 0.3, noise_db: str = "-35dB") -> list[dict]:
    cmd = [
        "ffmpeg", "-hide_banner", "-i", str(wav),
        "-af", f"silencedetect=noise={noise_db}:d={min_dur}",
        "-f", "null", "-",
    ]
    proc = subprocess.run(cmd, capture_output=True, text=True, encoding="utf-8", errors="ignore")
    silencios: list[dict] = []
    inicio = None
    for linha in proc.stderr.splitlines():
        m_start = re.search(r"silence_start:\s*([0-9.]+)", linha)
        if m_start:
            inicio = float(m_start.group(1))
        m_end = re.search(r"silence_end:\s*([0-9.]+)\s*\|\s*silence_duration:\s*([0-9.]+)", linha)
        if m_end and inicio is not None:
            silencios.append({
                "inicio": round(inicio, 3),
                "fim": round(float(m_end.group(1)), 3),
                "duracao": round(float(m_end.group(2)), 3),
            })
            inicio = None
    return silencios


def converter_wav16k(entrada: Path, saida: Path) -> None:
    subprocess.run(
        ["ffmpeg", "-y", "-i", str(entrada), "-ar", "16000", "-ac", "1", "-c:a", "pcm_s16le", str(saida)],
        check=True,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )


def formatar_tc(seg: float) -> str:
    m = int(seg // 60)
    s = seg - m * 60
    return f"{m:02d}:{s:05.2f}"


def salvar_estado(pasta: Path, atualizacao: dict) -> None:
    arq = pasta / "_AGENTS" / "projeto.json"
    dados = json.loads(arq.read_text(encoding="utf-8"))
    for k, v in atualizacao.items():
        if k == "etapas":
            dados.setdefault("etapas", {}).update(v)
        else:
            dados[k] = v
    fd, tmp = tempfile.mkstemp(dir=str(arq.parent), prefix=".tmp_", suffix=".json")
    with os.fdopen(fd, "w", encoding="utf-8") as fh:
        json.dump(dados, fh, ensure_ascii=False, indent=2)
        fh.write("\n")
    os.replace(tmp, arq)


def main() -> None:
    parser = argparse.ArgumentParser(description="Roda inventário, silencedetect e WhisperX na GPU.")
    parser.add_argument("pasta", help="Pasta raiz do projeto de vídeo")
    parser.add_argument("--audio", help="Caminho relativo do áudio principal (padrão: do projeto.json)")
    parser.add_argument("--modelo", default="medium", help="Modelo WhisperX (small | medium | large-v3-turbo)")
    args = parser.parse_args()

    pasta = Path(args.pasta).resolve()
    estado = json.loads((pasta / "_AGENTS" / "projeto.json").read_text(encoding="utf-8"))

    audio_rel = args.audio or estado.get("roteiro", {}).get("audio_wav")
    if not audio_rel:
        print("ERRO: nenhum áudio principal definido (--audio ou roteiro.audio_wav).", file=sys.stderr)
        sys.exit(2)
    audio_path = pasta / audio_rel
    if not audio_path.exists():
        print(f"ERRO: áudio não encontrado em {audio_path}", file=sys.stderr)
        sys.exit(2)

    device = "cuda" if torch.cuda.is_available() else "cpu"
    compute_type = "float16" if device == "cuda" else "int8"
    print(f"DEVICE: {device} ({compute_type}) | MODELO: {args.modelo}", flush=True)

    info_audio = ffprobe_info(audio_path)
    silencios = detectar_silencios(audio_path)

    out_dir = pasta / "_AGENTS" / "transcricao"
    out_dir.mkdir(parents=True, exist_ok=True)
    wav16 = out_dir / "audio_16k.wav"
    converter_wav16k(audio_path, wav16)

    model = whisperx.load_model(args.modelo, device, compute_type=compute_type, language="pt")
    audio_np = whisperx.load_audio(str(wav16))
    result = model.transcribe(audio_np, batch_size=8, language="pt")

    model_a, metadata = whisperx.load_align_model(language_code="pt", device=device)
    aligned = whisperx.align(
        result["segments"], model_a, metadata, audio_np, device, return_char_alignments=False
    )

    palavras_json = out_dir / "palavras.json"
    palavras_json.write_text(json.dumps(aligned, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")

    linhas_frases: list[str] = []
    total_palavras = 0
    fim_anterior = 0.0
    for idx, seg in enumerate(aligned.get("segments", []), start=1):
        ini = float(seg.get("start", 0.0))
        fim = float(seg.get("end", 0.0))
        pausa = ini - fim_anterior
        if idx > 1 and pausa >= 0.3:
            linhas_frases.append(f"  [pausa {pausa:.2f}s]")
        texto = str(seg.get("text", "")).strip()
        total_palavras += len(seg.get("words", []))
        linhas_frases.append(f"[{formatar_tc(ini)} -> {formatar_tc(fim)}] (seg{idx:02d}) {texto}")
        fim_anterior = fim

    frases_txt = out_dir / "frases.txt"
    frases_txt.write_text("\n".join(linhas_frases) + "\n", encoding="utf-8")

    silencios_json = out_dir / "silencios.json"
    silencios_json.write_text(json.dumps(silencios, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")

    salvar_estado(
        pasta,
        {
            "midia": {
                "audio_principal": audio_rel,
                "duracao_s": info_audio["duracao_s"],
                "info": info_audio,
            },
            "transcricao": {
                "device": device,
                "modelo": args.modelo,
                "palavras_json": "_AGENTS/transcricao/palavras.json",
                "frases_txt": "_AGENTS/transcricao/frases.txt",
                "silencios_json": "_AGENTS/transcricao/silencios.json",
                "total_segmentos": len(aligned.get("segments", [])),
                "total_palavras": total_palavras,
                "total_silencios": len(silencios),
            },
            "etapas": {
                "roteiro": "concluido",
                "preparar": "concluido",
            },
        },
    )
    print(f"OK: {len(aligned.get('segments', []))} segmentos | {total_palavras} palavras alinhadas | {len(silencios)} silêncios | {frases_txt}")


if __name__ == "__main__":
    main()
