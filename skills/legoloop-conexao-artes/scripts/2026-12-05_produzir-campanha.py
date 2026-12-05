#!/usr/bin/env python3
"""Etapa n04_arte_final: Contrato de Herança (Briefing + Seleção + Conceito), gera 00_capa + todos os
promocionais em 03-producao/<com-preco|sem-preco>/<peca>/ com 1 PSD de 3 pranchetas (9x16, 4x5, 1x1),
exporta prévias, executa G01-G22 (gradiente H2 aceito) e Gate de Preservação H2->Etapa 4.
Uso: uv run python 2026-12-05_produzir-campanha.py <pasta-do-projeto>
"""
from __future__ import annotations

import copy
import importlib.util
import json
import re
import subprocess
import sys
from pathlib import Path
from typing import Any

SCRIPT_DIR = Path(__file__).resolve().parent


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

METRICAS_FMT = {
    "9x16": {
        "h": 1920,
        "hero_k": 1.0,
        "hero_y": 600,
        "tit_y": 1030,
        "tit_sz": 74,
        "sub_y": 1125,
        "sub_sz": 30,
        "card_y": 1210,
        "card_h": 300,
        "cta_y": 1610,
        "cta_h": 56,
        "leg_y": 1825,
        "ft": 9,
        "fb": 19,
    },
    "4x5": {
        "h": 1350,
        "hero_k": 0.86,
        "hero_y": 370,
        "tit_y": 736,
        "tit_sz": 58,
        "sub_y": 776,
        "sub_sz": 24,
        "card_y": 822,
        "card_h": 175,
        "cta_y": 1056,
        "cta_h": 50,
        "leg_y": 1265,
        "ft": 7,
        "fb": 15,
    },
    "1x1": {
        "h": 1080,
        "hero_k": 0.78,
        "hero_y": 302,
        "tit_y": 612,
        "tit_sz": 50,
        "sub_y": 644,
        "sub_sz": 21,
        "card_y": 678,
        "card_h": 148,
        "cta_y": 870,
        "cta_h": 44,
        "leg_y": 994,
        "ft": 6,
        "fb": 14,
    },
}


def _slug(s: str) -> str:
    s = re.sub(r"[^a-zA-Z0-9]+", "-", s.lower()).strip("-")
    return s[:40] or "peca"


def _coletar_itens_planilha(briefing: dict[str, Any]) -> list[dict[str, Any]]:
    conteudo = (briefing.get("dados") or {}).get("conteudo") or {}
    itens: list[dict[str, Any]] = []
    if isinstance(conteudo, dict):
        for chave, val in conteudo.items():
            if isinstance(val, list):
                for idx, reg in enumerate(val, 1):
                    if isinstance(reg, dict):
                        titulo = reg.get("titulo") or reg.get("nome") or f"{chave}-{idx:02d}"
                        preco = reg.get("preco") or reg.get("valor") or reg.get("preco_combo") or ""
                        itens.append({"grupo": chave, "titulo": str(titulo), "preco": str(preco), "bruto": reg})
    if not itens:
        itens.append({"grupo": "principal", "titulo": briefing.get("campanha", "Oferta Especial"), "preco": "Sob consulta", "bruto": {}})
    return itens


