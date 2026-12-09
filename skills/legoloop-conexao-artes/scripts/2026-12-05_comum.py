#!/usr/bin/env python3
"""Biblioteca compartilhada determinística do Processo legoloop-conexao-artes."""
from __future__ import annotations

import datetime
import hashlib
import importlib.util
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
    "adornos-3d",
    "svgs",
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
    "03-producao/com-preco/com-preco-cheio",
    "03-producao/com-preco/com-preco-parcelado",
    "03-producao/sem-preco",
    "04-entrega/01-folha-selecao",
    "04-entrega/02-psd",
    "04-entrega/03-storyboard",
    "04-entrega/04-auditoria",
    "04-entrega/05-apresentacao-preview",
    "04-entrega/com-preco/com-preco-cheio/9x16",
    "04-entrega/com-preco/com-preco-cheio/4x5",
    "04-entrega/com-preco/com-preco-cheio/1x1",
    "04-entrega/com-preco/com-preco-parcelado/9x16",
    "04-entrega/com-preco/com-preco-parcelado/4x5",
    "04-entrega/com-preco/com-preco-parcelado/1x1",
    "04-entrega/sem-preco/9x16",
    "04-entrega/sem-preco/4x5",
    "04-entrega/sem-preco/1x1",
    "05-processo/ferramentas",
    "05-processo/memoria",
)


VERSOES_OFICIAIS = (
    "com-preco/com-preco-cheio",
    "com-preco/com-preco-parcelado",
    "sem-preco",
)
_ALIASES_VERSAO = {
    "todas": list(VERSOES_OFICIAIS),
    "all": list(VERSOES_OFICIAIS),
    "com-preco": ["com-preco/com-preco-cheio", "com-preco/com-preco-parcelado"],
    "cheio": ["com-preco/com-preco-cheio"],
    "com-preco-cheio": ["com-preco/com-preco-cheio"],
    "com-preco/com-preco-cheio": ["com-preco/com-preco-cheio"],
    "parcelado": ["com-preco/com-preco-parcelado"],
    "com-preco-parcelado": ["com-preco/com-preco-parcelado"],
    "com-preco/com-preco-parcelado": ["com-preco/com-preco-parcelado"],
    "sem-preco": ["sem-preco"],
    "beneficio": ["sem-preco"],
}

PARADAS_HUMANAS: dict[str, tuple[str, str]] = {
    "n00_entrevista": ("P1", "P1 · Entrada"),
    "n01_briefing": ("P2", "P2 · Briefing"),
    "n02_selecao_ativos": ("P3", "P3 · Ativos"),
    "n03a_anatomia_arte": ("P4", "P4 · Anatomia"),
    "n03_conceito": ("P5", "P5 · Conceito"),
    "n05_refinamento": ("P6", "P6 · Refinamento"),
    "n06_exportacao_entrega": ("P7", "P7 · Entrega"),
}


def versao_slug(versao: str) -> str:
    return str(versao or "").strip("/").split("/")[-1] or "com-preco-cheio"


def versao_rotulo(versao: str) -> str:
    mapa = {
        "com-preco-cheio": "Com preço cheio",
        "com-preco-parcelado": "Com preço parcelado",
        "sem-preco": "Sem preço (benefício)",
        "com-preco": "Com preço",
    }
    return mapa.get(versao_slug(versao), versao)


def eh_versao_com_preco(versao: str) -> bool:
    return "sem-preco" not in str(versao or "").lower()


def eh_versao_parcelada(versao: str) -> bool:
    return versao_slug(versao) == "com-preco-parcelado"


def resolver_versoes_solicitadas(bruto: Any) -> list[str]:
    if not bruto:
        return list(VERSOES_OFICIAIS)
    itens = bruto if isinstance(bruto, (list, tuple)) else [t.strip() for t in str(bruto).split(",") if t.strip()]
    escolhidas: list[str] = []
    for raw in itens:
        chave = str(raw).strip().lower().strip("/")
        for alvo in _ALIASES_VERSAO.get(chave, []):
            if alvo not in escolhidas:
                escolhidas.append(alvo)
    return escolhidas or list(VERSOES_OFICIAIS)


def descobrir_versoes_producao(prod_dir: Path) -> list[str]:
    achadas: list[str] = []
    for v in VERSOES_OFICIAIS:
        vdir = prod_dir / v
        if vdir.is_dir() and any(p.is_dir() for p in vdir.iterdir()):
            achadas.append(v)
    legado = prod_dir / "com-preco"
    if legado.is_dir():
        ignorados = {"com-preco-cheio", "com-preco-parcelado"}
        if any(p.is_dir() and p.name not in ignorados for p in legado.iterdir()):
            achadas.append("com-preco")
    return achadas


