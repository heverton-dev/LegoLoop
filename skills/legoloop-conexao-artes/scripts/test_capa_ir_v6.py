#!/usr/bin/env python3
"""Suite pytest determinística para a Capa IR v6 (topologia fiel à anatomia + N planos dinâmicos)."""
from __future__ import annotations

import importlib.util
import json
import sys
from pathlib import Path

from PIL import Image

SCRIPTS_DIR = Path(__file__).resolve().parent
OUT_DIR = Path(
    r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v6"
)


def _load_mod(name: str, filename: str):
    spec = importlib.util.spec_from_file_location(name, SCRIPTS_DIR / filename)
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    sys.modules[name] = mod
    spec.loader.exec_module(mod)
    return mod


C4 = _load_mod("contratos_ir_v4", "2026-12-08_contratos_ir_v4.py")
T4 = _load_mod("transpilador_0r_v4", "2026-12-08_transpilador_0r.py")


def test_artefatos_capa_v6_existem():
    esperados = [
        "01_anatomia_capa.ir.json",
        "01_overlay_anatomia_capa.png",
        "02_brand_constitution.ir.json",
        "03_scene_blueprint_capa_3x4.ir.json",
        "03_scene_blueprint_capa_9x16.ir.json",
        "04_capa_v6_nativo_3x4.png",
        "05_capa_v6_story_9x16.png",
        "06_auditoria_capa_v6.json",
        "07_comparativo_capa_v6.png",
    ]
    for nome in esperados:
        p = OUT_DIR / nome
        assert p.is_file(), f"Artefato ausente: {p}"
        assert p.stat().st_size > 0, f"Artefato vazio: {p}"


def test_dimensoes_pngs_v6():
    with Image.open(OUT_DIR / "04_capa_v6_nativo_3x4.png") as im34:
        assert im34.size == (1080, 1440)
    with Image.open(OUT_DIR / "05_capa_v6_story_9x16.png") as im916:
        assert im916.size == (1080, 1920)


def test_fidelidade_topologica_anatomia_v6():
    for fname in ("03_scene_blueprint_capa_3x4.ir.json", "03_scene_blueprint_capa_9x16.ir.json"):
        bp = json.loads((OUT_DIR / fname).read_text(encoding="utf-8"))
        camadas = {c["nome"]: c for c in bp["camadas"]}

        # Topo centralizado
        assert camadas["05_EYEBROW-TOPO"]["params"]["align"] == "center"
        assert camadas["05_EYEBROW-TOPO"]["params"]["x"] == 540
        assert camadas["04_TITULO"]["params"]["align"] == "center"
        assert camadas["04_TITULO"]["params"]["x"] == 540

        # Miolo 2 colunas: heróis à esquerda (x <= 615) e editorial à direita (x >= 635)
        produtos = [c for c in bp["camadas"] if c["tipo"] == "product"]
        assert len(produtos) == 3
        max_hero_x1 = max(c["params"]["vis_box"][2] for c in produtos)
        assert max_hero_x1 <= 615
        assert camadas["05_OFERTA-TAG"]["params"]["x"] >= 635
        assert camadas["05_OFERTA-IMPACTO"]["params"]["x"] >= 635
        assert camadas["05_OFERTA-APOIO"]["params"]["x"] >= 635
        assert camadas["05_OFERTA-TAG"]["params"]["x"] - max_hero_x1 >= 24

        # Pílula contornada na coluna esquerda abaixo do herói
        assert camadas["05_PILULA-BENEFICIO"]["tipo"] == "pill_outline"
        assert camadas["05_PILULA-BENEFICIO"]["params"]["x"] == 96

        # Rodapé tripartido: logo à esquerda, CTA à direita, legal ao centro
        assert camadas["06_LOGO-CONEXAO"]["params"]["x"] == 96
        assert camadas["07_CTA-PILULA"]["params"]["align"] == "right"
        assert camadas["07_CTA-PILULA"]["params"]["x"] == 984
        assert camadas["08_LEGAL-DISCLAIMER"]["params"]["x"] == 540


def test_planos_profundidade_dinamicos_3_e_5_ativos():
    # 1) Na Capa v6: 3 ativos -> 3 planos distintos
    for fname in ("03_scene_blueprint_capa_3x4.ir.json", "03_scene_blueprint_capa_9x16.ir.json"):
        bp = json.loads((OUT_DIR / fname).read_text(encoding="utf-8"))
        planos = bp.get("planos_profundidade", [])
        assert len(planos) == 3
        assert [p["plano_profundidade"] for p in planos] == ["1_de_3", "2_de_3", "3_de_3"]
        assert planos[0]["z_order"] < planos[1]["z_order"] < planos[2]["z_order"]
        assert planos[0]["y_piso"] < planos[1]["y_piso"] < planos[2]["y_piso"]

    # 2) Teste sintético com 5 ativos -> 5 planos distintos
    anat = C4.AnatomiaIR.from_json_file(OUT_DIR / "01_anatomia_capa.ir.json")
    tokens = Path(r"F:\03--campanhas-e-design\00--manual-de-marca\tokens\2026-12-04_tokens-marca.json")
    regras = Path(r"F:\03--campanhas-e-design\artes--combos-scanner\03-arte-final\2026-12-04_regras-gate.json")
    ac = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\skills\legoloop-conexao-artes\referencias\2026-12-04_anticorpos.jsonl")
    brand = C4.build_brand_constitution_v02(tokens, regras, ac)

    ativos_5 = [
        {"nome": f"03_ATIVO-{i+1}", "role": "MACRO_BENCH" if i == 0 else "MICRO_CLINICAL", "path": f"ativo_{i+1}.png"}
        for i in range(5)
    ]
    bp5 = T4.transpile_anatomy_to_blueprint(
        anatomia_ir=anat,
        brand_ir=brand,
        campaign_content={"peca": "teste_5_planos", "ativos_heroi": ativos_5},
        canvas_format="3x4",
    )
    assert len(bp5.planos_profundidade) == 5
    assert [p["plano_profundidade"] for p in bp5.planos_profundidade] == [
        "1_de_5", "2_de_5", "3_de_5", "4_de_5", "5_de_5"
    ]
    z_list = [p["z_order"] for p in bp5.planos_profundidade]
    y_list = [p["y_piso"] for p in bp5.planos_profundidade]
    assert all(z_list[i] < z_list[i + 1] for i in range(4))
    assert all(y_list[i] < y_list[i + 1] for i in range(4))
    prod_layers = [c for c in bp5.camadas if c.tipo == "product"]
    shadow_layers = [c for c in bp5.camadas if c.tipo == "shadow_contact"]
    assert len(prod_layers) == 5
    assert len(shadow_layers) == 5


