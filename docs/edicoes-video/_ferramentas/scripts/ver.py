#!/usr/bin/env python3
"""Script de estado do processo legoloop-filmaker (_AGENTS/projeto.json)."""

from __future__ import annotations

import argparse
import json
import os
import sys
import tempfile
from pathlib import Path

ETAPAS_ORDEM = [
    "iniciar",
    "roteiro",
    "preparar",
    "cortes",
    "motion_mapa",
    "assets",
    "motion_render",
    "camera",
    "sfx",
    "render",
]


def caminho_estado(pasta: str) -> Path:
    return Path(pasta) / "_AGENTS" / "projeto.json"


def carregar(pasta: str) -> dict:
    arq = caminho_estado(pasta)
    if not arq.exists():
        print(f"ERRO: estado não encontrado em {arq}", file=sys.stderr)
        sys.exit(2)
    return json.loads(arq.read_text(encoding="utf-8"))


def salvar_atomico(pasta: str, dados: dict) -> None:
    arq = caminho_estado(pasta)
    arq.parent.mkdir(parents=True, exist_ok=True)
    fd, tmp = tempfile.mkstemp(dir=str(arq.parent), prefix=".tmp_", suffix=".json")
    try:
        with os.fdopen(fd, "w", encoding="utf-8") as fh:
            json.dump(dados, fh, ensure_ascii=False, indent=2)
            fh.write("\n")
        os.replace(tmp, arq)
    except Exception:
        if os.path.exists(tmp):
            os.remove(tmp)
        raise


def contar_aprendizados(pasta: str) -> tuple[int, int]:
    caderno = Path(pasta) / "_AGENTS" / "aprendizados.md"
    if not caderno.exists():
        return 0, 0
    abertos = 0
    total = 0
    for linha in caderno.read_text(encoding="utf-8").splitlines():
        s = linha.strip()
        if s.startswith("- [ ]"):
            abertos += 1
            total += 1
        elif s.startswith("- [x]") or s.startswith("- [-]"):
            total += 1
    return abertos, total


def mostrar_status(pasta: str, dados: dict) -> None:
    etapas = dados.get("etapas", {})
    print(f"Projeto: {dados.get('projeto', '?')} | Perfil: {dados.get('perfil', '?')} | Marca: {dados.get('marca', '?')}")
    print(f"Formato: {dados.get('formato', '?')} | FPS: {dados.get('fps', '?')}")
    print("Etapas:")
    for e in ETAPAS_ORDEM:
        st = etapas.get(e, "pendente")
        print(f"  - {e}: {st}")
    pend = [p for p in dados.get("pendencias", []) if not p.get("resolvida")]
    if pend:
        print(f"Pendências ({len(pend)}):")
        for p in pend:
            print(f"  - [{p.get('id')}] ({p.get('etapa')}) {p.get('texto')}")
    alertas = dados.get("alertas", [])
    if alertas:
        print(f"Alertas ({len(alertas)}):")
        for a in alertas:
            print(f"  - {a}")
    abertos, total = contar_aprendizados(pasta)
    print(f"Aprendizados: {abertos} abertos / {total} total")


def buscar_item(dados: dict, item_id: str) -> dict | None:
    colecoes = [
        dados.get("notas_edicao", []),
        dados.get("cortes", {}).get("segmentos", []),
        dados.get("marcadores", []),
        dados.get("motions", {}).get("itens", []),
        dados.get("camera", {}).get("movimentos", []),
        dados.get("sfx", {}).get("itens", []),
        dados.get("pendencias", []),
    ]
    for col in colecoes:
        if isinstance(col, list):
            for it in col:
                if isinstance(it, dict) and it.get("id") == item_id:
                    return it
    return None


def definir_caminho(dados: dict, caminho: str, valor_raw: str) -> None:
    try:
        valor = json.loads(valor_raw)
    except json.JSONDecodeError:
        valor = valor_raw
    partes = caminho.split(".")
    alvo = dados
    for p in partes[:-1]:
        if p not in alvo or not isinstance(alvo[p], dict):
            alvo[p] = {}
        alvo = alvo[p]
    alvo[partes[-1]] = valor


def main() -> None:
    parser = argparse.ArgumentParser(description="Leitor/editor leve de _AGENTS/projeto.json")
    parser.add_argument("pasta", help="Pasta raiz do projeto de vídeo")
    parser.add_argument("alvo", nargs="?", default="status", help="status ou nome da seção do JSON")
    parser.add_argument("--json", action="store_true", dest="as_json", help="Imprimir seção em JSON completo")
    parser.add_argument("--item", help="Ler item específico por ID (ex.: s001, mo04, cam02, sfx05)")
    parser.add_argument("--set", nargs=2, metavar=("CAMINHO", "VALOR"), help="Definir campo (ex.: fps 30)")
    parser.add_argument("--etapa", help="Atualizar status de etapa (ex.: roteiro=concluido)")
    parser.add_argument("--pendencia", nargs=2, metavar=("ETAPA", "TEXTO"), help="Registrar pendência")
    parser.add_argument("--resolver", metavar="ID", help="Marcar pendência como resolvida")
    args = parser.parse_args()

    dados = carregar(args.pasta)
    alterado = False

    if args.set:
        definir_caminho(dados, args.set[0], args.set[1])
        alterado = True
    if args.etapa:
        if "=" not in args.etapa:
            print("ERRO: use --etapa nome=status", file=sys.stderr)
            sys.exit(2)
        k, v = args.etapa.split("=", 1)
        dados.setdefault("etapas", {})[k] = v
        alterado = True
    if args.pendencia:
        pend = dados.setdefault("pendencias", [])
        pid = f"p{len(pend) + 1:02d}"
        pend.append({"id": pid, "etapa": args.pendencia[0], "texto": args.pendencia[1], "resolvida": False})
        alterado = True
    if args.resolver:
        for p in dados.get("pendencias", []):
            if p.get("id") == args.resolver:
                p["resolvida"] = True
                alterado = True

    if alterado:
        salvar_atomico(args.pasta, dados)
        print("OK: estado atualizado.")
        return

    if args.item:
        it = buscar_item(dados, args.item)
        if it is None:
            print(f"ERRO: item {args.item} não encontrado", file=sys.stderr)
            sys.exit(1)
        print(json.dumps(it, ensure_ascii=False, indent=2))
        return

    if args.alvo == "status":
        mostrar_status(args.pasta, dados)
        return

    sec = dados.get(args.alvo)
    if sec is None:
        print(f"ERRO: seção '{args.alvo}' não existe", file=sys.stderr)
        sys.exit(1)
    if args.as_json or not isinstance(sec, dict):
        print(json.dumps(sec, ensure_ascii=False, indent=2))
    else:
        for k, v in sec.items():
            resumo = f"{len(v)} itens" if isinstance(v, list) else v
            print(f"{k}: {resumo}")


if __name__ == "__main__":
    main()