def parse_valor_brl(val: Any) -> float | None:
    if isinstance(val, (int, float)) and not isinstance(val, bool):
        return float(val) if float(val) > 0 else None
    s = str(val or "").strip()
    if not s or "%" in s or "PARTIR" in s.upper() or "CONSULTE" in s.upper():
        return None
    import re as _re
    m = _re.search(r"(\d{1,3}(?:\.\d{3})*(?:,\d{1,2})?|\d+(?:[.,]\d{1,2})?)", s)
    if not m:
        return None
    num = m.group(1)
    if "," in num:
        num = num.replace(".", "").replace(",", ".")
    try:
        f = float(num)
        return f if f > 0 else None
    except ValueError:
        return None


def formatar_brl(val: float) -> str:
    s = f"{val:,.2f}".replace(",", "X").replace(".", ",").replace("X", ".")
    return f"R$ {s}"


def tem_parcelamento_explicito(reg: dict[str, Any] | None) -> bool:
    if not isinstance(reg, dict):
        return False
    chaves = ("parcelas", "parcelas_boleto", "parcelas_cartao", "valor_parcela", "condicao_parcelamento", "parcelado")
    for ch in chaves:
        v = reg.get(ch)
        if v is None or v is False:
            continue
        if isinstance(v, str) and not v.strip():
            continue
        if ch in ("parcelas", "parcelas_boleto", "parcelas_cartao"):
            try:
                if int(str(v).lower().replace("x", "").strip()) < 2:
                    continue
            except (ValueError, TypeError):
                pass
        return True
    return False


def calcular_parcelamento(preco_bruto: Any, reg: dict[str, Any] | None = None, ent: dict[str, Any] | None = None) -> dict[str, Any]:
    reg = reg or {}
    if not tem_parcelamento_explicito(reg):
        return {
            "elegivel": False,
            "tem_valor": False,
            "n_parcelas": None,
            "destaque": "",
            "por_label": "",
            "sub_parcela": "",
            "condicao": "",
        }
    val = parse_valor_brl(preco_bruto)
    v_parc_explicit = parse_valor_brl(reg.get("valor_parcela"))
    raw_n = reg.get("parcelas") or reg.get("parcelas_cartao") or reg.get("parcelas_boleto")
    n: int | None = None
    if raw_n is not None and str(raw_n).strip():
        try:
            n_cand = int(str(raw_n).lower().replace("x", "").strip())
            if n_cand >= 2:
                n = n_cand
        except ValueError:
            n = None
    n_bol = reg.get("parcelas_boleto")
    n_car = reg.get("parcelas_cartao")
    if v_parc_explicit is not None and n is not None:
        v_parc = v_parc_explicit
        extra = str(reg.get("condicao_parcelamento") or (f"À VISTA {formatar_brl(val)}" if val else "")).upper()
        return {
            "elegivel": True,
            "tem_valor": True,
            "n_parcelas": n,
            "valor_total": val,
            "valor_parcela": v_parc,
            "destaque": f"{n}x {formatar_brl(v_parc)}",
            "por_label": f"{n}x DE",
            "sub_parcela": extra,
            "condicao": f"{n}x de {formatar_brl(v_parc)}" + (f" ({extra})" if extra else ""),
        }
    if val is None or n is None:
        cond = str(reg.get("condicao_parcelamento") or (f"{n}x" if n else "") or "").strip().upper()
        if not cond:
            return {"elegivel": False, "tem_valor": False, "n_parcelas": None, "destaque": "", "por_label": "", "sub_parcela": "", "condicao": ""}
        return {
            "elegivel": True,
            "tem_valor": False,
            "n_parcelas": n,
            "destaque": cond,
            "por_label": "PARCELAMENTO",
            "sub_parcela": str(preco_bruto or "").upper(),
            "condicao": cond,
        }
    v_parc = round(val / n, 2)
    extra = f"À VISTA {formatar_brl(val)}"
    if n_bol and n_car:
        try:
            vb = round(val / max(2, int(n_bol)), 2)
            vc = round(val / max(2, int(n_car)), 2)
            extra = f"{int(n_bol)}x {formatar_brl(vb)} BOL · {int(n_car)}x {formatar_brl(vc)} CART"
        except (ValueError, TypeError):
            pass
    return {
        "elegivel": True,
        "tem_valor": True,
        "n_parcelas": n,
        "valor_total": val,
        "valor_parcela": v_parc,
        "destaque": f"{n}x {formatar_brl(v_parc)}",
        "por_label": f"ATÉ {n}x DE",
        "sub_parcela": extra,
        "condicao": f"{n}x de {formatar_brl(v_parc)} ({extra})",
    }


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
    _metricas_mod().garantir_documento_metricas(proj, data_iso=data)
    return proj


