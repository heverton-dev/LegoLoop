"""Auditoria e instalacao automatica de dependencias da skill legoloop-video-estudio."""
from __future__ import annotations

import argparse
import json
import os
import platform
import shutil
import subprocess
import sys
import tempfile
import urllib.error
import urllib.request
from pathlib import Path

SKILL_DIR = Path(__file__).resolve().parent.parent
REQ_FILE = SKILL_DIR / "requirements.txt"
WHISPER_MODEL_URL = "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.bin"

MOTORES_SUPORTADOS = [
    "auto",
    "flow",
    "flow-music",
    "museai",
    "google-vids",
    "filme-py",
    "threejs",
    "blender",
    "diagrama-svg-canvas",
    "hyperframes",
    "remotion",
    "blender-threejs-hyperframes",
]

CDP_MOTORS = {"flow", "flow-music", "museai", "google-vids"}
BLENDER_MOTORS = {"blender", "blender-threejs-hyperframes"}

PKG_HINTS = {
    "ffmpeg": {"Windows": "winget install Gyan.FFmpeg", "Darwin": "brew install ffmpeg", "Linux": "sudo apt-get install -y ffmpeg"},
    "yt-dlp": {"Windows": "winget install yt-dlp.yt-dlp", "Darwin": "brew install yt-dlp", "Linux": "sudo apt-get install -y yt-dlp"},
    "node": {"Windows": "winget install OpenJS.NodeJS.LTS", "Darwin": "brew install node", "Linux": "sudo apt-get install -y nodejs npm"},
    "uv": {"Windows": "winget install astral-sh.uv", "Darwin": "brew install uv", "Linux": "curl -LsSf https://astral.sh/uv/install.sh | sh"},
    "whisper-cli": {"Windows": "winget install Whisper.cpp", "Darwin": "brew install whisper-cpp", "Linux": "sudo apt-get install -y whisper.cpp"},
    "blender": {"Windows": "winget install BlenderFoundation.Blender", "Darwin": "brew install --cask blender", "Linux": "sudo apt-get install -y blender"},
}

WINGET_IDS = {
    "ffmpeg": "Gyan.FFmpeg",
    "yt-dlp": "yt-dlp.yt-dlp",
    "node": "OpenJS.NodeJS.LTS",
    "uv": "astral-sh.uv",
    "whisper-cli": "Whisper.cpp",
    "blender": "BlenderFoundation.Blender",
}


def default_whisper_model() -> Path:
    """Resolve o caminho portável do modelo whisper-cpp via env ou Path.home()."""
    env_path = os.environ.get("LEGOLOOP_WHISPER_MODEL", "").strip()
    if env_path:
        return Path(env_path).expanduser()
    return Path.home() / "tools" / "whisper-cpp" / "models" / "ggml-base.bin"


def default_kokoro_venv() -> Path:
    """Resolve o diretório portável do venv Kokoro via env ou Path.home()."""
    env_py = os.environ.get("LEGOLOOP_KOKORO_PYTHON", "").strip()
    if env_py:
        return Path(env_py).expanduser().parent.parent
    return Path.home() / "tools" / "kokoro" / ".venv"


def find_kokoro_python() -> Path | None:
    """Localiza o interpretador Python dedicado ao Kokoro validando modulos obrigatorios."""
    candidates: list[Path] = []
    env_py = os.environ.get("LEGOLOOP_KOKORO_PYTHON", "").strip()
    if env_py:
        candidates.append(Path(env_py).expanduser())
    venv_rel = "Scripts/python.exe" if platform.system() == "Windows" else "bin/python"
    candidates.extend([
        Path.home() / "tools" / "kokoro" / ".venv" / venv_rel,
        Path(sys.executable),
    ])
    for cand in candidates:
        if not cand.exists():
            continue
        res = subprocess.run(
            [str(cand), "-c", "import kokoro, soundfile, numpy, misaki, espeakng_loader; print(kokoro.__file__)"],
            capture_output=True, text=True,
        )
        if res.returncode == 0:
            return cand
    return None


def install_kokoro_requirements() -> Path | None:
    """Instala requirements.txt no venv dedicado via uv ou pip quando ausente."""
    if not REQ_FILE.exists():
        return None
    target_dir = default_kokoro_venv()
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


