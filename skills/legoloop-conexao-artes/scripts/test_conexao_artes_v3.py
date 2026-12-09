from __future__ import annotations

import importlib.util
import json
import shutil
import sys
from pathlib import Path

SCRIPT_DIR = Path(__file__).resolve().parent
FIXTURES_DIR = SCRIPT_DIR.parent / "referencias" / "fixtures_black_friday"


def _carregar_modulo(nome_arquivo: str, mod_name: str):
    spec = importlib.util.spec_from_file_location(mod_name, SCRIPT_DIR / nome_arquivo)
    mod = importlib.util.module_from_spec(spec)
    assert spec and spec.loader
    spec.loader.exec_module(mod)
    return mod


def _preparar_projeto_teste(tmp_path: Path) -> Path:
    proj = tmp_path / "campanha-teste"
    bdir = proj / "00-briefing"
    (bdir / "dados").mkdir(parents=True, exist_ok=True)
    (bdir / "referencias").mkdir(parents=True, exist_ok=True)
    (bdir / "textos").mkdir(parents=True, exist_ok=True)
    shutil.copy2(FIXTURES_DIR / "inputs-entrevista.json", bdir / "inputs-entrevista.json")
    shutil.copy2(FIXTURES_DIR / "dados" / "2026-12-05_ofertas-black-friday.json", bdir / "dados" / "2026-12-05_ofertas-black-friday.json")
    shutil.copy2(FIXTURES_DIR / "textos" / "capa.json", bdir / "textos" / "capa.json")
    return proj


