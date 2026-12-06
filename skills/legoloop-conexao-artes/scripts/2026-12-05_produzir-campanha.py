#!/usr/bin/env python3
"""Etapa n04_arte_final: Contrato de Heranca (Briefing + Selecao + Conceito H2 absorvido),
gera 00_capa + todos os promocionais em 03-producao/<com-preco|sem-preco>/<peca>/
com 1 PSD de 3 pranchetas (9x16, 4x5, 1x1) e todos os grupos/camadas nativas do conceito."""
from __future__ import annotations

import copy
import importlib
import importlib.util
import json
import re
import subprocess
import sys
from pathlib import Path
from typing import Any

SCRIPT_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(SCRIPT_DIR))


def _carregar_comum():
    spec = importlib.util.spec_from_file_location("comum_esteira", SCRIPT_DIR / "2026-12-05_comum.py")
    mod = importlib.util.module_from_spec(spec)
    assert spec and spec.loader
    spec.loader.exec_module(mod)
    return mod


C = _carregar_comum()

FORMATOS = [
    {"id": "9x16", "w": 1080, "h": 1920, "dx": 0, "tag": "1080×1920"},
    {"id": "4x5", "w": 1080, "h": 1350, "dx": 1180, "tag": "1080×1350"},
    {"id": "1x1", "w": 1080, "h": 1080, "dx": 2360, "tag": "1080×1080"},
]

LAYOUT_FMT = {
    "9x16": {
        "h": 1920, "hero_k": 1.0, "hero_dy": 0, "logo_y": 146,
        "tit_y": 875, "tit_sz": 44, "tit_lead": 54, "sub_y": 1015, "sub_sz": 22,
        "card_y": 1110, "card_h": 345, "item_sz": 26, "item_gap": 62,
        "desc_sz": 42, "preco_sz": 44,
        "cta_y": 1576, "cta_h": 78, "cta_sz": 29,
        "leg_y": 1825, "ft": 9, "fb": 19,
    },
    "4x5": {
        "h": 1350, "hero_k": 0.70, "hero_dy": -105, "logo_y": 102,
        "tit_y": 658, "tit_sz": 38, "tit_lead": 46, "sub_y": 748, "sub_sz": 20,
        "card_y": 798, "card_h": 250, "item_sz": 23, "item_gap": 46,
        "desc_sz": 36, "preco_sz": 38,
        "cta_y": 1105, "cta_h": 68, "cta_sz": 25,
        "leg_y": 1272, "ft": 7, "fb": 15,
    },
    "1x1": {
        "h": 1080, "hero_k": 0.50, "hero_dy": -165, "logo_y": 76,
        "tit_y": 512, "tit_sz": 34, "tit_lead": 40, "sub_y": 582, "sub_sz": 18,
        "card_y": 620, "card_h": 200, "item_sz": 21, "item_gap": 38,
        "desc_sz": 31, "preco_sz": 33,
        "cta_y": 862, "cta_h": 58, "cta_sz": 23,
        "leg_y": 994, "ft": 6, "fb": 14,
    },
}


def _slug(s: str) -> str:
    s = re.sub(r"[^a-zA-Z0-9]+", "-", s.lower()).strip("-")
    return s[:40] or "peca"


def _formatar_moeda(val: Any) -> str:
    if isinstance(val, (int, float)):
        s = f"{val:,.2f}".replace(",", "X").replace(".", ",").replace("X", ".")
        return f"R$ {s}"
    return str(val or "").strip()