_METRICAS_CACHE = None


def _metricas_mod():
    global _METRICAS_CACHE
    if _METRICAS_CACHE is None:
        p = Path(__file__).resolve().parent / "2026-12-07_metricas-auditoria.py"
        spec = importlib.util.spec_from_file_location("metricas_auditoria_conexao", p)
        mod = importlib.util.module_from_spec(spec)
        assert spec and spec.loader
        spec.loader.exec_module(mod)
        _METRICAS_CACHE = mod
    return _METRICAS_CACHE


def registrar_erro_etapa(projeto: str | Path, etapa_id: str, mensagem: str, tipo: str = "execucao") -> Path:
    jp, _ = _metricas_mod().registrar_evento_etapa(
        projeto, etapa_id, status="erro", erro=mensagem, tipo_erro=tipo
    )
    return jp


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
    _metricas_mod().registrar_evento_etapa(
        proj,
        etapa_id,
        status=status,
        op_deterministicas=0 if etapa_id == "n00_entrevista" else 1,
        op_probabilisticas=1 if etapa_id == "n00_entrevista" else 0,
        campanha=(campanha or {}).get("nome") or (campanha or {}).get("campanha"),
    )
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


def _normalizar_chave_produto(txt: str) -> str:
    t = str(txt or "").lower().strip()
    t = t.translate(str.maketrans("áàãâäéèêëíìîïóòõôöúùûüçñ", "aaaaaeeeeiiiiooooouuuucn"))
    return "".join(ch if ch.isalnum() else "_" for ch in t).strip("_")