def test_briefing_copy_e_faixas(tmp_path: Path, monkeypatch) -> None:
    proj = _preparar_projeto_teste(tmp_path)
    mod = _carregar_modulo("2026-12-05_preparar-briefing.py", "prep_briefing")
    monkeypatch.setattr(mod.C, "preflight_fontes", lambda: {"ok": True, "encontradas": {}, "ausentes_obrigatorias": []})
    monkeypatch.setattr(mod.C, "inicializar_biblioteca_fts5", lambda: tmp_path / "bib.sqlite")
    monkeypatch.setattr(mod.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_preparar-briefing.py", str(proj)])

    rc = mod.main()
    assert rc == 0

    briefing = json.loads((proj / "00-briefing" / "briefing.json").read_text(encoding="utf-8"))
    assert briefing["esquema"] == "legoloop-conexao-artes/briefing/v3"
    assert briefing["fio_condutor"]
    assert len(briefing["gatilhos_mentais"]) >= 2

    copy_p = proj / "00-briefing" / "copy-aprovada.json"
    assert copy_p.is_file()
    copy_cfg = json.loads(copy_p.read_text(encoding="utf-8"))
    assert copy_cfg["esquema"] == "legoloop-conexao-artes/copy-aprovada/v2"
    pecas = copy_cfg["pecas"]
    assert "04_recompra_implantes" in pecas
    recompra = pecas["04_recompra_implantes"]
    assert "copy_com_preco" in recompra and "copy_sem_preco" in recompra
    assert recompra["copy_com_preco"]["headline"] != recompra["copy_sem_preco"]["headline"]
    assert recompra["copy_sem_preco"]["objetivo_clinico"]
    assert recompra["arquetipo_grid"]
    assert len(recompra["faixas"]) == 3


def test_selecao_mapa_pecas(tmp_path: Path, monkeypatch) -> None:
    from PIL import Image

    proj = _preparar_projeto_teste(tmp_path)
    prep = _carregar_modulo("2026-12-05_preparar-briefing.py", "prep_briefing")
    monkeypatch.setattr(prep.C, "preflight_fontes", lambda: {"ok": True, "encontradas": {}, "ausentes_obrigatorias": []})
    monkeypatch.setattr(prep.C, "inicializar_biblioteca_fts5", lambda: tmp_path / "bib.sqlite")
    monkeypatch.setattr(prep.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_preparar-briefing.py", str(proj)])
    assert prep.main() == 0

    prod_dir = proj / "01-selecao-ativos" / "produtos"
    prod_dir.mkdir(parents=True, exist_ok=True)
    for nm in [
        "implante-he-unit.png",
        "kit-start-flex-unit.png",
        "kit-master-flex-unit.png",
        "kit-protetico-unit.png",
        "componente-pilar-unit.png",
    ]:
        Image.new("RGBA", (180, 180), (200, 200, 200, 255)).save(prod_dir / nm)

    folha_mod = _carregar_modulo("2026-12-05_gerar-folha-ativos.py", "gerar_folha")
    monkeypatch.setattr(folha_mod.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_gerar-folha-ativos.py", str(proj)])
    assert folha_mod.main() == 0

    sel = json.loads((proj / "01-selecao-ativos" / "selecao-produtos.json").read_text(encoding="utf-8"))
    assert sel["esquema"] == "legoloop-conexao-artes/selecao/v3"
    mapa = sel["mapa_pecas"]
    ativos_por_cod = {a["codigo"]: a["nome"] for a in sel["ativos"]}

    cods_start = mapa["01_combo_start_flex"]
    nomes_start = " ".join(ativos_por_cod[c] for c in cods_start)
    assert "implante" in nomes_start
    assert "start-flex" in nomes_start
    assert "master-flex" not in nomes_start
    assert "protetico" not in nomes_start

    cods_recompra = mapa["04_recompra_implantes"]
    assert all("implante" in ativos_por_cod[c] for c in cods_recompra)


def test_conceito_dna_e_arquetipos() -> None:
    conc = _carregar_modulo("2026-12-05_gerar-previa-conceito.py", "gerar_conc")
    assert hasattr(conc, "extrair_dna_e_arquetipos")
    specs_lista = [
        ("rota-A", {"rota": conc.ROTAS_BASE[0]}),
        ("rota-B", {"rota": conc.ROTAS_BASE[1]}),
        ("rota-C", {"rota": conc.ROTAS_BASE[2]}),
    ]
    res = conc.extrair_dna_e_arquetipos(specs_lista, "rota-C")
    assert "dna_visual" in res and "catalogo_arquetipos" in res
    assert res["dna_visual"]["gradiente"] == conc.ROTAS_BASE[2]["gradiente"]
    assert "camadas_produtos" not in res["dna_visual"]
    assert len(res["catalogo_arquetipos"]) >= 6
    assert "tabela_faixas" in res["catalogo_arquetipos"]


def test_producao_herois_e_grids(tmp_path: Path, monkeypatch) -> None:
    from PIL import Image

    proj = _preparar_projeto_teste(tmp_path)
    prep = _carregar_modulo("2026-12-05_preparar-briefing.py", "prep_briefing")
    monkeypatch.setattr(prep.C, "preflight_fontes", lambda: {"ok": True, "encontradas": {}, "ausentes_obrigatorias": []})
    monkeypatch.setattr(prep.C, "inicializar_biblioteca_fts5", lambda: tmp_path / "bib.sqlite")
    monkeypatch.setattr(prep.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_preparar-briefing.py", str(proj)])
    assert prep.main() == 0

    prod_dir = proj / "01-selecao-ativos" / "produtos"
    prod_dir.mkdir(parents=True, exist_ok=True)
    for nm in [
        "implante-he-unit.png",
        "kit-start-flex-unit.png",
        "kit-master-flex-unit.png",
        "kit-protetico-unit.png",
        "componente-pilar-unit.png",
    ]:
        Image.new("RGBA", (180, 180), (200, 200, 200, 255)).save(prod_dir / nm)

    folha_mod = _carregar_modulo("2026-12-05_gerar-folha-ativos.py", "gerar_folha")
    monkeypatch.setattr(folha_mod.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_gerar-folha-ativos.py", str(proj)])
    assert folha_mod.main() == 0

    conc_dir = proj / "02-conceito"
    conc_dir.mkdir(parents=True, exist_ok=True)
    (conc_dir / "rota-escolhida.json").write_text(
        json.dumps(
            {
                "esquema": "legoloop-conexao-artes/conceito/v3",
                "status": "aprovado_h2",
                "rota_aprovada": "rota-C",
                "dna_visual": {
                    "rota_base": "rota-C",
                    "gradiente": [[0, "#080A0F"], [0.5, "#0E2D63"], [1, "#080A0F"]],
                    "painel_fill": "#0D1420",
                    "painel_borda": "#253652",
                    "titulo_peso": 300,
                },
            },
            ensure_ascii=False,
        ),
        encoding="utf-8",
    )

    prod_mod = _carregar_modulo("2026-12-05_produzir-campanha.py", "prod_camp")
    monkeypatch.setattr(prod_mod.C, "achar_cli", lambda: "photocraft-cli")
    monkeypatch.setattr(prod_mod.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(prod_mod, "_montar_psd_3pranchetas", lambda pdir, nm, sp, cli: (0, ["a.png", "b.png", "c.png"]))
    abs_mod = _carregar_modulo("2026-12-05_absorver-conceito-psd.py", "abs_conc")
    monkeypatch.setattr(abs_mod, "absorver_conceito_psd", lambda *a, **kw: None)
    sys.modules["2026-12-05_absorver-conceito-psd"] = abs_mod
    monkeypatch.setattr(sys, "argv", ["2026-12-05_produzir-campanha.py", str(proj)])

    rc = prod_mod.main()
    assert rc == 0

    aud = json.loads((proj / "03-producao" / "auditoria-campanha.json").read_text(encoding="utf-8"))
    assert aud["esquema"] == "legoloop-conexao-artes/auditoria-campanha/v4"
    assert aud["herois_intrusos"] == 0
    assert aud["repeticao_consecutiva_grid"] is False

    data_p = prod_mod.C.resolver_data_projeto(proj)
    spec_start = json.loads(
        (proj / "03-producao" / "com-preco" / "com-preco-cheio" / "01_combo_start_flex" / f"{data_p}_01_combo_start_flex-com-preco-cheio_spec.json").read_text(encoding="utf-8")
    )
    cams_9x16 = spec_start["pranchetas"]["9x16"]["camadas"]
    prod_paths = [c["params"]["path"] for c in cams_9x16 if c.get("cmd") == "file.placeEmbedded" and "04_PROD" in c.get("nome", "")]
    assert prod_paths
    assert all("master-flex" not in p and "protetico" not in p for p in prod_paths)

    spec_start_parc = proj / "03-producao" / "com-preco" / "com-preco-parcelado" / "01_combo_start_flex"
    assert not spec_start_parc.exists()

    spec_recompra_preco = json.loads(
        (proj / "03-producao" / "com-preco" / "com-preco-cheio" / "04_recompra_implantes" / f"{data_p}_04_recompra_implantes-com-preco-cheio_spec.json").read_text(encoding="utf-8")
    )
    spec_recompra_sem = json.loads(
        (proj / "03-producao" / "sem-preco" / "04_recompra_implantes" / f"{data_p}_04_recompra_implantes-sem-preco_spec.json").read_text(encoding="utf-8")
    )
    txt_preco = " ".join(str(c.get("params", {}).get("text", "")) for c in spec_recompra_preco["pranchetas"]["9x16"]["camadas"])
    txt_sem = " ".join(str(c.get("params", {}).get("text", "")) for c in spec_recompra_sem["pranchetas"]["9x16"]["camadas"])
    assert "Linha Completa Conexão" not in txt_preco
    assert "30x" in txt_preco
    assert txt_preco != txt_sem
    assert spec_start["arquetipo_grid"] != spec_recompra_preco["arquetipo_grid"]


def test_refinamento_heterogeneo(tmp_path: Path, monkeypatch) -> None:
    from PIL import Image

    proj = tmp_path / "proj-ref"
    pdir = proj / "03-producao" / "com-preco" / "04_recompra_implantes"
    pdir.mkdir(parents=True, exist_ok=True)
    Image.new("RGB", (300, 500), (14, 21, 34)).save(pdir / "2026-12-06_04_recompra_implantes-com-preco__0002_9x16.png")
    (pdir / "auditoria.json").write_text(json.dumps({"arquetipo_grid": "tabela_faixas", "ativos_usados": ["C01"], "herois_intrusos": 0}), encoding="utf-8")

    ref_mod = _carregar_modulo("2026-12-05_refinar-e-comparar.py", "ref_mod")
    monkeypatch.setattr(ref_mod.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_refinar-e-comparar.py", str(proj)])
    assert ref_mod.main() == 0

    rev = json.loads((proj / "03-producao" / "psd-revisado.json").read_text(encoding="utf-8"))
    assert rev["esquema"] == "legoloop-conexao-artes/refinamento/v3"
    assert rev["pecas"][0]["arquetipo_grid"] == "tabela_faixas"
    assert rev["pecas"][0]["ativos_usados"] == ["C01"]


def test_entrega_e_manifesto(tmp_path: Path, monkeypatch) -> None:
    from PIL import Image

    proj = _preparar_projeto_teste(tmp_path)
    prep = _carregar_modulo("2026-12-05_preparar-briefing.py", "prep_briefing")
    monkeypatch.setattr(prep.C, "preflight_fontes", lambda: {"ok": True, "encontradas": {}, "ausentes_obrigatorias": []})
    monkeypatch.setattr(prep.C, "inicializar_biblioteca_fts5", lambda: tmp_path / "bib.sqlite")
    monkeypatch.setattr(prep.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_preparar-briefing.py", str(proj)])
    assert prep.main() == 0

    for ver in ("com-preco", "sem-preco"):
        for cod, arq in [("00_capa", "capa_heroica"), ("01_combo_start_flex", "split_assimetrico")]:
            pdir = proj / "03-producao" / ver / cod
            pdir.mkdir(parents=True, exist_ok=True)
            (pdir / "auditoria.json").write_text(json.dumps({"arquetipo_grid": arq, "ativos_usados": ["C01"]}), encoding="utf-8")
            Image.new("RGB", (1080, 1920), (14, 21, 34)).save(pdir / f"2026-12-06_{cod}-{ver}__0002_9x16.png")

    emp = _carregar_modulo("2026-12-05_empacotar-entrega.py", "emp_mod")
    monkeypatch.setattr(emp.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_empacotar-entrega.py", str(proj)])
    assert emp.main() == 0

    mans = sorted((proj / "04-entrega").glob("*manifesto-entrega.json"))
    assert mans
    man = json.loads(mans[-1].read_text(encoding="utf-8"))
    assert man["esquema"] == "legoloop-conexao-artes/entrega/v3"
    assert man["fio_condutor"]
    assert man["itens"][0]["arquetipo_grid"] in ("capa_heroica", "split_assimetrico")
    assert man["itens"][0]["ativos_usados"] == ["C01"]


def test_retrospectiva_arquetipos(tmp_path: Path, monkeypatch) -> None:
    from PIL import Image

    proj = _preparar_projeto_teste(tmp_path)
    prep = _carregar_modulo("2026-12-05_preparar-briefing.py", "prep_briefing")
    monkeypatch.setattr(prep.C, "preflight_fontes", lambda: {"ok": True, "encontradas": {}, "ausentes_obrigatorias": []})
    monkeypatch.setattr(prep.C, "inicializar_biblioteca_fts5", lambda: tmp_path / "bib.sqlite")
    monkeypatch.setattr(prep.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_preparar-briefing.py", str(proj)])
    assert prep.main() == 0

    for cod, arq in [("00_capa", "capa_heroica"), ("04_recompra_implantes", "tabela_faixas")]:
        pdir = proj / "03-producao" / "com-preco" / cod
        pdir.mkdir(parents=True, exist_ok=True)
        (pdir / "auditoria.json").write_text(json.dumps({"arquetipo_grid": arq, "ativos_usados": ["C01"]}), encoding="utf-8")
        ent_dir = proj / "04-entrega" / "com-preco" / "9x16"
        ent_dir.mkdir(parents=True, exist_ok=True)
        Image.new("RGB", (540, 960), (14, 21, 34)).save(ent_dir / f"2026-12-06_{cod}-com-preco-9x16.png")

    retro = _carregar_modulo("2026-12-05_retrospectiva-processo.py", "retro_mod")
    promovidos_calls = []
    monkeypatch.setattr(retro.C, "inicializar_biblioteca_fts5", lambda: tmp_path / "bib.sqlite")
    monkeypatch.setattr(retro.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(retro.C, "promover_componente_fts5", lambda *a, **kw: promovidos_calls.append(a[1]) or {"nome": a[1]})
    monkeypatch.setattr(sys, "argv", ["2026-12-05_retrospectiva-processo.py", str(proj)])
    assert retro.main() == 0
    assert len(promovidos_calls) >= 2


def test_e2e_pipeline_limpo_com_fixtures(tmp_path: Path, monkeypatch) -> None:
    from PIL import Image

    proj = _preparar_projeto_teste(tmp_path)
    prep = _carregar_modulo("2026-12-05_preparar-briefing.py", "prep_e2e")
    monkeypatch.setattr(prep.C, "preflight_fontes", lambda: {"ok": True, "encontradas": {}, "ausentes_obrigatorias": []})
    monkeypatch.setattr(prep.C, "inicializar_biblioteca_fts5", lambda: tmp_path / "bib.sqlite")
    monkeypatch.setattr(prep.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_preparar-briefing.py", str(proj)])
    assert prep.main() == 0

    prod_dir = proj / "01-selecao-ativos" / "produtos"
    prod_dir.mkdir(parents=True, exist_ok=True)
    for nm in [
        "implante-he-unit.png",
        "kit-start-flex-unit.png",
        "kit-master-flex-unit.png",
        "kit-protetico-unit.png",
        "componente-pilar-unit.png",
    ]:
        Image.new("RGBA", (180, 180), (200, 200, 200, 255)).save(prod_dir / nm)

    folha = _carregar_modulo("2026-12-05_gerar-folha-ativos.py", "folha_e2e")
    monkeypatch.setattr(folha.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_gerar-folha-ativos.py", str(proj)])
    assert folha.main() == 0

    conc = _carregar_modulo("2026-12-05_gerar-previa-conceito.py", "conc_e2e")
    dna_info = conc.extrair_dna_e_arquetipos([("rota-C", {"rota": conc.ROTAS_BASE[2]})], "rota-C")
    (proj / "02-conceito").mkdir(parents=True, exist_ok=True)
    (proj / "02-conceito" / "rota-escolhida.json").write_text(
        json.dumps(
            {
                "esquema": "legoloop-conexao-artes/conceito/v3",
                "status": "aprovado_h2",
                "rota_aprovada": "rota-C",
                **dna_info,
            },
            ensure_ascii=False,
        ),
        encoding="utf-8",
    )

    prod = _carregar_modulo("2026-12-05_produzir-campanha.py", "prod_e2e")
    monkeypatch.setattr(prod.C, "achar_cli", lambda: "photocraft-cli")
    monkeypatch.setattr(prod.C, "rodar_leia_me", lambda *a, **kw: None)

    def _fake_psd(peca_dir: Path, nome_psd: str, spec_multi: dict, cli: str):
        (peca_dir / f"{nome_psd}.psd").write_bytes(b"PSD")
        prevs = []
        for fmt, sz in [("1x1", (1080, 1080)), ("4x5", (1080, 1350)), ("9x16", (1080, 1920))]:
            fn = f"{nome_psd}__{fmt}.png"
            Image.new("RGB", sz, (14, 21, 34)).save(peca_dir / fn)
            prevs.append(fn)
        return 0, prevs

    monkeypatch.setattr(prod, "_montar_psd_3pranchetas", _fake_psd)
    abs_mod = _carregar_modulo("2026-12-05_absorver-conceito-psd.py", "abs_e2e")
    monkeypatch.setattr(abs_mod, "absorver_conceito_psd", lambda *a, **kw: None)
    sys.modules["2026-12-05_absorver-conceito-psd"] = abs_mod
    monkeypatch.setattr(sys, "argv", ["2026-12-05_produzir-campanha.py", str(proj)])
    assert prod.main() == 0

    ref = _carregar_modulo("2026-12-05_refinar-e-comparar.py", "ref_e2e")
    monkeypatch.setattr(ref.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_refinar-e-comparar.py", str(proj)])
    assert ref.main() == 0

    emp = _carregar_modulo("2026-12-05_empacotar-entrega.py", "emp_e2e")
    monkeypatch.setattr(emp.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_empacotar-entrega.py", str(proj)])
    assert emp.main() == 0

    retro = _carregar_modulo("2026-12-05_retrospectiva-processo.py", "retro_e2e")
    proms = []
    monkeypatch.setattr(retro.C, "inicializar_biblioteca_fts5", lambda: tmp_path / "bib.sqlite")
    monkeypatch.setattr(retro.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(retro.C, "promover_componente_fts5", lambda *a, **kw: proms.append(a[1]) or {"nome": a[1]})
    monkeypatch.setattr(sys, "argv", ["2026-12-05_retrospectiva-processo.py", str(proj)])
    assert retro.main() == 0

    aud = json.loads((proj / "03-producao" / "auditoria-campanha.json").read_text(encoding="utf-8"))
    assert aud["aprovado"] is True
    assert aud["total_psds"] == 14
    assert aud["total_pranchetas"] == 42
    assert aud["versoes_pendentes"] == []
    assert aud["versoes_nao_aplicaveis"] == ["com-preco/com-preco-parcelado"]
    assert aud["herois_intrusos"] == 0
    assert aud["repeticao_consecutiva_grid"] is False
    assert (proj / "04-entrega" / "apresentacao-diretoria.pdf").is_file()
    assert len(proms) >= 5


def test_split_assimetrico_sem_sobreposicao_painel_titulo():
    prod = _carregar_modulo("2026-12-05_produzir-campanha.py", "prod_split")
    m = prod.LAYOUT_FMT["4x5"]
    peca = {
        "codigo": "01_combo_start_flex",
        "arquetipo_grid": "split_assimetrico",
        "linhas": ["30x Implantes", "1x Kit Start Flex"],
        "desconto": "77% OFF",
        "por_label": "POR APENAS",
        "preco": "R$ 3.900,00",
        "bruto": "DE R$ 16.782,00",
        "copy_sem_preco": {"objetivo_clinico": "PRECISAO DESDE O PRIMEIRO CASO"},
    }
    cams, _ = prod._compor_grid_arquetipo(peca, "com-preco", m, {}, 0)
    paineis = [c for c in cams if c["nome"].startswith("07_")]
    assert paineis and all(p["params"]["rect"][1] >= m["card_y"] for p in paineis)
    itens = [c for c in cams if c["nome"].startswith("05_ITEM")]
    precos = [c for c in cams if c["nome"] in {"05_DESCONTO-TAG", "05_PRECO-LIQUIDO"}]
    assert itens and precos
    assert min(pr["params"]["x"] for pr in precos) - max(it["params"]["x"] for it in itens) >= 350


def test_gerar_leia_me_restrito_a_raiz_e_pastas_principais(tmp_path):
    import subprocess
    proj = tmp_path / "campanha"
    for sub in [
        "00-briefing/dados",
        "00-briefing/textos",
        "01-selecao-ativos/produtos",
        "02-conceito",
        "03-producao/com-preco/00_capa",
        "04-entrega/com-preco/1x1",
        "05-processo/memoria",
    ]:
        (proj / sub).mkdir(parents=True, exist_ok=True)
    script = SCRIPT_DIR / "2026-12-04_gerar-leia-me.py"
    res = subprocess.run([sys.executable, str(script), str(proj), "2026-12-06"], capture_output=True, text=True)
    assert res.returncode == 0
    leias = sorted(p.relative_to(proj).as_posix() for p in proj.rglob("*_leia-me.md"))
    assert leias == [
        "00-briefing/2026-12-06_leia-me.md",
        "01-selecao-ativos/2026-12-06_leia-me.md",
        "02-conceito/2026-12-06_leia-me.md",
        "03-producao/2026-12-06_leia-me.md",
        "04-entrega/2026-12-06_leia-me.md",
        "05-processo/2026-12-06_leia-me.md",
        "2026-12-06_leia-me.md",
    ]


def test_preparar_briefing_gera_espelho_humano_markdown(tmp_path, monkeypatch):
    proj = _preparar_projeto_teste(tmp_path)
    shutil.copy2(FIXTURES_DIR / "copy-aprovada.json", proj / "00-briefing" / "copy-aprovada.json")

    prep = _carregar_modulo("2026-12-05_preparar-briefing.py", "prep_md")
    monkeypatch.setattr(prep.C, "resolver_data_projeto", lambda _p: "2026-12-06")
    monkeypatch.setattr(prep.C, "inicializar_biblioteca_fts5", lambda: tmp_path / "bib.sqlite")
    monkeypatch.setattr(prep.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_preparar-briefing.py", str(proj)])
    assert prep.main() == 0

    md_conf = proj / "00-briefing" / "2026-12-06_BRIEFING_CONFERENCIA.md"
    md_txt = proj / "00-briefing" / "textos" / "2026-12-06_capa-e-textos.md"
    assert md_conf.is_file()
    assert md_txt.is_file()
    conteudo = md_conf.read_text(encoding="utf-8")
    assert "Fio condutor" in conteudo
    assert "Gatilhos mentais" in conteudo
    assert "Objetivo clínico" in conteudo
    assert "01_combo_start_flex" in conteudo
    assert "R$ 3.900,00" in conteudo
    assert "R$ 16.782,00" in conteudo
    assert "77% OFF" in conteudo
    assert "30x Implantes" in conteudo
    assert "100x Implantes" in conteudo
    assert "Aprovação · P2 · Briefing" in conteudo
    assert "—" not in conteudo
    assert "•" in conteudo


def test_anatomia_analise_referencia_planta_e_sombra_alfa(tmp_path):
    from PIL import Image, ImageDraw

    ref = tmp_path / "ref_pilha.png"
    im = Image.new("RGB", (1080, 1080), (210, 95, 10))
    dr = ImageDraw.Draw(im)
    # Onda organica direita e hotspot esquerdo
    dr.ellipse([780, -80, 1280, 620], fill=(235, 120, 20))
    dr.ellipse([80, 320, 560, 820], fill=(240, 165, 35))
    # Bloco titulo 3 niveis no topo
    dr.rectangle([280, 55, 800, 105], fill=(255, 255, 255))
    dr.rectangle([240, 118, 840, 215], fill=(250, 210, 40))
    dr.rectangle([260, 225, 820, 265], fill=(255, 248, 220))
    # Pilha arco S de 3 herois com sombras entre planos
    dr.ellipse([190, 310, 540, 520], fill=(245, 235, 210))
    dr.ellipse([110, 530, 460, 740], fill=(225, 210, 185))
    dr.ellipse([230, 720, 560, 910], fill=(195, 180, 155))
    # Oferta vertical aberta a direita (sem card fechado)
    dr.rectangle([635, 510, 960, 640], fill=(255, 255, 255))
    dr.rectangle([635, 655, 975, 760], fill=(250, 205, 35))
    # Pilula inferior
    dr.rounded_rectangle([260, 975, 820, 1045], radius=30, fill=(250, 205, 35))
    im.save(ref)

    ativo = tmp_path / "kit_mock.png"
    a_im = Image.new("RGBA", (240, 180), (0, 0, 0, 0))
    a_dr = ImageDraw.Draw(a_im)
    a_dr.polygon([(20, 40), (220, 20), (200, 160), (30, 150)], fill=(230, 230, 230, 255))
    a_im.save(ativo)

    ana_mod = _carregar_modulo("2026-12-06_anatomia-arte.py", "ana_mod")
    anat = ana_mod.analisar_anatomia_referencia(ref)
    assert anat["esquema"] == "legoloop-conexao-artes/anatomia/v1"
    assert anat["regras_marca"]["logo_obrigatorio"] is True
    assert anat["regras_marca"]["faixas_douradas_assinatura"] is True
    assert anat["formatos"]["9x16"]["largura"] == 1080
    assert anat["formatos"]["9x16"]["altura"] == 1920
    assert {"4x5", "1x1"}.issubset(set(anat["formatos"].keys()))
    assert anat["luz_sombra"]["tipo_sombra"] == "oclusao_colada_alfa"
    assert any(c["id"] == "bloco_titulo_3_niveis_filete" for c in anat["componentes_novos"])
    assert any(c["id"] == "bloco_oferta_vertical_aberto" for c in anat["componentes_novos"])

    planta_png = tmp_path / "planta.png"
    ana_mod.gerar_planta_anatomia(anat, planta_png)
    assert planta_png.is_file()

    sombra_png = tmp_path / "sombra_colada.png"
    ana_mod.gerar_sombra_colada_alfa(ativo, (-12, 16), 14, 0.65, sombra_png)
    assert sombra_png.is_file()
    with Image.open(sombra_png) as sim:
        assert sim.mode == "RGBA"
        assert sim.getbbox() is not None


def test_anatomia_indexa_arquetipo_e_componentes_fts5(tmp_path):
    from PIL import Image, ImageDraw

    ref = tmp_path / "ref_fts.png"
    im = Image.new("RGB", (800, 800), (20, 40, 80))
    dr = ImageDraw.Draw(im)
    dr.rectangle([160, 40, 640, 160], fill=(240, 220, 140))
    dr.ellipse([120, 240, 420, 560], fill=(230, 230, 230))
    dr.rectangle([470, 380, 740, 580], fill=(250, 250, 250))
    im.save(ref)

    ana_mod = _carregar_modulo("2026-12-06_anatomia-arte.py", "ana_fts")
    anat = ana_mod.analisar_anatomia_referencia(ref)
    planta = tmp_path / "planta_fts.png"
    ana_mod.gerar_planta_anatomia(anat, planta)
    bib_root = tmp_path / "bib"
    prom = ana_mod.catalogar_anatomia_no_inventario(anat, planta, "Campanha FTS", raiz_bib=bib_root)
    assert len(prom) >= 3
    achados = ana_mod.C.buscar_biblioteca_fts5("anatomia", raiz_bib=bib_root)
    assert len(achados) >= 1
    cats = {a["categoria"] for a in achados}
    assert "composicoes" in cats


def test_conceito_processa_anatomia_com_e_sem_referencias(tmp_path, monkeypatch):
    from PIL import Image, ImageDraw

    proj = _preparar_projeto_teste(tmp_path)
    conc = _carregar_modulo("2026-12-05_gerar-previa-conceito.py", "conc_ana")
    bib_dir = tmp_path / "bib_conc"
    conceito_dir = proj / "02-conceito"
    conceito_dir.mkdir(parents=True, exist_ok=True)
    briefing = {"campanha": "BLACK TESTE", "data": "2026-12-06"}

    ref = proj / "00-briefing" / "referencias" / "ref_teste.png"
    im = Image.new("RGB", (600, 600), (180, 70, 20))
    dr = ImageDraw.Draw(im)
    dr.rectangle([120, 40, 480, 140], fill=(255, 255, 255))
    dr.ellipse([80, 180, 320, 480], fill=(230, 230, 230))
    dr.rectangle([360, 280, 560, 460], fill=(250, 230, 160))
    im.save(ref)

    monkeypatch.setattr(conc.C, "biblioteca_dir", lambda _r=None: bib_dir)
    info_com = conc._processar_anatomia_conceito(proj, "2026-12-06", briefing, conceito_dir, raiz_bib=bib_dir)
    assert len(info_com["anatomias"]) == 1
    assert (proj / info_com["plantas"][0]).is_file()
    assert "02-conceito/anatomia/plantas/" in info_com["plantas"][0]
    assert len(info_com["componentes_novos"]) >= 1

    # Agora remove referencias e verifica reuso do inventario FTS5
    ref.unlink()
    info_sem = conc._processar_anatomia_conceito(proj, "2026-12-06", briefing, conceito_dir, raiz_bib=bib_dir)
    assert len(info_sem["anatomias"]) == 0
    assert len(info_sem["inventario_reutilizado"]) >= 1


def test_producao_suporta_pilha_diagonal_arco_s_e_assinatura(tmp_path):
    prod = _carregar_modulo("2026-12-05_produzir-campanha.py", "prod_arco")
    m = prod.LAYOUT_FMT["9x16"]
    peca = {
        "codigo": "01_combo_start_flex",
        "arquetipo_grid": "pilha_diagonal_arco_s",
        "linhas": ["30x Implantes", "1x Kit Start Flex"],
        "desconto": "77% OFF",
        "por_label": "POR APENAS",
        "preco": "R$ 3.900,00",
        "bruto": "DE R$ 16.782,00",
        "copy_com_preco": {"headline": "ECONOMIA REAL", "subtitulo": "BLACK", "cta": "GARANTIR"},
        "copy_sem_preco": {"headline": "PRECISAO CLINICA", "subtitulo": "CLINICA", "cta": "CONHECER", "objetivo_clinico": "PRECISAO"},
        "ativos_peca": [],
    }
    cams, _ = prod._compor_grid_arquetipo(peca, "com-preco", m, {}, 0)
    assert not any("PAINEL" in c["nome"] or "MODULO" in c["nome"] for c in cams)
    assert any(c["nome"] == "05_PRECO-LIQUIDO" for c in cams)
    cams_full, _, _ = prod._camadas_prancheta("9x16", 0, peca, "com-preco", {"validade": "nov", "capa": {}}, {})
    assert any(c["nome"] == "FILETE-TOPO" for c in cams_full)
    assert any(c["nome"] == "FILETE-BASE" for c in cams_full)


def test_cli_n03a_anatomia_arte_gera_anatomia_aprovada_h2a(tmp_path, monkeypatch):
    from PIL import Image, ImageDraw

    proj = _preparar_projeto_teste(tmp_path)
    (proj / "00-briefing" / "briefing.json").write_text(json.dumps({"campanha": "BLACK H2A", "data": "2026-12-06"}), encoding="utf-8")
    ref = proj / "00-briefing" / "referencias" / "ref_h2a.png"
    im = Image.new("RGB", (600, 600), (180, 70, 20))
    dr = ImageDraw.Draw(im)
    dr.rectangle([120, 40, 480, 140], fill=(255, 255, 255))
    dr.ellipse([80, 180, 320, 480], fill=(230, 230, 230))
    im.save(ref)

    ana_mod = _carregar_modulo("2026-12-06_anatomia-arte.py", "ana_cli")
    bib_dir = tmp_path / "bib_h2a"
    monkeypatch.setenv("ESTEIRA_BIBLIOTECA_DESIGN", str(bib_dir))
    monkeypatch.setattr(ana_mod.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-06_anatomia-arte.py", str(proj)])
    assert ana_mod.main() == 0

    out = proj / "02-conceito" / "anatomia-aprovada.json"
    assert out.is_file()
    dados = json.loads(out.read_text(encoding="utf-8"))
    assert dados["status"] == "aguardando_p4"
    assert len(dados["plantas"]) >= 1
    assert len(dados["mapas_luz"]) >= 1
    assert len(dados["comparativos_p4"]) >= 1
    assert (proj / dados["mapas_luz"][0]).is_file()
    assert (proj / dados["comparativos_p4"][0]).is_file()
    assert len(dados["rotas_planejadas"]) == 3


def test_anatomia_motores_reais_paleta_ocr_e_artefatos_visuais(tmp_path):
    from PIL import Image, ImageDraw, ImageFont

    ref = tmp_path / "ref_motores.png"
    im = Image.new("RGB", (900, 900), (195, 85, 15))
    dr = ImageDraw.Draw(im)
    dr.ellipse([-120, -120, 420, 420], fill=(245, 195, 90))
    f_big = ImageFont.load_default(size=44)
    f_med = ImageFont.load_default(size=28)
    dr.text((220, 60), "OFERTA BLACK", font=f_big, fill=(255, 255, 255))
    dr.ellipse([140, 260, 400, 440], fill=(235, 235, 240))
    dr.ellipse([80, 460, 350, 650], fill=(215, 215, 225))
    dr.ellipse([190, 640, 450, 810], fill=(195, 195, 210))
    dr.text((530, 430), "30x IMPLANTES", font=f_med, fill=(255, 255, 255))
    dr.text((530, 510), "R$ 3.900", font=f_big, fill=(255, 225, 90))
    dr.rounded_rectangle([240, 825, 660, 875], radius=20, fill=(245, 200, 55))
    dr.text((370, 835), "CONFERIR", font=f_med, fill=(25, 25, 25))
    im.save(ref)

    ana_mod = _carregar_modulo("2026-12-06_anatomia-arte.py", "ana_real")
    anat = ana_mod.analisar_anatomia_referencia(ref)
    assert anat["motores"]["opencv"] is True
    assert anat["motores"]["rapidocr"] is True
    assert anat["motores"]["rembg"] is True
    assert anat["paleta"]["fundo_hex"].startswith("#")
    assert len(anat["paleta"]["cores_hex"]) >= 2
    assert anat["ocr_blocos_qtd"] >= 2
    assert isinstance(anat["ocr_blocos"], list) and len(anat["ocr_blocos"]) == anat["ocr_blocos_qtd"]
    assert len(anat["luz_sombra"]["hotspot_xy_pct"]) == 2
    assert len(anat["formatos"]["9x16"]["titulo"]) == 4
    fmt9 = anat["formatos"]["9x16"]
    p0 = fmt9["herois"][0]
    assert fmt9["titulo"][3] < (p0["cy"] - int(p0["larg_w"] * 0.36))

    # Garante segmentacao tambem quando o ativo principal fica a direita (x > 0.65)
    ref_dir = tmp_path / "ref_dir.png"
    imd = Image.new("RGB", (800, 900), (35, 35, 38))
    drd = ImageDraw.Draw(imd)
    drd.text((160, 60), "BLACK FRIDAY", font=f_big, fill=(235, 220, 175))
    drd.rectangle([570, 290, 740, 680], fill=(215, 218, 225))
    drd.text((80, 440), "40 COMPONENTES", font=f_med, fill=(255, 255, 255))
    imd.save(ref_dir)
    anat_dir = ana_mod.analisar_anatomia_referencia(ref_dir)
    assert any(p["cx_pct"] >= 0.65 for p in anat_dir["herois"]["planos"])
    p_dir0 = anat_dir["formatos"]["9x16"]["herois"][0]
    assert (p_dir0["cx"] + p_dir0["larg_w"] // 2) <= 1040

    planta_png = tmp_path / "planta.png"
    mapa_png = tmp_path / "mapa-luz.png"
    comp_png = tmp_path / "comparativo-p4.png"
    ana_mod.gerar_planta_anatomia(anat, planta_png)
    ana_mod.gerar_mapa_luz_anatomia(anat, ref, mapa_png)
    ana_mod.gerar_comparativo_h2a(anat, ref, planta_png, mapa_png, comp_png)
    assert mapa_png.is_file() and comp_png.is_file()
    with Image.open(comp_png) as cim:
        assert cim.width > cim.height


def test_anatomia_analisa_todas_refs_deduplica_e_gera_triagem_h2a(tmp_path, monkeypatch):
    from PIL import Image, ImageDraw, ImageFont

    proj = _preparar_projeto_teste(tmp_path)
    (proj / "00-briefing" / "briefing.json").write_text(json.dumps({"campanha": "BLACK N REFS", "data": "2026-12-07"}), encoding="utf-8")
    rdir = proj / "00-briefing" / "referencias"
    f_med = ImageFont.load_default(size=28)

    # 01 e 02: duplicadas estruturalmente (arco esquerda + oferta direita)
    for nm in ("01_dup_a.png", "02_dup_b.png"):
        im = Image.new("RGB", (600, 600), (190, 80, 15))
        dr = ImageDraw.Draw(im)
        dr.text((170, 35), "BLACK FRIDAY", font=f_med, fill=(255, 255, 255))
        dr.ellipse([80, 160, 250, 290], fill=(235, 235, 240))
        dr.ellipse([50, 300, 220, 420], fill=(220, 220, 225))
        dr.ellipse([110, 420, 270, 530], fill=(205, 205, 215))
        dr.text((340, 290), "30x IMPLANTES", font=f_med, fill=(255, 220, 90))
        im.save(rdir / nm)

    # 03: estrutura distinta (produto unico a direita)
    im3 = Image.new("RGB", (600, 600), (25, 32, 48))
    dr3 = ImageDraw.Draw(im3)
    dr3.text((170, 35), "COMPONENTES", font=f_med, fill=(255, 255, 255))
    dr3.rectangle([410, 180, 540, 460], fill=(220, 225, 230))
    dr3.text((60, 290), "100x UNIDADES", font=f_med, fill=(255, 255, 255))
    im3.save(rdir / "03_direita.png")

    # 04: estrutura central simetrica
    im4 = Image.new("RGB", (600, 600), (18, 22, 30))
    dr4 = ImageDraw.Draw(im4)
    dr4.text((180, 40), "LINHA PREMIUM", font=f_med, fill=(245, 215, 110))
    dr4.ellipse([210, 210, 390, 440], fill=(230, 235, 240))
    im4.save(rdir / "04_centro.png")

    # 05: terceira variacao extra
    im5 = Image.new("RGB", (600, 600), (40, 25, 60))
    dr5 = ImageDraw.Draw(im5)
    dr5.ellipse([90, 190, 260, 350], fill=(240, 240, 240))
    dr5.ellipse([330, 230, 500, 410], fill=(210, 210, 220))
    im5.save(rdir / "05_dupla.png")

    ana_mod = _carregar_modulo("2026-12-06_anatomia-arte.py", "ana_multi")
    bib_dir = tmp_path / "bib_multi"
    resumo = ana_mod.executar_etapa_anatomia(proj, raiz_bib=bib_dir)
    assert resumo["total_referencias"] == 5
    assert resumo["referencias_analisadas"] == 5
    assert len(resumo["eleitas"]) == 3
    # Nao deve eleger as duas duplicadas identicas ao mesmo tempo
    assert not ({"01_dup_a.png", "02_dup_b.png"}.issubset(set(resumo["eleitas"])))
    assert (proj / resumo["triagem_p4"]).is_file()


def test_filetes_dourados_usam_gradiente_metalico_oficial(tmp_path):
    prod = _carregar_modulo("2026-12-05_produzir-campanha.py", "prod_grad")
    peca = {
        "codigo": "01_combo_start_flex",
        "arquetipo_grid": "pilha_diagonal_arco_s",
        "linhas": ["30x Implantes"],
        "desconto": "77% OFF",
        "por_label": "POR APENAS",
        "preco": "R$ 3.900,00",
        "bruto": "",
        "copy_com_preco": {"headline": "ECONOMIA", "subtitulo": "BLACK", "cta": "GARANTIR"},
        "copy_sem_preco": {"headline": "CLINICA", "subtitulo": "CLINICA", "cta": "CONHECER", "objetivo_clinico": "CLINICA"},
        "ativos_peca": [],
    }
    cams, _, _ = prod._camadas_prancheta("9x16", 0, peca, "com-preco", {"validade": "nov", "capa": {}}, {})
    for nome in ("FILETE-TOPO", "FILETE-BASE"):
        cam = next(c for c in cams if c["nome"] == nome)
        fill = cam["params"]["fill"]
        assert isinstance(fill, dict) and "gradient" in fill
        assert len(fill["gradient"]["stops"]) >= 3


def test_anatomia_estratificada_capa_vs_promos_e_cardapio_ofertas(tmp_path):
    from PIL import Image, ImageDraw, ImageFont

    proj = _preparar_projeto_teste(tmp_path)
    brief = {
        "campanha": "BLACK ESTRATIFICADA",
        "data": "2026-12-07",
        "dados": {
            "conteudo": {
                "promocionais": [
                    {"id": "01_combo_a", "titulo": "COMBO A", "itens": [{"qtd": 10, "item": "Implantes"}, {"qtd": 1, "item": "Kit"}], "preco": "R$ 3.900,00", "desconto": "70% OFF"},
                    {"id": "02_combo_b", "titulo": "COMBO B", "itens": [{"qtd": 20, "item": "Implantes"}, {"qtd": 1, "item": "Kit Master"}], "preco": "R$ 4.980,00", "desconto": "74% OFF"},
                    {"id": "03_faixa_imp", "titulo": "RECOMPRA", "faixas": [{"qtd": 30, "item": "Implantes", "desconto": "68%"}, {"qtd": 100, "item": "Implantes", "desconto": "76%"}], "preco": "ATÉ 76% OFF"},
                    {"id": "04_conj_plat", "titulo": "CONJUNTOS", "faixas": [{"item": "Conjunto HE", "preco": "R$ 150,00"}, {"item": "Conjunto GMF", "preco": "R$ 180,00"}], "preco": "R$ 150,00"},
                ]
            }
        },
    }
    (proj / "00-briefing" / "briefing.json").write_text(json.dumps(brief), encoding="utf-8")

    rdir = proj / "00-briefing" / "referencias"
    f_big = ImageFont.load_default(size=42)
    f_med = ImageFont.load_default(size=24)

    # 1 capa na raiz (deve ser classificada como capa e eleita fora da disputa comercial)
    imc = Image.new("RGB", (600, 900), (22, 24, 30))
    drc = ImageDraw.Draw(imc)
    drc.text((150, 120), "BLACK FRIDAY", font=f_big, fill=(235, 220, 175))
    drc.text((140, 520), "20 A 30 DE NOVEMBRO", font=f_med, fill=(255, 255, 255))
    imc.save(rdir / "00_capa-campanha.jpg")

    # 3 promocionais distintas
    for nm, x0, txt in [
        ("01_promo_esq.png", 90, "30 IMPLANTES"),
        ("02_promo_dir.png", 390, "40 COMPONENTES"),
        ("03_promo_ctr.png", 230, "77% OFF COMBO"),
    ]:
        imp = Image.new("RGB", (600, 900), (28, 30, 38))
        drp = ImageDraw.Draw(imp)
        drp.text((140, 60), "BLACK FRIDAY", font=f_big, fill=(235, 220, 175))
        drp.rectangle([x0, 290, x0 + 140, 620], fill=(215, 220, 230))
        drp.text((60, 700), txt, font=f_med, fill=(255, 255, 255))
        imp.save(rdir / nm)

    ana_mod = _carregar_modulo("2026-12-06_anatomia-arte.py", "ana_estrat")
    resumo = ana_mod.executar_etapa_anatomia(proj, raiz_bib=tmp_path / "bib_estrat")

    assert resumo["capa_eleita"] == "00_capa-campanha.jpg"
    assert "00_capa-campanha.jpg" in resumo["eleitas"]
    assert len(resumo["promocionais_eleitas"]) >= 2
    assert any(p.startswith("02-conceito/anatomia/comparativos/") and (proj / p).is_file() for p in resumo["comparativos_p4"])
    assert any(p.startswith("02-conceito/anatomia/plantas/") and (proj / p).is_file() for p in resumo["plantas"])
    assert any(p.startswith("02-conceito/anatomia/mapas-luz/") and (proj / p).is_file() for p in resumo["mapas_luz"])
    assert len(resumo["cardapio_arquetipos"]) >= 6
    ofertas = {c["codigo"]: c for c in resumo["cardapio_ofertas"]}
    assert set(ofertas) == {"00_capa", "01_combo_a", "02_combo_b", "03_faixa_imp", "04_conj_plat"}
    assert ofertas["00_capa"]["papel"] == "capa"
    assert ofertas["01_combo_a"]["recomendado"] != ofertas["02_combo_b"]["recomendado"]
    assert ofertas["04_conj_plat"]["mecanica"] == "grade_plataformas"
    assert ofertas["04_conj_plat"]["recomendado"] == "grade_interfaces"

    # Roteador de producao respeita cardapio aprovado sem monotonia
    prod_mod = _carregar_modulo("2026-12-05_produzir-campanha.py", "prod_estrat")
    pecas = prod_mod._coletar_pecas_briefing(proj, brief, {"pecas": {}}, {"ativos": [], "mapa_pecas": {}})
    pecas_idx = {p["codigo"]: p for p in pecas}
    assert pecas_idx["00_capa"]["arquetipo_grid"] == ofertas["00_capa"]["recomendado"]
    assert pecas_idx["01_combo_a"]["arquetipo_grid"] == ofertas["01_combo_a"]["recomendado"]
    assert pecas_idx["04_conj_plat"]["arquetipo_grid"] == "grade_interfaces"


def test_producao_leitura_parametrica_planta_anatomia_e_biblioteca(tmp_path, monkeypatch):
    from PIL import Image

    proj = _preparar_projeto_teste(tmp_path)
    ativo_png = proj / "01-selecao-ativos" / "produtos" / "A01.png"
    ativo_png.parent.mkdir(parents=True, exist_ok=True)
    Image.new("RGBA", (200, 200), (200, 200, 200, 255)).save(ativo_png)

    planta_doc = {
        "arquetipo_id": "anatomia_2026_12_07_param",
        "referencia": "ref.jpg",
        "formatos": {
            "9x16": {
                "largura": 1080,
                "altura": 1920,
                "logo": [540, 118, 250],
                "titulo": [120, 200, 960, 480],
                "herois": [{"cx": 312, "cy": 765, "larg_w": 390, "angulo": -9.0, "opacidade": 0.92}],
                "oferta": [180, 920, 920, 1340],
                "cta": [190, 1590, 890, 1672],
                "legal": [96, 1755, 984, 1870],
            },
            "4x5": {
                "largura": 1080,
                "altura": 1350,
                "logo": [165, 65, 210],
                "titulo": [120, 140, 960, 350],
                "herois": [{"cx": 312, "cy": 540, "larg_w": 340, "angulo": -9.0, "opacidade": 0.92}],
                "oferta": [180, 650, 920, 960],
                "cta": [190, 1110, 890, 1180],
                "legal": [96, 1245, 984, 1310],
            },
            "1x1": {
                "largura": 1080,
                "altura": 1080,
                "logo": [145, 58, 185],
                "titulo": [120, 110, 960, 270],
                "herois": [{"cx": 312, "cy": 430, "larg_w": 310, "angulo": -9.0, "opacidade": 0.92}],
                "oferta": [180, 500, 920, 760],
                "cta": [190, 885, 890, 950],
                "legal": [96, 975, 984, 1040],
            },
        },
        "herois": {"disposicao": "hero_central", "qtd_planos": 1, "planos": [{"plano": 1, "cx_pct": 0.29, "cy_pct": 0.4, "larg_pct": 0.36, "escala_rel": 1.0, "angulo": -9.0, "opacidade": 0.92}]},
        "ui_detectada": {"oferta_aberta_sem_card": True},
        "luz_sombra": {"tipo_sombra": "oclusao_colada_alfa", "opacidade_sombra": 0.65, "deslocamento_sombra_px": [-12, 8]},
        "paleta": {"cores_hex": ["#111111"]},
        "componentes_novos": [],
    }
    jdir = proj / "02-conceito" / "anatomia" / "json"
    jdir.mkdir(parents=True, exist_ok=True)
    (jdir / "2026-12-07_promo_anatomia_2026_12_07_param.json").write_text(json.dumps(planta_doc), encoding="utf-8")
    (proj / "02-conceito" / "anatomia-aprovada.json").write_text(
        json.dumps({"cardapio_ofertas": [{"codigo": "01_combo_a", "recomendado": "anatomia_2026_12_07_param"}]}),
        encoding="utf-8",
    )

    prod = _carregar_modulo("2026-12-05_produzir-campanha.py", "prod_param")
    brief = {"campanha": "TESTE PARAM", "dados": {"conteudo": {"combos": [{"id": "01_combo_a", "titulo": "COMBO A", "preco": 990}]}}}
    sel = {"ativos": [{"codigo": "A01", "arquivo": "01-selecao-ativos/produtos/A01.png"}], "mapa_pecas": {"01_combo_a": ["A01"]}}
    pecas = prod._coletar_pecas_briefing(
        proj,
        brief,
        {"pecas": {"01_combo_a": {"arquetipo_grid": "split_assimetrico"}}},
        sel,
    )
    p_promo = next(p for p in pecas if p["codigo"] == "01_combo_a")
    assert p_promo["arquetipo_grid"] == "anatomia_2026_12_07_param"
    assert p_promo["planta_anatomia"]["arquetipo_id"] == "anatomia_2026_12_07_param"

    cams, _, _ = prod._camadas_prancheta("9x16", 0, p_promo, "com-preco", {"validade": "nov", "capa": {}}, {})
    by_name = {c["nome"]: c for c in cams}
    assert by_name["04_PRODUTO-A01"]["params"]["center"] == [312, 765]
    assert by_name["04_PRODUTO-A01"]["props"]["opacity"] == 0.92
    assert by_name["SOMBRA-ATIVO-01"]["props"]["opacity"] == 0.65
    assert by_name["CTA-PILULA"]["params"]["rect"] == [190, 1590, 700, 82]
    assert "07_PAINEL-UNICO" not in by_name
    assert by_name["05_ITEM-01"]["params"]["x"] == 214

    p_fechado = {**p_promo, "planta_anatomia": {**planta_doc, "ui_detectada": {"oferta_aberta_sem_card": False}}}
    cams_f, _, _ = prod._camadas_prancheta("9x16", 0, p_fechado, "com-preco", {"validade": "nov", "capa": {}}, {})
    by_name_f = {c["nome"]: c for c in cams_f}
    assert by_name_f["07_PAINEL-UNICO"]["params"]["rect"] == [180, 920, 740, 420]

    # Persistencia em biblioteca FTS5 e reuso em campanha sem JSON local
    ana_mod = _carregar_modulo("2026-12-06_anatomia-arte.py", "ana_bib_param")
    bib_dir = tmp_path / "bib_param"
    monkeypatch.setenv("ESTEIRA_BIBLIOTECA_DESIGN", str(bib_dir))
    planta_png = proj / "02-conceito" / "anatomia" / "plantas" / "param.png"
    planta_png.parent.mkdir(parents=True, exist_ok=True)
    Image.new("RGB", (100, 100), (10, 20, 30)).save(planta_png)
    ana_mod.catalogar_anatomia_no_inventario(planta_doc, planta_png, "CAMP PARAM", raiz_bib=bib_dir)

    recuperada = prod._buscar_planta_biblioteca("anatomia_2026_12_07_param")
    assert recuperada is not None
    assert recuperada["formatos"]["9x16"]["herois"][0]["cx"] == 312
    assert recuperada["ui_detectada"]["oferta_aberta_sem_card"] is True


def test_metricas_auditoria_macroprocesso(tmp_path: Path) -> None:
    comum = _carregar_modulo("2026-12-05_comum.py", "comum_metricas_test")
    met = _carregar_modulo("2026-12-07_metricas-auditoria.py", "metricas_test")

    proj = tmp_path / "campanha-metricas"
    comum.garantir_scaffold(proj, data_iso="2026-12-07")

    json_p = proj / "05-processo" / "2026-12-07_metricas-auditoria.json"
    md_p = proj / "05-processo" / "2026-12-07_METRICAS_AUDITORIA.md"
    assert json_p.is_file() and md_p.is_file()

    # Registrar etapa probabilística (entrevista) com tokens exatos e 1 erro
    met.registrar_evento_etapa(
        proj,
        "n00_entrevista",
        status="concluido",
        tokens_entrada=2000,
        tokens_saida=500,
        fonte_tokens="exato",
        op_probabilisticas=2,
        erro="Faltou validade no primeiro prompt",
        campanha="CAMPANHA METRICAS",
    )
    # Registrar etapa determinística sem consumo de LLM (0 tokens, 1 op determinística)
    comum.atualizar_memoria(proj, "n01_briefing", "concluido", "Seguir para P3 · Ativos")

    res = met.consolidar_metricas(proj)["resumo"]
    assert res["etapas_concluidas"] == 2
    assert res["etapas_total"] == 9
    assert res["percentual_macroprocesso"] == 22.2
    assert res["quantidade_erros"] == 1
    assert res["tokens_entrada"] == 2000
    assert res["tokens_saida"] == 500
    assert res["tokens_total"] == 2500
    # Custo padrão: (2000/1M)*1.25 + (500/1M)*10.0 = 0.0025 + 0.005 = 0.0075 USD; * 5.80 = 0.0435 BRL
    assert res["previsao_gasto_usd"] == 0.0075
    assert res["previsao_gasto_brl"] == 0.0435
    # 1 op det / (1 det + 2 prob) = 33.3% determinismo e 66.7% probabilismo
    assert res["percentual_determinismo"] == 33.3
    assert res["percentual_probabilismo"] == 66.7

    md_txt = md_p.read_text(encoding="utf-8")
    assert "CAMPANHA METRICAS" in md_txt
    assert "Faltou validade no primeiro prompt" in md_txt


def test_tres_versoes_selecao_parcial_e_incremental(tmp_path: Path, monkeypatch) -> None:
    from PIL import Image

    proj = _preparar_projeto_teste(tmp_path)
    dados_p = sorted((proj / "00-briefing" / "dados").glob("*.json"))[-1]
    dados = json.loads(dados_p.read_text(encoding="utf-8"))
    dados["promocionais"][0]["parcelas"] = 10
    dados_p.write_text(json.dumps(dados, ensure_ascii=False, indent=2), encoding="utf-8")

    ent_p = proj / "00-briefing" / "inputs-entrevista.json"
    ent = json.loads(ent_p.read_text(encoding="utf-8"))
    ent["versoes_solicitadas"] = ["sem-preco"]
    ent_p.write_text(json.dumps(ent, ensure_ascii=False, indent=2), encoding="utf-8")

    prep = _carregar_modulo("2026-12-05_preparar-briefing.py", "prep_inc")
    monkeypatch.setattr(prep.C, "preflight_fontes", lambda: {"ok": True, "encontradas": {}, "ausentes_obrigatorias": []})
    monkeypatch.setattr(prep.C, "inicializar_biblioteca_fts5", lambda: tmp_path / "bib.sqlite")
    monkeypatch.setattr(prep.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_preparar-briefing.py", str(proj)])
    assert prep.main() == 0

    prod_dir = proj / "01-selecao-ativos" / "produtos"
    prod_dir.mkdir(parents=True, exist_ok=True)
    for nm in ["implante-he-unit.png", "kit-start-flex-unit.png", "kit-master-flex-unit.png", "kit-protetico-unit.png", "componente-pilar-unit.png"]:
        Image.new("RGBA", (180, 180), (200, 200, 200, 255)).save(prod_dir / nm)

    folha = _carregar_modulo("2026-12-05_gerar-folha-ativos.py", "folha_inc")
    monkeypatch.setattr(folha.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_gerar-folha-ativos.py", str(proj)])
    assert folha.main() == 0

    (proj / "02-conceito").mkdir(parents=True, exist_ok=True)
    (proj / "02-conceito" / "rota-escolhida.json").write_text(
        json.dumps({"status": "aprovado_h2", "rota_aprovada": "rota-C", "dna_visual": {"rota_base": "rota-C"}}),
        encoding="utf-8",
    )

    prod = _carregar_modulo("2026-12-05_produzir-campanha.py", "prod_inc")
    monkeypatch.setattr(prod.C, "achar_cli", lambda: "photocraft-cli")
    monkeypatch.setattr(prod.C, "rodar_leia_me", lambda *a, **kw: None)

    def _fake_psd(peca_dir: Path, nome_psd: str, spec_multi: dict, cli: str):
        (peca_dir / f"{nome_psd}.psd").write_bytes(b"PSD")
        prevs = []
        for fmt, sz in [("1x1", (1080, 1080)), ("4x5", (1080, 1350)), ("9x16", (1080, 1920))]:
            fn = f"{nome_psd}__{fmt}.png"
            Image.new("RGB", sz, (14, 21, 34)).save(peca_dir / fn)
            prevs.append(fn)
        return 0, prevs

    monkeypatch.setattr(prod, "_montar_psd_3pranchetas", _fake_psd)
    abs_mod = _carregar_modulo("2026-12-05_absorver-conceito-psd.py", "abs_inc")
    monkeypatch.setattr(abs_mod, "absorver_conceito_psd", lambda *a, **kw: None)
    sys.modules["2026-12-05_absorver-conceito-psd"] = abs_mod

    # Rodada 1: apenas sem-preco
    monkeypatch.setattr(sys, "argv", ["2026-12-05_produzir-campanha.py", str(proj)])
    assert prod.main() == 0
    aud1 = json.loads((proj / "03-producao" / "auditoria-campanha.json").read_text(encoding="utf-8"))
    assert aud1["total_psds"] == 7
    assert aud1["versoes_geradas"] == ["sem-preco"]
    assert aud1["versoes_pendentes"] == ["com-preco/com-preco-cheio", "com-preco/com-preco-parcelado"]

    # Rodada 2 (incremental): gera com-preco-parcelado apenas para o único promocional elegível
    monkeypatch.setattr(sys, "argv", ["2026-12-05_produzir-campanha.py", str(proj), "--versoes", "com-preco-parcelado"])
    assert prod.main() == 0
    aud2 = json.loads((proj / "03-producao" / "auditoria-campanha.json").read_text(encoding="utf-8"))
    assert aud2["total_psds"] == 8
    parc_dir = proj / "03-producao" / "com-preco" / "com-preco-parcelado"
    pecas_parc = sorted(p.name for p in parc_dir.iterdir() if p.is_dir())
    assert pecas_parc == ["01_combo_start_flex"]
    spec_parc = json.loads(sorted((parc_dir / "01_combo_start_flex").glob("*_spec.json"))[-1].read_text(encoding="utf-8"))
    txt_parc = " ".join(str(c.get("params", {}).get("text", "")) for c in spec_parc["pranchetas"]["9x16"]["camadas"])
    assert "10x R$ 390,00" in txt_parc
    assert set(aud2["versoes_geradas"]) == {"com-preco/com-preco-parcelado", "sem-preco"}
    assert aud2["versoes_pendentes"] == ["com-preco/com-preco-cheio"]

    emp = _carregar_modulo("2026-12-05_empacotar-entrega.py", "emp_inc")
    monkeypatch.setattr(emp.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_empacotar-entrega.py", str(proj)])
    assert emp.main() == 0
    man = json.loads(sorted((proj / "04-entrega").glob("*manifesto-entrega.json"))[-1].read_text(encoding="utf-8"))
    assert set(man["versoes_entregues"]) == {"com-preco/com-preco-parcelado", "sem-preco"}
    assert man["versoes_pendentes"] == ["com-preco/com-preco-cheio"]
    assert (proj / "04-entrega" / "apresentacao-diretoria.pdf").is_file()


def test_folha_ativos_sem_duplicata_sem_mapa_cobre_briefing(tmp_path: Path, monkeypatch) -> None:
    import sqlite3
    from PIL import Image, ImageDraw

    proj = _preparar_projeto_teste(tmp_path)
    ent_p = proj / "00-briefing" / "inputs-entrevista.json"
    ent_cfg = json.loads(ent_p.read_text(encoding="utf-8"))
    ent_cfg["especificacao_ofertas"] = {"modo": "por_termo", "por_termo": {"implantes": "todos", "componentes": "todos"}}
    ent_p.write_text(json.dumps(ent_cfg, ensure_ascii=False, indent=2), encoding="utf-8")
    prep = _carregar_modulo("2026-12-05_preparar-briefing.py", "prep_dedup")
    monkeypatch.setattr(prep.C, "preflight_fontes", lambda: {"ok": True, "encontradas": {}, "ausentes_obrigatorias": []})
    monkeypatch.setattr(prep.C, "inicializar_biblioteca_fts5", lambda: tmp_path / "bib.sqlite")
    monkeypatch.setattr(prep.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_preparar-briefing.py", str(proj)])
    assert prep.main() == 0

    acervo = tmp_path / "acervo"
    cat_dir = acervo / "00--catalogo"
    cat_dir.mkdir(parents=True, exist_ok=True)
    db_p = cat_dir / "catalogo.sqlite"

    def _salvar_forma(rel: str, sz: tuple[int, int], cor: tuple[int, int, int, int], forma: str) -> Path:
        out = acervo / rel
        out.parent.mkdir(parents=True, exist_ok=True)
        im = Image.new("RGBA", sz, (0, 0, 0, 0))
        d = ImageDraw.Draw(im)
        if forma == "caixa":
            d.rectangle((20, 20, sz[0] - 20, sz[1] - 20), fill=cor)
        elif forma == "circulo":
            d.ellipse((20, 20, sz[0] - 20, sz[1] - 20), fill=cor)
        elif forma == "tri":
            d.polygon([(sz[0] // 2, 20), (sz[0] - 20, sz[1] - 20), (20, sz[1] - 20)], fill=cor)
        elif forma == "multi_comp":
            d.rectangle((40, 40, 260, 260), fill=(40, 120, 220, 255))
            d.ellipse((340, 40, 560, 260), fill=(220, 120, 40, 255))
        im.save(out, format="PNG")
        return out

    # 1. Start Flex oficial + cópia exata em A--drive + mapa diagramado + fresa isolada
    p_sf = _salvar_forma("classificadas/00--produtos-conexao/03-kits/02--start-flex/start-flex-frontal.png", (300, 300), (20, 80, 160, 255), "caixa")
    p_sf_dup = acervo / "classificadas/00--produtos-conexao/A--drive-produtos-engenharia/start-flex-frontal.png"
    p_sf_dup.parent.mkdir(parents=True, exist_ok=True)
    p_sf_dup.write_bytes(p_sf.read_bytes())
    _salvar_forma("classificadas/00--produtos-conexao/03-kits/02--start-flex/kit-start-desmenbrado/mapa-kit-cirurgico-start-flex.png", (600, 400), (250, 250, 250, 255), "caixa")
    _salvar_forma("classificadas/00--produtos-conexao/03-kits/02--start-flex/kit-start-desmenbrado/fresa-lanca-ou-start.png", (140, 1488), (120, 120, 120, 255), "caixa")

    # 2. Master Flex + Protético + Implantes + Componentes (composto p/ desmembramento)
    _salvar_forma("classificadas/00--produtos-conexao/03-kits/01--master-flex/master-flex-frontal.png", (300, 300), (160, 60, 40, 255), "circulo")
    _salvar_forma("classificadas/00--produtos-conexao/03-kits/07--protetico/kit-protetico-01.png", (300, 300), (40, 160, 80, 255), "tri")
    _salvar_forma("classificadas/00--produtos-conexao/01-implantes/familia-implantes-001.png", (320, 420), (180, 180, 50, 255), "circulo")
    _salvar_forma("classificadas/00--produtos-conexao/02-componentes/02--componentes/completos-componentes.png", (620, 300), (80, 80, 80, 255), "multi_comp")

    conn = sqlite3.connect(str(db_p))
    conn.execute("CREATE TABLE arquivo (caminho TEXT PRIMARY KEY, nome TEXT, ext TEXT, bytes INT, mtime REAL, sha256 TEXT, largura INT, altura INT, modo TEXT, transparente INT, recortado INT, area_util REAL, tags TEXT, erro TEXT)")
    conn.execute("CREATE VIRTUAL TABLE busca USING fts5(caminho, tags)")
    import hashlib
    for arq in acervo.rglob("*.png"):
        rel = str(arq.relative_to(acervo)).replace("\\", "/")
        sha = hashlib.sha256(arq.read_bytes()).hexdigest()
        with Image.open(arq) as im:
            w, h = im.size
        conn.execute("INSERT INTO arquivo VALUES (?, ?, 'png', 100, 0, ?, ?, ?, 'RGBA', 1, 1, 1.0, ?, NULL)", (rel, arq.name, sha, w, h, rel))
        conn.execute("INSERT INTO busca VALUES (?, ?)", (rel, rel))
    conn.commit()
    conn.close()

    folha_mod = _carregar_modulo("2026-12-05_gerar-folha-ativos.py", "gerar_folha_dedup")
    monkeypatch.setattr(folha_mod.C, "CATALOGO_PROD_DEFAULT", str(db_p))
    monkeypatch.setattr(folha_mod.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_gerar-folha-ativos.py", str(proj)])
    assert folha_mod.main() == 0

    sel = json.loads((proj / "01-selecao-ativos" / "selecao-produtos.json").read_text(encoding="utf-8"))
    arqs = [a["arquivo"].replace("\\", "/") for a in sel["ativos"]]
    nomes = [a["nome"] for a in sel["ativos"]]
    assert not any("mapa-kit" in n for n in nomes)
    assert not any("fresa-" in n for n in nomes)
    assert not any("A--drive-produtos-engenharia" in p for p in arqs)
    assert nomes.count("start-flex-frontal") == 1
    fams = {a["familia"] for a in sel["ativos"]}
    assert {"kit_start_flex", "kit_master_flex", "kit_protetico", "implantes", "componentes"}.issubset(fams)
    fam_por_cod = {a["codigo"]: a["familia"] for a in sel["ativos"]}
    if "05_componentes" in sel["mapa_pecas"]:
        assert all(fam_por_cod[c] == "componentes" for c in sel["mapa_pecas"]["05_componentes"])


def test_especificacao_positiva_lote_ou_oferta_e_blindagem_p3(tmp_path: Path, monkeypatch) -> None:
    import hashlib
    import sqlite3
    from PIL import Image, ImageDraw

    proj = _preparar_projeto_teste(tmp_path)
    # Remove especificacao_ofertas para simular entrevista inicial com termos vagos (Implantes e Componentes)
    ent_p = proj / "00-briefing" / "inputs-entrevista.json"
    ent = json.loads(ent_p.read_text(encoding="utf-8"))
    ent.pop("especificacao_ofertas", None)
    ent_p.write_text(json.dumps(ent, ensure_ascii=False, indent=2), encoding="utf-8")

    prep = _carregar_modulo("2026-12-05_preparar-briefing.py", "prep_pos")
    monkeypatch.setattr(prep.C, "preflight_fontes", lambda: {"ok": True, "encontradas": {}, "ausentes_obrigatorias": []})
    monkeypatch.setattr(prep.C, "inicializar_biblioteca_fts5", lambda: tmp_path / "bib.sqlite")
    monkeypatch.setattr(prep.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_preparar-briefing.py", str(proj)])
    assert prep.main() == 0

    espec = json.loads((proj / "00-briefing" / "especificacao-ofertas.json").read_text(encoding="utf-8"))
    assert espec["completa"] is False
    assert espec["total_ofertas_com_genericos"] == 5
    assert "01_combo_start_flex" in espec["ofertas_pendentes"]
    assert "05_componentes" in espec["ofertas_pendentes"]
    assert "06_conjuntos_implante_comp" not in espec["ofertas_pendentes"]
    assert {g["termo"] for g in espec["resumo_genericos"]} == {"implantes", "componentes"}

    # Gate P3 deve bloquear com exit code 3 enquanto houver termos genericos sem definicao positiva
    folha_mod = _carregar_modulo("2026-12-05_gerar-folha-ativos.py", "folha_gate")
    monkeypatch.setattr(folha_mod.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_gerar-folha-ativos.py", str(proj)])
    assert folha_mod.main() == 3

    # Preenche especificacao em modo misto: por_termo em lote + override na 04_recompra_implantes
    ent["especificacao_ofertas"] = {
        "modo": "misto",
        "por_termo": {"implantes": ["flex_gold"], "componentes": ["ti_base", "esteticone"]},
        "por_oferta": {"04_recompra_implantes": {"implantes": ["flex_gold"]}},
    }
    ent_p.write_text(json.dumps(ent, ensure_ascii=False, indent=2), encoding="utf-8")
    monkeypatch.setattr(sys, "argv", ["2026-12-05_preparar-briefing.py", str(proj)])
    assert prep.main() == 0
    espec_ok = json.loads((proj / "00-briefing" / "especificacao-ofertas.json").read_text(encoding="utf-8"))
    assert espec_ok["completa"] is True
    assert espec_ok["ofertas_pendentes"] == []
    wl_imp = espec_ok["whitelist_campanha_patterns"]["implantes"]
    assert "he-rd" not in wl_imp and "fit-01" not in wl_imp and "familia-implantes-gmf" not in wl_imp

    # Monta catalogo SQLite com: Flex Gold unitario, Ptery NP fora da whitelist, mu com fundo opaco e ti-base composto (2 caixas)
    acervo = tmp_path / "acervo"
    cat_dir = acervo / "00--catalogo"
    cat_dir.mkdir(parents=True, exist_ok=True)
    db_p = cat_dir / "catalogo.sqlite"

    def _mk_img(rel: str, modo_des: str) -> Path:
        out = acervo / rel
        out.parent.mkdir(parents=True, exist_ok=True)
        sz = (640, 320) if modo_des == "composto_tibase" else (320, 320)
        bg = (10, 30, 80, 255) if modo_des == "fundo_opaco" else (0, 0, 0, 0)
        im = Image.new("RGBA", sz, bg)
        d = ImageDraw.Draw(im)
        if modo_des == "flex":
            d.ellipse((50, 40, 270, 280), fill=(210, 175, 70, 255))
            d.rectangle((110, 90, 210, 230), fill=(120, 90, 20, 255))
        elif modo_des == "ptery":
            d.polygon([(160, 30), (280, 280), (40, 280)], fill=(180, 40, 40, 255))
        elif modo_des == "fundo_opaco":
            d.rectangle((60, 60, 260, 260), fill=(220, 220, 220, 255))
        elif modo_des == "composto_tibase":
            d.rectangle((40, 40, 260, 260), fill=(40, 120, 220, 255))
            d.rectangle((90, 90, 210, 210), fill=(210, 210, 220, 255))
            d.ellipse((360, 40, 580, 260), fill=(210, 170, 80, 255))
        elif modo_des == "kit":
            d.rectangle((30, 30, 290, 290), fill=(40, 80, 140, 255))
        im.save(out, format="PNG")
        return out

    _mk_img("classificadas/00--produtos-conexao/03-kits/02--start-flex/start-flex-ok.png", "kit")
    _mk_img("classificadas/00--produtos-conexao/03-kits/01--master-flex/master-flex-ok.png", "kit")
    _mk_img("classificadas/00--produtos-conexao/03-kits/07--protetico/protetico-ok.png", "kit")
    _mk_img("classificadas/00--produtos-conexao/01-implantes/01--flex/flex-gold-ok.png", "flex")
    _mk_img("classificadas/00--produtos-conexao/02-componentes/01--biblioteca-digital/he-rd.png", "ptery")
    _mk_img("classificadas/00--produtos-conexao/01-implantes/04--ptery-np/ptery-np-proibido.png", "ptery")
    _mk_img("classificadas/00--produtos-conexao/02-componentes/02--componentes/mu-esteticone-opaco.png", "fundo_opaco")
    _mk_img("classificadas/00--produtos-conexao/02-componentes/02--componentes/ti-base-s-e-l-juntos.png", "composto_tibase")

    conn = sqlite3.connect(str(db_p))
    conn.execute("CREATE TABLE arquivo (caminho TEXT PRIMARY KEY, nome TEXT, ext TEXT, bytes INT, mtime REAL, sha256 TEXT, largura INT, altura INT, modo TEXT, transparente INT, recortado INT, area_util REAL, tags TEXT, erro TEXT)")
    conn.execute("CREATE VIRTUAL TABLE busca USING fts5(caminho, tags)")
    for arq in acervo.rglob("*.png"):
        rel = str(arq.relative_to(acervo)).replace("\\", "/")
        sha = hashlib.sha256(arq.read_bytes()).hexdigest()
        with Image.open(arq) as im:
            w, h = im.size
        conn.execute("INSERT INTO arquivo VALUES (?, ?, 'png', 100, 0, ?, ?, ?, 'RGBA', 1, 1, 1.0, ?, NULL)", (rel, arq.name, sha, w, h, rel))
        conn.execute("INSERT INTO busca VALUES (?, ?)", (rel, rel))
    conn.commit()
    conn.close()

    folha_ok_mod = _carregar_modulo("2026-12-05_gerar-folha-ativos.py", "folha_blindada")
    monkeypatch.setattr(folha_ok_mod.C, "CATALOGO_PROD_DEFAULT", str(db_p))
    monkeypatch.setattr(folha_ok_mod.C, "rodar_leia_me", lambda *a, **kw: None)
    monkeypatch.setattr(sys, "argv", ["2026-12-05_gerar-folha-ativos.py", str(proj)])
    assert folha_ok_mod.main() == 0

    sel = json.loads((proj / "01-selecao-ativos" / "selecao-produtos.json").read_text(encoding="utf-8"))
    nomes = [a["nome"] for a in sel["ativos"]]
    assert "flex-gold-ok" in nomes
    assert "he-rd" not in nomes
    assert "ptery-np-proibido" not in nomes
    assert "mu-esteticone-opaco" not in nomes
    assert "ti-base-s-e-l-juntos" not in nomes
    assert any(n.startswith("ti-base-s-e-l-juntos_u") for n in nomes)
    for a in sel["ativos"]:
        if not str(a.get("familia", "")).startswith("kit_"):
            assert int(a.get("qtd_caixas") or 1) == 1
            assert float(a.get("borda_opaca") or 0.0) <= 0.05


def test_anatomia_semantica_planos_relacoes_espaciais_e_slug_unico(tmp_path):
    from PIL import Image, ImageDraw, ImageFont

    proj = _preparar_projeto_teste(tmp_path)
    (proj / "00-briefing" / "briefing.json").write_text(
        json.dumps({"campanha": "BLACK SEMANTICA", "data": "2026-12-07"}),
        encoding="utf-8",
    )
    rdir = proj / "00-briefing" / "referencias"
    f_big = ImageFont.load_default(size=40)
    f_med = ImageFont.load_default(size=24)

    # Ref com 1 produto grande a esquerda, 1 adorno pequeno no canto superior direito e textos top/dir/rodape
    ref_sem = rdir / "2026-12-07_promo-ref-03-14071643.png"
    im1 = Image.new("RGB", (600, 900), (22, 26, 38))
    dr1 = ImageDraw.Draw(im1)
    dr1.text((120, 45), "BLACK FRIDAY", font=f_big, fill=(235, 220, 175))
    dr1.rectangle([70, 260, 320, 660], fill=(225, 230, 238))  # produto grande (lado esquerdo)
    dr1.ellipse([440, 215, 530, 305], fill=(235, 80, 65))     # adorno/selo pequeno no canto superior direito
    dr1.text((345, 420), "30x IMPLANTES", font=f_med, fill=(255, 255, 255))
    dr1.text((345, 480), "R$ 3.900", font=f_big, fill=(255, 225, 90))
    dr1.rounded_rectangle([140, 790, 460, 845], radius=16, fill=(235, 200, 75))
    dr1.text((220, 802), "COMPRAR AGORA", font=f_med, fill=(20, 20, 20))
    im1.save(ref_sem)

    # Segunda ref com mesmo prefixo de data para garantir que arquetipo_id nao colida nem sobrescreva PNGs
    ref_dir2 = rdir / "2026-12-07_promo-ref-04-14071000.png"
    im2 = Image.new("RGB", (600, 900), (35, 20, 32))
    dr2 = ImageDraw.Draw(im2)
    dr2.text((130, 50), "OFERTA PROTETICA", font=f_big, fill=(255, 255, 255))
    dr2.rectangle([330, 280, 520, 640], fill=(220, 225, 235))  # heroi na direita
    dr2.text((60, 430), "50 COMPONENTES", font=f_med, fill=(255, 220, 90))
    im2.save(ref_dir2)

    ana_mod = _carregar_modulo("2026-12-06_anatomia-arte.py", "ana_sem")
    anat = ana_mod.analisar_anatomia_referencia(ref_sem)

    planos = anat["herois"]["planos"]
    assert len(planos) >= 2
    assert any(p.get("papel_semantico") == "produto_heroi" for p in planos)
    assert any(p.get("papel_semantico") in ("adorno_secundario", "selo_ou_emblema") for p in planos)
    for p in planos:
        assert len(p.get("bbox_pct", [])) == 4
        assert 0.0 <= float(p.get("confianca_semantica", -1.0)) <= 1.0
    res_sem = anat["herois"].get("resumo_semantico", {})
    assert res_sem.get("produtos", 0) >= 1

    rel = anat.get("relacoes_espaciais", {})
    assert isinstance(rel.get("relacoes"), list) and len(rel["relacoes"]) >= 2
    assert any(r.get("origem") and r.get("relacao") and r.get("alvo") for r in rel["relacoes"])
    assert all(not (r["origem"] == r["alvo"] == "produto_heroi") for r in rel["relacoes"])
    assert isinstance(rel.get("fluxo_leitura"), list) and len(rel["fluxo_leitura"]) >= 2
    assert rel.get("composicao_semantica") in ("integrada_com_sobreposicao", "respiro_separado")

    resumo = ana_mod.executar_etapa_anatomia(proj, raiz_bib=tmp_path / "bib_sem")
    ids_promos = [a["arquetipo_id"] for a in resumo["anatomias"]]
    assert len(ids_promos) == len(set(ids_promos))
    assert len(set(resumo["comparativos_p4"])) == len(resumo["comparativos_p4"])
    assert len(set(resumo["plantas"])) == len(resumo["plantas"])


def test_conceito_rotas_p5_aplicam_capa_e_promos_da_anatomia(tmp_path):
    from PIL import Image

    proj = _preparar_projeto_teste(tmp_path)
    pdir = proj / "01-selecao-ativos" / "produtos"
    pdir.mkdir(parents=True, exist_ok=True)
    for nm, cor in [("P01.png", (210, 215, 225, 255)), ("P02.png", (225, 195, 120, 255))]:
        Image.new("RGBA", (320, 480), cor).save(pdir / nm)

    selecao = {
        "ativos": [
            {"codigo": "P01", "arquivo": "01-selecao-ativos/produtos/P01.png", "nome": "Implante Flex", "categoria": "implante"},
            {"codigo": "P02", "arquivo": "01-selecao-ativos/produtos/P02.png", "nome": "Kit Cirurgico", "categoria": "kit"},
        ],
        "mapa_pecas": {"00_capa": ["P01", "P02"], "01_combo": ["P01", "P02"]},
    }
    briefing = {
        "campanha": "BLACK PARAM",
        "slogan": "Integracao cirurgica e protetica",
        "validade": "nov · 2026",
        "fio_condutor": "Precisao do implante a protese.",
        "capa": {"legal": "© Conexao Sistema de Proteses LTDA."},
        "dados": {
            "conteudo": {
                "combos": [
                    {
                        "id": "01_combo",
                        "titulo": "COMBO START FLEX",
                        "grupo": "Combos",
                        "itens": [{"qtd": 30, "item": "Implantes Flex"}, {"qtd": 1, "item": "Kit Start"}],
                        "desconto": "75% OFF",
                        "por_label": "POR APENAS",
                        "preco": "R$ 3.900,00",
                        "bruto": "DE R$ 15.600,00",
                    }
                ]
            }
        },
    }
    copy_doc = {
        "pecas": {
            "00_capa": {
                "tipo": "capa",
                "headline": "BLACK PARAM",
                "subtitulo": "Linha completa de implantes e kits",
                "cta": "CONHECER A LINHA",
                "itens": ["Implantes Linha Completa", "Kits Cirurgicos", "Componentes Proteticos"],
            },
            "01_combo": {
                "tipo": "promocional",
                "headline": "DO IMPLANTE A PROTESE",
                "subtitulo": "Condicao Black Param · Combos",
                "cta": "GARANTIR CONDICAO",
            },
        }
    }
    (proj / "00-briefing" / "briefing.json").write_text(json.dumps(briefing), encoding="utf-8")
    (proj / "00-briefing" / "copy-aprovada.json").write_text(json.dumps(copy_doc), encoding="utf-8")
    (proj / "01-selecao-ativos" / "selecao-produtos.json").write_text(json.dumps(selecao), encoding="utf-8")

    anat_capa = {
        "arquetipo_id": "anatomia_capa_teste",
        "papel": "capa",
        "formatos": {
            "9x16": {
                "largura": 1080,
                "altura": 1920,
                "logo": [540, 128, 260],
                "titulo": [210, 260, 860, 560],
                "herois": [
                    {"cx": 250, "cy": 720, "larg_w": 280, "angulo": -8.0, "opacidade": 1.0},
                    {"cx": 610, "cy": 780, "larg_w": 320, "angulo": 3.0, "opacidade": 1.0},
                ],
                "oferta": [160, 1080, 920, 1490],
                "cta": [600, 1560, 920, 1635],
                "legal": [96, 1795, 984, 1885],
            }
        },
        "herois": {"disposicao": "hero_central_2_planos", "qtd_planos": 2, "planos": []},
        "ui_detectada": {"oferta_aberta_sem_card": True},
        "luz_sombra": {"tipo_sombra": "suave", "opacidade_sombra": 0.45, "deslocamento_sombra_px": [0, 12]},
        "paleta": {"cores_hex": ["#0B1B3A", "#D9BC6E"]},
    }
    anat_esq = {
        "arquetipo_id": "anatomia_promo_esq",
        "papel": "promocional",
        "formatos": {
            "9x16": {
                "largura": 1080,
                "altura": 1920,
                "logo": [230, 128, 250],
                "titulo": [120, 210, 620, 520],
                "herois": [{"cx": 720, "cy": 740, "larg_w": 360, "angulo": -6.0, "opacidade": 1.0}],
                "oferta": [150, 1060, 930, 1480],
                "cta": [160, 1555, 910, 1645],
                "legal": [96, 1795, 984, 1885],
            }
        },
        "herois": {"disposicao": "hero_direita", "qtd_planos": 1, "planos": []},
        "ui_detectada": {"oferta_aberta_sem_card": False},
        "luz_sombra": {"tipo_sombra": "suave", "opacidade_sombra": 0.45, "deslocamento_sombra_px": [-10, 12]},
        "paleta": {"cores_hex": ["#0E2D63", "#508BBF"]},
    }
    anat_dir = {
        "arquetipo_id": "anatomia_promo_dir",
        "papel": "promocional",
        "formatos": {
            "9x16": {
                "largura": 1080,
                "altura": 1920,
                "logo": [540, 128, 260],
                "titulo": [140, 210, 940, 480],
                "herois": [{"cx": 270, "cy": 820, "larg_w": 340, "angulo": -15.0, "opacidade": 1.0}],
                "oferta": [480, 820, 950, 1420],
                "cta": [190, 1560, 890, 1650],
                "legal": [96, 1795, 984, 1885],
            }
        },
        "herois": {"disposicao": "hero_esquerda", "qtd_planos": 1, "planos": []},
        "ui_detectada": {"oferta_aberta_sem_card": True},
        "luz_sombra": {"tipo_sombra": "oclusao", "opacidade_sombra": 0.55, "deslocamento_sombra_px": [12, 12]},
        "paleta": {"cores_hex": ["#071E44", "#38BDF8"]},
    }
    anat_info = {
        "status": "aprovado",
        "capa_eleita": "capa.jpg",
        "promocionais_eleitas": ["promo1.jpg", "promo2.jpg"],
        "anatomias": [anat_capa, anat_esq, anat_dir],
        "cardapio_ofertas": [{"codigo": "00_capa", "papel": "capa", "recomendado": "anatomia_capa_teste"}],
        "rotas_planejadas": [
            {"rota": "rota-A", "arquetipo": "anatomia_promo_esq"},
            {"rota": "rota-B", "arquetipo": "anatomia_promo_dir"},
            {"rota": "rota-C", "arquetipo": "pilha_diagonal_arco_s"},
        ],
    }
    conceito_dir = proj / "02-conceito"
    conceito_dir.mkdir(parents=True, exist_ok=True)
    (conceito_dir / "anatomia-aprovada.json").write_text(json.dumps(anat_info), encoding="utf-8")

    conc = _carregar_modulo("2026-12-05_gerar-previa-conceito.py", "conc_p5_anat")
    rotas = conc._resolver_rotas_conceito(anat_info, proj)
    ids = [r["id"] for r in rotas]
    assert ids == ["capa", "rota-A", "rota-B", "rota-C"]
    assert rotas[0]["papel"] == "capa"
    assert rotas[0]["arquetipo"] == "anatomia_capa_teste"
    assert [r["arquetipo"] for r in rotas[1:]] == [
        "anatomia_promo_esq",
        "anatomia_promo_dir",
        "pilha_diagonal_arco_s",
    ]

    piloto = conc._eleger_oferta_piloto(briefing)
    specs = {
        r["id"]: conc._construir_spec_rota(proj, r, briefing, selecao, piloto, conceito_dir)
        for r in rotas
    }

    # Anti-oclusao preservado em todas as rotas
    for rid, sp in specs.items():
        for cam_nm, pct in sp["visibilidade_produtos_pct"].items():
            assert pct >= 85.0, f"{rid}/{cam_nm}: {pct} < 85%"

    def _by_name(sp):
        return {c["nome"]: c for c in sp["camadas"]}

    capa_cams = _by_name(specs["capa"])
    a_cams = _by_name(specs["rota-A"])
    b_cams = _by_name(specs["rota-B"])
    c_cams = _by_name(specs["rota-C"])

    # Capa renderiza copy de capa sem bloco de preco comercial de combo
    assert "BLACK PARAM" in capa_cams["TITULO"]["params"]["text"]
    assert not any("POR APENAS" in str((c.get("params") or {}).get("text", "")) for c in specs["capa"]["camadas"])

    # Rota-A (titulo a esquerda + painel fechado)
    assert a_cams["TITULO"]["params"]["align"] == "left"
    assert "02_PAINEL-OFERTA" in a_cams

    # Rota-B (oferta aberta sem painel + produtos a esquerda diferente de rota-A)
    assert "02_PAINEL-OFERTA" not in b_cams
    prod_a = next(c for c in specs["rota-A"]["camadas"] if c["nome"].startswith("04_PRODUTO-"))
    prod_b = next(c for c in specs["rota-B"]["camadas"] if c["nome"].startswith("04_PRODUTO-"))
    assert prod_a["params"]["center"][0] > 500
    assert prod_b["params"]["center"][0] < 450

    # Rota-C (pilha_diagonal_arco_s aberta sem painel fechado)
    assert "02_PAINEL-OFERTA" not in c_cams

    # Posicoes estruturais distintas entre as rotas (CTA / Titulo)
    assert capa_cams["CTA-PILULA"]["params"]["rect"] != a_cams["CTA-PILULA"]["params"]["rect"]


def test_gemeo_estrutural_capa_geometria_e_overlay_1x1(tmp_path: Path):
    from PIL import Image

    gemeo_mod = _carregar_modulo("2026-12-07_gemeo_estrutural.py", "gemeo_estrutural")
    gemeo = gemeo_mod.definir_gemeo_capa()
    elementos = gemeo["elementos"]
    assert len(elementos) == 17
    assert [e["z_order"] for e in elementos] == list(range(1, 18))

    rects = {e["id"]: gemeo_mod.projetar_rect_3x4_para_9x16(e["rect_ref_pct"]) for e in elementos}
    # Heroi esquerdo e coluna editorial direita não se invadem horizontalmente
    hx, _, hw, _ = rects["heroi_principal"]
    sx, _, _, _ = rects["slogan_col_titulo"]
    assert hx + hw < sx

    # 3 adornos presentes e 3 pilulas horizontais de rodape alinhadas no mesmo Y
    assert {"adorno_topo_esq", "adorno_topo_dir", "adorno_titulo_dir"} <= set(rects.keys())
    r_logo = rects["rodape_pilula_logo"]
    r_leg = rects["rodape_pilula_legal"]
    r_cta = rects["rodape_pilula_cta"]
    assert r_logo[1] == r_leg[1] == r_cta[1]
    assert r_logo[0] + r_logo[2] < r_leg[0]
    assert r_leg[0] + r_leg[2] < r_cta[0]

    ref_img = tmp_path / "ref.jpg"
    Image.new("RGB", (300, 400), (20, 40, 80)).save(ref_img)
    ov_img = tmp_path / "overlay.png"
    gemeo_mod.renderizar_overlay_referencia(ref_img, gemeo, ov_img)
    assert ov_img.is_file() and ov_img.stat().st_size > 5000


def test_construir_spec_capa_gemeo_hermetico(tmp_path: Path):
    from PIL import Image, ImageDraw

    gemeo_mod = _carregar_modulo("2026-12-07_gemeo_estrutural.py", "gemeo_estrutural")
    proj = tmp_path / "proj"
    (proj / "00-briefing").mkdir(parents=True)
    (proj / "01-selecao-ativos").mkdir(parents=True)
    (proj / "02-conceito").mkdir(parents=True)

    im_v = Image.new("RGBA", (300, 900), (0, 0, 0, 0))
    ImageDraw.Draw(im_v).rectangle([40, 40, 260, 860], fill=(217, 188, 110, 255))
    p_heroi = tmp_path / "c07.png"
    im_v.save(p_heroi)

    im_k = Image.new("RGBA", (600, 400), (0, 0, 0, 0))
    ImageDraw.Draw(im_k).rectangle([30, 30, 570, 370], fill=(220, 230, 245, 255))
    p_kit = tmp_path / "c03.png"
    im_k.save(p_kit)

    p_comp = tmp_path / "c13.png"
    im_v.resize((200, 400)).save(p_comp)

    (proj / "00-briefing" / "briefing.json").write_text(
        json.dumps({"validade": "nov • 2026", "slogan": "Condicoes especiais"}),
        encoding="utf-8",
    )
    (proj / "00-briefing" / "copy-aprovada.json").write_text(
        json.dumps(
            {
                "pecas": {
                    "00_capa": {
                        "copy_sem_preco": {
                            "subtitulo": "Previsibilidade cirurgica",
                            "cta": "CONHECER A LINHA",
                        }
                    }
                }
            }
        ),
        encoding="utf-8",
    )
    (proj / "01-selecao-ativos" / "selecao-produtos.json").write_text(
        json.dumps(
            {
                "ativos": [
                    {"codigo": "C07", "arquivo": str(p_heroi)},
                    {"codigo": "C03", "arquivo": str(p_kit)},
                    {"codigo": "C13", "arquivo": str(p_comp)},
                ]
            }
        ),
        encoding="utf-8",
    )

    spec = gemeo_mod.construir_spec_capa_gemeo(proj, indexar_fts5=True, raiz_bib=tmp_path / "bib")
    por_nome = {c["nome"]: c for c in spec["camadas"]}
    assert "BLACK" in por_nome["03_TITULO-PRINCIPAL"]["params"]["text"]
    assert por_nome["03_TITULO-PRINCIPAL"]["params"]["size"] >= 110
    assert {"02_ADORNO-3D-SUP-ESQ", "03_PLACA-TITULO-3D", "04_HEROI-PRINCIPAL", "04_HEROI-APOIO-BASE"} <= set(por_nome.keys())
    assert {"05_PILULA-01-TXT", "05_PILULA-02-TXT", "05_SLOGAN-LEAD"} <= set(por_nome.keys())
    assert {"06_RODAPE-PILULA-LOGO", "06_RODAPE-PILULA-LEGAL", "06_RODAPE-PILULA-CTA"} <= set(por_nome.keys())
    assert len(spec["grupos"]) >= 5


def test_extrator_nano_e_protecao_rotulo(tmp_path):
    from PIL import Image, ImageDraw
    nano_mod = _carregar_modulo("2026-12-07_extrator_nano.py", "extrator_nano_test")

    ref_p = tmp_path / "ref_teste.png"
    im = Image.new("RGB", (300, 400), (14, 34, 88))
    dr = ImageDraw.Draw(im)
    dr.rounded_rectangle([30, 220, 170, 255], radius=16, fill=(217, 188, 110), outline=(255, 255, 255), width=2)
    dr.ellipse([20, 20, 82, 82], fill=(220, 45, 65))
    im.save(ref_p)

    ocr_sim = [{"texto": "OFERTA ESPECIAL", "x_pct": 0.14, "y_pct": 0.56, "w_pct": 0.38, "h_pct": 0.05, "zona": "oferta"}]
    dna = nano_mod.extrair_dna_nano_referencia(ref_p, papel="capa", ocr_itens=ocr_sim)
    assert dna["esquema"].endswith("dna-nano/v2")
    assert len(dna["tipografia_nano"]) == 1
    assert dna["tipografia_nano"][0]["font_weight_est"] >= 300
    assert (len(dna["pilulas_formas_nano"]) + len(dna["adornos_3d_nano"])) >= 1
    assert any("descricao_prosa" in it for it in dna["pilulas_formas_nano"] + dna["adornos_3d_nano"])

    # Produto RGBA com faixa densa de rotulo simulada no terco inferior
    prod_p = tmp_path / "prod_rotulo.png"
    pr = Image.new("RGBA", (240, 280), (0, 0, 0, 0))
    pdr = ImageDraw.Draw(pr)
    pdr.rectangle([40, 30, 200, 250], fill=(210, 215, 225, 255))
    for i in range(12):
        pdr.rectangle([58 + i * 11, 180, 64 + i * 11, 215], fill=(12, 24, 52, 255))
    pr.save(prod_p)
    z = nano_mod.medir_zona_rotulo_produto(prod_p)
    assert len(z["zonas_rotulo_pct"]) >= 1
    assert z["altura_segura_pilula_y_rel"] < 0.80


def test_motor_3d_pbr_svg_e_multi_formato_rotas(tmp_path):
    pbr_mod = _carregar_modulo("2026-12-07_motor_3d_pbr.py", "motor_3d_test")
    gemeo_mod = _carregar_modulo("2026-12-07_gemeo_estrutural.py", "gemeo_v2_test")
    comum = _carregar_modulo("2026-12-05_comum.py", "comum_v2_test")

    bib = tmp_path / "bib_fts5"
    out_el = tmp_path / "elementos"
    res = pbr_mod.renderizar_lote_3d_pbr(
        [{"id": "moeda_tst", "tipo": "moeda_emblema_3d", "cor_primaria": "#1E4B9A", "cor_destaque": "#C9A655", "largura": 180, "altura": 180, "blur_px": 1.2}],
        out_el,
        campanha_slug="camp-hermetica",
        indexar_fts5=True,
        raiz_bib=bib,
    )
    assert Path(res["moeda_tst"]["png"]).is_file()
    assert Path(res["moeda_tst"]["svg"]).is_file()
    achados = comum.buscar_biblioteca_fts5("moeda_tst", raiz_bib=bib)
    assert len(achados) >= 2

    # Multi-rota (capa, rota-A, rota-B, rota-C) + elasticidade multi-formato (9x16, 4x5, 1x1)
    for rid in ("capa", "rota-A", "rota-B", "rota-C"):
        g = gemeo_mod.definir_gemeo_por_rota(rid)
        assert g["rota_id"] == rid
        assert len(g["elementos"]) >= 10
        r_916 = gemeo_mod.solver_elastico_formato([0.1, 0.88, 0.3, 0.93], "9x16", "rodape")
        r_45 = gemeo_mod.solver_elastico_formato([0.1, 0.88, 0.3, 0.93], "4x5", "rodape")
        r_11 = gemeo_mod.solver_elastico_formato([0.1, 0.88, 0.3, 0.93], "1x1", "rodape")
        assert r_916[1] > r_45[1] > r_11[1]


def test_upscale_contorno_poligonal_e_flow_despill(tmp_path):
    from PIL import Image, ImageDraw
    flow_mod = _carregar_modulo("2026-12-07_ativo_3d_flow.py", "ativo_3d_flow_test")
    comum = _carregar_modulo("2026-12-05_comum.py", "comum_flow_test")

    # 1) Upscale de referência 300x400 -> >= 1200px mantendo proporção 3:4
    ref_lo = tmp_path / "ref_300x400.jpg"
    im_lo = Image.new("RGB", (300, 400), (14, 34, 88))
    dr = ImageDraw.Draw(im_lo)
    dr.ellipse([80, 120, 220, 260], fill=(217, 188, 110))
    im_lo.save(ref_lo, quality=92)
    ref_hd = flow_mod.preparar_referencia_alta_definicao(ref_lo, cache_dir=tmp_path / "ups", largura_minima=1200)
    with Image.open(ref_hd) as im_hd:
        assert im_hd.size == (1200, 1600)

    # 2) Segmentação e extração de contorno poligonal real na região do objeto
    arr_rgb, masc = flow_mod.segmentar_mascara_global(ref_hd)
    pts = flow_mod.extrair_contorno_poligonal_regiao(arr_rgb, [0.22, 0.26, 0.78, 0.68], masc_u2net=masc)
    assert len(pts) >= 4
    assert all(0.0 <= p[0] <= 1.0 and 0.0 <= p[1] <= 1.0 for p in pts)

    # 3) Recorte Chroma #00FF00 com despill verde e indexação FTS5 hermética
    bib = tmp_path / "bib_flow"
    chroma_src = tmp_path / "moeda_chroma.png"
    im_ch = Image.new("RGB", (260, 260), (0, 255, 0))
    dch = ImageDraw.Draw(im_ch)
    dch.ellipse([50, 50, 210, 210], fill=(215, 175, 72))
    im_ch.save(chroma_src)
    out_cut = tmp_path / "cut" / "moeda_limpa.png"
    flow_mod.recortar_chroma_flow_png(
        chroma_src, out_cut, largura_max=260, campanha_slug="camp-flow", categoria_id="adorno_3d",
        descricao="Moeda teste chroma", indexar_fts5=True, raiz_bib=bib
    )
    assert out_cut.is_file()
    with Image.open(out_cut) as im_res:
        rgba = im_res.convert("RGBA")
        w_r, h_r = rgba.size
        assert rgba.getpixel((0, 0))[3] == 0
        assert rgba.getpixel((w_r // 2, h_r // 2))[3] > 200
    assert len(comum.buscar_biblioteca_fts5("moeda_limpa", raiz_bib=bib)) >= 1


















