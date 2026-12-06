#!/usr/bin/env python3
"""Biblioteca compartilhada determinística do Processo legoloop-conexao-artes."""
from __future__ import annotations

import datetime
import hashlib
import json
import os
import platform
import shutil
import sqlite3
import subprocess
import sys
import tempfile
from pathlib import Path
from typing import Any

from PIL import Image, ImageFont

Image.MAX_IMAGE_PIXELS = None

RAIZ_BIB_DEFAULT = r"F:\02--imagens-de-produtos\00--biblioteca-design"
CATALOGO_PROD_DEFAULT = r"F:\02--imagens-de-produtos\00--catalogo\2026-12-04_catalogo-produtos.sqlite"
CATEGORIAS_BIB = (
    "cards",
    "botoes",
    "titulos",
    "fundos",
    "luz-sombra",
    "composicoes",
    "fontes",
    "tabelas",
)

FILL_FILETE_DOURADO = {
    "gradient": {
        "stops": [[0, "#A8873A"], [0.4, "#E8D48B"], [0.7, "#A8873A"], [1, "#C9A655"]],
        "angle": 0,
        "style": "linear",
    }
}

SCAFFOLD_PASTAS = (
    "00-briefing/dados",
    "00-briefing/referencias",
    "00-briefing/textos",
    "01-selecao-ativos/produtos",
    "01-selecao-ativos/elementos",
    "02-conceito",
    "03-producao/com-preco",
    "03-producao/sem-preco",
    "04-entrega/01-folha-selecao",
    "04-entrega/02-psd",
    "04-entrega/03-storyboard",
    "04-entrega/04-auditoria",
    "04-entrega/05-apresentacao-preview",
    "04-entrega/com-preco/9x16",
    "04-entrega/com-preco/4x5",
    "04-entrega/com-preco/1x1",
    "04-entrega/sem-preco/9x16",
    "04-entrega/sem-preco/4x5",
    "04-entrega/sem-preco/1x1",
    "05-processo/ferramentas",
    "05-processo/memoria",
)


def repo_root() -> Path:
    return Path(__file__).resolve().parents[3]


def skill_dir() -> Path:
    return Path(__file__).resolve().parents[1]


def achar_cli() -> str:
    if os.environ.get("PHOTOCRAFT_CLI"):
        return os.environ["PHOTOCRAFT_CLI"]
    encontrado = shutil.which("photocraft-cli") or shutil.which("photocraft-cli.exe")
    if encontrado:
        return encontrado
    win = r"C:\Program Files\ArtCraft\PhotoCraft\photocraft-cli.exe"
    if os.path.exists(win):
        return win
    return os.path.expanduser("~/pc/x/photocraft-0.23.1-linux-x86_64/bin/photocraft-cli")


def achar_fontes() -> Path:
    candidatos = [
        os.environ.get("ESTEIRA_FONTES"),
        r"F:\03--campanhas-e-design\00--skill-esteira-artes\fontes",
        os.path.join(RAIZ_BIB_DEFAULT, "fontes"),
        os.path.expanduser(r"~\AppData\Local\Microsoft\Windows\Fonts"),
        os.path.expanduser("~/.fonts"),
    ]
    for c in candidatos:
        if c and os.path.isdir(c):
            return Path(c)
    return Path.home() / ".fonts"


