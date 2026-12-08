#!/usr/bin/env python3
"""Suite pytest determinística para a Capa IR v7 (vitrine ampla + lições da edição humana)."""
from __future__ import annotations

import importlib.util
import json
import sys
from pathlib import Path

import numpy as np
from PIL import Image

SCRIPTS_DIR = Path(__file__).resolve().parent
ANTICORPOS_PATH = SCRIPTS_DIR.parent / "referencias" / "2026-12-04_anticorpos.jsonl"
V6_DIR = Path(
    r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v6"
)
V7_DIR = Path(
    r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\capa-ir-v7"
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


def test_anticorpos_edicao_humana_v7_registrados():
    lines = [ln.strip() for ln in ANTICORPOS_PATH.read_text(encoding="utf-8").splitlines() if ln.strip()]
    parsed = [json.loads(ln) for ln in lines]
    by_id = {item["id"]: item for item in parsed}

    for ac_id in ("AC-077", "AC-078", "AC-079", "AC-080"):
        assert ac_id in by_id, f"{ac_id} ausente em {ANTICORPOS_PATH}"
        rec = by_id[ac_id]
        assert rec["origem"] == "edicao-humana"
        for campo in ("etapa", "area", "sintoma", "vacina", "gate"):
            assert str(rec.get(campo, "")).strip(), f"Campo {campo} vazio em {ac_id}"
        assert "—" not in json.dumps(rec, ensure_ascii=False), f"Travessão proibido em {ac_id}"


def test_v6_intacto_e_artefatos_v7_completos():
    v6_psd = V6_DIR / "04_capa_v6_nativo_3x4.psd"
    assert v6_psd.is_file()
    assert v6_psd.stat().st_size == 33344057

    esperados = [
        "01_anatomia_capa.ir.json",
        "01_overlay_anatomia_capa.png",
        "02_brand_constitution.ir.json",
        "03_scene_blueprint_capa_3x4.ir.json",
        "03_scene_blueprint_capa_9x16.ir.json",
        "04_capa_v7_nativo_3x4.png",
        "05_capa_v7_story_9x16.png",
        "06_auditoria_capa_v7.json",
        "07_comparativo_capa_v7.png",
        "04_spec_photocraft_3x4.json",
        "04_capa_v7_nativo_3x4.psd",
        "04_psd_preview_3x4.png",
        "05_spec_photocraft_9x16.json",
        "05_capa_v7_story_9x16.psd",
        "05_psd_preview_9x16.png",
    ]
    for nome in esperados:
        p = V7_DIR / nome
        assert p.is_file(), f"Artefato v7 ausente: {p}"
        assert p.stat().st_size > 0, f"Artefato v7 vazio: {p}"


def test_topologia_v7_vitrine_ampla_e_colunas_inferiores():
    for fname in ("03_scene_blueprint_capa_3x4.ir.json", "03_scene_blueprint_capa_9x16.ir.json"):
        bp = json.loads((V7_DIR / fname).read_text(encoding="utf-8"))
        camadas = {c["nome"]: c for c in bp["camadas"]}

        # Topo dourado e escalado
        assert camadas["05_EYEBROW-TOPO"]["params"]["color"] == "#D9BC6E"
        assert camadas["05_EYEBROW-TOPO"]["params"]["x"] == 540
        assert camadas["04_TITULO"]["params"]["size"] >= 62
        assert camadas["05_SUBTITULO"]["params"]["size"] >= 26

        # Vitrine ampla (x=70..986) com 3 planos Z distintos
        produtos = [c for c in bp["camadas"] if c["tipo"] == "product"]
        assert len(produtos) == 3
        min_x0 = min(c["params"]["vis_box"][0] for c in produtos)
        max_x1 = max(c["params"]["vis_box"][2] for c in produtos)
        assert min_x0 <= 75
        assert max_x1 >= 980

        # Faixa inferior em 2 colunas: tag centralizada sobre pílula à esquerda; oferta à direita
        assert camadas["05_OFERTA-TAG"]["params"]["align"] == "center"
        assert camadas["05_PILULA-BENEFICIO"]["params"]["align"] == "center"
        assert abs(camadas["05_OFERTA-TAG"]["params"]["x"] - camadas["05_PILULA-BENEFICIO"]["params"]["x"]) <= 2
        assert camadas["05_OFERTA-IMPACTO"]["params"]["x"] == 609
        assert camadas["05_OFERTA-IMPACTO"]["params"]["size"] >= 67
        runs_imp = camadas["05_OFERTA-IMPACTO"]["params"]["runs"]
        assert any(r["color"].upper() == "#D9BC6E" and "77% OFF" in r["text"] for r in runs_imp)
        assert camadas["05_OFERTA-APOIO"]["params"]["x"] == 609
        assert camadas["05_OFERTA-APOIO"]["params"]["size"] >= 25

        # Rodapé alinhado pelo centro Y
        logo_cy = camadas["06_LOGO-CONEXAO"]["params"]["y"] + camadas["06_LOGO-CONEXAO"]["params"]["height"] / 2.0
        cta_cy = camadas["07_CTA-PILULA"]["params"]["y"] + camadas["07_CTA-PILULA"]["params"]["height"] / 2.0
        assert abs(logo_cy - cta_cy) <= 2.0


def test_auditoria_pixel_a_pixel_v7_aprovada():
    audit = json.loads((V7_DIR / "06_auditoria_capa_v7.json").read_text(encoding="utf-8"))
    assert audit["aprovado_geral"] is True

    for fmt in ("3x4", "9x16"):
        m = audit[fmt]
        assert m["aprovado"] is True
        assert m["g22_wcag_min_nao_legal"] >= 8.0
        assert m["g22_eyebrow_dourado"] >= 5.0
        assert m["g12_dourado_pct"] <= 5.0
        assert m["colisoes_qtd"] == 0
        assert m["colisoes_texto_texto"] == 0
        assert m["colisoes_texto_heroi"] == 0
        assert m["alinhamento_logo_cta_y_px"] <= 2.0
        assert m["alinhamento_tag_pilula_x_px"] <= 2.0

        pp = m["planos_profundidade"]
        assert pp["ok"] is True
        assert pp["qtd_ativos"] == pp["qtd_planos_distintos"] == 3
        assert pp["z_orders_crescentes"] is True
        assert pp["y_pisos_crescentes"] is True
        assert m["margem_min_px"] >= 96
        assert m["respiro_pct"] >= 40.0
        assert m["travessoes_proibidos"] == []


def test_psds_editaveis_v7_e_fidelidade_preview():
    from psd_tools import PSDImage

    esperadas = {
        "01_FUNDO",
        "02_LUZ-AZUL",
        "03_KIT-STARTFLEX",
        "03_IMPLANTE-FLEX",
        "03_COMPONENTE-TIBASE",
        "04_TITULO",
        "05_EYEBROW-TOPO",
        "05_OFERTA-TAG",
        "05_OFERTA-IMPACTO",
        "05_OFERTA-APOIO",
        "05_PILULA-BENEFICIO",
        "06_LOGO-CONEXAO",
        "07_CTA-PILULA",
        "05_CTA-TEXTO",
        "08_LEGAL",
    }
    casos = [
        ("04_capa_v7_nativo_3x4.psd", "04_spec_photocraft_3x4.json", "04_capa_v7_nativo_3x4.png", "04_psd_preview_3x4.png", (1080, 1440)),
        ("05_capa_v7_story_9x16.psd", "05_spec_photocraft_9x16.json", "05_capa_v7_story_9x16.png", "05_psd_preview_9x16.png", (1080, 1920)),
    ]
    for psd_nome, spec_nome, nativo_nome, preview_nome, dim in casos:
        psd = PSDImage.open(V7_DIR / psd_nome)
        assert psd.size == dim
        nomes = {layer.name for layer in psd}
        assert esperadas.issubset(nomes), f"Camadas ausentes em {psd_nome}: {esperadas - nomes}"

        by_name = {layer.name: layer for layer in psd.descendants()}
        assert by_name["03_KIT-STARTFLEX"].kind == "smartobject"
        assert by_name["03_IMPLANTE-FLEX"].kind == "smartobject"
        assert by_name["03_COMPONENTE-TIBASE"].kind == "smartobject"
        assert by_name["06_LOGO-CONEXAO"].kind == "smartobject"
        assert by_name["04_TITULO"].kind == "type"
        assert by_name["05_EYEBROW-TOPO"].kind == "type"
        assert by_name["05_OFERTA-IMPACTO"].kind == "type"
        assert by_name["05_CTA-TEXTO"].kind == "type"
        assert by_name["08_LEGAL"].kind == "group"

        # Dual-run dourado em 05_OFERTA-IMPACTO na spec e nos pixels da camada type
        spec = json.loads((V7_DIR / spec_nome).read_text(encoding="utf-8"))
        pos_imp = [pt for pt in spec.get("pos_texto", []) if pt["camada"] == "05_OFERTA-IMPACTO"]
        assert pos_imp and any(r.get("color", "").upper() == "#D9BC6E" for r in pos_imp[0]["runs"])

        imp_arr = np.array(by_name["05_OFERTA-IMPACTO"].topil().convert("RGBA"))
        vis = imp_arr[imp_arr[..., 3] > 128]
        has_gold = np.any((vis[:, 0] > 200) & (vis[:, 1] > 170) & (vis[:, 2] < 130))
        assert has_gold, f"05_OFERTA-IMPACTO sem pixels dourados em {psd_nome}"

        # 05_EYEBROW-TOPO dourado no PSD
        ey_arr = np.array(by_name["05_EYEBROW-TOPO"].topil().convert("RGBA"))
        ey_vis = ey_arr[ey_arr[..., 3] > 128]
        assert np.any((ey_vis[:, 0] > 200) & (ey_vis[:, 1] > 170) & (ey_vis[:, 2] < 130))

        # Alinhamento vertical Logo vs CTA no PSD <= 2.0 px
        logo_box = by_name["06_LOGO-CONEXAO"].bbox
        cta_box = by_name["07_CTA-PILULA"].bbox
        logo_cy = (logo_box[1] + logo_box[3]) / 2.0
        cta_cy = (cta_box[1] + cta_box[3]) / 2.0
        assert abs(logo_cy - cta_cy) <= 2.0

        # Fidelidade PNG nativo vs PSD preview (mesmas dimensões e baixa diferença média)
        with Image.open(V7_DIR / nativo_nome) as im_nat, Image.open(V7_DIR / preview_nome) as im_prv:
            assert im_nat.size == dim
            assert im_prv.size == dim
            a = np.array(im_nat.convert("RGB"), dtype=np.float32)
            b = np.array(im_prv.convert("RGB"), dtype=np.float32)
            mae = float(np.mean(np.abs(a - b)))
            assert mae < 18.0, f"MAE alto ({mae:.2f}) entre nativo e preview em {psd_nome}"
