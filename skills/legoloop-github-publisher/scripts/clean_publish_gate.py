#!/usr/bin/env python3
"""
legoloop-github-publisher - portao deterministico de publicacao limpa.
Python 3.9+ stdlib pura. Auditoria somente leitura sobre o espaco de trabalho.

Subcomandos:
  classificar      Separa os arquivos em essencial, sanitizar e local (nao muda nada).
  isolar           Isolamento nao destrutivo: bloco no .gitignore, git rm --cached
                   e .env.example. Sem --aplicar, so mostra o plano.
  audit            Procura artefatos proibidos, segredos, caminhos locais, referencias
                   fantasma, vazamento no historico e falta de onboarding. Emite o
                   manifest_sha256 para a aprovacao humana.
  snapshot         Estrategia C: copia so os arquivos publicaveis para um repositorio
                   novo, sem historico (use quando o historico vazou segredo).
  gen-env-example  Gera .env.example sem valores a partir do .env local.
  clean-room       Exporta os arquivos publicaveis para uma pasta temporaria e roda a
                   verificacao de sintaxe e de build da pilha detectada.
  verify-hash      Confere se os arquivos ainda batem com o manifest_sha256 aprovado.
  publicar         Confere o hash, faz commit e, com --push, envia ao remoto.

A opcao global --saida grava o resultado em JSON com a chave exit_code.
"""

import argparse
import fnmatch
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path
from typing import Any, Dict, List, Optional, Set, Tuple

FORBIDDEN_DIR_NAMES: Set[str] = {
    ".agent", ".agents", ".claude", ".cursor", ".codex", ".windsurf",
    ".antigravity", ".opencode", ".gemini", "kanban", "scratchpad",
    "local_tests", "playground", "sandbox", ".pytest_cache", "__pycache__",
    "node_modules", ".venv", "venv",
}

FORBIDDEN_PATH_PREFIXES: Tuple[str, ...] = (
    "docs/specs/", "docs/planning/", "docs/design/extra/",
    "specs/", "prompts/", "tmp/", "temp/", ".tmp/",
)

FORBIDDEN_FILE_GLOBS: Tuple[str, ...] = (
    ".env", ".env.local", ".env.*.local", ".env.production", ".env.development",
    "*.pem", "*.key", "*.p12", "*.pfx", "*.jks", "id_rsa", "id_ed25519",
    "credentials.json", "service-account*.json", "secrets.yaml", "secrets.json",
    "CLAUDE.local.md", ".cursorrules", ".cursorignore", ".aider*",
    "*.prompt.md", ".DS_Store", "Thumbs.db", "*.log", "*.bak", "*.old", "*.dump",
)

HISTORY_SENSITIVE_GLOBS: Tuple[str, ...] = (
    ".env", ".env.local", ".env.production", "*.pem", "*.key",
    "id_rsa", "id_ed25519", "credentials.json", "service-account*.json",
    "secrets.yaml", "secrets.json",
)

SECRET_PATTERNS: List[Tuple[str, "re.Pattern[str]"]] = [
    ("aws_access_key", re.compile(r"AKIA[0-9A-Z]{16}")),
    ("github_pat", re.compile(r"gh[pousr]_[A-Za-z0-9_]{36,}")),
    ("openai_key", re.compile(r"sk-[A-Za-z0-9]{20,}")),
    ("anthropic_key", re.compile(r"sk-ant-[A-Za-z0-9\-_]{20,}")),
    ("google_api_key", re.compile(r"AIza[0-9A-Za-z\-_]{35}")),
    ("slack_token", re.compile(r"xox[baprs]-[0-9A-Za-z\-]{10,}")),
    ("stripe_live_key", re.compile(r"sk_live_[0-9a-zA-Z]{24,}")),
    ("private_key_block", re.compile(r"-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----")),
    ("generic_secret_assign", re.compile(
        r"(?i)\b(?:api_key|apikey|secret_key|access_token|auth_token|db_password|database_password)\s*[:=]\s*['\"]([A-Za-z0-9_\-/+=]{16,})['\"]"
    )),
]

LOCAL_PATH_PATTERNS: List[Tuple[str, "re.Pattern[str]"]] = [
    ("windows_user_path", re.compile(r"[A-Za-z]:\\Users\\[^\s\"'<>]+")),
    ("macos_user_path", re.compile(r"/Users/[A-Za-z0-9._-]+/[^\s\"'<>]+")),
    ("linux_home_path", re.compile(r"/home/[A-Za-z0-9._-]+/[^\s\"'<>]+")),
]