CATALOGO_SUBFAMILIAS: dict[str, list[dict[str, Any]]] = {
    "implantes": [
        {"id": "flex_gold", "nome": "Flex Gold", "patterns": ["01--flex", "familia-flex", "flex-gold", "flex_u", "flex-3-5", "flex-01", "flex-02", "flex-03", "flex-04", "flex-05", "flex-08", "gm-top"], "aliases": ["flex", "flex_gold", "flexgold"]},
        {"id": "flex_gold_cm", "nome": "Flex Gold CM", "patterns": ["familia-flex-cm", "flex-cm"], "aliases": ["flex_gold_cm", "flexgold_cm", "flex_cm", "flex-gold-cm"]},
        {"id": "flex_gold_he", "nome": "Flex Gold HE", "patterns": ["flex-01", "flex-02", "flex-03", "flex-04", "flex-05", "flex-08", "familia-flex_u", "familia-flex.png", "flex_u", "flex-3-5"], "aliases": ["flex_gold_he", "flexgold_he", "flex_he", "flex-gold-he"]},
        {"id": "flash", "nome": "Flash", "patterns": ["02--flash", "flash"], "aliases": ["flash"]},
        {"id": "fast", "nome": "Fast", "patterns": ["00--fast", "fast"], "aliases": ["fast"]},
        {"id": "torq", "nome": "Torq", "patterns": ["03--torq", "torq"], "aliases": ["torq"]},
        {"id": "ptery_np", "nome": "Ptery NP", "patterns": ["04--ptery-np", "ptery"], "aliases": ["ptery", "ptery_np"]},
        {"id": "long", "nome": "Long", "patterns": ["04b--long", "long"], "aliases": ["long"]},
        {"id": "short", "nome": "Short", "patterns": ["05--short", "short"], "aliases": ["short"]},
        {"id": "slim", "nome": "Slim", "patterns": ["06--slim", "slim"], "aliases": ["slim"]},
        {"id": "easy_grip", "nome": "Easy Grip", "patterns": ["07--easy-grip", "easy-grip"], "aliases": ["easy_grip", "easygrip"]},
        {"id": "conect_ar_hi", "nome": "Conect AR / HI", "patterns": ["08--conect-ar-hi", "conect-ar"], "aliases": ["conect_ar", "conect_ar_hi"]},
        {"id": "zigomaticos", "nome": "Zigomáticos", "patterns": ["09--zigomaticos", "zigomatic"], "aliases": ["zigomatico", "zigomaticos"]},
        {"id": "double_he", "nome": "Double HE", "patterns": ["10--double-he", "double-he"], "aliases": ["double_he"]},
        {"id": "expand", "nome": "Expand", "patterns": ["11--expand", "expand"], "aliases": ["expand"]},
    ],
    "componentes": [
        {"id": "ti_base", "nome": "Ti-Base", "patterns": ["ti-base", "tibase"], "aliases": ["ti_base", "tibase"]},
        {"id": "mini_pilar", "nome": "Mini Pilar / Multi-Base", "patterns": ["mini-pilar", "minipilar", "multi-base", "multi_base", "/mu.", "mu_u", "ti-cement-mu"], "aliases": ["mini_pilar", "minipilar", "mu", "multi_base"]},
        {"id": "esteticone", "nome": "Esteticone", "patterns": ["esteticone"], "aliases": ["esteticone"]},
        {"id": "scan_body", "nome": "Scan Body / Scan Reverso", "patterns": ["scan-body", "scan-reverso", "scanbody"], "aliases": ["scan_body", "scan_reverso", "scan"]},
        {"id": "ucla", "nome": "UCLA / Munhão / Pilar", "patterns": ["ucla", "munhao", "pilar"], "aliases": ["ucla", "munhao", "pilar"]},
        {"id": "analogo", "nome": "Análogo", "patterns": ["analogo"], "aliases": ["analogo", "analogos"]},
        {"id": "parafuso", "nome": "Parafuso", "patterns": ["parafuso"], "aliases": ["parafuso"]},
        {"id": "cicatrizador", "nome": "Cicatrizador", "patterns": ["cicatrizador"], "aliases": ["cicatrizador"]},
    ],
    "kits": [
        {"id": "kit_start_flex", "nome": "Kit Start Flex", "patterns": ["02--start-flex", "start-flex", "startflex"], "aliases": ["start_flex", "kit_start_flex"]},
        {"id": "kit_master_flex", "nome": "Kit Master Flex", "patterns": ["01--master-flex", "master-flex", "masterflex"], "aliases": ["master_flex", "kit_master_flex"]},
        {"id": "kit_protetico", "nome": "Kit Protético", "patterns": ["07--protetico", "kit-protetico"], "aliases": ["protetico", "kit_protetico"]},
        {"id": "expertguide", "nome": "ExpertGuide", "patterns": ["03--expertguide", "expertguide"], "aliases": ["expertguide"]},
        {"id": "startguide", "nome": "StartGuide", "patterns": ["04--startguide", "startguide"], "aliases": ["startguide"]},
        {"id": "zigomatico", "nome": "Kit Zigomático", "patterns": ["05--zigomatico", "zigomatic"], "aliases": ["kit_zigomatico"]},
        {"id": "stop_drill", "nome": "Stop Drill", "patterns": ["06--stop-drill", "stop-drill"], "aliases": ["stop_drill"]},
        {"id": "in_lego", "nome": "In Lego", "patterns": ["08--in-lego", "in-lego"], "aliases": ["in_lego"]},
    ],
}


def listar_opcoes_catalogo(cat_sqlite: Path | None = None) -> dict[str, list[dict[str, Any]]]:
    """Lista linhas/subfamílias disponíveis por termo genérico consultando SQLite quando acessível."""
    caminhos: list[str] = []
    db_path = Path(cat_sqlite or CATALOGO_PROD_DEFAULT)
    if db_path.is_file():
        try:
            conn = sqlite3.connect(str(db_path))
            caminhos = [
                str(r[0]).lower().replace("\\", "/")
                for r in conn.execute(
                    "SELECT caminho FROM arquivo WHERE coalesce(transparente,0)=1 AND lower(ext) IN ('png','.png','webp','.webp')"
                ).fetchall()
            ]
            conn.close()
        except sqlite3.Error:
            caminhos = []

    res: dict[str, list[dict[str, Any]]] = {}
    for termo, itens in CATALOGO_SUBFAMILIAS.items():
        lista: list[dict[str, Any]] = []
        for it in itens:
            qtd = sum(1 for c in caminhos if any(p in c for p in it["patterns"])) if caminhos else 0
            lista.append({"id": it["id"], "nome": it["nome"], "patterns": list(it["patterns"]), "qtd_catalogo": qtd})
        res[termo] = lista
    return res


