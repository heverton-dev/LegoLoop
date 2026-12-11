"""Portão dos contratos IR do vídeo generativo: valida cada cluster antes do próximo.

Subcomandos: intake, validar (story|bible|art|audio|scene), qc-lote e montar.
O flag global --saida grava um JSON com exit_code, no padrão dos gates do LegoLoop.
"""

import argparse
import json
import math
import os
import re
import struct
import subprocess
import sys

AQUI = os.path.dirname(os.path.abspath(__file__))
BACKENDS = ("muse", "flow", "vids", "local")
FORMATOS = ("9:16", "16:9", "1:1")
RESOLUCAO = {
    "muse": {"9:16": (704, 1248), "16:9": (1248, 704)},
    "flow": {"9:16": (720, 1280), "16:9": (1280, 720), "1:1": (720, 720)},
    "vids": {"9:16": (1080, 1920), "16:9": (1920, 1080), "1:1": (1080, 1080)},
    "local": {"9:16": (1080, 1920), "16:9": (1920, 1080), "1:1": (1080, 1080)},
}
FALLBACK = {"muse": "flow", "flow": "vids", "vids": "flow", "local": "local"}
QUEBRAS = re.compile(
    r"360|confete|fa[ií]sca|respingo|destro[cç]o|multid[aã]o|arremess|troca de m[aã]o|texto na cena|placa com",
    re.IGNORECASE,
)
PREFIXO_MUSE = "Anime EXATAMENTE a imagem anexa"


def carregar(caminho):
    """Lê um JSON IR com tolerância a BOM."""
    with open(caminho, encoding="utf-8-sig") as fh:
        return json.load(fh)


def faltam(obj, chaves):
    """Lista as chaves obrigatórias ausentes ou vazias."""
    return [k for k in chaves if k not in obj or obj[k] in (None, "", [])]


def dim_png(caminho):
    """Lê largura e altura do cabeçalho PNG, ou None quando o arquivo não é PNG."""
    with open(caminho, "rb") as fh:
        cab = fh.read(24)
    if cab[:8] != b"\x89PNG\r\n\x1a\n":
        return None
    return struct.unpack(">II", cab[16:24])


def intake_ir(ir_dir):
    """Carrega o intake.ir.json já validado do diretório IR."""
    return carregar(os.path.join(ir_dir, "intake.ir.json"))


def cmd_intake(args):
    """Valida o intake, calcula as cenas, a resolução e o plano de backend."""
    ir = carregar(os.path.join(args.ir_dir, "intake.ir.json"))
    erros = [f"campo ausente: {k}" for k in faltam(
        ir, ["tema", "estilo", "formato", "duracao_seg", "idioma", "personagens", "backend"])]
    res = {"erros": erros}
    if not erros:
        if ir["backend"] not in BACKENDS:
            erros.append(f"backend inválido: {ir['backend']}")
        if ir["formato"] not in FORMATOS:
            erros.append(f"formato inválido: {ir['formato']}")
        if not isinstance(ir["duracao_seg"], (int, float)) or ir["duracao_seg"] <= 0:
            erros.append("duracao_seg precisa ser número positivo")
    if not erros:
        backend, formato = ir["backend"], ir["formato"]
        if backend == "local" and ir.get("precisa_difusao"):
            erros.append("backend local não gera difusão: escolha muse, flow ou vids")
        if backend != "local" and ir.get("cota_verificada") is not True:
            erros.append("cota_verificada deve ser true (vids_plan ou flow_status) antes de gastar")
        tabela = RESOLUCAO[backend]
        if formato not in tabela:
            erros.append(f"formato {formato} não existe no backend {backend}")
        else:
            res["resolucao"] = list(tabela[formato])
    if not erros:
        res["num_cenas"] = math.ceil(ir["duracao_seg"] / 10)
        res["backend"] = ir["backend"]
        res["fallback"] = FALLBACK[ir["backend"]]
        res["mudo"] = bool(ir.get("mudo"))
    return res, not erros