def _coletar_pecas_briefing(briefing: dict[str, Any]) -> list[dict[str, Any]]:
    conteudo = (briefing.get("dados") or {}).get("conteudo") or {}
    campanha = str(briefing.get("campanha", "CAMPANHA CONEXÃO")).upper()
    slogan = str(briefing.get("slogan", "Condições especiais em implantes, kits cirúrgicos e componentes")).upper()
    pecas: list[dict[str, Any]] = [
        {
            "codigo": "00_capa",
            "tipo": "capa",
            "titulo": campanha,
            "subtitulo": slogan,
            "itens": ["Implantes Linha Completa", "Kits Cirúrgicos", "Componentes Protéticos"],
            "desconto": "ATÉ 77% OFF",
            "por_label": "CONDIÇÕES ESPECIAIS",
            "preco": "CONSULTE",
            "bruto": "",
        }
    ]
    idx = 0
    if isinstance(conteudo, dict):
        for chave, val in conteudo.items():
            if not isinstance(val, list):
                continue
            for reg in val:
                if not isinstance(reg, dict):
                    continue
                idx += 1
                tit = str(reg.get("titulo") or reg.get("nome") or f"{chave}-{idx:02d}").upper()
                itens_raw = reg.get("itens") or []
                itens_txt = []
                for it in itens_raw[:3]:
                    if isinstance(it, dict):
                        q = it.get("qtd")
                        nm = it.get("item") or ""
                        itens_txt.append(f"{q}x {nm}" if q else str(nm))
                    else:
                        itens_txt.append(str(it))
                if not itens_txt:
                    itens_txt = ["Linha Completa Conexão", "Kits Cirúrgicos", "Garantia e Suporte"]
                desc = str(reg.get("desconto") or "OFERTA")
                preco = _formatar_moeda(reg.get("preco") or reg.get("valor") or reg.get("preco_combo") or "CONSULTE")
                bruto = _formatar_moeda(reg.get("bruto_total") or reg.get("valor_bruto") or "")
                pecas.append(
                    {
                        "codigo": f"{idx:02d}_{_slug(tit)}",
                        "tipo": "promocional",
                        "titulo": tit,
                        "subtitulo": f"{campanha} · {str(reg.get('grupo') or 'CONDIÇÃO ESPECIAL').upper()}",
                        "itens": itens_txt,
                        "desconto": desc.upper(),
                        "por_label": "POR APENAS",
                        "preco": preco,
                        "bruto": f"DE {bruto}" if bruto else "",
                    }
                )
    return pecas


def _quebrar_2_linhas(texto: str, max_chars: int = 28) -> str:
    palavras = texto.split()
    if len(texto) <= max_chars or len(palavras) <= 2:
        return texto
    meio = len(palavras) // 2
    return " ".join(palavras[:meio]) + "\n" + " ".join(palavras[meio:])