def _resolver_ids_subfamilia(termo: str, escolha: Any) -> list[str]:
    itens = CATALOGO_SUBFAMILIAS.get(termo, [])
    todos_ids = [it["id"] for it in itens]
    if escolha is None:
        return []
    if isinstance(escolha, str):
        norm = _normalizar_chave_produto(escolha)
        if norm in ("todos", "todas", "all", "*"):
            return todos_ids
        valores = [x.strip() for x in escolha.replace(";", ",").split(",") if x.strip()]
    elif isinstance(escolha, list):
        valores = [str(x).strip() for x in escolha if str(x).strip()]
    elif isinstance(escolha, dict):
        if escolha.get("modo") in ("todos", "todas"):
            return todos_ids
        valores = [str(x).strip() for x in (escolha.get("linhas") or escolha.get("itens") or []) if str(x).strip()]
    else:
        valores = []

    resolvidos: list[str] = []
    for val in valores:
        nv = _normalizar_chave_produto(val)
        if nv in ("todos", "todas", "all", "*"):
            return todos_ids
        for it in itens:
            candidatos_nv = {_normalizar_chave_produto(it["id"]), _normalizar_chave_produto(it["nome"])}
            candidatos_nv.update(_normalizar_chave_produto(a) for a in it["aliases"])
            if nv in candidatos_nv or any(nv == a for a in candidatos_nv):
                if it["id"] not in resolvidos:
                    resolvidos.append(it["id"])
    return resolvidos


def _patterns_por_subfamilias(termo: str, ids: list[str]) -> list[str]:
    catalogo = CATALOGO_SUBFAMILIAS.get(termo, [])
    if catalogo and len(set(ids)) >= len(catalogo):
        return ["*"]
    mapa = {it["id"]: it["patterns"] for it in catalogo}
    pats: list[str] = []
    for i in ids:
        for p in mapa.get(i, []):
            if p not in pats:
                pats.append(p)
    return pats


def _classificar_item_especifico_ou_vago(item_txt: str) -> tuple[list[dict[str, Any]], list[str]]:
    """Retorna (itens_especificos, termos_genericos_vagos) encontrados no rótulo de um item de oferta."""
    n = _normalizar_chave_produto(item_txt)
    especificos: list[dict[str, Any]] = []
    genericos: list[str] = []

    for it_kit in CATALOGO_SUBFAMILIAS["kits"]:
        if it_kit["id"] in n or any(a in n for a in it_kit["aliases"]) or (
            it_kit["id"] == "kit_protetico" and "protetico" in n
        ):
            especificos.append({"familia": "kits", "id": it_kit["id"], "nome": it_kit["nome"], "patterns": list(it_kit["patterns"])})

    conj_pats = {
        "he": ["01--flex", "familia-flex", "he-rd", "flexgold-herd", "hex-externo"],
        "fit": ["01--flex", "familia-flex", "fit-01", "flexgold-fit"],
        "gmf": ["01--flex", "familia-flex", "flexgold-gmf", "familia-implantes-gmf"],
        "np": ["01--flex", "familia-flex", "flexgold-np", "morse-index-np", "conjunto-np"],
    }
    for conj, pats in conj_pats.items():
        if f"conjunto_{conj}" in n:
            especificos.append({"familia": f"conjunto_{conj}", "id": f"conjunto_{conj}", "nome": f"Conjunto {conj.upper()}", "patterns": pats})

    for imp in CATALOGO_SUBFAMILIAS["implantes"]:
        if imp["id"] in n or any(f"_{a}" in f"_{n}_" or a == n for a in imp["aliases"]):
            if "implante" in n or len(imp["id"]) >= 4:
                especificos.append({"familia": "implantes", "id": imp["id"], "nome": imp["nome"], "patterns": list(imp["patterns"])})

    for comp in CATALOGO_SUBFAMILIAS["componentes"]:
        if comp["id"] in n or any(a in n for a in comp["aliases"]):
            especificos.append({"familia": "componentes", "id": comp["id"], "nome": comp["nome"], "patterns": list(comp["patterns"])})

    if "implante" in n and not any(e["familia"] == "implantes" or e["familia"].startswith("conjunto_") for e in especificos):
        genericos.append("implantes")
    if ("componente" in n or "comp" == n) and not any(e["familia"] == "componentes" or e["familia"].startswith("conjunto_") for e in especificos):
        genericos.append("componentes")
    if "kit" in n and not any(e["familia"] == "kits" for e in especificos):
        genericos.append("kits")

    return especificos, genericos


