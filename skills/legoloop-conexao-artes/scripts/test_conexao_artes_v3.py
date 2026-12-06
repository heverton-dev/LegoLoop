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

    spec_start = json.loads(
        (proj / "03-producao" / "com-preco" / "01_combo_start_flex" / "2026-12-06_01_combo_start_flex-com-preco_spec.json").read_text(encoding="utf-8")
    )
    cams_9x16 = spec_start["pranchetas"]["9x16"]["camadas"]
    prod_paths = [c["params"]["path"] for c in cams_9x16 if c.get("cmd") == "file.placeEmbedded" and "04_PROD" in c.get("nome", "")]
    assert prod_paths
    assert all("master-flex" not in p and "protetico" not in p for p in prod_paths)

    spec_recompra_preco = json.loads(
        (proj / "03-producao" / "com-preco" / "04_recompra_implantes" / "2026-12-06_04_recompra_implantes-com-preco_spec.json").read_text(encoding="utf-8")
    )
    spec_recompra_sem = json.loads(
        (proj / "03-producao" / "sem-preco" / "04_recompra_implantes" / "2026-12-06_04_recompra_implantes-sem-preco_spec.json").read_text(encoding="utf-8")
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
    assert "Aprovação H1" in conteudo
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
    assert (conceito_dir / f"2026-12-06_anatomia-{info_com['anatomias'][0]['arquetipo_id']}-planta.png").is_file()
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
    assert dados["status"] == "aguardando_h2a"
    assert len(dados["plantas"]) >= 1
    assert len(dados["rotas_planejadas"]) == 3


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











