#!/usr/bin/env python3
"""Testes pytest dos 3 Contratos IR e dos gates determinísticos da Capa (v3)."""
from __future__ import annotations

import importlib.util
import json
import sys
from pathlib import Path
from unittest.mock import patch

import pytest

SCRIPTS_DIR = Path(__file__).resolve().parent
OUT_DIR = Path(
    r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v3"
)


def _load(nome: str, arquivo: str):
    spec = importlib.util.spec_from_file_location(nome, SCRIPTS_DIR / arquivo)
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    sys.modules[nome] = mod
    spec.loader.exec_module(mod)
    return mod


CONTRATOS = _load("contratos_ir_test", "2026-12-08_contratos_ir.py")


def test_fail_fast_sem_fallback_cv_quando_gemini_falha(tmp_path: Path) -> None:
    ref = Path(
        r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\00-briefing\referencias\2026-12-07_capa-ref-01-13552993.jpg"
    )
    with patch.object(CONTRATOS, "_chamar_gemini_json", side_effect=RuntimeError("503 UNAVAILABLE")):
        with pytest.raises(RuntimeError, match="503 UNAVAILABLE"):
            CONTRATOS.gerar_anatomia_ir(ref, tmp_path / "anat.json", tmp_path / "ov.png")


def test_schemas_dos_3_contratos_ir() -> None:
    anat = json.loads((OUT_DIR / "01_anatomia_capa.ir.json").read_text(encoding="utf-8"))
    for campo in ("scene_lighting_ir", "hero_blocking_ir", "typography_ir", "peripheral_ornaments_ir"):
        assert campo in anat, f"Campo obrigatório ausente em 01_anatomia_capa.ir.json: {campo}"
    assert anat["vlm_usado"] is True

    brand = json.loads((OUT_DIR / "02_brand_constitution.ir.json").read_text(encoding="utf-8"))
    assert brand["signature_bars"]["top"]["height_px"] == 10
    assert brand["signature_bars"]["bottom"]["height_px"] == 18
    assert brand["gold_governance"]["max_area_pct"] == 5.0
    assert brand["gold_governance"]["surface_fill_forbidden"] is True
    assert brand["logo_governance"]["container"] == "FORBIDDEN"
    assert brand["mobile_typography_floors_1080w"]["wcag_aaa_min"] == 8.1

    bp = json.loads((OUT_DIR / "03_scene_blueprint_capa.ir.json").read_text(encoding="utf-8"))
    assert bp["llm_blueprint_ok"] is True
    assert bp["hero_cluster_3d"]["has_hard_photo_frame"] is False
    assert 0.10 <= bp["hero_cluster_3d"]["overlap_ratio_vertical"] <= 0.18
    assert bp["typography_layout"]["footer"]["logo_container"] == "FORBIDDEN"


def test_gates_deterministicos_3x4_e_9x16() -> None:
    audit = json.loads((OUT_DIR / "04_audit_report_capa.json").read_text(encoding="utf-8"))
    for fmt in ("3x4", "9x16"):
        r = audit[fmt]
        assert r["aprovado"] is True, f"Falhas em {fmt}: {r['falhas']}"
        assert r["vlm_anatomia_ok"] is True
        assert r["llm_blueprint_ok"] is True
        assert r["top_gold_bar_ok"] is True
        assert r["bottom_gold_bar_ok"] is True
        assert r["logo_free_no_container"] is True
        assert r["gold_pixels_pct"] <= 5.0
        assert r["wcag_aaa_min"] >= 8.1
        assert r["mobile_font_floors_ok"] is True
        assert r["colisoes_texto_texto"] == 0
        assert r["colisoes_texto_heroi"] == 0


def test_artefatos_visuais_e_psds_presentes() -> None:
    esperados = [
        "01_overlay_anatomia_capa.png",
        "02_capa_ir_nativo_3x4.png",
        "capa_ir_3x4.psd",
        "03_capa_ir_9x16.png",
        "capa_ir_9x16.psd",
        "05_comparativo_evolucao_capa.png",
    ]
    for nome in esperados:
        p = OUT_DIR / nome
        assert p.is_file() and p.stat().st_size > 1024, f"Artefato ausente ou vazio: {p}"