def auditar_especificacao_ofertas(
    promocionais: list[dict[str, Any]],
    especificacao_cfg: dict[str, Any] | None = None,
    cat_sqlite: Path | None = None,
) -> dict[str, Any]:
    """Audita ofertas por especificidade e resolve whitelist positiva por termo (lote) ou por oferta."""
    cfg = especificacao_cfg or {}
    por_termo = cfg.get("por_termo") or {}
    por_oferta = cfg.get("por_oferta") or {}
    opcoes_cat = listar_opcoes_catalogo(cat_sqlite)

    ofertas_detalhe: dict[str, dict[str, Any]] = {}
    grupos_genericos: dict[str, list[str]] = {}
    pendentes_ids: list[str] = []
    whitelist_global: dict[str, list[str]] = {}

    for idx, of in enumerate(promocionais or [], 1):
        oid = str(of.get("id") or f"oferta_{idx:02d}")
        titulo = str(of.get("titulo") or of.get("titulo_oferta") or oid)
        rotulos = [str(it.get("item") if isinstance(it, dict) else it) for it in (of.get("itens") or []) + (of.get("faixas") or [])]
        if not rotulos:
            rotulos = [titulo]

        especs: list[dict[str, Any]] = []
        vagos: list[str] = []
        for rot in rotulos:
            es, vs = _classificar_item_especifico_ou_vago(rot)
            for e in es:
                if e["id"] not in {x["id"] for x in especs}:
                    especs.append(e)
            for v in vs:
                if v not in vagos:
                    vagos.append(v)

        of_override = por_oferta.get(oid) if isinstance(por_oferta.get(oid), dict) else {}
        resolvidos_oferta: dict[str, list[str]] = {}
        termos_pend_oferta: list[str] = []

        for termo in vagos:
            grupos_genericos.setdefault(termo, []).append(oid)
            raw_esc = of_override.get(termo) if termo in of_override else por_termo.get(termo)
            ids_res = _resolver_ids_subfamilia(termo, raw_esc)
            if ids_res:
                resolvidos_oferta[termo] = ids_res
            else:
                termos_pend_oferta.append(termo)

        wl_oferta: dict[str, list[str]] = {}
        for e in especs:
            fam_wl = "conjuntos" if e["familia"].startswith("conjunto_") else e["familia"]
            wl_oferta.setdefault(fam_wl, [])
            for pat in e["patterns"]:
                if pat not in wl_oferta[fam_wl]:
                    wl_oferta[fam_wl].append(pat)
        for termo, ids_res in resolvidos_oferta.items():
            pats = _patterns_por_subfamilias(termo, ids_res)
            wl_oferta.setdefault(termo, [])
            for pat in pats:
                if pat not in wl_oferta[termo]:
                    wl_oferta[termo].append(pat)

        for fam_k, pats in wl_oferta.items():
            whitelist_global.setdefault(fam_k, [])
            for p in pats:
                if p not in whitelist_global[fam_k]:
                    whitelist_global[fam_k].append(p)

        pend_bool = len(termos_pend_oferta) > 0
        if pend_bool:
            pendentes_ids.append(oid)

        ofertas_detalhe[oid] = {
            "id": oid,
            "titulo": titulo,
            "especificos": [e["nome"] for e in especs],
            "genericos": vagos,
            "especificacoes_resolvidas": resolvidos_oferta,
            "termos_pendentes": termos_pend_oferta,
            "pendente": pend_bool,
            "whitelist_patterns": wl_oferta,
        }

    resumo_gen = [
        {
            "termo": termo,
            "qtd_ofertas": len(oids),
            "ofertas_ids": oids,
            "opcoes_catalogo": opcoes_cat.get(termo, []),
        }
        for termo, oids in grupos_genericos.items()
    ]

    return {
        "esquema": "legoloop-conexao-artes/especificacao-ofertas/v1",
        "total_ofertas": len(promocionais or []),
        "total_ofertas_com_genericos": len({oid for oids in grupos_genericos.values() for oid in oids}),
        "completa": len(pendentes_ids) == 0,
        "ofertas_pendentes": pendentes_ids,
        "modo_interativo": "por_termo_em_lote_ou_por_oferta",
        "resumo_genericos": resumo_gen,
        "whitelist_campanha_patterns": whitelist_global,
        "ofertas": ofertas_detalhe,
    }
