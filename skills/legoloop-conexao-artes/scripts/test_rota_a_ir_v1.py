#!/usr/bin/env python3
"""Suite pytest determinística para a Rota A IR v1 (topologia split assimétrica + oferta bipartida)."""
from __future__ import annotations

import json
from pathlib import Path

import numpy as np
from PIL import Image

ROTA_A_DIR = Path(
    r"C:\Users\trcnologia\Desktop\LegoLoop\projetos\legoloop-conexao-artes\black-friday-guiada\02-conceito\experimentos\rota-a-ir-v1"
)


def test_artefatos_rota_a_v1_completos():
    esperados = [
        "01_anatomia_rota_a.ir.json",
        "01_overlay_anatomia_rota_a.png",
        "02_brand_constitution.ir.json",
        "03_scene_blueprint_rota_a_3x4.ir.json",
        "03_scene_blueprint_rota_a_9x16.ir.json",
        "04_rota_a_v1_nativo_3x4.png",
        "05_rota_a_v1_story_9x16.png",
        "06_auditoria_rota_a_v1.json",
        "07_comparativo_rota_a_v1.png",
        "04_spec_photocraft_3x4.json",
        "04_rota_a_v1_nativo_3x4.psd",
        "04_psd_preview_3x4.png",
        "05_spec_photocraft_9x16.json",
        "05_rota_a_v1_story_9x16.psd",
        "05_psd_preview_9x16.png",
    ]
    for nome in esperados:
        p = ROTA_A_DIR / nome
        assert p.is_file(), f"Artefato Rota A ausente: {p}"
        assert p.stat().st_size > 0, f"Artefato Rota A vazio: {p}"


def test_topologia_split_e_oferta_bipartida_rota_a():
    for fname in ("03_scene_blueprint_rota_a_3x4.ir.json", "03_scene_blueprint_rota_a_9x16.ir.json"):
        bp = json.loads((ROTA_A_DIR / fname).read_text(encoding="utf-8"))
        camadas = {c["nome"]: c for c in bp["camadas"]}

        # Coluna esquerda superior (x=96, align=left)
        assert camadas["05_EYEBROW-TOPO"]["params"]["x"] == 96
        assert camadas["05_EYEBROW-TOPO"]["params"]["align"] == "left"
        assert camadas["05_EYEBROW-TOPO"]["params"]["color"].upper() == "#FFFFFF"
        assert camadas["04_TITULO"]["params"]["x"] == 96
        assert camadas["04_TITULO"]["params"]["align"] == "left"
        assert camadas["05_SUBTITULO"]["params"]["x"] == 96
        assert camadas["05_SUBTITULO"]["params"]["align"] == "left"

        # Vitrine direita com 2 planos Z distintos (x >= 524)
        produtos = [c for c in bp["camadas"] if c["tipo"] == "product"]
        assert len(produtos) == 2
        assert {c["nome"] for c in produtos} == {"03_KIT-STARTFLEX", "03_IMPLANTE-FLEX"}
        assert all(c["params"]["vis_box"][0] >= 524 for c in produtos)

        # Faixa de oferta bipartida horizontal (2 card_surface sobrios)
        assert camadas["05_CARD-OFERTA-ESQ"]["tipo"] == "card_surface"
        assert camadas["05_CARD-OFERTA-DIR"]["tipo"] == "card_surface"
        assert camadas["05_OFERTA-ESQ-IMPACTO"]["params"]["runs"][0]["color"].upper() == "#D9BC6E"
        runs_por = camadas["05_OFERTA-DIR-POR"]["params"]["runs"]
        assert any(r["color"].upper() == "#D9BC6E" and "3.900" in r["text"] for r in runs_por)

        # Rodapé tripartido único (sem CTA duplicado)
        ctas = [c for c in bp["camadas"] if c["tipo"] == "pill_cta"]
        assert len(ctas) == 1
        assert camadas["06_LOGO-CONEXAO"]["params"]["x"] == 96
        assert camadas["07_CTA-PILULA"]["params"]["x"] == 984
        assert camadas["07_CTA-PILULA"]["params"]["align"] == "right"
        logo_cy = camadas["06_LOGO-CONEXAO"]["params"]["y"] + camadas["06_LOGO-CONEXAO"]["params"]["height"] / 2.0
        cta_cy = camadas["07_CTA-PILULA"]["params"]["y"] + camadas["07_CTA-PILULA"]["params"]["height"] / 2.0
        assert abs(logo_cy - cta_cy) <= 1.0