def test_auditoria_pixel_a_pixel_v6_aprovada():
    audit = json.loads((OUT_DIR / "06_auditoria_capa_v6.json").read_text(encoding="utf-8"))
    assert audit["aprovado_geral"] is True

    for fmt in ("3x4", "9x16"):
        m = audit[fmt]
        assert m["aprovado"] is True
        assert m["g22_wcag_min_nao_legal"] >= 8.0
        assert m["g12_dourado_pct"] <= 5.0
        assert m["pilula_cta_centralizacao"]["erro_centro_x_px"] <= 1.5
        assert m["pilula_cta_centralizacao"]["erro_centro_y_px"] <= 1.5
        pp = m["planos_profundidade"]
        assert pp["ok"] is True
        assert pp["qtd_ativos"] == pp["qtd_planos_distintos"] == 3
        assert pp["z_orders_crescentes"] is True
        assert pp["y_pisos_crescentes"] is True
        esc = m["escala_fisica"]
        assert esc["ok"] is True
        assert esc["razao_largura_kit_implante"] > 2.2
        assert esc["area_kit_px2"] > esc["area_implante_px2"] > esc["area_componente_px2"]
        assert m["colisoes_texto_texto"] == 0
        assert m["colisoes_texto_heroi"] == 0
        assert m["colisoes_qtd"] == 0
        assert m["margem_min_px"] >= 96
        assert m["respiro_pct"] >= 40.0
        assert m["travessoes_proibidos"] == []


def test_psds_editaveis_v6_via_psd_tools():
    from psd_tools import PSDImage

    exp_mod = _load_mod("exportar_psd_ir_v6", "2026-12-08_exportar_psd_ir.py")
    esperadas = {
        "01_FUNDO",
        "03_KIT-STARTFLEX",
        "03_IMPLANTE-FLEX",
        "03_COMPONENTE-TIBASE",
        "04_TITULO",
        "06_LOGO-CONEXAO",
        "07_CTA-PILULA",
        "05_CTA-TEXTO",
        "08_LEGAL",
    }
    casos = [
        ("04_capa_v6_nativo_3x4.psd", "04_spec_photocraft_3x4.json", "03_scene_blueprint_capa_3x4.ir.json", (1080, 1440)),
        ("05_capa_v6_story_9x16.psd", "05_spec_photocraft_9x16.json", "03_scene_blueprint_capa_9x16.ir.json", (1080, 1920)),
    ]
    for psd_nome, spec_nome, bp_nome, dim in casos:
        psd_p = OUT_DIR / psd_nome
        spec_p = OUT_DIR / spec_nome
        bp_p = OUT_DIR / bp_nome
        assert psd_p.is_file() and psd_p.stat().st_size > 0
        assert spec_p.is_file() and spec_p.stat().st_size > 0

        # Garante determinismo da funcao blueprint_to_photocraft_spec
        bp_dict = json.loads(bp_p.read_text(encoding="utf-8"))
        spec_gerado = exp_mod.blueprint_to_photocraft_spec(bp_dict)
        assert spec_gerado["documento"]["width"] == dim[0]
        assert spec_gerado["documento"]["height"] == dim[1]

        psd = PSDImage.open(psd_p)
        assert psd.size == dim
        nomes = {layer.name for layer in psd}
        assert esperadas.issubset(nomes), f"Camadas ausentes em {psd_nome}: {esperadas - nomes}"

        by_name = {layer.name: layer for layer in psd.descendants()}
        assert by_name["03_KIT-STARTFLEX"].kind == "smartobject"
        assert by_name["03_IMPLANTE-FLEX"].kind == "smartobject"
        assert by_name["03_COMPONENTE-TIBASE"].kind == "smartobject"
        assert by_name["06_LOGO-CONEXAO"].kind == "smartobject"
        assert by_name["04_TITULO"].kind == "type"
        assert by_name["05_CTA-TEXTO"].kind == "type"
        assert by_name["08_LEGAL"].kind == "group"

        # Centralizacao do texto dentro do CTA no PSD <= 1.5 px
        s_box = by_name["07_CTA-PILULA"].bbox
        t_layer = by_name["05_CTA-TEXTO"]
        tb = t_layer.topil().getchannel("A").getbbox()
        assert tb is not None
        t_cx = t_layer.left + (tb[0] + tb[2]) / 2.0
        t_cy = t_layer.top + (tb[1] + tb[3]) / 2.0
        s_cx = (s_box[0] + s_box[2]) / 2.0
        s_cy = (s_box[1] + s_box[3]) / 2.0
        assert abs(t_cx - s_cx) <= 1.5
        assert abs(t_cy - s_cy) <= 1.5

