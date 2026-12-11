#!/usr/bin/env python3
"""Gate pós-extração do legoloop-layers-extract.
Uso: python validate_extract.py <pasta_saida> --saida out/03_validacao.json
Aceita um manifest.json (PSD único) ou subpastas com manifest.json (lote).
Reprova se errors > 0 ou non_empty_pngs == 0 em qualquer manifest.
Grava {"exit_code": N, "manifests": N, "errors": [...]}.
"""
import argparse
import json
import os
import sys


def achar_manifests(pasta: str) -> list:
    unico = os.path.join(pasta, "manifest.json")
    if os.path.isfile(unico):
        return [unico]
    achados = []
    if os.path.isdir(pasta):
        for nome in sorted(os.listdir(pasta)):
            m = os.path.join(pasta, nome, "manifest.json")
            if os.path.isfile(m):
                achados.append(m)
    return achados


def checar(caminho: str) -> list:
    erros = []
    try:
        with open(caminho, encoding="utf-8") as f:
            doc = json.load(f)
    except (OSError, ValueError) as exc:
        return [f"{caminho}: manifest ilegível ({exc})"]
    stats = doc.get("stats", {})
    if stats.get("errors", 1) != 0:
        erros.append(f"{caminho}: errors={stats.get('errors')}")
    if stats.get("non_empty_pngs", 0) <= 0:
        erros.append(f"{caminho}: non_empty_pngs={stats.get('non_empty_pngs', 0)}")
    base = os.path.dirname(caminho)
    if not os.path.isfile(os.path.join(base, "_preview_completo.png")):
        erros.append(f"{caminho}: _preview_completo.png ausente")
    return erros


def gravar(caminho: str, codigo: int, total: int, erros: list) -> None:
    if not caminho:
        return
    pasta = os.path.dirname(caminho)
    if pasta:
        os.makedirs(pasta, exist_ok=True)
    with open(caminho, "w", encoding="utf-8") as f:
        json.dump({"exit_code": codigo, "manifests": total, "errors": erros}, f, ensure_ascii=False, indent=2)


def main() -> int:
    ap = argparse.ArgumentParser(description="Valida a extração de camadas PSD.")
    ap.add_argument("pasta", help="pasta de saída da extração")
    ap.add_argument("--saida", default="", help="arquivo JSON de resultado")
    args = ap.parse_args()
    manifests = achar_manifests(args.pasta)
    erros = []
    if not manifests:
        erros.append(f"{args.pasta}: nenhum manifest.json encontrado")
    for m in manifests:
        erros.extend(checar(m))
    codigo = 1 if erros else 0
    gravar(args.saida, codigo, len(manifests), erros)
    print(json.dumps({"exit_code": codigo, "manifests": len(manifests), "errors": erros}, ensure_ascii=False))
    return codigo


if __name__ == "__main__":
    sys.exit(main())