GHOST_REF_PATTERN = re.compile(
    r"(?:\.agent/|\.claude/|\.cursor/|\.codex/|\.antigravity/|docs/specs/|docs/planning/|kanban/)"
)

TEXT_EXTENSIONS: Set[str] = {
    ".py", ".go", ".js", ".ts", ".tsx", ".jsx", ".html", ".css", ".scss",
    ".json", ".yaml", ".yml", ".toml", ".md", ".txt", ".sh", ".ps1",
    ".sql", ".env", ".example", ".dockerfile", ".conf", ".ini", ".xml",
}

MAX_SCAN_BYTES = 1_048_576  # 1 MB por arquivo
MARCA_INICIO = "# >>> legoloop-github-publisher >>>"
MARCA_FIM = "# <<< legoloop-github-publisher <<<"
PASTAS_PESADAS: Set[str] = {".git", "node_modules", ".venv", "venv"}

Resultado = Tuple[int, Dict[str, Any]]


def run_cmd(args: List[str], cwd: Path) -> Tuple[int, str, str]:
    try:
        proc = subprocess.run(
            args, cwd=str(cwd), capture_output=True, text=True,
            encoding="utf-8", errors="replace", timeout=120, stdin=subprocess.DEVNULL,
        )
        return proc.returncode, proc.stdout, proc.stderr
    except FileNotFoundError:
        return 127, "", f"Command not found: {args[0]}"
    except subprocess.TimeoutExpired:
        return 124, "", f"Command timed out: {' '.join(args)}"


def is_git_repo(repo_dir: Path) -> bool:
    code, out, _ = run_cmd(["git", "rev-parse", "--is-inside-work-tree"], repo_dir)
    return code == 0 and out.strip() == "true"


def get_candidate_files(repo_dir: Path) -> Tuple[List[str], str]:
    """Devolve os caminhos relativos (POSIX) elegiveis para publicacao."""
    if is_git_repo(repo_dir):
        code1, out1, _ = run_cmd(["git", "ls-files", "-z"], repo_dir)
        code2, out2, _ = run_cmd(["git", "ls-files", "--others", "--exclude-standard", "-z"], repo_dir)
        if code1 == 0 and code2 == 0:
            raw = [p for p in (out1 + out2).split("\0") if p]
            existing = sorted({p.replace("\\", "/") for p in raw if (repo_dir / p).is_file()})
            return existing, "git_index_and_unignored"
    collected: List[str] = []
    for root, dirs, files in os.walk(repo_dir):
        dirs[:] = [d for d in dirs if d != ".git"]
        for fname in files:
            collected.append((Path(root) / fname).relative_to(repo_dir).as_posix())
    return sorted(collected), "filesystem_walk"


def is_forbidden_path(rel_path: str) -> Optional[str]:
    parts = rel_path.split("/")
    fname = parts[-1]
    if fname == ".env.example":
        return None
    for part in parts[:-1]:
        if part in FORBIDDEN_DIR_NAMES:
            return f"forbidden_directory:{part}"
    for prefix in FORBIDDEN_PATH_PREFIXES:
        if rel_path.startswith(prefix):
            return f"forbidden_prefix:{prefix}"
    for glob in FORBIDDEN_FILE_GLOBS:
        if fnmatch.fnmatch(fname, glob) or fnmatch.fnmatch(rel_path, glob):
            return f"forbidden_file:{glob}"
    return None


def compute_manifest_sha256(repo_dir: Path, files: List[str]) -> str:
    hasher = hashlib.sha256()
    for rel in sorted(files):
        file_hash = hashlib.sha256()
        with (repo_dir / rel).open("rb") as fh:
            for chunk in iter(lambda: fh.read(65536), b""):
                file_hash.update(chunk)
        hasher.update(f"{rel}:{file_hash.hexdigest()}\n".encode("utf-8"))
    return hasher.hexdigest()


def is_scannable_text(fpath: Path) -> bool:
    if fpath.stat().st_size > MAX_SCAN_BYTES:
        return False
    return fpath.suffix.lower() in TEXT_EXTENSIONS or fpath.name.lower() in {"dockerfile", "makefile", "license", "readme"}


