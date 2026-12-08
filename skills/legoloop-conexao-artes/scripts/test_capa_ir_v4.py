#!/usr/bin/env python3
"""Suite pytest determinística para a Capa IR v4 (contratos, transpilador 0R, compilador e auditoria)."""
from __future__ import annotations

import importlib.util
import json
import sys
from pathlib import Path

from PIL import Image

SCRIPTS_DIR = Path(__file__).resolve().parent
OUT_DIR = Path(
    r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v4"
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
COMP = _load_mod("compilador_ir_v4", "2026-12-08_compilador_ir_v4.py")


def test_artefatos_capa_v4_existem():
    esperados = [
        "01_anatomia_capa.ir.json",
        "01_overlay_anatomia_capa.png",
        "02_brand_constitution.ir.json",
        "03_scene_blueprint_capa_3x4.ir.json",
        "03_scene_blueprint_capa_9x16.ir.json",
        "04_capa_v4_nativo_3x4.png",
        "05_capa_v4_story_9x16.png",
        "06_auditoria_capa_v4.json",
        "07_comparativo_padrao_ouro_capa_v4.png",
    ]
    for nome in esperados:
        p = OUT_DIR / nome
        assert p.is_file(), f"Artefato ausente: {p}"
        assert p.stat().st_size > 0, f"Artefato vazio: {p}"


def test_dimensoes_pngs():
    with Image.open(OUT_DIR / "04_capa_v4_nativo_3x4.png") as im34:
        assert im34.size == (1080, 1440)
    with Image.open(OUT_DIR / "05_capa_v4_story_9x16.png") as im916:
        assert im916.size == (1080, 1920)


def test_decisoes_filtro_0r_explicitas():
    for fname in ("03_scene_blueprint_capa_3x4.ir.json", "03_scene_blueprint_capa_9x16.ir.json"):
        bp = json.loads((OUT_DIR / fname).read_text(encoding="utf-8"))
        decisoes = bp.get("decisoes_filtro_0r", [])
        assert len(decisoes) >= 8
        regras = {d["regra_0r"] for d in decisoes}
        assert "VETAR_ORNAMENTO_VAREJO_FORA_DA_GRADE" in regras
        assert "PRESERVAR_ANCORA_REMOVER_CONTAINER" in regras
        assert "TRADUZIR_WORDART_PARA_EDITORIAL_2_RUNS" in regras
        assert "TRADUZIR_CLUSTER_HEROI_ESCALA_CLINICA_REAL" in regras
        assert "TRADUZIR_FECHAMENTO_CTA_E_LEGAL" in regras
        for c in bp["camadas"]:
            if c["tipo"] == "product":
                assert c["params"]["filters"] == "NONE"
            if c["tipo"] == "logo":
                assert c["params"]["container"] == "FORBIDDEN"


def test_auditoria_pixel_a_pixel_aprovada():
    audit = json.loads((OUT_DIR / "06_auditoria_capa_v4.json").read_text(encoding="utf-8"))
    assert audit["aprovado_geral"] is True

    for fmt in ("3x4", "9x16"):
        m = audit[fmt]
        assert m["aprovado"] is True
        assert m["g22_wcag_min_nao_legal"] >= 8.0
        assert m["g12_dourado_pct"] <= 5.0
        assert m["pilula_cta_centralizacao"]["erro_centro_x_px"] <= 1.5
        assert m["pilula_cta_centralizacao"]["erro_centro_y_px"] <= 1.5
        esc = m["escala_fisica"]
        assert esc["ok"] is True
        assert esc["razao_largura_kit_implante"] > 2.2
        assert esc["area_kit_px2"] > esc["area_implante_px2"] > esc["area_componente_px2"]
        assert m["colisoes_qtd"] == 0
        assert m["margem_min_px"] >= 96
        assert m["respiro_pct"] >= 40.0
        assert m["travessoes_proibidos"] == []


def test_transpilador_generico_aceita_anatomia_sintetica():
    anat = C4.AnatomiaIR.from_json_file(OUT_DIR / "01_anatomia_capa.ir.json")
    tokens = Path(r"F:\03--campanhas-e-design\00--manual-de-marca\tokens\2026-12-04_tokens-marca.json")
    regras = Path(r"F:\03--campanhas-e-design\artes--combos-scanner\03-arte-final\2026-12-04_regras-gate.json")
    ac = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\skills\legoloop-conexao-artes\referencias\2026-12-04_anticorpos.jsonl")
    brand = C4.build_brand_constitution_v02(tokens, regras, ac)

    bp = T4.transpile_anatomy_to_blueprint(
        anatomia_ir=anat,
        brand_ir=brand,
        campaign_content={
            "peca": "teste_generico",
            "campanha": "CAMPANHA TESTE",
            "eyebrow": "FLUXO DIGITAL • TESTE",
            "cta": "SAIBA MAIS",
            "ativos": {
                "kit": {"path": "kit.png"},
                "implante": {"path": "impl.png"},
                "componente": {"path": "comp.png"},
            },
        },
        canvas_format="9x16",
    )
    assert bp.peca == "teste_generico"
    assert bp.width == 1080 and bp.height == 1920
    assert any(c.nome == "07_CTA-PILULA" for c in bp.camadas)