def preflight_fontes() -> dict[str, Any]:
    """Garante disponibilidade das fontes Roboto e JetBrains Mono no host."""
    src_dir = achar_fontes()
    sis_win = Path(os.environ.get("LOCALAPPDATA", "")) / "Microsoft" / "Windows" / "Fonts"
    sis_win_sys = Path(r"C:\Windows\Fonts")
    sis_lin = Path.home() / ".fonts"
    alvo_dir = sis_win if platform.system() == "Windows" else sis_lin
    alvo_dir.mkdir(parents=True, exist_ok=True)

    essenciais = ["Roboto[wdth,wght].ttf", "JetBrainsMono[wght].ttf"]
    estaticas = ["Roboto-Light.ttf", "Roboto-Bold.ttf", "Roboto-Black.ttf", "Roboto-Regular.ttf"]
    encontradas = {}
    instaladas = []
    ausentes = []

    for nome in essenciais + estaticas:
        loc = None
        for d in (src_dir, alvo_dir, sis_win_sys):
            p = d / nome
            if p.is_file():
                loc = p
                break
        if loc is None:
            if nome in essenciais:
                ausentes.append(nome)
            continue
        encontradas[nome] = str(loc)
        dest = alvo_dir / nome
        if not dest.exists() and loc != dest:
            try:
                shutil.copy2(loc, dest)
                instaladas.append(nome)
            except OSError:
                pass
    return {
        "fonte_dir": str(src_dir),
        "destino_sistema": str(alvo_dir),
        "encontradas": encontradas,
        "instaladas_agora": instaladas,
        "ausentes_obrigatorias": ausentes,
        "ok": len(ausentes) == 0,
    }


def _fonte_path(fam: str = "r") -> str:
    fdir = achar_fontes()
    arq = "Roboto[wdth,wght].ttf" if fam == "r" else "JetBrainsMono[wght].ttf"
    p = fdir / arq
    if p.is_file():
        return str(p)
    fallback = Path(os.environ.get("LOCALAPPDATA", "")) / "Microsoft" / "Windows" / "Fonts" / "Roboto-Regular.ttf"
    if fallback.is_file():
        return str(fallback)
    return r"C:\Windows\Fonts\Roboto-Regular.ttf"


def largura_texto(txt: str, size: float, peso: int = 400, fam: str = "r", track: float = 0) -> float:
    f = ImageFont.truetype(_fonte_path(fam), size)
    try:
        f.set_variation_by_axes([peso, 100] if fam == "r" else [peso])
    except Exception:
        pass
    return float(f.getlength(txt) + track / 1000.0 * size * len(txt))


def sha256_arquivo(path: str | Path) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(65536), b""):
            h.update(chunk)
    return h.hexdigest()


def sha256_pixels(path: str | Path) -> str:
    with Image.open(path) as im:
        return hashlib.sha256(im.convert("RGBA").tobytes()).hexdigest()


def garantir_scaffold(projeto: str | Path, data_iso: str | None = None) -> Path:
    proj = Path(projeto).resolve()
    for rel in SCAFFOLD_PASTAS:
        (proj / rel).mkdir(parents=True, exist_ok=True)
    data = data_iso or datetime.date.today().isoformat()
    mem_proc = sorted(proj.glob("*_memoria-execucao.json"))
    if not mem_proc:
        modelo_p = skill_dir() / "modelos" / "memoria-execucao.json"
        if modelo_p.is_file():
            raw = modelo_p.read_text(encoding="utf-8")
            raw = raw.replace("__PROJETO__", proj.name).replace("__DATA__", data)
            (proj / f"{data}_memoria-execucao.json").write_text(raw, encoding="utf-8")
    return proj