def scan_file_contents(repo_dir: Path, rel_path: str) -> Tuple[List[Dict[str, Any]], List[Dict[str, Any]]]:
    blockers: List[Dict[str, Any]] = []
    warnings: List[Dict[str, Any]] = []
    fpath = repo_dir / rel_path
    if not is_scannable_text(fpath):
        return blockers, warnings
    if rel_path.endswith("clean_publish_gate.py") or rel_path.startswith("references/"):
        return blockers, warnings
    try:
        content = fpath.read_text(encoding="utf-8", errors="ignore")
    except OSError:
        return blockers, warnings
    for lineno, line in enumerate(content.splitlines(), start=1):
        for rule_name, pattern in SECRET_PATTERNS:
            if pattern.search(line):
                lowered = line.lower()
                if any(tok in lowered for tok in ("your_", "example", "placeholder", "changeme", "xxx")):
                    continue
                blockers.append({"type": "secret_leak", "rule": rule_name, "file": rel_path, "line": lineno})
        for rule_name, pattern in LOCAL_PATH_PATTERNS:
            if pattern.search(line):
                warnings.append({"type": "hardcoded_local_path", "rule": rule_name, "file": rel_path, "line": lineno})
        if GHOST_REF_PATTERN.search(line) and rel_path != ".gitignore":
            warnings.append({"type": "ghost_reference_to_excluded_dir", "file": rel_path, "line": lineno})
    return blockers, warnings


def check_git_history_leaks(repo_dir: Path) -> List[Dict[str, Any]]:
    leaks: List[Dict[str, Any]] = []
    if not is_git_repo(repo_dir):
        return leaks
    code, out, _ = run_cmd(["git", "log", "--all", "--pretty=format:", "--name-only"], repo_dir)
    if code != 0:
        return leaks
    seen: Set[str] = set()
    for raw_line in out.splitlines():
        path = raw_line.strip().replace("\\", "/")
        if not path or path in seen:
            continue
        seen.add(path)
        fname = path.split("/")[-1]
        if fname == ".env.example":
            continue
        for glob in HISTORY_SENSITIVE_GLOBS:
            if fnmatch.fnmatch(fname, glob) or fnmatch.fnmatch(path, glob):
                leaks.append({"type": "git_history_sensitive_file", "file": path, "rule": glob})
                break
    return leaks


def cmd_classificar(repo_dir: Path) -> Resultado:
    if not repo_dir.is_dir():
        return 1, {"status": "FAIL", "error": f"Pasta inexistente: {repo_dir}"}
    essencial: List[str] = []
    local: List[str] = []
    sanitizar: List[str] = []
    for root, dirs, files in os.walk(repo_dir):
        dirs[:] = [d for d in dirs if d not in PASTAS_PESADAS]
        for fname in files:
            rel = (Path(root) / fname).relative_to(repo_dir).as_posix()
            if fname == ".env":
                sanitizar.append(rel)
            elif is_forbidden_path(rel):
                local.append(rel)
            else:
                essencial.append(rel)
    return 0, {
        "status": "PASS",
        "essencial_count": len(essencial),
        "sanitizar": sorted(sanitizar),
        "local_count": len(local),
        "local": sorted(local)[:200],
        "tem_env_sem_exemplo": bool(sanitizar) and not (repo_dir / ".env.example").is_file(),
    }


def _bloco_gitignore() -> str:
    linhas = [MARCA_INICIO]
    linhas += [f"{nome}/" for nome in sorted(FORBIDDEN_DIR_NAMES)]
    linhas += sorted(FORBIDDEN_PATH_PREFIXES)
    linhas += [g for g in FORBIDDEN_FILE_GLOBS if g != ".env.example"]
    linhas += ["!.env.example", MARCA_FIM]
    return "\n".join(linhas) + "\n"


