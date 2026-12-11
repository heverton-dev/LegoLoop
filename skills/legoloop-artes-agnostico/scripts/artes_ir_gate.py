"""Portão dos contratos IR do processo de artes agnóstico à marca.

Subcomandos: intake e validar (brandspec|assets|concept|production|qa|export|retro).
O flag global --saida grava um JSON com exit_code, no padrão dos gates do LegoLoop.
A marca entra só pelo BrandSpec: nenhum valor de marca fica no código.
"""

import argparse
import hashlib
import json
import os
import re
import sys

HEX = re.compile(r"^#[0-9a-fA-F]{6}$")
SHA = re.compile(r"^[0-9a-f]{64}$")
TAMANHO = {"9x16": (1080, 1920), "4x5": (1080, 1350), "1x1": (1080, 1080)}
FRENTES = ("visual", "marca", "tecnico", "copy")
AAA = 7.0
MAX_PARALELO = 3


def carregar(ir_dir, nome):
    """Lê um JSON IR com tolerância a BOM."""
    with open(os.path.join(ir_dir, nome), encoding="utf-8-sig") as fh:
        return json.load(fh)


def faltam(obj, chaves):
    """Lista as chaves obrigatórias ausentes ou vazias."""
    return [k for k in chaves if k not in obj or obj[k] in (None, "", [])]


def luminancia(cor):
    """Calcula a luminância relativa WCAG de uma cor #RRGGBB."""
    canais = []
    for i in (1, 3, 5):
        c = int(cor[i:i + 2], 16) / 255
        canais.append(c / 12.92 if c <= 0.03928 else ((c + 0.055) / 1.055) ** 2.4)
    return 0.2126 * canais[0] + 0.7152 * canais[1] + 0.0722 * canais[2]


def contraste(a, b):
    """Calcula a razão de contraste WCAG entre duas cores."""
    la, lb = sorted((luminancia(a), luminancia(b)), reverse=True)
    return (la + 0.05) / (lb + 0.05)


def hash_brandspec(bs):
    """Calcula o SHA-256 canônico de cores e fontes, que congela o BrandSpec."""
    base = json.dumps({"cores": bs.get("cores"), "fontes": bs.get("fontes")}, sort_keys=True, ensure_ascii=False)
    return hashlib.sha256(base.encode("utf-8")).hexdigest()


def chave_cache(hb, peca, formato):
    """Calcula a chave de cache: depende do conteúdo, nunca de run_id nem de data."""
    base = f"{hb}|{peca['id']}|{formato}|{peca.get('copy', '')}"
    return hashlib.sha256(base.encode("utf-8")).hexdigest()


def cmd_intake(args):
    """Valida o briefing: marca, peças, copy e formatos."""
    ir = carregar(args.ir_dir, "intake.ir.json")
    erros = [f"campo ausente: {k}" for k in faltam(ir, ["marca", "campanha", "pecas", "formatos"])]
    pecas = ir.get("pecas") or []
    ids = [p.get("id") for p in pecas]
    if len(ids) != len(set(ids)):
        erros.append("ids de peça repetidos")
    for p in pecas:
        if not p.get("copy"):
            erros.append(f"peça {p.get('id')} sem copy")
    for f in ir.get("formatos") or []:
        if f not in TAMANHO:
            erros.append(f"formato desconhecido: {f}")
    return {"marca": ir.get("marca"), "pecas": len(pecas), "formatos": ir.get("formatos"), "erros": erros}, not erros


def val_brandspec(ir_dir):
    """Valida o BrandSpec: cores AAA calculadas, fontes e congelamento por hash."""
    bs = carregar(ir_dir, "brandspec.ir.json")
    erros = [f"campo ausente: {k}" for k in faltam(bs, ["marca", "cores", "fontes", "logo"])]
    cores = bs.get("cores") or {}
    for k in ("fundo", "texto", "destaque"):
        if not HEX.match(str(cores.get(k, ""))):
            erros.append(f"cor inválida ou ausente: {k}")
    razoes = {}
    if not erros:
        for par in ("texto", "destaque"):
            razao = round(contraste(cores["fundo"], cores[par]), 2)
            razoes[par] = razao
            if razao < AAA:
                erros.append(f"contraste {par}/fundo {razao} abaixo de {AAA}")
    hb = hash_brandspec(bs)
    if bs.get("hash") and bs["hash"] != hb:
        erros.append("hash do BrandSpec não confere: o design system mudou")
    return {"brandspec_hash": hb, "contrastes": razoes, "erros": erros}, not erros


def val_assets(ir_dir):
    """Valida o inventário de ativos: arquivo existente e SHA-256 conferido."""
    ir = carregar(ir_dir, "assets.ir.json")
    erros = []
    ativos = ir.get("ativos") or []
    if not ativos:
        erros.append("inventário sem ativos")
    ids = [a.get("id") for a in ativos]
    if len(ids) != len(set(ids)):
        erros.append("ids de ativo repetidos")
    for a in ativos:
        caminho = os.path.join(ir_dir, a.get("arquivo", ""))
        if not SHA.match(str(a.get("sha256", ""))):
            erros.append(f"ativo {a.get('id')} sem SHA-256 válido")
        elif not os.path.isfile(caminho):
            erros.append(f"ativo {a.get('id')} sem arquivo")
        else:
            with open(caminho, "rb") as fh:
                if hashlib.sha256(fh.read()).hexdigest() != a["sha256"]:
                    erros.append(f"ativo {a.get('id')} com hash divergente")
    return {"ativos": len(ativos), "erros": erros}, not erros