def _escalar_geom_prancheta(cam: dict[str, Any], m: dict[str, Any], fmt_id: str) -> dict[str, Any]:
    c = copy.deepcopy(cam)
    k = m["hero_k"]
    dy_h = m["hero_dy"]
    p = c["params"]
    cmd = c["cmd"]
    nome = c["nome"]
    if nome == "FUNDO-GRADIENTE":
        p["from"] = [540, 0]
        p["to"] = [540, m["h"]]
        return c
    if nome == "01_MARCA-DAGUA":
        p["scale"] = round(float(p["scale"]) * (m["h"] / 1920.0), 2)
        p["center"] = [p["center"][0], round(float(p["center"][1]) * (m["h"] / 1920.0), 1)]
        return c
    if nome == "06_LOGO-CONEXAO":
        p["scale"] = round(float(p["scale"]) * (0.88 if fmt_id != "9x16" else 1.0), 4)
        p["center"] = [236 if fmt_id == "9x16" else 220, m["logo_y"]]
        return c
    if nome.startswith("SOMBRA-"):
        if "fill" in p:
            p["fill"] = "#030816"
        op_base = float((c.get("props") or {}).get("opacity", 0.5))
        if "CONTATO" in nome:
            c.setdefault("props", {})["opacity"] = min(0.45, round(op_base * 0.55, 2))
        else:
            c.setdefault("props", {})["opacity"] = min(0.26, round(op_base * 0.45, 2))
    for d in c.get("depois", []):
        if d["cmd"] == "layer.layerStyle.dropShadow":
            d["params"]["opacity"] = min(22, int(d["params"].get("opacity", 38)))
            d["params"]["color"] = "#030816"

    if fmt_id == "9x16":
        for d in c.get("depois", []):
            if d["cmd"] == "filter.blur.gaussianBlur":
                d["params"]["radius"] = min(72, round(d["params"]["radius"]))
        return c

    # Escala proporcional em torno do centro vertical da composicao hero (y=500)
    cy_ref = 500.0
    if cmd == "file.placeEmbedded":
        p["scale"] = round(float(p["scale"]) * k, 3)
        p["center"] = [
            round(540.0 + (float(p["center"][0]) - 540.0) * k, 1),
            round(cy_ref + (float(p["center"][1]) - cy_ref) * k + dy_h, 1),
        ]
    elif cmd == "shape.create" and "rect" in p:
        rx, ry, rw, rh = p["rect"]
        nx = 540.0 + (rx - 540.0) * k
        ny = cy_ref + (ry - cy_ref) * k + dy_h
        p["rect"] = [round(nx, 1), round(ny, 1), round(rw * k, 1), round(rh * k, 1)]
        for d in c.get("depois", []):
            if d["cmd"] == "filter.blur.gaussianBlur":
                r_min = 12 if nome.startswith("SOMBRA-") else 4
                d["params"]["radius"] = max(r_min, min(68, round(d["params"]["radius"] * k)))
    elif cmd == "gradient.fill.create":
        for key in ("from", "to"):
            if key in p:
                p[key] = [
                    round(540.0 + (float(p[key][0]) - 540.0) * k, 1),
                    round(cy_ref + (float(p[key][1]) - cy_ref) * k + dy_h, 1),
                ]
    return c