def cmd_validar(args):
    """Valida o contrato IR de um cluster."""
    it = intake_ir(args.ir_dir)
    n = math.ceil(it["duracao_seg"] / 10)
    erros = []
    res = {"cluster": args.cluster}
    arq = os.path.join(args.ir_dir, f"{args.cluster}.ir.json")
    if args.cluster == "scene":
        cenas = sorted(f for f in os.listdir(args.ir_dir) if re.fullmatch(r"scene-\d+\.ir\.json", f))
        res["cenas"] = len(cenas)
        if len(cenas) != n:
            erros.append(f"esperadas {n} cenas, achei {len(cenas)}")
        for f in cenas:
            erros += validar_cena(os.path.join(args.ir_dir, f), it, args.ir_dir)
    else:
        if not os.path.isfile(arq):
            erros.append(f"arquivo ausente: {arq}")
        else:
            ir = carregar(arq)
            erros += {"story": validar_story, "bible": validar_bible,
                      "art": validar_art, "audio": validar_audio}[args.cluster](ir, it, n, args.ir_dir)
    res["erros"] = erros
    return res, not erros


def validar_story(ir, it, n, _dir):
    """Cada cena: 6 a 10 s, no máximo 1 falante, fala nominal e sem quebra conhecida."""
    erros = []
    cenas = ir.get("cenas", [])
    if len(cenas) != n:
        erros.append(f"esperadas {n} cenas, achei {len(cenas)}")
    for c in cenas:
        cid = c.get("id", "?")
        if not 6 <= c.get("duracao_seg", 0) <= 10:
            erros.append(f"cena {cid}: duracao_seg fora de 6 a 10")
        if len(c.get("falantes", [])) > 1:
            erros.append(f"cena {cid}: mais de 1 falante (AC-VID-006)")
        if not it.get("mudo") and not c.get("fala"):
            erros.append(f"cena {cid}: fala ausente (AC-VID-004)")
        if c.get("transicao") not in ("corte", "cadeia"):
            erros.append(f"cena {cid}: transicao deve ser corte ou cadeia")
        achou = QUEBRAS.search(c.get("acao", ""))
        if achou:
            erros.append(f"cena {cid}: ação quebra o modelo ({achou.group(0)})")
    return erros


def validar_bible(ir, it, _n, ir_dir):
    """Entidades com DNA, escala e voz; folha de modelo existente."""
    erros = []
    ents = ir.get("entidades", [])
    if len(ents) < len(it["personagens"]):
        erros.append("há personagem do intake sem entidade na bíblia")
    for e in ents:
        miss = faltam(e, ["nome", "dna", "escala", "voz"])
        if miss:
            erros.append(f"entidade {e.get('nome', '?')}: faltam {miss}")
        elif len(e["dna"]) < 20:
            erros.append(f"entidade {e['nome']}: dna curto demais")
    if not ir.get("cenarios"):
        erros.append("cenarios ausente")
    folha = os.path.join(ir_dir, ir.get("folha_modelo", "folha_modelo.png"))
    if not os.path.isfile(folha):
        erros.append("folha_modelo.png ausente")
    return erros


def validar_art(ir, it, _n, ir_dir):
    """Imagens existem e têm a proporção e a resolução alvo (AC-VID-001)."""
    erros = []
    alvo = RESOLUCAO[it["backend"]][it["formato"]]
    imgs = ir.get("imagens", [])
    if not imgs:
        erros.append("imagens ausente")
    for im in imgs:
        p = os.path.join(ir_dir, im.get("arquivo", ""))
        if not os.path.isfile(p):
            erros.append(f"imagem ausente: {im.get('arquivo')}")
            continue
        d = dim_png(p)
        if d and tuple(d) != tuple(alvo):
            erros.append(f"{im['arquivo']}: {d[0]}x{d[1]} difere de {alvo[0]}x{alvo[1]}")
    return erros


def validar_audio(ir, it, n, _dir):
    """Uma fala por cena (salvo mudo), mais trilha e SFX com modo declarado."""
    erros = []
    falas = {f.get("cena") for f in ir.get("falas", [])}
    if not it.get("mudo") and len(falas) != n:
        erros.append(f"esperadas falas para {n} cenas, achei {len(falas)}")
    for chave in ("trilha", "sfx"):
        if not ir.get(chave, {}).get("modo"):
            erros.append(f"{chave}.modo ausente")
    return erros


def validar_cena(caminho, it, ir_dir):
    """Valida um scene-NN.ir.json."""
    ir = carregar(caminho)
    nome = os.path.basename(caminho)
    erros = [f"{nome}: falta {k}" for k in faltam(ir, ["cena", "backend", "prompt", "anexo1", "video", "exit_sec"])]
    if erros:
        return erros
    if ir.get("tentativas", 1) > 3:
        erros.append(f"{nome}: mais de 3 tentativas, pausar com diagnóstico")
    if ir["backend"] == "muse" and not ir["prompt"].startswith(PREFIXO_MUSE):
        erros.append(f"{nome}: prompt muse deve começar com '{PREFIXO_MUSE}'")
    for chave in ("anexo1", "video"):
        if not os.path.isfile(os.path.join(ir_dir, ir[chave])):
            erros.append(f"{nome}: arquivo ausente {ir[chave]}")
    return erros