def cmd_isolar(repo_dir: Path, aplicar: bool) -> Resultado:
    """Modo A: .gitignore estrito e git rm --cached. Nunca apaga arquivo do disco."""
    gitignore = repo_dir / ".gitignore"
    atual = gitignore.read_text(encoding="utf-8", errors="replace") if gitignore.is_file() else ""
    precisa_bloco = MARCA_INICIO not in atual
    rastreados: List[str] = []
    if is_git_repo(repo_dir):
        code, out, _ = run_cmd(["git", "ls-files", "-z"], repo_dir)
        if code == 0:
            rastreados = [p.replace("\\", "/") for p in out.split("\0") if p]
    a_remover = sorted(p for p in rastreados if is_forbidden_path(p))
    gera_exemplo = (repo_dir / ".env").is_file() and not (repo_dir / ".env.example").is_file()
    falhas: List[str] = []
    if aplicar:
        if precisa_bloco:
            base = atual if atual.endswith("\n") or not atual else atual + "\n"
            gitignore.write_text(base + _bloco_gitignore(), encoding="utf-8")
        for caminho in a_remover:
            code, _, err = run_cmd(["git", "rm", "--cached", "-r", "--quiet", "--", caminho], repo_dir)
            if code != 0:
                falhas.append(f"{caminho}: {err.strip()[:200]}")
        if gera_exemplo:
            cmd_gen_env_example(repo_dir / ".env", repo_dir / ".env.example")
    return (1 if falhas else 0), {
        "status": "FAIL" if falhas else "PASS",
        "aplicado": aplicar,
        "gitignore_bloco_adicionado": precisa_bloco,
        "git_rm_cached": a_remover,
        "env_example_gerado": gera_exemplo,
        "falhas": falhas,
    }


def cmd_audit(repo_dir: Path) -> Resultado:
    files, source_mode = get_candidate_files(repo_dir)
    blockers: List[Dict[str, Any]] = []
    warnings: List[Dict[str, Any]] = []
    for rel in files:
        reason = is_forbidden_path(rel)
        if reason:
            blockers.append({"type": "forbidden_artifact", "file": rel, "reason": reason})
            continue
        file_blockers, file_warnings = scan_file_contents(repo_dir, rel)
        blockers.extend(file_blockers)
        warnings.extend(file_warnings)
    blockers.extend(check_git_history_leaks(repo_dir))
    file_set = set(files)
    lower_set = {f.lower() for f in files}
    if "readme.md" not in lower_set:
        warnings.append({"type": "onboarding_missing", "file": "README.md"})
    if ".gitignore" not in file_set:
        blockers.append({"type": "onboarding_missing_required", "file": ".gitignore"})
    if not any(f.lower().startswith("license") for f in files):
        warnings.append({"type": "onboarding_missing_optional", "file": "LICENSE"})
    if (repo_dir / ".env").is_file() and ".env.example" not in file_set:
        blockers.append({
            "type": "missing_env_example",
            "detail": "Local .env detected but .env.example is not in candidate publish files.",
        })
    status = "PASS" if not blockers else "FAIL"
    return (0 if status == "PASS" else 1), {
        "status": status,
        "manifest_sha256": compute_manifest_sha256(repo_dir, files),
        "summary": {
            "discovery_mode": source_mode,
            "candidate_files_count": len(files),
            "top_level_entries": sorted({f.split("/")[0] + ("/" if "/" in f else "") for f in files}),
            "blockers_count": len(blockers),
            "warnings_count": len(warnings),
        },
        "blockers": blockers,
        "warnings": warnings,
    }


def cmd_gen_env_example(env_file: Path, output_file: Path) -> Resultado:
    if not env_file.is_file():
        return 1, {"status": "FAIL", "error": f"Env file not found: {env_file}"}
    sanitized: List[str] = []
    keys_count = 0
    for line in env_file.read_text(encoding="utf-8", errors="replace").splitlines():
        if not line.strip():
            sanitized.append(line)
            continue
        # Comentario ou linha sem NOME=valor pode carregar segredo (chave privada, curl com token): descarta.
        if not re.match(r"^[A-Za-z_][A-Za-z0-9_]*\s*=", line):
            continue
        clean_key = line.split("=", 1)[0].strip()
        sanitized.append(f"{clean_key}=your_{clean_key.lower()}_here")
        keys_count += 1
    output_file.write_text("\n".join(sanitized) + "\n", encoding="utf-8")
    return 0, {"status": "PASS", "output": output_file.name, "keys_sanitized": keys_count}