def val_concept(ir_dir):
    """Valida o conceito: 3 rotas, rota escolhida, prévia e vínculo com o BrandSpec."""
    ir = carregar(ir_dir, "concept.ir.json")
    erros = [f"campo ausente: {k}" for k in faltam(ir, ["rotas", "escolhida", "previa", "brandspec_hash"])]
    rotas = [r.get("id") for r in ir.get("rotas") or []]
    if len(rotas) < 3:
        erros.append("o conceito exige 3 rotas")
    if ir.get("escolhida") and ir["escolhida"] not in rotas:
        erros.append("rota escolhida fora das rotas")
    hb = hash_brandspec(carregar(ir_dir, "brandspec.ir.json"))
    if ir.get("brandspec_hash") and ir["brandspec_hash"] != hb:
        erros.append("o conceito usa um BrandSpec diferente do congelado")
    return {"rotas": len(rotas), "erros": erros}, not erros


def val_production(ir_dir):
    """Valida a produção: cobertura exata, chave de cache por conteúdo e paralelismo."""
    ir = carregar(ir_dir, "production.ir.json")
    intake = carregar(ir_dir, "intake.ir.json")
    hb = hash_brandspec(carregar(ir_dir, "brandspec.ir.json"))
    erros = []
    if int(ir.get("paralelismo", 1)) > MAX_PARALELO:
        erros.append(f"paralelismo acima de {MAX_PARALELO}")
    pecas = {p["id"]: p for p in intake["pecas"]}
    esperado = {(i, f) for i in pecas for f in intake["formatos"]}
    visto = set()
    for item in ir.get("itens") or []:
        par = (item.get("peca"), item.get("formato"))
        visto.add(par)
        if par not in esperado:
            erros.append(f"item fora do briefing: {par[0]}/{par[1]}")
            continue
        if item.get("chave_cache") != chave_cache(hb, pecas[par[0]], par[1]):
            erros.append(f"chave de cache errada em {par[0]}/{par[1]}")
        if not item.get("psd"):
            erros.append(f"item sem PSD: {par[0]}/{par[1]}")
    for par in sorted(esperado - visto):
        erros.append(f"produção ausente: {par[0]}/{par[1]}")
    return {"itens": len(visto), "erros": erros}, not erros


def val_qa(ir_dir):
    """Valida o QA em 4 frentes: todas presentes e todas aprovadas."""
    ir = carregar(ir_dir, "qa.ir.json")
    erros = []
    frentes = ir.get("frentes") or {}
    for f in FRENTES:
        if f not in frentes:
            erros.append(f"frente ausente: {f}")
        elif frentes[f].get("aprovado") is not True:
            achados = "; ".join(frentes[f].get("achados") or ["sem detalhe"])
            erros.append(f"frente {f} reprovada: {achados}")
    return {"frentes": sorted(frentes), "erros": erros}, not erros


def val_export(ir_dir):
    """Valida a entrega: um arquivo por peça e formato, com dimensão e hash."""
    ir = carregar(ir_dir, "export.ir.json")
    intake = carregar(ir_dir, "intake.ir.json")
    erros = []
    esperado = {(p["id"], f) for p in intake["pecas"] for f in intake["formatos"]}
    visto = set()
    for a in ir.get("arquivos") or []:
        par = (a.get("peca"), a.get("formato"))
        visto.add(par)
        if par[1] in TAMANHO and (a.get("largura"), a.get("altura")) != TAMANHO[par[1]]:
            erros.append(f"dimensão errada em {par[0]}/{par[1]}")
        if not SHA.match(str(a.get("sha256", ""))):
            erros.append(f"entrega sem SHA-256 em {par[0]}/{par[1]}")
    for par in sorted(esperado - visto):
        erros.append(f"entrega ausente: {par[0]}/{par[1]}")
    if not ir.get("manifesto"):
        erros.append("manifesto ausente")
    return {"arquivos": len(visto), "erros": erros}, not erros


def val_retro(ir_dir):
    """Valida a retrospectiva: ao menos uma lição com texto."""
    ir = carregar(ir_dir, "retro.ir.json")
    licoes = [x for x in ir.get("licoes") or [] if x.get("texto")]
    erros = [] if licoes else ["retrospectiva sem lição"]
    return {"licoes": len(licoes), "erros": erros}, not erros


VALIDAR = {
    "brandspec": val_brandspec, "assets": val_assets, "concept": val_concept,
    "production": val_production, "qa": val_qa, "export": val_export, "retro": val_retro,
}


def main():
    """Despacha o subcomando e grava o JSON de saída com exit_code."""
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--saida", required=True)
    sub = p.add_subparsers(dest="cmd", required=True)
    sub.add_parser("intake").add_argument("--ir-dir", required=True)
    v = sub.add_parser("validar")
    v.add_argument("cluster", choices=sorted(VALIDAR))
    v.add_argument("--ir-dir", required=True)
    args = p.parse_args()
    try:
        res, ok = cmd_intake(args) if args.cmd == "intake" else VALIDAR[args.cluster](args.ir_dir)
    except (OSError, ValueError, KeyError, TypeError) as exc:
        res, ok = {"erros": [f"{type(exc).__name__}: {exc}"]}, False
    res["exit_code"] = 0 if ok else 1
    os.makedirs(os.path.dirname(os.path.abspath(args.saida)), exist_ok=True)
    with open(args.saida, "w", encoding="utf-8") as fh:
        json.dump(res, fh, indent=2, ensure_ascii=False)
    print(json.dumps(res, ensure_ascii=False))
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
