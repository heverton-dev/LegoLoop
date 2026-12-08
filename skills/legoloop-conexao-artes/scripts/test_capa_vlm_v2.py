#!/usr/bin/env python3
"""Testes unitários curtos dos invariantes do pipeline VLM+CV+Solver da Capa."""
from __future__ import annotations

import importlib.util
import json
import sys
import unittest
from pathlib import Path
from unittest.mock import patch

SCRIPTS_DIR = Path(__file__).resolve().parent


def _load(nome: str, arquivo: str):
    spec = importlib.util.spec_from_file_location(nome, SCRIPTS_DIR / arquivo)
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    sys.modules[nome] = mod
    spec.loader.exec_module(mod)
    return mod


ANAT_VLM = _load("anatomia_vlm_mod", "2026-12-08_anatomia_vlm.py")
SOLVER = _load("solver_capa_vlm_mod", "2026-12-08_solver_capa_vlm.py")


class TestCapaVlmInvariantes(unittest.TestCase):
    def test_aborta_sem_fallback_cv_cego_quando_vlm_falha(self) -> None:
        ref = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\00-briefing\referencias\2026-12-07_capa-ref-01-13552993.jpg")
        with patch.object(ANAT_VLM, "_chamar_vlm_com_retry", side_effect=RuntimeError("503 UNAVAILABLE")):
            with self.assertRaises(RuntimeError):
                ANAT_VLM.extrair_anatomia_vlm_cv(ref)

    def test_metricas_rigidas_3x4_e_9x16(self) -> None:
        met_p = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-v2\metricas_capa_v2.json")
        self.assertTrue(met_p.is_file(), f"Arquivo de métricas ausente: {met_p}")
        dados = json.loads(met_p.read_text(encoding="utf-8"))
        for fmt in ("3x4", "9x16"):
            m = dados[fmt]
            self.assertTrue(m["vlm_usado"])
            self.assertEqual(m["colisoes_texto_texto"], 0)
            self.assertEqual(m["colisoes_texto_heroi"], 0)
            self.assertEqual(m["containers_vazios"], 0)
            self.assertTrue(m["tem_logo"])
            self.assertGreaterEqual(m["contraste_min"], 4.5)

    def test_intersecao_caixas_com_folga(self) -> None:
        self.assertTrue(SOLVER._intersecao_caixas([0, 0, 100, 100], [105, 0, 200, 100], folga=8))
        self.assertFalse(SOLVER._intersecao_caixas([0, 0, 100, 100], [120, 0, 200, 100], folga=8))


if __name__ == "__main__":
    unittest.main(verbosity=2)