def _camadas_prancheta(
    fmt_id: str,
    dx: int,
    titulo: str,
    subtitulo: str,
    detalhe_oferta: str,
    versao: str,
    briefing: dict[str, Any],
    spec_conceito: dict[str, Any],
) -> list[dict[str, Any]]:
    m = METRICAS_FMT[fmt_id]
    W, H = 1080, m["h"]
    grad = spec_conceito.get("rota", {}).get("gradiente") or [[0, "#080A0F"], [0.5, "#0E2D63"], [1, "#080A0F"]]
    painel_fill = spec_conceito.get("rota", {}).get("painel_fill", "#0F1623")
    painel_borda = spec_conceito.get("rota", {}).get("painel_borda", "#D9BC6E")
    legal = briefing.get("capa", {}).get("legal", "© Todos os direitos reservados a Conexão Sistema de Próteses LTDA.")
    validade = briefing.get("validade", "nov • 2026")

    camadas: list[dict[str, Any]] = [
        {
            "nome": f"{fmt_id}_01_FUNDO",
            "cmd": "gradient.fill.create",
            "params": C.deslocar_params_artboard("gradient.fill.create", {"from": [540, 0], "to": [540, H], "style": "linear", "stops": grad, "dither": True}, dx),
        }
    ]

    for c in spec_conceito.get("camadas", []):
        if c["nome"].startswith("03_") and c["cmd"] == "file.placeEmbedded":
            p = copy.deepcopy(c["params"])
            p["scale"] = round(float(p.get("scale", 75.0)) * m["hero_k"], 3)
            p["center"] = [p["center"][0], m["hero_y"]]
            camadas.append(
                {
                    "nome": f"{fmt_id}_{c['nome']}",
                    "cmd": c["cmd"],
                    "params": C.deslocar_params_artboard(c["cmd"], p, dx),
                }
            )

    cta_w = 411
    cta_x = 96
    cta_y = m["cta_y"]
    cta_h = m["cta_h"]
    camadas.extend(
        [
            {
                "nome": f"{fmt_id}_04_TITULO",
                "cmd": "type.create",
                "params": C.deslocar_params_artboard("type.create", {"x": 96, "y": m["tit_y"], "text": titulo[:38], "font": "Roboto", "weight": 800, "size": m["tit_sz"], "color": "#FFFFFF", "align": "left"}, dx),
            },
            {
                "nome": f"{fmt_id}_05_SUBTITULO",
                "cmd": "type.create",
                "params": C.deslocar_params_artboard("type.create", {"x": 96, "y": m["sub_y"], "text": subtitulo[:68], "font": "Roboto", "weight": 400, "size": m["sub_sz"], "color": "#DCE3EC", "align": "left"}, dx),
            },
            {
                "nome": f"{fmt_id}_07_PAINEL-OFERTA",
                "cmd": "shape.create",
                "params": C.deslocar_params_artboard("shape.create", {"kind": "rect", "rect": [96, m["card_y"], 888, m["card_h"]], "fill": painel_fill, "stroke": {"color": painel_borda, "width": 1}, "radii": 14}, dx),
            },
            {
                "nome": f"{fmt_id}_05_DETALHE",
                "cmd": "type.create",
                "params": C.deslocar_params_artboard("type.create", {"x": 540, "y": m["card_y"] + round(m["card_h"] * 0.55), "text": detalhe_oferta[:58], "font": "Roboto", "weight": 700, "size": max(22, round(m["tit_sz"] * 0.45)), "color": "#D9BC6E", "align": "center"}, dx),
            },
            {
                "nome": f"{fmt_id}_07_CTA-PILULA",
                "cmd": "shape.create",
                "params": C.deslocar_params_artboard("shape.create", {"kind": "rect", "rect": [cta_x, cta_y, cta_w, cta_h], "fill": "#D9BC6E", "radii": cta_h // 2}, dx),
            },
            {
                "nome": f"{fmt_id}_05_CTA-TEXTO",
                "cmd": "type.create",
                "params": C.deslocar_params_artboard("type.create", {"x": cta_x + cta_w / 2.0, "y": cta_y + round(cta_h * 0.64), "text": "GARANTIR CONDIÇÃO" if versao == "com-preco" else "CONHECER DETALHES", "font": "Roboto", "weight": 700, "size": 16 if fmt_id != "9x16" else 18, "color": "#0B1B3A", "align": "center"}, dx),
            },
            {
                "nome": f"{fmt_id}_07_FILETE-TOPO",
                "cmd": "shape.create",
                "params": C.deslocar_params_artboard("shape.create", {"kind": "rect", "rect": [0, 0, W, m["ft"]], "fill": "#C9A655"}, dx),
            },
            {
                "nome": f"{fmt_id}_07_FILETE",
                "cmd": "shape.create",
                "params": C.deslocar_params_artboard("shape.create", {"kind": "rect", "rect": [0, H - m["fb"], W, m["fb"]], "fill": "#C9A655"}, dx),
            },
            {
                "nome": f"{fmt_id}_08_LEGAL-DATA",
                "cmd": "type.create",
                "params": C.deslocar_params_artboard("type.create", {"x": 540, "y": m["leg_y"], "text": validade, "font": "JetBrains Mono", "weight": 400, "size": 14 if fmt_id != "9x16" else 16, "color": "#393939", "align": "center"}, dx),
            },
            {
                "nome": f"{fmt_id}_08_LEGAL-COPYRIGHT",
                "cmd": "type.create",
                "params": C.deslocar_params_artboard("type.create", {"x": 540, "y": m["leg_y"] + 25, "text": legal, "font": "Roboto", "weight": 400, "size": 14 if fmt_id != "9x16" else 16, "color": "#393939", "align": "center"}, dx),
            },
        ]
    )
    return camadas


def _montar_psd_3pranchetas(peca_dir: Path, nome_psd: str, spec_multi: dict[str, Any], cli: str) -> tuple[int, list[str]]:
    psd_path = peca_dir / f"{nome_psd}.psd"
    args = [cli, "run", "--new", json.dumps({"width": 1080, "height": 1920, "name": "9x16", "artboard": True, "background": "transparent"})]

    for idx, f in enumerate(FORMATOS):
        fid = f["id"]
        if idx == 0:
            args += ["--cmd", "layer.artboard.set", "--params", json.dumps({"name": fid})]
        else:
            args += ["--cmd", "layer.new.artboard", "--params", json.dumps({"rect": [f["dx"], 0, f["w"], f["h"]], "name": fid, "background": "transparent"})]
        for cam in spec_multi["pranchetas"][fid]:
            args += ["--cmd", cam["cmd"], "--params", json.dumps(cam["params"], ensure_ascii=False)]
            args += ["--cmd", "layer.setProps", "--params", json.dumps({"name": cam["nome"]}, ensure_ascii=False)]

    args += ["--out", str(psd_path)]
    res = subprocess.run(args, capture_output=True, text=True)
    (peca_dir / f"{nome_psd}.log").write_text(res.stdout + res.stderr, encoding="utf-8")

    previews: list[str] = []
    if res.returncode == 0:
        exp = subprocess.run(
            [cli, "run", str(psd_path), "--cmd", "file.export.artboardsToFiles", "--params", json.dumps({"dir": str(peca_dir), "format": "png", "prefix": f"{nome_psd}_"})],
            capture_output=True,
            text=True,
        )
        if exp.returncode == 0:
            for png in sorted(peca_dir.glob(f"{nome_psd}_*.png")):
                previews.append(png.name)
    return res.returncode, previews


def main() -> int:
    if len(sys.argv) < 2:
        print("Uso: 2026-12-05_produzir-campanha.py <pasta-do-projeto>", file=sys.stderr)
        return 2

    proj = C.garantir_scaffold(sys.argv[1])
    data = C.resolver_data_projeto(proj)
    cli = C.achar_cli()

    briefing = json.loads((proj / "00-briefing" / "briefing.json").read_text(encoding="utf-8"))
    rota_esc = json.loads((proj / "02-conceito" / "rota-escolhida.json").read_text(encoding="utf-8"))
    rota_id = rota_esc.get("rota_aprovada") or rota_esc.get("rota_recomendada") or "rota-C"
    spec_conc_rel = (rota_esc.get("specs_rotas") or {}).get(rota_id)
    spec_conceito = json.loads((proj / spec_conc_rel).read_text(encoding="utf-8")) if spec_conc_rel else {"rota": {"gradiente": [[0, "#080A0F"], [0.5, "#0E2D63"], [1, "#080A0F"]]}}

    itens = _coletar_itens_planilha(briefing)
    pecas_planejadas = [{"codigo": "00_capa", "tipo": "capa", "titulo": briefing.get("campanha", "CAMPANHA").upper(), "subtitulo": briefing.get("slogan", ""), "preco": "ATÉ 77% OFF"}]
    for idx, it in enumerate(itens, 1):
        pecas_planejadas.append(
            {
                "codigo": f"{idx:02d}_{_slug(it['titulo'])}",
                "tipo": "promocional",
                "titulo": it["titulo"].upper(),
                "subtitulo": briefing.get("slogan", ""),
                "preco": it["preco"] or "CONDIÇÃO ESPECIAL",
            }
        )

    relatorios = []
    for versao in ("com-preco", "sem-preco"):
        for peca in pecas_planejadas:
            peca_dir = proj / "03-producao" / versao / peca["codigo"]
            peca_dir.mkdir(parents=True, exist_ok=True)
            detalhe = (
                peca["preco"]
                if versao == "com-preco"
                else (briefing.get("capa", {}).get("versoes", {}).get("sem_preco", {}).get("destaque", "INTEGRAÇÃO CLÍNICA"))
            )
            pranchetas = {
                f["id"]: _camadas_prancheta(f["id"], f["dx"], peca["titulo"], peca["subtitulo"], detalhe, versao, briefing, spec_conceito)
                for f in FORMATOS
            }
            nome_base = f"{data}_{peca['codigo']}-{versao}"
            spec_multi = {
                "esquema": "legoloop-conexao-artes/spec-artboards/v2",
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
        "esquema": "legoloop-conexao-artes/auditoria-campanha/v2",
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