def cmd_clean_room(repo_dir: Path, run_npm_build: bool) -> Resultado:
    files, _ = get_candidate_files(repo_dir)
    clean_files = [f for f in files if is_forbidden_path(f) is None]
    checks: List[Dict[str, Any]] = []
    failed = False
    with tempfile.TemporaryDirectory(prefix="clean_room_") as tmp_str:
        tmp_dir = Path(tmp_str)
        for rel in clean_files:
            dst = tmp_dir / rel
            dst.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(repo_dir / rel, dst)
        if (tmp_dir / "go.mod").is_file():
            code, _, err = run_cmd(["go", "vet", "./..."], tmp_dir)
            checks.append({"stack": "go", "cmd": "go vet ./...", "exit_code": code, "stderr": err.strip()[:500]})
            failed = failed or code != 0
        py_files = [str(tmp_dir / f) for f in clean_files if f.endswith(".py")]
        if py_files:
            code, _, err = run_cmd([sys.executable, "-I", "-m", "py_compile", *py_files], tmp_dir)
            checks.append({"stack": "python", "cmd": "py_compile", "files": len(py_files), "exit_code": code, "stderr": err.strip()[:500]})
            failed = failed or code != 0
        json_files = [f for f in clean_files if f.endswith(".json")]
        bad_json: List[str] = []
        for jf in json_files:
            try:
                json.loads((tmp_dir / jf).read_text(encoding="utf-8"))
            except (ValueError, OSError) as exc:
                bad_json.append(f"{jf}: {exc}")
        if json_files:
            checks.append({"stack": "json", "files": len(json_files), "invalid": bad_json, "exit_code": 1 if bad_json else 0})
            failed = failed or bool(bad_json)
        if (tmp_dir / "package.json").is_file() and run_npm_build:
            code, _, err = run_cmd(["npm", "ci", "--ignore-scripts"], tmp_dir)
            if code == 0:
                code, _, err = run_cmd(["npm", "run", "build"], tmp_dir)
            checks.append({"stack": "node", "cmd": "npm run build", "exit_code": code, "stderr": err.strip()[:500]})
            failed = failed or code != 0
    return (1 if failed else 0), {
        "status": "FAIL" if failed else "PASS",
        "exported_files_count": len(clean_files),
        "checks": checks,
    }


def cmd_verify_hash(repo_dir: Path, expected_hash: str) -> Resultado:
    files, _ = get_candidate_files(repo_dir)
    current = compute_manifest_sha256(repo_dir, files)
    expected = expected_hash.strip().lower()
    matched = current == expected
    return (0 if matched else 1), {
        "status": "PASS" if matched else "FAIL",
        "expected_hash": expected,
        "current_hash": current,
        "matched": matched,
    }


def cmd_snapshot(repo_dir: Path, destino: Path, mensagem: str) -> Resultado:
    """Estrategia C: copia so os arquivos publicaveis para um repositorio novo, sem historico.
    O repositorio de origem nao muda."""
    if destino.exists() and any(destino.iterdir()):
        return 1, {"status": "FAIL", "error": "O destino ja existe e nao esta vazio."}
    files, _ = get_candidate_files(repo_dir)
    limpos = [f for f in files if is_forbidden_path(f) is None]
    destino.mkdir(parents=True, exist_ok=True)
    for rel in limpos:
        alvo = destino / rel
        alvo.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(repo_dir / rel, alvo)
    _, nome, _ = run_cmd(["git", "config", "user.name"], repo_dir)
    _, email, _ = run_cmd(["git", "config", "user.email"], repo_dir)
    ident = ["-c", f"user.name={nome.strip() or 'legoloop'}", "-c", f"user.email={email.strip() or 'legoloop@localhost'}"]
    for args in (["git", "init", "-q", "-b", "main"], ["git", "add", "-A"],
                 ["git", *ident, "commit", "-q", "-m", mensagem or "chore: snapshot limpo para publicacao"]):
        c, _, err = run_cmd(args, destino)
        if c != 0:
            return 1, {"status": "FAIL", "error": f"{' '.join(args[:2])} falhou: {err.strip()[:300]}"}
    return 0, {"status": "PASS", "destino": destino.name, "arquivos": len(limpos), "historico": "novo, com 1 commit"}


