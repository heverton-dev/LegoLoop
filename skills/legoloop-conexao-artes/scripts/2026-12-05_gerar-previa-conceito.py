#!/usr/bin/env python3
"""Etapa n03_conceito (após Seleção de Ativos H3): renderiza 3 rotas via PhotoCraft CLI
usando os ativos escolhidos, prancha comparativa H2 e versão ajustada caso aprovada com ressalvas.
Uso: uv run python 2026-12-05_gerar-previa-conceito.py <pasta-do-projeto>
"""
from __future__ import annotations

import importlib.util
import json
import subprocess
import sys
from pathlib import Path
from typing import Any

from PIL import Image, ImageDraw, ImageFont

SCRIPT_DIR = Path(__file__).resolve().parent


def _carregar_comum():
    spec = importlib.util.spec_from_file_location("comum_esteira", SCRIPT_DIR / "2026-12-05_comum.py")
    mod = importlib.util.module_from_spec(spec)
    assert spec and spec.loader
    spec.loader.exec_module(mod)
    return mod


C = _carregar_comum()

ROTAS_BASE = [
    {
        "id": "rota-A",
        "nome": "Clássico Vitrine",
        "titulo_peso": 800,
        "painel_fill": "#121E33",
        "painel_borda": "#2A4365",
        "gradiente": [[0, "#0A3A7A"], [1, "#0D0D0D"]],
    },
    {
        "id": "rota-B",
        "nome": "Contraste Alto Destaque",
        "titulo_peso": 700,
        "painel_fill": "#111A2B",
        "painel_borda": "#508BBF",
        "gradiente": [[0, "#092554"], [0.55, "#0E2D63"], [1, "#090B10"]],
    },
    {
        "id": "rota-C",
        "nome": "Editorial Minimalista Escuro",
        "titulo_peso": 300,
        "painel_fill": "#0F1623",
        "painel_borda": "#1F2E47",
        "gradiente": [[0, "#080A0F"], [0.5, "#0E2D63"], [1, "#080A0F"]],
    },
]


def _construir_spec_rota(proj: Path, rota: dict[str, Any], briefing: dict[str, Any], selecao: dict[str, Any]) -> dict[str, Any]:
    W, H = 1080, 1920
    campanha = briefing.get("campanha", "CAMPANHA CONEXÃO")
    slogan = briefing.get("slogan", "Condições especiais Conexão Implantes")
    validade = briefing.get("validade", "nov • 2026")
    legal = briefing.get("capa", {}).get("legal", "© Todos os direitos reservados a Conexão Sistema de Próteses LTDA.")

    camadas: list[dict[str, Any]] = [
        {
            "nome": "01_FUNDO",
            "cmd": "gradient.fill.create",
            "params": {"from": [540, 0], "to": [540, H], "style": "linear", "stops": rota["gradiente"], "dither": True},
        }
    ]

    ativos = selecao.get("ativos") or []
    if ativos:
        heroi = ativos[0]
        arq = Path(heroi["arquivo"])
        if not arq.is_absolute():
            arq = proj / arq
        if arq.is_file():
            from PIL import Image as _Im
            with _Im.open(arq) as _im:
                w0, h0 = _im.size
            scale_pct = round(min(720 / w0, 620 / h0) * 100, 3)
            camadas.append(
                {
                    "nome": "03_KEY-VISUAL",
                    "cmd": "file.placeEmbedded",
                    "params": {"path": str(arq), "scale": scale_pct, "fit": False, "smartObject": True, "center": [540, 560]},
                }
            )

    camadas.extend(
        [
            {
                "nome": "04_TITULO",
                "cmd": "type.create",
                "params": {
                    "x": 96,
                    "y": 1030,
                    "text": campanha.upper(),
                    "font": "Roboto",
                    "weight": 800,
                    "size": 74,
                    "color": "#FFFFFF",
                    "align": "left",
                },
            },
            {
                "nome": "05_SUBTITULO",
                "cmd": "type.create",
                "params": {
                    "x": 96,
                    "y": 1125,
                    "text": slogan[:64],
                    "font": "Roboto",
                    "weight": 400,
                    "size": 30,
                    "color": "#DCE3EC",
                    "align": "left",
                },
            },
        ]
    )

    for idx in range(3):
        x0 = 96 + idx * 304
        camadas.append(
            {
                "nome": f"07_PAINEL-{idx + 1:02d}",
                "cmd": "shape.create",
                "params": {
                    "kind": "rect",
                    "rect": [x0, 1210, 280, 320],
                    "fill": rota["painel_fill"],
                    "stroke": {"color": rota["painel_borda"], "width": 1},
                    "radii": 14,
                },
            }
        )
        camadas.append(
            {
                "nome": f"05_ITEM-{idx + 1:02d}",
                "cmd": "type.create",
                "params": {
                    "x": x0 + 24,
                    "y": 1265,
                    "text": f"OPÇÃO {idx + 1:02d}",
                    "font": "JetBrains Mono",
                    "weight": 500,
                    "size": 20,
                    "color": "#D9BC6E",
                    "align": "left",
                },
            }
        )

    camadas.extend(
        [
            {
                "nome": "07_CTA-PILULA",
                "cmd": "shape.create",
                "params": {"kind": "rect", "rect": [96, 1610, 411, 56], "fill": "#D9BC6E", "radii": 28},
            },
            {
                "nome": "05_CTA-TEXTO",
                "cmd": "type.create",
                "params": {
                    "x": 301.5,
                    "y": 1647,
                    "text": "FALAR COM CONSULTOR",
                    "font": "Roboto",
                    "weight": 700,
                    "size": 18,
                    "color": "#0B1B3A",
                    "align": "center",
                },
            },
            {
                "nome": "07_FILETE-TOPO",
                "cmd": "shape.create",
                "params": {"kind": "rect", "rect": [0, 0, W, 9], "fill": "#C9A655"},
            },
            {
                "nome": "07_FILETE",
                "cmd": "shape.create",
                "params": {"kind": "rect", "rect": [0, H - 19, W, 19], "fill": "#C9A655"},
            },
            {
                "nome": "08_LEGAL-DATA",
                "cmd": "type.create",
                "params": {"x": 540, "y": 1825, "text": validade, "font": "JetBrains Mono", "weight": 400, "size": 16, "color": "#393939", "align": "center"},
            },
            {
                "nome": "08_LEGAL-COPYRIGHT",
                "cmd": "type.create",
                "params": {"x": 540, "y": 1855, "text": legal, "font": "Roboto", "weight": 400, "size": 16, "color": "#393939", "align": "center"},
            },
        ]
    )

    return {
        "documento": {"width": W, "height": H, "name": rota["id"], "background": "transparent"},
        "rota": rota,
        "camadas": camadas,
    }


