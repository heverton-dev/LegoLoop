#!/usr/bin/env python3
"""
legoloop-dag-v5 - corrige um DAG v5 ja migrado, em 7 etapas deterministicas.
Python 3.9+ stdlib pura. Cada subcomando roda uma etapa e grava JSON com a chave exit_code.

Ordem:
  checar-legado  O legado em processos/<slug>/.legoloop-bak/pipeline.dag.json existe e e JSON valido
                 (a edicao do legado e feita antes, por quem corrige).
  regerar        legoloop migrar-v5 <slug> --gravar --regravar (gera pipeline.dag.v5.json ao lado).
  trocar         Move pipeline.dag.v5.json sobre pipeline.dag.json.
  baselines      GRAVAR_BASELINE=1 go test ./internal/migrar -run Baseline.
  validar        legoloop validate processos/<slug>/pipeline.dag.json.
  fechar         legoloop fechar <slug> --skip-build --json.
  testar         go test dos pacotes migrar, golden, runner, fechar, espinha, dag e route2dag.

Opcao global: --saida arquivo.json. Opcao comum: --slug (obrigatoria) e --raiz (padrao: pasta atual).
"""

import argparse
import json
import os
import subprocess
import sys
from pathlib import Path
from typing import Any, Dict, List, Optional, Tuple

PACOTES = ["migrar", "golden", "runner", "fechar", "espinha", "dag", "route2dag"]
Resultado = Tuple[int, Dict[str, Any]]


def rodar(args: List[str], cwd: Path, limite: int, env: Optional[Dict[str, str]] = None) -> Tuple[int, str, str]:
    try:
        proc = subprocess.run(
            args, cwd=str(cwd), capture_output=True, text=True, encoding="utf-8", errors="replace",
            timeout=limite, stdin=subprocess.DEVNULL, env=env,
        )
        return proc.returncode, proc.stdout, proc.stderr
    except FileNotFoundError:
        return 127, "", f"comando nao encontrado: {args[0]}"
    except subprocess.TimeoutExpired:
        return 124, "", f"estouro de {limite}s: {' '.join(args)}"


def _cauda(texto: str, n: int = 600) -> str:
    texto = texto.strip()
    return texto[-n:] if len(texto) > n else texto


def _legado(raiz: Path, slug: str) -> Path:
    return raiz / "processos" / slug / ".legoloop-bak" / "pipeline.dag.json"


def _json_valido(caminho: Path) -> Optional[str]:
    try:
        json.loads(caminho.read_text(encoding="utf-8"))
    except (OSError, ValueError) as exc:
        return f"{caminho.name}: {exc}"
    return None


def cmd_checar_legado(raiz: Path, slug: str) -> Resultado:
    legado = _legado(raiz, slug)
    if not legado.is_file():
        return 1, {"status": "FAIL", "erro": f"legado ausente: {legado.relative_to(raiz).as_posix()}"}
    erro = _json_valido(legado)
    if erro:
        return 1, {"status": "FAIL", "erro": erro}
    return 0, {"status": "PASS", "legado": legado.relative_to(raiz).as_posix(), "bytes": legado.stat().st_size}


def cmd_regerar(raiz: Path, slug: str) -> Resultado:
    codigo, saida, erro = rodar(["legoloop", "migrar-v5", slug, "--gravar", "--regravar"], raiz, 300)
    v5 = raiz / "processos" / slug / "pipeline.dag.v5.json"
    ok = codigo == 0 and v5.is_file()
    return (0 if ok else 1), {"status": "PASS" if ok else "FAIL", "v5_gerado": v5.is_file(), "cauda": _cauda(saida + erro)}


def cmd_trocar(raiz: Path, slug: str) -> Resultado:
    pasta = raiz / "processos" / slug
    v5, alvo = pasta / "pipeline.dag.v5.json", pasta / "pipeline.dag.json"
    if not v5.is_file():
        return 1, {"status": "FAIL", "erro": "pipeline.dag.v5.json ausente: rode a etapa regerar antes"}
    erro = _json_valido(v5)
    if erro:
        return 1, {"status": "FAIL", "erro": erro}
    os.replace(v5, alvo)
    return 0, {"status": "PASS", "movido_para": alvo.relative_to(raiz).as_posix()}


def cmd_baselines(raiz: Path, slug: str) -> Resultado:
    env = dict(os.environ, GRAVAR_BASELINE="1")
    codigo, saida, erro = rodar(["go", "test", "./internal/migrar", "-run", "Baseline", "-count=1"], raiz, 600, env)
    return (0 if codigo == 0 else 1), {"status": "PASS" if codigo == 0 else "FAIL", "cauda": _cauda(saida + erro)}


def cmd_validar(raiz: Path, slug: str) -> Resultado:
    dag = f"processos/{slug}/pipeline.dag.json"
    codigo, saida, erro = rodar(["legoloop", "validate", dag], raiz, 120)
    return (0 if codigo == 0 else 1), {"status": "PASS" if codigo == 0 else "FAIL", "cauda": _cauda(saida + erro)}


def cmd_fechar(raiz: Path, slug: str) -> Resultado:
    codigo, saida, erro = rodar(["legoloop", "fechar", slug, "--skip-build", "--json"], raiz, 600)
    return (0 if codigo == 0 else 1), {"status": "PASS" if codigo == 0 else "FAIL", "cauda": _cauda(saida + erro)}


def cmd_testar(raiz: Path, slug: str) -> Resultado:
    pacotes = [f"./internal/{p}" for p in PACOTES if (raiz / "internal" / p).is_dir()]
    if not pacotes:
        return 1, {"status": "FAIL", "erro": "nenhum pacote de teste encontrado em internal/"}
    codigo, saida, erro = rodar(["go", "test", *pacotes, "-count=1"], raiz, 1200)
    return (0 if codigo == 0 else 1), {"status": "PASS" if codigo == 0 else "FAIL", "pacotes": pacotes, "cauda": _cauda(saida + erro)}


COMANDOS = {
    "checar-legado": cmd_checar_legado,
    "regerar": cmd_regerar,
    "trocar": cmd_trocar,
    "baselines": cmd_baselines,
    "validar": cmd_validar,
    "fechar": cmd_fechar,
    "testar": cmd_testar,
}


def _parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description="legoloop-dag-v5: corrige um DAG v5 ja migrado")
    parser.add_argument("--saida", type=Path, default=None, help="Grava o resultado em JSON com exit_code")
    sub = parser.add_subparsers(dest="command", required=True)
    for nome in COMANDOS:
        p = sub.add_parser(nome)
        p.add_argument("--slug", required=True)
        p.add_argument("--raiz", type=Path, default=Path("."))
    return parser


def main() -> int:
    args = _parser().parse_args()
    raiz = args.raiz.resolve()
    codigo, resultado = COMANDOS[args.command](raiz, args.slug)
    resultado["exit_code"] = codigo
    texto = json.dumps(resultado, indent=2, ensure_ascii=False)
    sys.stdout.buffer.write((texto + "\n").encode("utf-8"))
    if args.saida is not None:
        args.saida.parent.mkdir(parents=True, exist_ok=True)
        args.saida.write_text(texto + "\n", encoding="utf-8")
    return codigo


if __name__ == "__main__":
    sys.exit(main())