def install_system_binary(name: str) -> bool:
    """Tenta instalar binario ausente via gerenciador nativo do OS."""
    sys_name = platform.system()
    if sys_name == "Windows" and shutil.which("winget") and name in WINGET_IDS:
        res = subprocess.run(
            ["winget", "install", "--id", WINGET_IDS[name], "-e", "--silent", "--accept-source-agreements", "--accept-package-agreements"],
            capture_output=True, text=True, check=False,
        )
        return res.returncode == 0
    if sys_name == "Darwin" and shutil.which("brew"):
        cmd = ["brew", "install", "--cask", "blender"] if name == "blender" else ["brew", "install", name]
        return subprocess.run(cmd, capture_output=True, text=True, check=False).returncode == 0
    if sys_name == "Linux":
        pkg = "nodejs" if name == "node" else ("whisper.cpp" if name == "whisper-cli" else name)
        if shutil.which("apt-get"):
            return subprocess.run(["sudo", "apt-get", "install", "-y", pkg], capture_output=True, text=True, check=False).returncode == 0
        if shutil.which("dnf"):
            return subprocess.run(["sudo", "dnf", "install", "-y", pkg], capture_output=True, text=True, check=False).returncode == 0
    return False


def install_whisper_model(dest: Path) -> bool:
    """Baixa o modelo ggml-base.bin para whisper-cpp quando ausente."""
    try:
        dest.parent.mkdir(parents=True, exist_ok=True)
        urllib.request.urlretrieve(WHISPER_MODEL_URL, dest)
        return dest.exists() and dest.stat().st_size > 1_000_000
    except (urllib.error.URLError, OSError):
        return False


def check_cli(name: str, args: list[str]) -> tuple[str, str]:
    """Verifica binario CLI no PATH e retorna status e versao resumida."""
    exe = shutil.which(name)
    if not exe:
        return "MISSING", "-"
    res = subprocess.run([exe, *args], capture_output=True, text=True)
    out = (res.stdout or res.stderr or "").strip().splitlines()
    first = out[0][:60] if out else exe
    return ("READY" if res.returncode == 0 else "WARN"), first


def check_blender(motor: str) -> tuple[str, str]:
    """Verifica Blender quando exigido pelo motor 3D."""
    exe = shutil.which("blender")
    if exe:
        res = subprocess.run([exe, "--version"], capture_output=True, text=True)
        out = (res.stdout or res.stderr or "").strip().splitlines()
        first = out[0][:60] if out else exe
        return ("READY" if res.returncode == 0 else "WARN"), first
    return ("MISSING" if motor in BLENDER_MOTORS else "OPTIONAL"), "necessario apenas para motor blender"


def check_hyperframes() -> tuple[str, str]:
    """Verifica se npx e o pacote hyperframes respondem sem instalar interativamente."""
    npx = shutil.which("npx")
    if not npx:
        return "MISSING", "npx ausente"
    res = subprocess.run([npx, "--no-install", "hyperframes", "--version"], capture_output=True, text=True)
    out = (res.stdout or res.stderr or "").strip().splitlines()
    first = out[0][:60] if out else npx
    return ("READY" if res.returncode == 0 else "WARN"), first


def check_chrome_cdp(cdp_required: bool) -> tuple[str, str]:
    """Verifica Chrome CDP na porta 9222 (obrigatorio para Flow, Flow Music, Museai e Google Vids)."""
    try:
        with urllib.request.urlopen("http://127.0.0.1:9222/json/version", timeout=1.5) as resp:
            if resp.status == 200:
                return "READY", "http://127.0.0.1:9222"
    except (urllib.error.URLError, TimeoutError, OSError):
        pass
    return ("MISSING" if cdp_required else "OPTIONAL"), "porta :9222 (necessaria para Flow, Flow Music, Museai e Google Vids)"


def check_flow_mcp(flow_required: bool) -> tuple[str, str]:
    """Verifica configuracao/binario do flow-mcp (opcional fora do motor Flow)."""
    flow_bin = shutil.which("flow-mcp") or os.environ.get("LEGOLOOP_FLOW_MCP", "").strip()
    if flow_bin:
        return "READY", str(flow_bin)
    return ("WARN" if flow_required else "OPTIONAL"), "configurado no harness MCP"


def check_flow_music(cdp_ready: bool, cdp_required: bool) -> tuple[str, str]:
    """Audita disponibilidade do Flow Music (trilhas e SFX gratuitos via Chrome CDP :9222)."""
    if cdp_ready:
        return "READY", "Chrome CDP :9222 ativo para trilhas e SFX"
    return ("MISSING" if cdp_required else "OPTIONAL"), "requer Chrome CDP :9222 e login web"