def _renderizar_comparativo(rotas_png: list[tuple[str, Path]], out_png: Path) -> None:
    cols = len(rotas_png)
    w_mini = 540
    h_mini = 960
    gap = 40
    pad = 50
    W = pad * 2 + cols * w_mini + (cols - 1) * gap
    H = 140 + h_mini + pad
    quadro = Image.new("RGB", (W, H), (14, 21, 34))
    draw = ImageDraw.Draw(quadro)
    f_tit = ImageFont.truetype(C._fonte_path("r"), 34)
    f_lab = ImageFont.truetype(C._fonte_path("m"), 22)
    draw.text((pad, 40), "Conceito Visual · Comparativo das 3 Rotas (9:16)", font=f_tit, fill=(255, 255, 255))

    for idx, (label, png) in enumerate(rotas_png):
        x = pad + idx * (w_mini + gap)
        draw.text((x, 96), label, font=f_lab, fill=(217, 188, 110))
        if png.is_file():
            with Image.open(png) as im:
                mini = im.convert("RGB").resize((w_mini, h_mini), Image.LANCZOS)
                quadro.paste(mini, (x, 134))
    quadro.save(out_png)


def main() -> int:
    if len(sys.argv) < 2:
        print("Uso: 2026-12-05_gerar-previa-conceito.py <pasta-do-projeto>", file=sys.stderr)
        return 2

    proj = C.garantir_scaffold(sys.argv[1])
    data = C.resolver_data_projeto(proj)
    montar = SCRIPT_DIR / "2026-12-04_montar-psd.py"
    briefing = json.loads((proj / "00-briefing" / "briefing.json").read_text(encoding="utf-8"))
    selecao = json.loads((proj / "01-selecao-ativos" / "selecao-produtos.json").read_text(encoding="utf-8"))

    conceito_dir = proj / "02-conceito"
    rotas_png = []
    specs_geradas = {}
    for rota in ROTAS_BASE:
        rid = rota["id"]
        spec = _construir_spec_rota(proj, rota, briefing, selecao)
        spec_p = conceito_dir / f"{data}_{rid}-spec.json"
        psd_p = conceito_dir / f"{data}_{rid}.psd"
        png_p = conceito_dir / f"{data}_{rid}.png"
        spec_p.write_text(json.dumps(spec, ensure_ascii=False, indent=2), encoding="utf-8")
        res = subprocess.run([sys.executable, str(montar), str(spec_p), str(psd_p), "--png", str(png_p)], capture_output=True, text=True)
        if res.returncode != 0:
            print(res.stdout + res.stderr, file=sys.stderr)
            return res.returncode
        rotas_png.append((f"{rid} · {rota['nome']}", png_p))
        specs_geradas[rid] = str(spec_p.relative_to(proj))

    comp_png = conceito_dir / f"{data}_rotas-comparativo.png"
    _renderizar_comparativo(rotas_png, comp_png)

    rota_esc_p = conceito_dir / "rota-escolhida.json"
    if not rota_esc_p.is_file():
        rota_esc = {
            "esquema": "legoloop-conexao-artes/conceito/v2",
            "status": "aguardando_h2",
            "rota_recomendada": "rota-C",
            "rota_aprovada": None,
            "gradiente_aprovado": ROTAS_BASE[2]["gradiente"],
            "specs_rotas": specs_geradas,
            "comparativo_png": str(comp_png.relative_to(proj)),
            "ajustes_h2": [],
        }
        rota_esc_p.write_text(json.dumps(rota_esc, ensure_ascii=False, indent=2), encoding="utf-8")

    C.rodar_leia_me(proj, data)
    C.atualizar_memoria(
        proj,
        "n03_conceito",
        "aguardando_h2",
        "Escolher a rota em 02-conceito/rota-escolhida.json (Stop-Gate H2) usando os ativos já selecionados e avançar para n04_arte_final.",
        artefatos={"comparativo_rotas": str(comp_png.relative_to(proj)), "rota_escolhida": "02-conceito/rota-escolhida.json"},
    )
    print(json.dumps({"ok": True, "comparativo": str(comp_png), "rotas": list(specs_geradas.keys())}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
