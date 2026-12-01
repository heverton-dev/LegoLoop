#!/usr/bin/env python3
"""Sintetiza narração Edge-TTS (WAV 48 kHz) a partir de Docs/roteiro_vNN.md e extrai [NOTA: ...]."""

from __future__ import annotations

import argparse
import asyncio
import json
import os
import re
import subprocess
import sys
import tempfile
from pathlib import Path

import edge_tts

VOZES = {
    "thalita": "pt-BR-ThalitaMultilingualNeural",
    "antonio": "pt-BR-AntonioNeural",
    "francisca": "pt-BR-FranciscaNeural",
}

PRONUNCIA_EXTRA = {
    "BCB SGS": "Bê-Cê-Bê Ésse-Gê-Ésse",
    "IPCA": "Í-Pê-Cê-Á",
    "IGP-M": "Í-Gê-Pê-Ême",
    "PTAX": "Pê-Táx",
    "CDI": "Cê-Dê-Í",
    "MCP": "Ême-Cê-Pê",
    "API REST": "Á-Pê-Í Rést",
    "API": "Á-Pê-Í",
    "Studio Terminal": "Estúdio Términal",
    "Studio Launcher": "Estúdio Láuncher",
    "Studio Apps": "Estúdio Éps",
    "watchlists": "uótch-lísts",
}


def carregar_dicionario(caminho: Path) -> dict[str, str]:
    mapa = dict(PRONUNCIA_EXTRA)
    if caminho.exists():
        dados = json.loads(caminho.read_text(encoding="utf-8"))
        for k, v in dados.get("substituicoes", {}).items():
            mapa[k] = v
    return mapa


def aplicar_pronuncia(texto: str, mapa: dict[str, str]) -> str:
    resultado = texto
    for termo in sorted(mapa.keys(), key=len, reverse=True):
        padrao = re.compile(rf"(?<!\w){re.escape(termo)}(?!\w)")
        resultado = padrao.sub(mapa[termo], resultado)
    return resultado


def parse_roteiro(md_path: Path) -> tuple[list[dict], list[dict]]:
    linhas = md_path.read_text(encoding="utf-8").splitlines()
    cenas: list[dict] = []
    notas: list[dict] = []
    cena_atual: dict | None = None
    nota_idx = 0

    for linha in linhas:
        s = linha.strip()
        if s.startswith("## "):
            if cena_atual and cena_atual["falas"]:
                cenas.append(cena_atual)
            cena_atual = {"titulo": s[3:].strip(), "falas": []}
            continue
        if cena_atual is None:
            continue
        if not s or s.startswith("---"):
            continue
        for m in re.finditer(r"\[NOTA:\s*(.*?)\]", s):
            nota_idx += 1
            notas.append({
                "id": f"n{nota_idx:02d}",
                "cena": cena_atual["titulo"],
                "texto": m.group(1).strip(),
                "origem": "roteiro",
            })
        limpa = re.sub(r"\[NOTA:\s*.*?\]", "", s).strip()
        if limpa:
            cena_atual["falas"].append(limpa)

    if cena_atual and cena_atual["falas"]:
        cenas.append(cena_atual)
    return cenas, notas


def proxima_versao(pasta_narracao: Path) -> tuple[int, Path]:
    pasta_narracao.mkdir(parents=True, exist_ok=True)
    v = 1
    while (pasta_narracao / f"voz_v{v:02d}.wav").exists():
        v += 1
    return v, pasta_narracao / f"voz_v{v:02d}.wav"


async def sintetizar_cenas(cenas: list[dict], voz: str, mapa: dict[str, str], tmpdir: Path) -> list[Path]:
    arquivos: list[Path] = []
    for idx, cena in enumerate(cenas, start=1):
        texto_original = " ".join(cena["falas"])
        texto_tts = aplicar_pronuncia(texto_original, mapa)
        mp3_out = tmpdir / f"cena_{idx:02d}.mp3"
        comm = edge_tts.Communicate(texto_tts, voice=voz)
        await comm.save(str(mp3_out))
        arquivos.append(mp3_out)
    return arquivos