def cmd_publicar(repo_dir: Path, expected_hash: str, remote: str, branch: str, mensagem: str, push: bool) -> Resultado:
    """Confere o hash aprovado, faz commit e, so com --push, envia ao remoto."""
    if not is_git_repo(repo_dir):
        return 1, {"status": "FAIL", "error": "A pasta nao e um repositorio Git."}
    code, resultado = cmd_verify_hash(repo_dir, expected_hash)
    if code != 0:
        resultado["error"] = "O espaco de trabalho mudou depois da aprovacao. Nada foi enviado."
        return 1, resultado
    for args in (["git", "add", "-A"],):
        c, _, err = run_cmd(args, repo_dir)
        if c != 0:
            return 1, {"status": "FAIL", "error": f"git add falhou: {err.strip()[:300]}"}
    msg = mensagem or f"chore: publicacao limpa (manifest {expected_hash.strip().lower()[:12]})"
    tem_mudanca, _, _ = run_cmd(["git", "diff", "--cached", "--quiet"], repo_dir)
    commit_feito = False
    if tem_mudanca != 0:
        c, _, err = run_cmd(["git", "commit", "-m", msg], repo_dir)
        if c != 0:
            return 1, {"status": "FAIL", "error": f"git commit falhou: {err.strip()[:300]}"}
        commit_feito = True
    _, sha, _ = run_cmd(["git", "rev-parse", "HEAD"], repo_dir)
    enviado = False
    if push:
        c, _, err = run_cmd(["git", "push", remote, branch], repo_dir)
        if c != 0:
            return 1, {"status": "FAIL", "error": f"git push falhou: {err.strip()[:300]}", "commit": sha.strip()}
        enviado = True
    return 0, {
        "status": "PASS",
        "manifest_sha256": expected_hash.strip().lower(),
        "commit_feito": commit_feito,
        "commit": sha.strip(),
        "push_feito": enviado,
        "remoto": remote if push else "",
        "branch": branch if push else "",
    }


def _parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description="legoloop-github-publisher: portao deterministico")
    parser.add_argument("--saida", type=Path, default=None, help="Grava o resultado em JSON com exit_code")
    sub = parser.add_subparsers(dest="command", required=True)
    for nome in ("classificar", "audit", "clean-room"):
        p = sub.add_parser(nome)
        p.add_argument("--repo-dir", type=Path, default=Path("."))
        if nome == "clean-room":
            p.add_argument("--run-npm-build", action="store_true")
    p_iso = sub.add_parser("isolar")
    p_iso.add_argument("--repo-dir", type=Path, default=Path("."))
    p_iso.add_argument("--aplicar", action="store_true", help="Sem a opcao, so mostra o plano")
    p_env = sub.add_parser("gen-env-example")
    p_env.add_argument("--env-file", type=Path, default=Path(".env"))
    p_env.add_argument("--output", type=Path, default=Path(".env.example"))
    p_ver = sub.add_parser("verify-hash")
    p_ver.add_argument("--repo-dir", type=Path, default=Path("."))
    p_ver.add_argument("--expected-hash", required=True)
    p_snap = sub.add_parser("snapshot")
    p_snap.add_argument("--repo-dir", type=Path, default=Path("."))
    p_snap.add_argument("--destino", type=Path, required=True)
    p_snap.add_argument("--mensagem", default="")
    p_pub = sub.add_parser("publicar")
    p_pub.add_argument("--repo-dir", type=Path, default=Path("."))
    p_pub.add_argument("--expected-hash", required=True)
    p_pub.add_argument("--remote", default="origin")
    p_pub.add_argument("--branch", default="main")
    p_pub.add_argument("--mensagem", default="")
    p_pub.add_argument("--push", action="store_true", help="Sem a opcao, so faz o commit local")
    return parser


def _executar(args: argparse.Namespace) -> Resultado:
    if args.command == "classificar":
        return cmd_classificar(args.repo_dir)
    if args.command == "isolar":
        return cmd_isolar(args.repo_dir, args.aplicar)
    if args.command == "audit":
        return cmd_audit(args.repo_dir)
    if args.command == "gen-env-example":
        return cmd_gen_env_example(args.env_file, args.output)
    if args.command == "clean-room":
        return cmd_clean_room(args.repo_dir, args.run_npm_build)
    if args.command == "verify-hash":
        return cmd_verify_hash(args.repo_dir, args.expected_hash)
    if args.command == "snapshot":
        return cmd_snapshot(args.repo_dir, args.destino, args.mensagem)
    return cmd_publicar(args.repo_dir, args.expected_hash, args.remote, args.branch, args.mensagem, args.push)


def main() -> int:
    args = _parser().parse_args()
    codigo, resultado = _executar(args)
    resultado["exit_code"] = codigo
    texto = json.dumps(resultado, indent=2, ensure_ascii=False)
    sys.stdout.buffer.write((texto + "\n").encode("utf-8"))
    if args.saida is not None:
        args.saida.parent.mkdir(parents=True, exist_ok=True)
        args.saida.write_text(texto + "\n", encoding="utf-8")
    return codigo


if __name__ == "__main__":
    sys.exit(main())
