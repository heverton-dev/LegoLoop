"""Auditoria e instalacao automatica de dependencias da skill legoloop-pagina-viva-v1."""
from __future__ import annotations

import argparse
import os
import platform
import shutil
import subprocess
import sys
from pathlib import Path

SKILL_DIR = Path(__file__).resolve().parent.parent
REQ_FILE = SKILL_DIR / "requirements.txt"
DEFAULT_WHISPER_MODEL = Path(r"C:\Users\trcnologia\tools\whisper-cpp\models\ggml-base.bin")


def find_kokoro_python() -> Path | None:
    """Localiza o interpretador Python dedicado ao Kokoro ou o atual se tiver o pacote."""
    candidates = [
        Path(r"C:\Users\trcnologia\tools\kokoro\.venv\Scripts\python.exe"),
        Path.home() / "tools" / "kokoro" / ".venv" / ("Scripts/python.exe" if platform.system() == "Windows" else "bin/python"),
        Path(sys.executable),
    ]
    for cand in candidates:
        if not cand.exists():
            continue
        res = subprocess.run(
            [str(cand), "-c", "import kokoro, soundfile, numpy; print(kokoro.__file__)"],
            capture_output=True, text=True,
        )
        if res.returncode == 0:
            return cand
    return None


def install_kokoro_requirements() -> Path | None:
    """Instala requirements.txt no venv dedicado via uv ou pip quando ausente."""
    if not REQ_FILE.exists():
        return None
    target_dir = Path(r"C:\Users\trcnologia\tools\kokoro\.venv") if platform.system() == "Windows" else Path.home() / "tools" / "kokoro" / ".venv"
    target_py = target_dir / ("Scripts/python.exe" if platform.system() == "Windows" else "bin/python")
    uv_bin = shutil.which("uv")

    if not target_py.exists():
        target_dir.parent.mkdir(parents=True, exist_ok=True)
        if uv_bin:
            subprocess.run([uv_bin, "venv", str(target_dir), "--python", "3.11"], check=False)
        else:
            subprocess.run([sys.executable, "-m", "venv", str(target_dir)], check=False)

    if target_py.exists():
        if uv_bin:
            subprocess.run([uv_bin, "pip", "install", "--python", str(target_py), "-r", str(REQ_FILE)], check=False)
        else:
            subprocess.run([str(target_py), "-m", "pip", "install", "-r", str(REQ_FILE)], check=False)
    return find_kokoro_python()


def check_cli(name: str, args: list[str]) -> tuple[str, str]:
    """Verifica binario CLI no PATH e retorna status e versao resumida."""
    exe = shutil.which(name)
    if not exe:
        return "MISSING", "-"
    res = subprocess.run([exe, *args], capture_output=True, text=True)
    out = (res.stdout or res.stderr or "").strip().splitlines()
    first = out[0][:60] if out else exe
    return ("READY" if res.returncode == 0 else "WARN"), first


def main() -> None:
    parser = argparse.ArgumentParser(description="Preflight Passo 0 - legoloop-pagina-viva-v1")
    parser.add_argument("--install", action="store_true", help="Instala requirements.txt se Kokoro estiver ausente")
    args = parser.parse_args()

    print(f"OS: {platform.system()} {platform.release()} ({platform.machine()})")
    kokoro_py = find_kokoro_python()
    kokoro_status = "READY" if kokoro_py else "MISSING"
    if not kokoro_py and args.install:
        kokoro_py = install_kokoro_requirements()
        kokoro_status = "INSTALLED" if kokoro_py else "MISSING"

    rows = [
        ("kokoro (pm_santa OBRIGATORIO)", kokoro_status, str(kokoro_py or "instalar requirements.txt")),
        ("ffmpeg", *check_cli("ffmpeg", ["-version"])),
        ("whisper-cli", *check_cli("whisper-cli", ["--help"])),
        ("yt-dlp", *check_cli("yt-dlp", ["--version"])),
        ("node", *check_cli("node", ["--version"])),
        ("uv", *check_cli("uv", ["--version"])),
    ]

    if platform.system() == "Windows":
        w_ok = "READY" if DEFAULT_WHISPER_MODEL.exists() else "MISSING"
        rows.append(("whisper ggml-base.bin", w_ok, str(DEFAULT_WHISPER_MODEL)))

    print(f"{'COMPONENTE':<32} | {'STATUS':<10} | {'DETALHE'}")
    print("-" * 80)
    for comp, st, det in rows:
        print(f"{comp:<32} | {st:<10} | {det}")

    if not kokoro_py:
        raise SystemExit("BLOQUEIO: Kokoro (pm_santa) e requisito obrigatorio (sine qua non) e nao foi localizado.")


if __name__ == "__main__":
    main()