def check_flow_lock(flow_required: bool) -> tuple[str, str]:
    """Verifica lock global exclusivo do Google Flow (AC-ROTAS-20)."""
    lock_path = Path(tempfile.gettempdir()) / "legoloop-flow.lock"
    if lock_path.exists():
        try:
            owner = lock_path.read_text(encoding="utf-8", errors="ignore").strip()[:60]
        except OSError:
            owner = "ocupado"
        return "BUSY", f"{lock_path} ({owner or 'ocupado'})"
    return ("READY" if flow_required else "OPTIONAL"), str(lock_path)


def build_next_user_action(rows: list[dict[str, str]], cdp_required: bool) -> list[str]:
    """Gera instrucoes guiadas para a LLM conduzir setup/login quando houver bloqueios."""
    actions: list[str] = []
    sys_name = platform.system()
    by_name = {r["name"]: r for r in rows}

    if cdp_required and by_name.get("chrome cdp :9222", {}).get("status") == "MISSING":
        if sys_name == "Windows":
            cmd = r'Start-Process "chrome.exe" "--remote-debugging-port=9222 --user-data-dir=$env:LOCALAPPDATA\Google\Chrome\LegoLoopCDP"'
        elif sys_name == "Darwin":
            cmd = 'open -na "Google Chrome" --args --remote-debugging-port=9222 --user-data-dir="$HOME/.legoloop-cdp"'
        else:
            cmd = 'google-chrome --remote-debugging-port=9222 --user-data-dir="$HOME/.legoloop-cdp" &'
        actions.append(f"Iniciar Chrome com depuracao na porta :9222: {cmd}")
        actions.append("Fazer login web no servico escolhido (Google Flow / Flow Music / Museai / Google Vids) e confirmar para revalidar o preflight.")

    if by_name.get("flow lock", {}).get("status") == "BUSY":
        actions.append("Aguardar a sessao paralela encerrar ou liberar o lock em %TEMP%/legoloop-flow.lock (AC-ROTAS-20).")

    for comp_name, hints in PKG_HINTS.items():
        if by_name.get(comp_name, {}).get("status") == "MISSING":
            hint = hints.get(sys_name, hints["Linux"])
            actions.append(f"Instalar {comp_name}: {hint}")

    if by_name.get("whisper ggml-base.bin", {}).get("status") == "MISSING":
        actions.append(f"Baixar modelo ggml-base.bin de {WHISPER_MODEL_URL} para {default_whisper_model()}")

    return actions