def cenas_ir(ir_dir):
    """Devolve os scene-NN.ir.json em ordem."""
    return sorted(f for f in os.listdir(ir_dir) if re.fullmatch(r"scene-\d+\.ir\.json", f))


def cmd_qc_lote(args):
    """Roda o QC de 5 pontos em cada cena e grava qc-NN.ir.json."""
    aprovadas, reprovadas = [], []
    for f in cenas_ir(args.ir_dir):
        cena = carregar(os.path.join(args.ir_dir, f))
        num = re.search(r"\d+", f).group(0)
        qc_json = os.path.join(args.ir_dir, f"qc-{num}.json")
        r = subprocess.run(
            [sys.executable, "-I", os.path.join(AQUI, "qc_5pontos.py"),
             os.path.join(args.ir_dir, cena["video"]), os.path.join(args.ir_dir, cena["anexo1"]),
             os.path.join(args.ir_dir, f"qc-{num}"), qc_json],
            capture_output=True, text=True, timeout=120, stdin=subprocess.DEVNULL)
        ok = r.returncode == 0
        ir = {"cena": int(num), "status": "APPROVED" if ok else "REJECTED"}
        if os.path.isfile(qc_json):
            ir["medidas"] = carregar(qc_json)
        with open(os.path.join(args.ir_dir, f"qc-{num}.ir.json"), "w", encoding="utf-8") as fh:
            json.dump(ir, fh, indent=2, ensure_ascii=False)
        (aprovadas if ok else reprovadas).append(int(num))
    return {"aprovadas": aprovadas, "reprovadas": reprovadas}, bool(aprovadas) and not reprovadas


def cmd_montar(args):
    """Monta a cadeia contínua só com cenas APPROVED e confere o sync."""
    segs = []
    for f in cenas_ir(args.ir_dir):
        cena = carregar(os.path.join(args.ir_dir, f))
        num = re.search(r"\d+", f).group(0)
        qc = carregar(os.path.join(args.ir_dir, f"qc-{num}.ir.json"))
        if qc.get("status") != "APPROVED":
            return {"erros": [f"cena {num} não aprovada no QC"]}, False
        segs.append({"clip": os.path.join(args.ir_dir, cena["video"]),
                     "start": cena.get("start_sec", 0.0), "end": cena["exit_sec"]})
    spec = os.path.join(args.ir_dir, "segments.json")
    with open(spec, "w", encoding="utf-8") as fh:
        json.dump(segs, fh, indent=2)
    mp4 = os.path.join(args.ir_dir, "master.mp4")
    master = os.path.join(args.ir_dir, "master.ir.json")
    r = subprocess.run([sys.executable, "-I", os.path.join(AQUI, "montar_cadeia.py"), spec, mp4, master],
                       capture_output=True, text=True, timeout=300, stdin=subprocess.DEVNULL)
    res = carregar(master) if os.path.isfile(master) else {"erros": [r.stderr[-300:]]}
    return res, r.returncode == 0


def main():
    """Despacha o subcomando e grava o JSON de saída com exit_code."""
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--saida", required=True)
    sub = p.add_subparsers(dest="cmd", required=True)
    for nome in ("intake", "qc-lote", "montar"):
        sub.add_parser(nome).add_argument("--ir-dir", required=True)
    v = sub.add_parser("validar")
    v.add_argument("cluster", choices=["story", "bible", "art", "audio", "scene"])
    v.add_argument("--ir-dir", required=True)
    args = p.parse_args()
    func = {"intake": cmd_intake, "validar": cmd_validar, "qc-lote": cmd_qc_lote, "montar": cmd_montar}[args.cmd]
    try:
        res, ok = func(args)
    except (OSError, ValueError, KeyError, subprocess.SubprocessError) as exc:
        res, ok = {"erros": [f"{type(exc).__name__}: {exc}"]}, False
    res["exit_code"] = 0 if ok else 1
    os.makedirs(os.path.dirname(os.path.abspath(args.saida)), exist_ok=True)
    with open(args.saida, "w", encoding="utf-8") as fh:
        json.dump(res, fh, indent=2, ensure_ascii=False)
    print(json.dumps(res, ensure_ascii=False))
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