def test_auditoria_pixel_a_pixel_rota_a_aprovada():
    audit = json.loads((ROTA_A_DIR / "06_auditoria_rota_a_v1.json").read_text(encoding="utf-8"))
    assert audit["aprovado_geral"] is True

    for fmt in ("3x4", "9x16"):
        m = audit[fmt]
        assert m["aprovado"] is True
        assert m["g22_wcag_min_nao_legal"] >= 8.0
        assert m["g12_dourado_pct"] <= 5.0
        assert m["colisoes_qtd"] == 0
        assert m["colisoes_texto_texto"] == 0
        assert m["colisoes_texto_heroi"] == 0
        assert m["pilula_cta_centralizacao"]["erro_centro_x_px"] <= 1.0
        assert m["pilula_cta_centralizacao"]["erro_centro_y_px"] <= 1.0
        assert m["alinhamento_logo_cta_y_px"] <= 1.0

        pp = m["planos_profundidade"]
        assert pp["ok"] is True
        assert pp["qtd_ativos"] == pp["qtd_planos_distintos"] == 2
        assert pp["z_orders_crescentes"] is True
        assert pp["y_pisos_crescentes"] is True
        assert m["margem_min_px"] >= 96
        assert m["respiro_pct"] >= 40.0
        assert m["travessoes_proibidos"] == []


def test_psds_editaveis_rota_a_e_fidelidade_preview():
    from psd_tools import PSDImage

    esperadas = {
        "01_FUNDO",
        "02_LUZ-AZUL",
        "03_KIT-STARTFLEX",
        "03_IMPLANTE-FLEX",
        "04_TITULO",
        "05_EYEBROW-TOPO",
        "05_SUBTITULO",
        "05_CARD-OFERTA-ESQ",
        "05_CARD-OFERTA-DIR",
        "05_OFERTA-ESQ-IMPACTO",
        "05_OFERTA-ESQ-LEGENDA",
        "05_OFERTA-DIR-DE",
        "05_OFERTA-DIR-POR",
        "05_PILULA-BENEFICIO",
        "06_LOGO-CONEXAO",
        "07_CTA-PILULA",
        "05_CTA-TEXTO",
        "08_LEGAL",
    }
    casos = [
        ("04_rota_a_v1_nativo_3x4.psd", "04_spec_photocraft_3x4.json", "04_rota_a_v1_nativo_3x4.png", "04_psd_preview_3x4.png", (1080, 1440)),
        ("05_rota_a_v1_story_9x16.psd", "05_spec_photocraft_9x16.json", "05_rota_a_v1_story_9x16.png", "05_psd_preview_9x16.png", (1080, 1920)),
    ]
    for psd_nome, spec_nome, nativo_nome, preview_nome, dim in casos:
        psd = PSDImage.open(ROTA_A_DIR / psd_nome)
        assert psd.size == dim
        nomes = {layer.name for layer in psd}
        assert esperadas.issubset(nomes), f"Camadas ausentes em {psd_nome}: {esperadas - nomes}"

        by_name = {layer.name: layer for layer in psd.descendants()}
        assert by_name["03_KIT-STARTFLEX"].kind == "smartobject"
        assert by_name["03_IMPLANTE-FLEX"].kind == "smartobject"
        assert by_name["06_LOGO-CONEXAO"].kind == "smartobject"
        assert by_name["04_TITULO"].kind == "type"
        assert by_name["05_EYEBROW-TOPO"].kind == "type"
        assert by_name["05_OFERTA-ESQ-IMPACTO"].kind == "type"
        assert by_name["05_OFERTA-DIR-POR"].kind == "type"
        assert by_name["05_CTA-TEXTO"].kind == "type"
        assert by_name["08_LEGAL"].kind == "group"

        spec = json.loads((ROTA_A_DIR / spec_nome).read_text(encoding="utf-8"))
        pos_por = [pt for pt in spec.get("pos_texto", []) if pt["camada"] == "05_OFERTA-DIR-POR"]
        assert pos_por and any(r.get("color", "").upper() == "#D9BC6E" for r in pos_por[0]["runs"])

        por_arr = np.array(by_name["05_OFERTA-DIR-POR"].topil().convert("RGBA"))
        vis = por_arr[por_arr[..., 3] > 128]
        assert np.any((vis[:, 0] > 200) & (vis[:, 1] > 170) & (vis[:, 2] < 130)), (
            f"05_OFERTA-DIR-POR sem pixels dourados em {psd_nome}"
        )

        logo_box = by_name["06_LOGO-CONEXAO"].bbox
        cta_box = by_name["07_CTA-PILULA"].bbox
        logo_cy = (logo_box[1] + logo_box[3]) / 2.0
        cta_cy = (cta_box[1] + cta_box[3]) / 2.0
        assert abs(logo_cy - cta_cy) <= 2.0

        with Image.open(ROTA_A_DIR / nativo_nome) as im_nat, Image.open(ROTA_A_DIR / preview_nome) as im_prv:
            assert im_nat.size == dim
            assert im_prv.size == dim
            a = np.array(im_nat.convert("RGB"), dtype=np.float32)
            b = np.array(im_prv.convert("RGB"), dtype=np.float32)
            mae = float(np.mean(np.abs(a - b)))
            assert mae < 18.0, f"MAE alto ({mae:.2f}) entre nativo e preview em {psd_nome}"