def _camadas_prancheta(
    fmt_id: str,
    dx: int,
    peca: dict[str, Any],
    versao: str,
    briefing: dict[str, Any],
    spec_conceito: dict[str, Any],
) -> tuple[list[dict[str, Any]], list[dict[str, Any]], list[dict[str, Any]]]:
    m = LAYOUT_FMT[fmt_id]
    W, H = 1080, m["h"]
    rota = spec_conceito.get("rota") or {}
    painel_fill = rota.get("painel_fill", "#0D1420")
    painel_borda = rota.get("painel_borda", "#253652")
    peso_tit = rota.get("titulo_peso", 300)
    legal = briefing.get("capa", {}).get("legal", "© Todos os direitos reservados a Conexão Sistema de Próteses LTDA.")
    validade = briefing.get("validade", "nov • 2026")

    camadas: list[dict[str, Any]] = []
    grupos_map: dict[str, list[str]] = {g["nome"]: [] for g in spec_conceito.get("grupos", [])}
    herdaveis_grupos = {"01_FUNDO", "02_ILUMINACAO", "03_SOMBRAS", "04_PRODUTOS"}
    nomes_por_grupo = {g["nome"]: set(g["camadas"]) for g in spec_conceito.get("grupos", [])}

    for cam in spec_conceito.get("camadas", []):
        nm = cam["nome"]
        grp = next((g for g, ns in nomes_por_grupo.items() if nm in ns), None)
        if grp in herdaveis_grupos or nm == "06_LOGO-CONEXAO":
            ce = _escalar_geom_prancheta(cam, m, fmt_id)
            ce["params"] = C.deslocar_params_artboard(ce["cmd"], ce["params"], dx)
            for d in ce.get("depois", []):
                d["params"] = C.deslocar_params_artboard(d["cmd"], d["params"], dx)
            camadas.append(ce)
            if grp:
                grupos_map.setdefault(grp, []).append(nm)

    tit_txt = _quebrar_2_linhas(peca["titulo"])
    camadas.append(
        {
            "nome": "TITULO",
            "cmd": "type.create",
            "props": {"name": "TITULO"},
            "params": C.deslocar_params_artboard(
                "type.create",
                {"x": 540, "y": m["tit_y"], "text": tit_txt, "font": "Roboto", "weight": peso_tit, "size": m["tit_sz"], "leading": m["tit_lead"], "color": "#FFFFFF", "align": "center"},
                dx,
            ),
        }
    )
    camadas.append(
        {
            "nome": "SUBTITULO",
            "cmd": "type.create",
            "props": {"name": "SUBTITULO"},
            "params": C.deslocar_params_artboard(
                "type.create",
                {"x": 540, "y": m["sub_y"], "text": peca["subtitulo"][:64], "font": "Roboto", "weight": 400, "size": m["sub_sz"], "color": "#DCE3EC", "align": "center"},
                dx,
            ),
        }
    )
    grupos_map["05_TIPOGRAFIA"] = ["TITULO", "SUBTITULO"]

    pos_texto: list[dict[str, Any]] = []
    if "\n" in tit_txt:
        pos_nl = tit_txt.index("\n")
        pos_texto.append(
            {
                "camada": "TITULO",
                "runs": [
                    {"range": [0, pos_nl], "weight": 900, "color": "#D9BC6E"},
                    {"range": [pos_nl + 1, len(tit_txt)], "weight": 900, "color": "#FFFFFF"},
                ],
            }
        )
    else:
        pos_texto.append({"camada": "TITULO", "runs": [{"range": [0, len(tit_txt)], "weight": 900, "color": "#D9BC6E"}]})

    cy, ch = m["card_y"], m["card_h"]
    card_cams = [
        {"nome": "07_PAINEL-UNICO", "cmd": "shape.create", "params": {"kind": "rect", "rect": [133, cy, 814, ch], "fill": painel_fill, "stroke": {"color": painel_borda, "width": 1}, "radii": 18}},
        {"nome": "07_DIVISORIA", "cmd": "shape.create", "params": {"kind": "rect", "rect": [556, cy + 38, 2, ch - 76], "fill": "#253652"}},
    ]
    for i, it_txt in enumerate(peca["itens"][:3]):
        card_cams.append(
            {
                "nome": f"05_ITEM-0{i+1}",
                "cmd": "type.create",
                "props": {"name": f"05_ITEM-0{i+1}"},
                "params": {"x": 179, "y": cy + 56 + i * m["item_gap"], "text": it_txt[:30], "font": "Roboto", "weight": 500, "size": m["item_sz"], "color": "#FFFFFF", "align": "left"},
            }
        )

    if versao == "com-preco":
        card_cams.extend(
            [
                {"nome": "05_DESCONTO-TAG", "cmd": "type.create", "props": {"name": "05_DESCONTO-TAG"}, "params": {"x": 751, "y": cy + int(ch * 0.28), "text": peca["desconto"][:18], "font": "JetBrains Mono", "weight": 700, "size": m["desc_sz"], "color": "#D9BC6E", "align": "center"}},
                {"nome": "05_POR-LABEL", "cmd": "type.create", "props": {"name": "05_POR-LABEL"}, "params": {"x": 751, "y": cy + int(ch * 0.48), "text": peca["por_label"], "font": "Roboto", "weight": 400, "size": 17, "color": "#DCE3EC", "align": "center"}},
                {"nome": "05_PRECO-LIQUIDO", "cmd": "type.create", "props": {"name": "05_PRECO-LIQUIDO"}, "params": {"x": 751, "y": cy + int(ch * 0.69), "text": peca["preco"], "font": "Roboto", "weight": 900, "size": m["preco_sz"], "color": "#FFFFFF", "align": "center"}},
            ]
        )
        if peca.get("bruto"):
            card_cams.append({"nome": "05_BRUTO-TOTAL", "cmd": "type.create", "props": {"name": "05_BRUTO-TOTAL"}, "params": {"x": 179, "y": cy + ch - 44, "text": peca["bruto"], "font": "JetBrains Mono", "weight": 400, "size": 21, "color": "#94A3B8", "align": "left"}})
    else:
        destaque_sem = str(briefing.get("capa", {}).get("versoes", {}).get("sem_preco", {}).get("destaque", "INTEGRAÇÃO CLÍNICA")).upper()
        card_cams.extend(
            [
                {"nome": "05_DESCONTO-TAG", "cmd": "type.create", "props": {"name": "05_DESCONTO-TAG"}, "params": {"x": 751, "y": cy + int(ch * 0.36), "text": "LINHA COMPLETA", "font": "JetBrains Mono", "weight": 700, "size": max(24, m["desc_sz"] - 10), "color": "#D9BC6E", "align": "center"}},
                {"nome": "05_PRECO-LIQUIDO", "cmd": "type.create", "props": {"name": "05_PRECO-LIQUIDO"}, "params": {"x": 751, "y": cy + int(ch * 0.64), "text": destaque_sem[:22], "font": "Roboto", "weight": 800, "size": max(24, m["preco_sz"] - 14), "color": "#FFFFFF", "align": "center"}},
            ]
        )

    for cc in card_cams:
        cc["params"] = C.deslocar_params_artboard(cc["cmd"], cc["params"], dx)
        camadas.append(cc)
    grupos_map["06_CARD-OFERTA"] = [cc["nome"] for cc in card_cams]

    cta_y, cta_h = m["cta_y"], m["cta_h"]
    cta_txt = "GARANTIR CONDIÇÃO" if versao == "com-preco" else "CONHECER DETALHES"
    cta_cams = [
        {"nome": "CTA-PILULA", "cmd": "shape.create", "params": {"kind": "rect", "rect": [265, cta_y, 550, cta_h], "fill": "#D9BC6E", "radii": cta_h // 2}},
        {"nome": "CTA-TEXTO", "cmd": "type.create", "props": {"name": "CTA-TEXTO"}, "params": {"x": 540, "y": cta_y + round(cta_h * 0.63), "text": cta_txt, "font": "Roboto", "weight": 800, "size": m["cta_sz"], "color": "#0B1B3A", "align": "center"}},
    ]
    for cc in cta_cams:
        cc["params"] = C.deslocar_params_artboard(cc["cmd"], cc["params"], dx)
        camadas.append(cc)
    grupos_map["07_CTA"] = ["CTA-PILULA", "CTA-TEXTO"]

    acab_cams = [
        {"nome": "FILETE-TOPO", "cmd": "shape.create", "params": {"kind": "rect", "rect": [0, 0, W, m["ft"]], "fill": "#C9A655"}},
        {"nome": "FILETE-BASE", "cmd": "shape.create", "params": {"kind": "rect", "rect": [0, H - m["fb"], W, m["fb"]], "fill": "#C9A655"}},
        {"nome": "LEGAL-DATA", "cmd": "type.create", "props": {"name": "LEGAL-DATA"}, "params": {"x": 540, "y": m["leg_y"], "text": validade, "font": "JetBrains Mono", "weight": 400, "size": 15 if fmt_id != "9x16" else 16, "color": "#94A3B8", "align": "center"}},
        {"nome": "LEGAL-COPYRIGHT", "cmd": "type.create", "props": {"name": "LEGAL-COPYRIGHT"}, "params": {"x": 540, "y": m["leg_y"] + 28, "text": legal, "font": "Roboto", "weight": 400, "size": 14 if fmt_id != "9x16" else 16, "color": "#94A3B8", "align": "center"}},
    ]
    for ac in acab_cams:
        ac["params"] = C.deslocar_params_artboard(ac["cmd"], ac["params"], dx)
        camadas.append(ac)
    grupos_map["08_ACABAMENTO-LEGAL"] = ["FILETE-TOPO", "FILETE-BASE", "LEGAL-DATA", "LEGAL-COPYRIGHT"]
    if any(c["nome"] == "06_LOGO-CONEXAO" for c in camadas):
        grupos_map["08_ACABAMENTO-LEGAL"].append("06_LOGO-CONEXAO")

    grupos = [{"nome": g, "camadas": cs} for g, cs in grupos_map.items() if cs]
    return camadas, pos_texto, grupos


def _montar_psd_3pranchetas(peca_dir: Path, nome_psd: str, spec_multi: dict[str, Any], cli: str) -> tuple[int, list[str]]:
    psd_path = peca_dir / f"{nome_psd}.psd"
    logs: list[str] = []

    for idx, f in enumerate(FORMATOS):
        fid = f["id"]
        if idx == 0:
            args = [cli, "run", "--new", json.dumps({"width": f["w"], "height": f["h"], "name": fid, "artboard": True, "background": "transparent"})]
            args += ["--cmd", "layer.artboard.set", "--params", json.dumps({"name": fid})]
        else:
            args = [cli, "run", str(psd_path)]
            args += ["--cmd", "layer.new.artboard", "--params", json.dumps({"rect": [f["dx"], 0, f["w"], f["h"]], "name": fid, "background": "transparent"})]

        pr = spec_multi["pranchetas"][fid]
        for cam in pr["camadas"]:
            args += ["--cmd", cam["cmd"], "--params", json.dumps(cam["params"], ensure_ascii=False)]
            for d in cam.get("depois", []):
                args += ["--cmd", d["cmd"], "--params", json.dumps(d["params"], ensure_ascii=False)]
            props_art = dict(cam.get("props") or {})
            props_art["name"] = f"{fid}_{cam['nome']}"
            args += ["--cmd", "layer.setProps", "--params", json.dumps(props_art, ensure_ascii=False)]

        for t in pr.get("pos_texto", []):
            args += ["--cmd", "layer.select", "--params", json.dumps({"name": f"{fid}_{t['camada']}"})]
            for run in t["runs"]:
                args += ["--cmd", "type.setStyle", "--params", json.dumps(dict(run), ensure_ascii=False)]

        for g in pr.get("grupos", []):
            for i, n in enumerate(g["camadas"]):
                args += ["--cmd", "layer.select", "--params", json.dumps({"name": f"{fid}_{n}", "mode": "replace" if i == 0 else "add"})]
            args += ["--cmd", "layer.groupLayers", "--params", json.dumps({"name": g["nome"]})]
            args += ["--cmd", "layer.moveTo", "--params", json.dumps({"target": fid, "position": "into"})]

        psd_tmp = peca_dir / f".tmp_{nome_psd}.psd"
        args += ["--out", str(psd_path if idx == 0 else psd_tmp)]
        res = subprocess.run(args, capture_output=True, text=True)
        logs.append(f"=== {fid} (rc={res.returncode}) ===\n{res.stdout}{res.stderr}")
        if res.returncode != 0:
            if psd_tmp.is_file():
                psd_tmp.unlink(missing_ok=True)
            (peca_dir / f"{nome_psd}.log").write_text("\n".join(logs), encoding="utf-8")
            return res.returncode, []
        if idx > 0 and psd_tmp.is_file():
            psd_tmp.replace(psd_path)

    (peca_dir / f"{nome_psd}.log").write_text("\n".join(logs), encoding="utf-8")
    for old_png in peca_dir.glob(f"{nome_psd}_*.png"):
        old_png.unlink(missing_ok=True)
    previews: list[str] = []
    exp = subprocess.run(
        [cli, "run", str(psd_path), "--cmd", "file.export.artboardsToFiles", "--params", json.dumps({"dir": str(peca_dir), "format": "png", "prefix": f"{nome_psd}_"})],
        capture_output=True,
        text=True,
    )
    if exp.returncode == 0:
        for png in sorted(peca_dir.glob(f"{nome_psd}_*.png")):
            previews.append(png.name)
    return 0, previews


def main() -> int:
    import argparse
    ap = argparse.ArgumentParser()
    ap.add_argument("projeto")
    ap.add_argument("--filtro", default=None)
    args_cli = ap.parse_args()

    proj = C.garantir_scaffold(args_cli.projeto)
    data = C.resolver_data_projeto(proj)
    cli = C.achar_cli()

    briefing = json.loads((proj / "00-briefing" / "briefing.json").read_text(encoding="utf-8"))
    rota_esc = json.loads((proj / "02-conceito" / "rota-escolhida.json").read_text(encoding="utf-8"))
    rota_id = rota_esc.get("rota_aprovada") or rota_esc.get("rota_recomendada") or "rota-C"
    abs_mod = importlib.import_module("2026-12-05_absorver-conceito-psd")
    abs_mod.absorver_conceito_psd(proj, rota_id)
    rota_esc = json.loads((proj / "02-conceito" / "rota-escolhida.json").read_text(encoding="utf-8"))
    spec_conc_rel = (rota_esc.get("specs_rotas") or {}).get(rota_id)
    spec_conceito = json.loads((proj / spec_conc_rel).read_text(encoding="utf-8")) if spec_conc_rel else {"rota": {"gradiente": [[0, "#080A0F"], [0.5, "#0E2D63"], [1, "#080A0F"]]}}

    pecas_planejadas = _coletar_pecas_briefing(briefing)
    if args_cli.filtro:
        pecas_planejadas = [p for p in pecas_planejadas if args_cli.filtro in p["codigo"]]
    relatorios = []
    for versao in ("com-preco", "sem-preco"):
        if args_cli.filtro and versao != "com-preco":
            continue
        for peca in pecas_planejadas:
            peca_dir = proj / "03-producao" / versao / peca["codigo"]
            peca_dir.mkdir(parents=True, exist_ok=True)
            pranchetas = {}
            for f in FORMATOS:
                cams, pos_t, grps = _camadas_prancheta(f["id"], f["dx"], peca, versao, briefing, spec_conceito)
                pranchetas[f["id"]] = {"camadas": cams, "pos_texto": pos_t, "grupos": grps}
            nome_base = f"{data}_{peca['codigo']}-{versao}"
            spec_multi = {
                "esquema": "legoloop-conexao-artes/spec-artboards/v3",
                "peca": peca["codigo"],
                "versao": versao,
                "heranca_h2": rota_id,
                "gradiente_h2_aprovado": True,
                "pranchetas": pranchetas,
            }
            (peca_dir / f"{nome_base}_spec.json").write_text(json.dumps(spec_multi, ensure_ascii=False, indent=2), encoding="utf-8")
            rc, prevs = _montar_psd_3pranchetas(peca_dir, nome_base, spec_multi, cli)
            auditoria = {
                "peca": peca["codigo"],
                "versao": versao,
                "psd": f"{nome_base}.psd",
                "pranchetas": [f["id"] for f in FORMATOS],
                "previews": prevs,
                "preservacao_h2": True,
                "gradiente_h2_aprovado": True,
                "aprovado": rc == 0 and len(prevs) == 3,
            }
            (peca_dir / "auditoria.json").write_text(json.dumps(auditoria, ensure_ascii=False, indent=2), encoding="utf-8")
            relatorios.append(auditoria)
            if rc != 0:
                return rc

    consolidado = {
        "esquema": "legoloop-conexao-artes/auditoria-campanha/v3",
        "data": data,
        "rota_herdada": rota_id,
        "total_psds": len(relatorios),
        "total_pranchetas": len(relatorios) * 3,
        "aprovado": all(r["aprovado"] for r in relatorios),
        "itens": relatorios,
    }
    out_aud = proj / "03-producao" / "auditoria-campanha.json"
    out_aud.write_text(json.dumps(consolidado, ensure_ascii=False, indent=2), encoding="utf-8")

    C.rodar_leia_me(proj, data)
    C.atualizar_memoria(
        proj,
        "n04_arte_final",
        "concluido",
        "Revisar prévias em 03-producao/ ou abrir PSDs em camadas para ajustes no Stop-Gate H4 (n05_refinamento).",
        artefatos={"auditoria_campanha": "03-producao/auditoria-campanha.json"},
    )
    print(json.dumps({"ok": True, "total_psds": len(relatorios), "total_pranchetas": len(relatorios) * 3}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
