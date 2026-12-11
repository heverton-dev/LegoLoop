#!/usr/bin/env python3
"""Gate de dependências do legoloop-layers-extract.
Uso: python check_deps.py --saida out/01_deps.json
Grava {"exit_code": N, "missing": [...]} e sai com 0 (tudo importa) ou 1 (falta módulo).
"""
import argparse
import importlib
import json
import os
import sys

MODULOS = ["psd_tools", "aggdraw", "PIL", "numpy"]


def faltando() -> list:
    ausentes = []
    for nome in MODULOS:
        try:
            importlib.import_module(nome)
        except ImportError:
            ausentes.append(nome)
    return ausentes


def gravar(caminho: str, codigo: int, ausentes: list) -> None:
    if not caminho:
        return
    pasta = os.path.dirname(caminho)
    if pasta:
        os.makedirs(pasta, exist_ok=True)
    with open(caminho, "w", encoding="utf-8") as f:
        json.dump({"exit_code": codigo, "missing": ausentes}, f, ensure_ascii=False, indent=2)


def main() -> int:
    ap = argparse.ArgumentParser(description="Verifica as dependências do motor de extração de PSD.")
    ap.add_argument("--saida", default="", help="arquivo JSON de resultado")
    args = ap.parse_args()
    ausentes = faltando()
    codigo = 1 if ausentes else 0
    gravar(args.saida, codigo, ausentes)
    print(json.dumps({"exit_code": codigo, "missing": ausentes}))
    return codigo


if __name__ == "__main__":
    sys.exit(main())