def main() -> None:
    parser = argparse.ArgumentParser(description="Preflight Passo 0 - legoloop-video-estudio")
    parser.add_argument("--install", action="store_true", help="Instala requirements.txt e dependencias ausentes por OS")
    parser.add_argument("--motor", default="auto", choices=MOTORES_SUPORTADOS, help="Motor visual/sonoro selecionado")
    parser.add_argument("--creditos", type=int, default=-1, help="Teto de creditos Flow (-1 = nao informado)")
    parser.add_argument("--json", action="store_true", help="Imprime relatorio estruturado em JSON")
    parser.add_argument("--out", default="", help="Salva o JSON estruturado no caminho informado (ex: out/00_preflight.json)")
    args = parser.parse_args()

    flow_required = args.motor == "flow" or (args.motor == "auto" and args.creditos > 0)
    cdp_required = args.motor in CDP_MOTORS or (args.motor == "auto" and args.creditos > 0)
    blender_required = args.motor in BLENDER_MOTORS

    kokoro_py = find_kokoro_python()
    kokoro_status = "READY" if kokoro_py else "MISSING"
    if not kokoro_py and args.install:
        kokoro_py = install_kokoro_requirements()
        kokoro_status = "INSTALLED" if kokoro_py else "MISSING"

    cli_specs = [
        ("ffmpeg", ["-version"], "CORE"),
        ("whisper-cli", ["--help"], "CORE"),
        ("yt-dlp", ["--version"], "OPTIONAL"),
        ("node", ["--version"], "CORE"),
        ("uv", ["--version"], "OPTIONAL"),
    ]
    cli_results: dict[str, tuple[str, str]] = {}
    for bin_name, bin_args, tier in cli_specs:
        st, det = check_cli(bin_name, bin_args)
        if st == "MISSING" and args.install:
            if install_system_binary(bin_name):
                st, det = check_cli(bin_name, bin_args)
        cli_results[bin_name] = (st, det)

    whisper_model = default_whisper_model()
    if not whisper_model.exists() and args.install:
        install_whisper_model(whisper_model)
    w_ok = "READY" if whisper_model.exists() else "MISSING"

    blender_st, blender_det = check_blender(args.motor)
    if blender_st == "MISSING" and args.install and blender_required:
        if install_system_binary("blender"):
            blender_st, blender_det = check_blender(args.motor)

    cdp_st, cdp_det = check_chrome_cdp(cdp_required)
    cdp_ready = cdp_st == "READY"
    flow_mcp_st, flow_mcp_det = check_flow_mcp(flow_required)
    flow_music_st, flow_music_det = check_flow_music(cdp_ready, cdp_required)
    flow_lock_st, flow_lock_det = check_flow_lock(flow_required)
    hf_st, hf_det = check_hyperframes()

    components = [
        {"name": "kokoro (pm_santa OBRIGATORIO)", "tier": "CORE", "status": kokoro_status, "detail": str(kokoro_py or "instalar requirements.txt")},
        {"name": "ffmpeg", "tier": "CORE", "status": cli_results["ffmpeg"][0], "detail": cli_results["ffmpeg"][1]},
        {"name": "whisper-cli", "tier": "CORE", "status": cli_results["whisper-cli"][0], "detail": cli_results["whisper-cli"][1]},
        {"name": "whisper ggml-base.bin", "tier": "CORE", "status": w_ok, "detail": str(whisper_model)},
        {"name": "yt-dlp", "tier": "OPTIONAL", "status": cli_results["yt-dlp"][0], "detail": cli_results["yt-dlp"][1]},
        {"name": "node", "tier": "CORE", "status": cli_results["node"][0], "detail": cli_results["node"][1]},
        {"name": "uv", "tier": "OPTIONAL", "status": cli_results["uv"][0], "detail": cli_results["uv"][1]},
        {"name": "hyperframes (npx)", "tier": "OPTIONAL", "status": hf_st, "detail": hf_det},
        {"name": "blender", "tier": "MOTOR_SPECIFIC" if blender_required else "OPTIONAL", "status": blender_st, "detail": blender_det},
        {"name": "chrome cdp :9222", "tier": "MOTOR_SPECIFIC" if cdp_required else "OPTIONAL", "status": cdp_st, "detail": cdp_det},
        {"name": "flow-mcp", "tier": "MOTOR_SPECIFIC" if flow_required else "OPTIONAL", "status": flow_mcp_st, "detail": flow_mcp_det},
        {"name": "flow-music", "tier": "MOTOR_SPECIFIC" if cdp_required else "OPTIONAL", "status": flow_music_st, "detail": flow_music_det},
        {"name": "flow lock", "tier": "MOTOR_SPECIFIC" if flow_required else "OPTIONAL", "status": flow_lock_st, "detail": flow_lock_det},
    ]

    blocking_missing = [
        c["name"]
        for c in components
        if (c["tier"] == "CORE" and c["status"] == "MISSING")
        or (c["tier"] == "MOTOR_SPECIFIC" and c["status"] in {"MISSING", "BUSY"})
    ]
    next_user_action = build_next_user_action(components, cdp_required)
    exit_code = 0 if not blocking_missing else 1

    payload = {
        "os": f"{platform.system()} {platform.release()} ({platform.machine()})",
        "motor": args.motor,
        "creditos": args.creditos,
        "flow_required": flow_required,
        "cdp_required": cdp_required,
        "components": components,
        "blocking_missing": blocking_missing,
        "next_user_action": next_user_action,
        "exit_code": exit_code,
    }

    if args.out:
        out_path = Path(args.out)
        out_path.parent.mkdir(parents=True, exist_ok=True)
        out_path.write_text(json.dumps(payload, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")

    if args.json:
        print(json.dumps(payload, indent=2, ensure_ascii=False))
    else:
        print(f"OS: {payload['os']}")
        print(f"{'COMPONENTE':<32} | {'TIER':<14} | {'STATUS':<10} | {'DETALHE'}")
        print("-" * 96)
        for c in components:
            print(f"{c['name']:<32} | {c['tier']:<14} | {c['status']:<10} | {c['detail']}")
        if next_user_action:
            print("\nPROXIMAS ACOES:")
            for act in next_user_action:
                print(f"- {act}")

    if exit_code != 0:
        sys.exit(exit_code)


if __name__ == "__main__":
    main()
