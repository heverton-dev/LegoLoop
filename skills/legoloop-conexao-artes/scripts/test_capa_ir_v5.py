#!/usr/bin/env python3
"""Suite pytest determinística para a Capa IR v5 (extrator auto-ativador, transpilador 0R, compilador e auditoria)."""
from __future__ import annotations

import importlib.util
import json
import sys
from pathlib import Path

from PIL import Image

SCRIPTS_DIR = Path(__file__).resolve().parent
OUT_DIR = Path(
    r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v5"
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


def test_artefatos_capa_v5_existem():
    esperados = [
        "01_anatomia_capa.ir.json",
        "01_overlay_anatomia_capa.png",
        "02_brand_constitution.ir.json",
        "03_scene_blueprint_capa_3x4.ir.json",
        "03_scene_blueprint_capa_9x16.ir.json",
        "04_capa_v5_nativo_3x4.png",
        "05_capa_v5_story_9x16.png",
        "06_auditoria_capa_v5.json",
        "07_comparativo_capa_v5.png",
    ]
    for nome in esperados:
        p = OUT_DIR / nome
        assert p.is_file(), f"Artefato ausente: {p}"
        assert p.stat().st_size > 0, f"Artefato vazio: {p}"


def test_anatomia_auto_ativadora_v5():
    raw = json.loads((OUT_DIR / "01_anatomia_capa.ir.json").read_text(encoding="utf-8"))
    assert raw.get("vlm_usado") is True
    assert raw.get("esquema") == "legoloop-conexao-artes/anatomia-ir/v5-auto-ativador"

    proto = raw.get("protocolo_ativacao_direcao_arte", {})
    assert proto.get("papel_cognitivo") == "Diretor de Arte Editorial B2B e Engenheiro de Tipometria"
    assert len(proto.get("invariantes_nao_negociaveis", [])) >= 8

    arq = raw.get("arquitetura_visual_observada", {})
    assert len(arq.get("ordem_leitura_ocular", [])) >= 4
    assert len(arq.get("patologias_varejo_detectadas", [])) >= 2

    anat = C4.AnatomiaIR.from_json_file(OUT_DIR / "01_anatomia_capa.ir.json")
    assert len(anat.nos) >= 10
    for node in anat.nos:
        assert node.funcao_direcao_arte
        assert isinstance(node.tipometria_observada, dict) and node.tipometria_observada
        assert isinstance(node.fisica_e_escala_no_palco, dict) and node.fisica_e_escala_no_palco
        assert isinstance(node.diagnostico_0r_na_origem, dict) and node.diagnostico_0r_na_origem


def test_dimensoes_pngs_v5():
    with Image.open(OUT_DIR / "04_capa_v5_nativo_3x4.png") as im34:
        assert im34.size == (1080, 1440)
    with Image.open(OUT_DIR / "05_capa_v5_story_9x16.png") as im916:
        assert im916.size == (1080, 1920)


def test_blueprints_e_kit_3d_angulado():
    for fname in ("03_scene_blueprint_capa_3x4.ir.json", "03_scene_blueprint_capa_9x16.ir.json"):
        bp = json.loads((OUT_DIR / fname).read_text(encoding="utf-8"))
        decisoes = bp.get("decisoes_filtro_0r", [])
        assert len(decisoes) >= 8
        kit_layer = next(c for c in bp["camadas"] if c["nome"] == "03_KIT-STARTFLEX")
        assert "kit-startflex-02.png" in kit_layer["params"]["path"]
        assert kit_layer["params"]["filters"] == "NONE"
        assert any(c["nome"] == "05_OFERTA-IMPACTO" for c in bp["camadas"])


def test_auditoria_pixel_a_pixel_v5_aprovada():
    audit = json.loads((OUT_DIR / "06_auditoria_capa_v5.json").read_text(encoding="utf-8"))
    assert audit["aprovado_geral"] is True

    for fmt in ("3x4", "9x16"):
        m = audit[fmt]
        assert m["aprovado"] is True
        assert m["g22_wcag_min_nao_legal"] >= 8.0
        assert m["g12_dourado_pct"] <= 5.0
        assert m["pilula_cta_centralizacao"]["erro_centro_x_px"] <= 1.0
        assert m["pilula_cta_centralizacao"]["erro_centro_y_px"] <= 1.0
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