def atualizar_memoria(
    projeto: str | Path,
    etapa_id: str,
    status: str,
    proximo_passo: str,
    artefatos: dict[str, Any] | None = None,
    decisao: str | None = None,
    campanha: dict[str, Any] | None = None,
) -> Path:
    proj = Path(projeto).resolve()
    agora = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    hoje = datetime.date.today().isoformat()
    arqs = sorted(proj.glob("*_memoria-execucao.json"))
    mem_path = arqs[-1] if arqs else (proj / f"{hoje}_memoria-execucao.json")
    if mem_path.is_file():
        mem = json.loads(mem_path.read_text(encoding="utf-8"))
    else:
        mem = {
            "esquema": "legoloop-conexao-artes/memoria/v2",
            "projeto": proj.name,
            "campanha": {},
            "iniciado_em": hoje,
            "etapas": [],
            "decisoes": [],
            "recursos": {},
        }
    mem["atualizado_em"] = hoje
    mem["etapa_atual"] = etapa_id
    mem["proximo_passo"] = proximo_passo
    if campanha:
        mem.setdefault("campanha", {}).update(campanha)
    if artefatos:
        mem.setdefault("recursos", {}).update(artefatos)
    if decisao:
        mem.setdefault("decisoes", []).append({"em": agora, "etapa": etapa_id, "decisao": decisao})
    etapas = mem.setdefault("etapas", [])
    encontrada = False
    for e in etapas:
        if e.get("id") == etapa_id:
            e["status"] = status
            e["atualizado_em"] = agora
            encontrada = True
            break
    if not encontrada:
        etapas.append({"id": etapa_id, "status": status, "atualizado_em": agora})
    mem_path.write_text(json.dumps(mem, ensure_ascii=False, indent=2), encoding="utf-8")

    # Espelho global no diretório do Processo LegoLoop
    proc_mem = repo_root() / "processos" / "legoloop-conexao-artes" / "memoria_execucao.json"
    if proc_mem.parent.is_dir():
        gmem = (
            json.loads(proc_mem.read_text(encoding="utf-8"))
            if proc_mem.is_file()
            else {"schema_version": "memoria_execucao.v1", "processo": "legoloop-conexao-artes", "sessoes": {}}
        )
        gmem.setdefault("sessoes", {})[str(proj)] = {
            "projeto": proj.name,
            "etapa_atual": etapa_id,
            "status": status,
            "proximo_passo": proximo_passo,
            "atualizado_em": agora,
        }
        gmem["atualizado_em"] = agora
        proc_mem.write_text(json.dumps(gmem, ensure_ascii=False, indent=2), encoding="utf-8")
    return mem_path


def rodar_leia_me(projeto: str | Path, data_iso: str | None = None) -> None:
    script = Path(__file__).resolve().parent / "2026-12-04_gerar-leia-me.py"
    if not script.is_file():
        return
    data = data_iso or datetime.date.today().isoformat()
    subprocess.run([sys.executable, str(script), str(projeto), data], capture_output=True)


def biblioteca_dir(raiz_bib: str | Path | None = None) -> Path:
    if raiz_bib:
        p = Path(raiz_bib)
    elif os.environ.get("ESTEIRA_BIBLIOTECA_DESIGN"):
        p = Path(os.environ["ESTEIRA_BIBLIOTECA_DESIGN"])
    elif os.path.isdir(r"F:\02--imagens-de-produtos"):
        p = Path(RAIZ_BIB_DEFAULT)
    else:
        p = Path.home() / ".legoloop" / "biblioteca-design"
    p.mkdir(parents=True, exist_ok=True)
    for cat in CATEGORIAS_BIB:
        (p / cat).mkdir(parents=True, exist_ok=True)
    return p


def inicializar_biblioteca_fts5(raiz_bib: str | Path | None = None) -> Path:
    """Cria ou atualiza o índice SQLite FTS5 + SHA-256 da biblioteca de design."""
    base = biblioteca_dir(raiz_bib)
    db_dest = base / "biblioteca-design.sqlite"
    tmp_dir = Path(tempfile.mkdtemp())
    tmp_db = tmp_dir / "biblioteca-design.sqlite"
    if db_dest.is_file():
        shutil.copy2(db_dest, tmp_db)

    conn = sqlite3.connect(str(tmp_db))
    conn.executescript(
        """
        CREATE TABLE IF NOT EXISTS componentes (
            id TEXT PRIMARY KEY,
            categoria TEXT NOT NULL,
            nome TEXT NOT NULL,
            caminho_rel TEXT NOT NULL,
            sha256 TEXT NOT NULL,
            campanha_origem TEXT,
            aprovado_em TEXT,
            metadados_json TEXT
        );
        CREATE VIRTUAL TABLE IF NOT EXISTS componentes_fts USING fts5(
            id, categoria, nome, caminho_rel, texto,
            tokenize='unicode61 remove_diacritics 2'
        );
        """
    )
    conn.commit()
    conn.close()
    shutil.copy2(tmp_db, db_dest)
    return db_dest


