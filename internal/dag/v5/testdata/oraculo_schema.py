"""Aplica o schema v5.3 a cada arquivo JSON e imprime {arquivo: [mensagens]}.

Uso: python -I oraculo_schema.py <schema.json> <arquivo.json>...
"""
import json
import sys

from jsonschema import validators


def main():
    with open(sys.argv[1], encoding="utf-8") as f:
        schema = json.load(f)
    validador = validators.validator_for(schema)(schema)
    saida = {}
    for caminho in sys.argv[2:]:
        with open(caminho, encoding="utf-8") as f:
            dados = json.load(f)
        saida[caminho] = [e.message[:200] for e in validador.iter_errors(dados)]
    print(json.dumps(saida))


main()