def montar_wav_final(mp3s: list[Path], wav_out: Path, pausa_s: float, tmpdir: Path) -> float:
    pausa_wav = tmpdir / "pausa.wav"
    subprocess.run(
        [
            "ffmpeg", "-y", "-f", "lavfi", "-i", "anullsrc=r=48000:cl=mono",
            "-t", f"{pausa_s:.3f}", "-c:a", "pcm_s16le", str(pausa_wav),
        ],
        check=True,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    lista = tmpdir / "concat.txt"
    partes: list[Path] = []
    for idx, mp3 in enumerate(mp3s):
        w = tmpdir / f"cena_{idx:02d}.wav"
        subprocess.run(
            [
                "ffmpeg", "-y", "-i", str(mp3),
                "-ar", "48000", "-ac", "1",
                "-af", "afade=t=in:st=0:d=0.02",
                "-c:a", "pcm_s16le", str(w),
            ],
            check=True,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
        )
        partes.append(w)
        if idx < len(mp3s) - 1:
            partes.append(pausa_wav)

    with lista.open("w", encoding="utf-8") as fh:
        for p in partes:
            safe = str(p).replace("\\", "/").replace("'", "'\\''")
            fh.write(f"file '{safe}'\n")

    bruto = tmpdir / "bruto.wav"
    subprocess.run(
        ["ffmpeg", "-y", "-f", "concat", "-safe", "0", "-i", str(lista), "-c:a", "pcm_s16le", str(bruto)],
        check=True,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    subprocess.run(
        [
            "ffmpeg", "-y", "-i", str(bruto),
            "-af", "loudnorm=I=-14:TP=-1.0:LRA=11",
            "-ar", "48000", "-ac", "1", "-c:a", "pcm_s16le", str(wav_out),
        ],
        check=True,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    probe = subprocess.run(
        [
            "ffprobe", "-v", "error", "-show_entries", "format=duration",
            "-of", "default=noprint_wrappers=1:nokey=1", str(wav_out),
        ],
        check=True,
        capture_output=True,
        text=True,
    )
    return float(probe.stdout.strip())


def atualizar_estado(pasta: Path, roteiro_rel: str, wav_rel: str, versao: int, voz: str, duracao: float, cenas: list[dict], notas: list[dict]) -> None:
    arq = pasta / "_AGENTS" / "projeto.json"
    dados = json.loads(arq.read_text(encoding="utf-8"))
    dados["roteiro"] = {
        "arquivo": roteiro_rel,
        "versao_audio": versao,
        "voz": voz,
        "audio_wav": wav_rel,
        "duracao_s": round(duracao, 2),
        "total_cenas": len(cenas),
    }
    outras_notas = [n for n in dados.get("notas_edicao", []) if n.get("origem") != "roteiro"]
    dados["notas_edicao"] = outras_notas + notas
    dados.setdefault("etapas", {})["roteiro"] = "aguardando_aprovacao"
    fd, tmp = tempfile.mkstemp(dir=str(arq.parent), prefix=".tmp_", suffix=".json")
    with os.fdopen(fd, "w", encoding="utf-8") as fh:
        json.dump(dados, fh, ensure_ascii=False, indent=2)
        fh.write("\n")
    os.replace(tmp, arq)


def main() -> None:
    parser = argparse.ArgumentParser(description="Sintetiza narração Edge-TTS a partir de roteiro Markdown.")
    parser.add_argument("pasta", help="Pasta raiz do projeto de vídeo")
    parser.add_argument("--roteiro", default="Docs/roteiro_v01.md", help="Caminho relativo do roteiro")
    parser.add_argument("--voz", default="thalita", help="thalita | antonio | francisca | nome neural completo")
    parser.add_argument("--pausa", type=float, default=0.35, help="Pausa em segundos entre cenas")
    parser.add_argument("--pronuncia", default="docs/motion-style/pronuncia_ptbr.json", help="JSON de pronúncia PT-BR")
    args = parser.parse_args()

    pasta = Path(args.pasta).resolve()
    roteiro_path = pasta / args.roteiro
    if not roteiro_path.exists():
        print(f"ERRO: roteiro não encontrado em {roteiro_path}", file=sys.stderr)
        sys.exit(2)

    voz = VOZES.get(args.voz.lower(), args.voz)
    mapa = carregar_dicionario(Path(args.pronuncia))
    cenas, notas = parse_roteiro(roteiro_path)
    if not cenas:
        print("ERRO: nenhuma cena com fala encontrada no roteiro.", file=sys.stderr)
        sys.exit(2)

    versao, wav_out = proxima_versao(pasta / "_AGENTS" / "narracao")
    with tempfile.TemporaryDirectory(prefix="edgetts_") as td:
        tmpdir = Path(td)
        mp3s = asyncio.run(sintetizar_cenas(cenas, voz, mapa, tmpdir))
        duracao = montar_wav_final(mp3s, wav_out, args.pausa, tmpdir)

    wav_rel = str(wav_out.relative_to(pasta)).replace("\\", "/")
    atualizar_estado(pasta, args.roteiro, wav_rel, versao, voz, duracao, cenas, notas)
    print(f"OK: {wav_out} ({duracao:.2f}s) | {len(cenas)} cenas | {len(notas)} notas extraídas | voz={voz}")


if __name__ == "__main__":
    main()