def promover_componente_fts5(
    categoria: str,
    nome: str,
    arquivo_origem: str | Path,
    campanha_origem: str,
    descricao: str = "",
    metadados: dict[str, Any] | None = None,
    raiz_bib: str | Path | None = None,
) -> dict[str, Any]:
    if categoria not in CATEGORIAS_BIB:
        raise ValueError(f"Categoria inválida: {categoria}")
    base = biblioteca_dir(raiz_bib)
    db_dest = inicializar_biblioteca_fts5(base)
    src = Path(arquivo_origem)
    digest = sha256_arquivo(src)
    dest = base / categoria / src.name
    if src.resolve() != dest.resolve():
        shutil.copy2(src, dest)
    rel = str(dest.relative_to(base)).replace("\\", "/")
    cid = f"{categoria}:{digest[:12]}"
    hoje = datetime.date.today().isoformat()
    meta_str = json.dumps(metadados or {}, ensure_ascii=False)

    tmp_db = Path(tempfile.mkdtemp()) / "bib.sqlite"
    shutil.copy2(db_dest, tmp_db)
    conn = sqlite3.connect(str(tmp_db))
    conn.execute(
        "INSERT OR REPLACE INTO componentes VALUES (?,?,?,?,?,?,?,?)",
        (cid, categoria, nome, rel, digest, campanha_origem, hoje, meta_str),
    )
    conn.execute("DELETE FROM componentes_fts WHERE id = ?", (cid,))
    conn.execute(
        "INSERT INTO componentes_fts VALUES (?,?,?,?,?)",
        (cid, categoria, nome, rel, f"{nome} {categoria} {campanha_origem} {descricao} {meta_str}"),
    )
    conn.commit()
    conn.close()
    shutil.copy2(tmp_db, db_dest)
    return {"id": cid, "categoria": categoria, "caminho": str(dest), "sha256": digest}


def buscar_biblioteca_fts5(termo: str, limite: int = 20, raiz_bib: str | Path | None = None) -> list[dict[str, Any]]:
    db_dest = inicializar_biblioteca_fts5(raiz_bib)
    tmp_db = Path(tempfile.mkdtemp()) / "bib_q.sqlite"
    shutil.copy2(db_dest, tmp_db)
    conn = sqlite3.connect(str(tmp_db))
    rows = conn.execute(
        """
        SELECT c.id, c.categoria, c.nome, c.caminho_rel, c.sha256, c.campanha_origem, c.metadados_json
        FROM componentes_fts f
        JOIN componentes c ON c.id = f.id
        WHERE componentes_fts MATCH ?
        LIMIT ?
        """,
        (termo, limite),
    ).fetchall()
    conn.close()
    return [
        {
            "id": r[0],
            "categoria": r[1],
            "nome": r[2],
            "caminho_rel": r[3],
            "sha256": r[4],
            "campanha_origem": r[5],
            "metadados": json.loads(r[6] or "{}"),
        }
        for r in rows
    ]


def deslocar_params_artboard(cmd: str, params: dict[str, Any], dx: int) -> dict[str, Any]:
    """Desloca coordenadas horizontais para montar múltiplas pranchetas no mesmo PSD."""
    if dx == 0:
        return dict(params)
    p = dict(params)
    if "x" in p and isinstance(p["x"], (int, float)):
        p["x"] = p["x"] + dx
    if "center" in p and isinstance(p["center"], list) and len(p["center"]) >= 2:
        p["center"] = [p["center"][0] + dx, p["center"][1]]
    if "rect" in p and isinstance(p["rect"], list) and len(p["rect"]) >= 4:
        p["rect"] = [p["rect"][0] + dx, p["rect"][1], p["rect"][2], p["rect"][3]]
    if "from" in p and isinstance(p["from"], list) and len(p["from"]) >= 2:
        p["from"] = [p["from"][0] + dx, p["from"][1]]
    if "to" in p and isinstance(p["to"], list) and len(p["to"]) >= 2:
        p["to"] = [p["to"][0] + dx, p["to"][1]]
    return p


def resolver_data_projeto(proj: Path) -> str:
    mems = sorted(proj.glob("*_memoria-execucao.json"))
    if mems:
        prefix = mems[-1].name[:10]
        if len(prefix) == 10 and prefix[4] == "-" and prefix[7] == "-":
            return prefix
    return datetime.date.today().isoformat()
