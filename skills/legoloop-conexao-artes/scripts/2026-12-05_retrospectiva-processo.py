#!/usr/bin/env python3
"""Etapa n07_retrospectiva_processo (último diretório 05-processo/): consolida diffs e anticorpos,
indexa conhecimento local FTS5 e promove componentes visuais aprovados para 00--biblioteca-design.
Uso: uv run python 2026-12-05_retrospectiva-processo.py <pasta-do-projeto>
"""
from __future__ import annotations

import importlib.util
import json
import shutil
import subprocess
import sys
from pathlib import Path

SCRIPT_DIR = Path(__file__).resolve().parent


def _carregar_comum():
    spec = importlib.util.spec_from_file_location("comum_esteira", SCRIPT_DIR / "2026-12-05_comum.py")
    mod = importlib.util.module_from_spec(spec)
    assert spec and spec.loader
    spec.loader.exec_module(mod)
    return mod


C = _carregar_comum()


def main() -> int:
    if len(sys.argv) < 2:
        print("Uso: 2026-12-05_retrospectiva-processo.py <pasta-do-projeto>", file=sys.stderr)
        return 2

    proj = C.garantir_scaffold(sys.argv[1])
    data = C.resolver_data_projeto(proj)
    proc_dir = proj / "05-processo"
    mem_dir = proc_dir / "memoria"
    mem_dir.mkdir(parents=True, exist_ok=True)

    # Copiar ferramentas e anticorpos atuais para 05-processo/ (auditoria offline do projeto)
    ferr_dir = proc_dir / "ferramentas"
    ferr_dir.mkdir(parents=True, exist_ok=True)
    for arq in SCRIPT_DIR.glob("*"):
        if arq.is_file():
            shutil.copy2(arq, ferr_dir / arq.name)

    ac_src = C.skill_dir() / "referencias" / "2026-12-04_anticorpos.jsonl"
    if ac_src.is_file():
        shutil.copy2(ac_src, mem_dir / f"{data}_anticorpos.jsonl")

    # Indexar conhecimento do projeto
    idx_script = SCRIPT_DIR / "2026-12-04_indexar-conhecimento.py"
    db_local = mem_dir / f"{data}_indice-conhecimento.sqlite"
    if idx_script.is_file():
        subprocess.run([sys.executable, str(idx_script), str(proj), str(db_local)], capture_output=True)

    # Promover ativos e arquétipos de grid aprovados para o inventário SQLite FTS5
    briefing = json.loads((proj / "00-briefing" / "briefing.json").read_text(encoding="utf-8"))
    campanha = briefing.get("campanha", proj.name)
    promovidos = []
    arqs_promovidos: set[str] = set()
    versoes_ok = C.descobrir_versoes_producao(proj / "03-producao") or ["com-preco/com-preco-cheio", "com-preco"]
    versao_ref = next((v for v in versoes_ok if C.eh_versao_com_preco(v)), versoes_ok[0])
    ent_9x16 = proj / "04-entrega" / versao_ref / "9x16"
    prod_cp = proj / "03-producao" / versao_ref
    if prod_cp.is_dir():
        for pdir in sorted(p for p in prod_cp.iterdir() if p.is_dir()):
            aud_p = pdir / "auditoria.json"
            aud_d = json.loads(aud_p.read_text(encoding="utf-8")) if aud_p.is_file() else {}
            arq_grid = aud_d.get("arquetipo_grid") or pdir.name
            if arq_grid in arqs_promovidos:
                continue
            pngs = sorted(ent_9x16.glob(f"*{pdir.name}*.png")) if ent_9x16.is_dir() else []
            if not pngs:
                continue
            arqs_promovidos.add(arq_grid)
            promovidos.append(
                C.promover_componente_fts5(
                    "composicoes",
                    f"{campanha} · {arq_grid}",
                    pngs[0],
                    campanha,
                    descricao=f"Arquétipo {arq_grid} validado para {pdir.name} (9:16)",
                    metadados={"formato": "9x16", "versao": versao_ref, "arquetipo_grid": arq_grid},
                )
            )
    if not promovidos and ent_9x16.is_dir():
        for c_png in sorted(ent_9x16.glob("*00_capa*.png"))[:1]:
            promovidos.append(
                C.promover_componente_fts5(
                    "composicoes",
                    f"Capa {campanha}",
                    c_png,
                    campanha,
                    descricao="Capa aprovada 9:16 no padrão editorial escuro",
                    metadados={"formato": "9x16", "versao": versao_ref},
                )
            )

    retro = {
        "esquema": "legoloop-conexao-artes/retrospectiva/v2",
        "data": data,
        "campanha": campanha,
        "indice_local": str(db_local.relative_to(proj)).replace("\\", "/"),
        "biblioteca_design": str(C.inicializar_biblioteca_fts5()),
        "componentes_promovidos": promovidos,
    }
    out = proc_dir / f"{data}_retrospectiva.json"
    out.write_text(json.dumps(retro, ensure_ascii=False, indent=2), encoding="utf-8")

    C.rodar_leia_me(proj, data)
    C.atualizar_memoria(
        proj,
        "n07_retrospectiva_processo",
        "concluido",
        "Campanha concluída, entregue e registrada no inventário FTS5 (05-processo).",
        artefatos={"retrospectiva": str(out.relative_to(proj))},
        decisao="Retrospectiva final concluída e componentes promovidos.",
    )
    res_metricas = C._metricas_mod().consolidar_metricas(proj)
    retro["metricas_auditoria"] = {
        "json": str(Path(res_metricas["json"]).relative_to(proj)).replace("\\", "/"),
        "markdown": str(Path(res_metricas["markdown"]).relative_to(proj)).replace("\\", "/"),
        "resumo": res_metricas["resumo"],
    }
    out.write_text(json.dumps(retro, ensure_ascii=False, indent=2), encoding="utf-8")
    print(json.dumps({"ok": True, "retrospectiva": str(out), "promovidos": len(promovidos), "metricas": res_metricas["resumo"]}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
