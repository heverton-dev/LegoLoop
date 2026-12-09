#!/usr/bin/env python3
"""Etapa n02_selecao_ativos (antes do Conceito): consulta catálogo FTS5 + biblioteca de design,
monta folha visual com sugestão técnica e persiste folha aprovada P3 · Ativos (borda/tag verde + P&B nos demais).
Uso: uv run python 2026-12-05_gerar-folha-ativos.py <pasta-do-projeto>
"""
from __future__ import annotations

import hashlib
import importlib.util
import json
import math
import sqlite3
import sys
from pathlib import Path
from typing import Any

from PIL import Image, ImageChops, ImageDraw, ImageFont, ImageOps

SCRIPT_DIR = Path(__file__).resolve().parent

_PREFIXOS_EXCLUIDOS = (
    "mapa-",
    "mapa_",
    "diagrama",
    "protocolo-",
    "marcacoes-",
    "codigos-",
    "instrumentais-",
    "instrumentais_",
    "qr_",
    "img-logo",
    "silhueta-",
)
_TRECHOS_DESMEMBRAMENTO_INTERNO = (
    "kit-start-desmenbrado",
    "fresa-",
    "pino-de-",
    "extensor-",
    "chave-instalacao",
    "chave-drive",
    "chave-finalizacao",
    "adaptador-chave",
    "chave-de-torque",
    "chave-fast",
)


def _carregar_modulo(nome_arquivo: str, mod_nome: str):
    spec = importlib.util.spec_from_file_location(mod_nome, SCRIPT_DIR / nome_arquivo)
    mod = importlib.util.module_from_spec(spec)
    assert spec and spec.loader
    spec.loader.exec_module(mod)
    return mod


C = _carregar_modulo("2026-12-05_comum.py", "comum_esteira")
DESM = _carregar_modulo("2026-12-05_desmembrar-ativos.py", "desmembrar_ativos")


def _carregar_especificacao_briefing(proj: Path) -> dict[str, Any] | None:
    espec_p = proj / "00-briefing" / "especificacao-ofertas.json"
    if espec_p.is_file():
        return json.loads(espec_p.read_text(encoding="utf-8"))
    brief_p = proj / "00-briefing" / "briefing.json"
    if brief_p.is_file():
        return json.loads(brief_p.read_text(encoding="utf-8")).get("especificacao_ofertas")
    return None


def _casa_whitelist(rel_path: str, nome: str, patterns: list[str] | None) -> bool:
    if not patterns or "*" in patterns:
        return True
    alvo = f"{rel_path} {nome}".lower().replace("\\", "/")
    return any(p.lower() in alvo for p in patterns)


def _extrair_necessidades_briefing(proj: Path) -> tuple[list[str], bool]:
    copy_p = proj / "00-briefing" / "copy-aprovada.json"
    brief_p = proj / "00-briefing" / "briefing.json"
    pecas: dict[str, Any] = {}
    if copy_p.is_file():
        pecas = json.loads(copy_p.read_text(encoding="utf-8")).get("pecas") or {}
    elif brief_p.is_file():
        for i, of in enumerate(json.loads(brief_p.read_text(encoding="utf-8")).get("ofertas") or [], 1):
            pecas[str(of.get("id") or f"oferta_{i:02d}")] = of

    if not pecas:
        return ["kit_start_flex", "kit_master_flex", "kit_protetico", "implantes", "componentes"], True

    fams_ordenadas: list[str] = []
    tem_comp_multi = False
    for pid, pdata in pecas.items():
        if not isinstance(pdata, dict):
            continue
        fams = _familias_da_peca(pid, pdata)
        if pid == "00_capa" or len(fams) >= 2:
            tem_comp_multi = True
        for f in fams:
            if f not in fams_ordenadas:
                fams_ordenadas.append(f)

    ordem_preferida = ["kit_start_flex", "kit_master_flex", "kit_protetico", "implantes", "componentes"]
    ordenadas = [f for f in ordem_preferida if f in fams_ordenadas]
    ordenadas.extend(f for f in fams_ordenadas if f not in ordenadas)
    return ordenadas or ordem_preferida, tem_comp_multi


def _ativo_catalogo_valido(rel_path: str, nome: str, w: int, h: int, ext: str) -> bool:
    if ext.lower().lstrip(".") not in ("png", "webp"):
        return False
    low = f"{rel_path} {nome}".lower().replace("\\", "/")
    nome_l = nome.lower()
    if any(nome_l.startswith(px) or f"/{px}" in low for px in _PREFIXOS_EXCLUIDOS):
        return False
    if any(t in low for t in _TRECHOS_DESMEMBRAMENTO_INTERNO):
        return False
    if min(w or 0, h or 0) < 160:
        return False
    return True


def _prioridade_caminho(rel_path: str) -> tuple[int, int, int, str]:
    low = rel_path.lower().replace("\\", "/")
    espelho = 1 if ("a--drive-" in low or "a--materiais-tecnicos-" in low) else 0
    nao_conexao = 1 if "00--produtos-conexao" not in low else 0
    frontal = 0 if "frontal" in low else 1
    return (espelho, nao_conexao, frontal, low)


def _assinatura_visual(arq: Path) -> tuple[int, list[tuple[int, int, int]]]:
    with Image.open(arq) as im:
        rgba = im.convert("RGBA")
        bb = rgba.getbbox()
        if bb:
            rgba = rgba.crop(bb)
        thumb_rgba = rgba.copy()
        thumb_rgba.thumbnail((60, 60), Image.Resampling.LANCZOS)
        canvas = Image.new("RGBA", (64, 64), (255, 255, 255, 255))
        canvas.alpha_composite(thumb_rgba, ((64 - thumb_rgba.width) // 2, (64 - thumb_rgba.height) // 2))
        rgb = canvas.convert("RGB")

        gray = rgb.convert("L").resize((9, 8), Image.Resampling.LANCZOS)
        gpx = list(gray.get_flattened_data() if hasattr(gray, "get_flattened_data") else gray.getdata())
        dhash = 0
        for r in range(8):
            for col in range(8):
                dhash = (dhash << 1) | (1 if gpx[r * 9 + col] > gpx[r * 9 + col + 1] else 0)
        rpx = list(rgb.get_flattened_data() if hasattr(rgb, "get_flattened_data") else rgb.getdata())
        return dhash, rpx


def _rmse_thumbs(px_a: list[tuple[int, int, int]], px_b: list[tuple[int, int, int]]) -> float:
    sq = sum((ra - rb) ** 2 + (ga - gb) ** 2 + (ba - bb) ** 2 for (ra, ga, ba), (rb, gb, bb) in zip(px_a, px_b))
    return math.sqrt(sq / (max(1, len(px_a)) * 3))


def _garantir_unitarios_necessarios(
    proj: Path,
    conn: sqlite3.Connection,
    raiz_acervo: Path,
    cat_sqlite: Path,
    familias_req: list[str],
    whitelist_fam: dict[str, list[str]] | None = None,
) -> None:
    if not any(f in ("implantes", "componentes") for f in familias_req):
        return
    wl = whitelist_fam or {}
    queries: list[tuple[str, str]] = []
    if "implantes" in familias_req:
        queries.append(("implantes", "lower(caminho) LIKE '%01-implantes%'"))
    if "componentes" in familias_req:
        queries.append(("componentes", "lower(caminho) LIKE '%02-componentes%'"))
    if not queries:
        return

    dest_proj = proj / "01-selecao-ativos" / "unitarios"
    dest_acervo = raiz_acervo / "classificadas" / "00--produtos-conexao" / "00--unitarios-desmembrados"
    for fam, cond_sql in queries:
        pats = wl.get(fam) or []
        rows = conn.execute(
            "SELECT caminho, coalesce(largura,0), coalesce(altura,0), coalesce(ext,'') FROM arquivo "
            f"WHERE coalesce(transparente,0)=1 AND lower(ext) IN ('png','.png','webp','.webp') AND ({cond_sql}) "
            "AND lower(caminho) NOT LIKE '%00--unitarios-desmembrados%' AND lower(caminho) NOT LIKE '%a--drive-%' AND lower(caminho) NOT LIKE '%a--materiais-%'"
        ).fetchall()
        for rel, w, h, ext in rows:
            src = raiz_acervo / rel
            if not src.is_file():
                continue
            if not _ativo_catalogo_valido(rel, src.stem, w, h, ext):
                continue
            if pats and not _casa_whitelist(rel, src.stem, pats):
                continue
            slug = src.stem.lower()
            ja_desm = conn.execute(
                "SELECT 1 FROM arquivo WHERE lower(caminho) LIKE ? LIMIT 1",
                (f"%00--unitarios-desmembrados/{slug}/{slug}_u%",),
            ).fetchone()
            if ja_desm:
                continue
            try:
                insp = DESM.inspecionar_ativo_unitario(src)
                if insp["composto"] and insp["borda_opaca"] <= 0.15:
                    DESM.desmembrar_e_persistir(src, dest_proj, dest_acervo, catalogo_sqlite=cat_sqlite)
            except Exception:
                pass


def _consultar_candidatos_familia(
    conn: sqlite3.Connection,
    fam: str,
    whitelist_patterns: list[str] | None = None,
) -> list[tuple[str, int, int, int, str, str]]:
    like_map = {
        "kit_start_flex": ["%start%flex%", "%startflex%"],
        "kit_master_flex": ["%master%flex%", "%masterflex%"],
        "kit_protetico": ["%07--protetico%", "%kit-protetico%"],
        "implantes": ["%01-implantes%", "%unitarios-desmembrados/%"],
        "componentes": ["%02-componentes%", "%unitarios-desmembrados/%"],
    }
    patterns = like_map.get(fam, [f"%{fam.replace('_', '%')}%"])
    cond = " OR ".join("lower(caminho) LIKE ?" for _ in patterns)
    sql = (
        "SELECT caminho, coalesce(largura,0), coalesce(altura,0), coalesce(recortado,0), coalesce(ext,''), coalesce(sha256,'') "
        f"FROM arquivo WHERE coalesce(transparente,0)=1 AND ({cond})"
    )
    rows = conn.execute(sql, tuple(patterns)).fetchall()
    if not whitelist_patterns:
        return rows
    return [r for r in rows if _casa_whitelist(r[0], Path(r[0]).stem, whitelist_patterns)]


def _eh_duplicata_visual(
    dhash: int,
    thumb: list[tuple[int, int, int]],
    tronco: str,
    sigs: list[tuple[int, list[tuple[int, int, int]], str]],
    limiar_rmse: float,
) -> bool:
    for dh0, th0, tr0 in sigs:
        rmse = _rmse_thumbs(thumb, th0)
        if rmse <= limiar_rmse:
            return True
        if tr0 == tronco and rmse <= limiar_rmse * 1.05 and (dhash ^ dh0).bit_count() <= 6:
            return True
    return False


def _intercalar_por_tronco(itens: list[dict[str, Any]]) -> list[dict[str, Any]]:
    grupos: dict[str, list[dict[str, Any]]] = {}
    for d in itens:
        tronco = Path(d["rel"]).parent.name.lower()
        grupos.setdefault(tronco, []).append(d)
    chaves = sorted(
        grupos.keys(),
        key=lambda k: (0 if "flex-01" in k or "he" in k else (1 if "flex-cm" in k else 2), k),
    )
    out: list[dict[str, Any]] = []
    idx = 0
    while True:
        adicionou = False
        for k in chaves:
            lst = grupos[k]
            if idx < len(lst):
                out.append(lst[idx])
                adicionou = True
        if not adicionou:
            break
        idx += 1
    return out


def _deduplicar_registros_catalogo(
    rows: list[tuple[str, int, int, int, str, str]],
    raiz_acervo: Path,
    limiar_rmse: float,
    fam: str = "",
    whitelist_patterns: list[str] | None = None,
) -> list[dict[str, Any]]:
    ordenados = sorted(rows, key=lambda r: (_prioridade_caminho(r[0])[:3], -(r[1] * r[2]), _prioridade_caminho(r[0])[3]))
    shas_vistos: set[str] = set()
    sigs_aceitas: list[tuple[int, list[tuple[int, int, int]], str]] = []
    unicos: list[dict[str, Any]] = []
    eh_kit = fam.startswith("kit_")

    for caminho, w, h, rec, ext, sha_db in ordenados:
        arq_abs = raiz_acervo / caminho
        if not arq_abs.is_file():
            continue
        if not _ativo_catalogo_valido(caminho, arq_abs.stem, w, h, ext or arq_abs.suffix):
            continue
        if whitelist_patterns and not _casa_whitelist(caminho, arq_abs.stem, whitelist_patterns):
            continue
        try:
            insp = DESM.inspecionar_ativo_unitario(arq_abs)
        except Exception:
            continue
        if eh_kit:
            if insp["borda_opaca"] > 0.25:
                continue
        else:
            if insp["fundo_opaco"] or insp["composto"] or insp["qtd_caixas"] != 1:
                continue
        sha = sha_db or hashlib.sha256(arq_abs.read_bytes()).hexdigest()
        if sha in shas_vistos:
            continue
        try:
            dhash, thumb = _assinatura_visual(arq_abs)
        except Exception:
            continue
        tronco = arq_abs.parent.name.lower()
        if _eh_duplicata_visual(dhash, thumb, tronco, sigs_aceitas, limiar_rmse):
            continue
        shas_vistos.add(sha)
        sigs_aceitas.append((dhash, thumb, tronco))
        unicos.append(
            {
                "arquivo": str(arq_abs),
                "rel": caminho.replace("\\", "/"),
                "nome": arq_abs.stem,
                "dimensoes": f"{w}x{h}",
                "recortado": bool(rec),
                "familia": _inferir_familia_ativo(arq_abs.stem, caminho),
                "eh_unitario": "00--unitarios-desmembrados" in caminho.lower() or insp["qtd_caixas"] == 1,
                "qtd_caixas": insp["qtd_caixas"],
                "borda_opaca": insp["borda_opaca"],
                "fracao_nevoa": insp.get("fracao_nevoa", 0.0),
                "fundo_opaco": insp["fundo_opaco"],
                "sha256": sha,
            }
        )
    return unicos


def _selecionar_por_familia_briefing(
    conn: sqlite3.Connection,
    raiz_acervo: Path,
    familias_req: list[str],
    tem_comp_multi: bool,
    whitelist_fam: dict[str, list[str]] | None = None,
) -> list[dict[str, Any]]:
    cotas = {
        "kit_start_flex": 2,
        "kit_master_flex": 2,
        "kit_protetico": 2,
        "implantes": 6,
        "componentes": 8,
    }
    selecionados: list[dict[str, Any]] = []
    shas_globais: set[str] = set()
    wl = whitelist_fam or {}

    for fam in familias_req:
        pats_fam = wl.get(fam) or None
        brutos = _consultar_candidatos_familia(conn, fam, pats_fam)
        limiar = 18.0 if fam in ("implantes", "componentes") else 24.0
        dedup = _deduplicar_registros_catalogo(brutos, raiz_acervo, limiar_rmse=limiar, fam=fam, whitelist_patterns=pats_fam)
        dedup = [d for d in dedup if d["familia"] == fam or fam not in ("kit_start_flex", "kit_master_flex", "kit_protetico", "implantes", "componentes")]

        if fam == "implantes":
            unitarios = _intercalar_por_tronco([d for d in dedup if "00--unitarios-desmembrados" in d["rel"].lower()])
            unitarios += [d for d in dedup if d not in unitarios]
            ordered = unitarios
        elif fam == "componentes":
            sublinhas_prio = ("ti-base", "ti-cement", "esteticone", "scan-reverso", "scan-body", "parafuso", "analogo", "ucla", "pilar")
            ordered = []
            for kw in sublinhas_prio:
                cand_kw = [d for d in dedup if kw in d["nome"].lower() or kw in d["rel"].lower()]
                cand_kw.sort(key=lambda d: (0 if "00--unitarios-desmembrados" in d["rel"].lower() else 1, d["rel"]))
                for d in cand_kw[:2]:
                    if d not in ordered:
                        ordered.append(d)
            for d in dedup:
                if d not in ordered:
                    ordered.append(d)
        else:
            ordered = dedup

        aceitos_fam = 0
        limite_fam = cotas.get(fam, 3)
        sigs_fam: list[tuple[int, list[tuple[int, int, int]], str]] = []
        for item in ordered:
            if aceitos_fam >= limite_fam:
                break
            if item["sha256"] in shas_globais:
                continue
            dhash, thumb = _assinatura_visual(Path(item["arquivo"]))
            tronco = Path(item["arquivo"]).parent.name.lower()
            if _eh_duplicata_visual(dhash, thumb, tronco, sigs_fam, 12.0):
                continue
            shas_globais.add(item["sha256"])
            sigs_fam.append((dhash, thumb, tronco))
            item["recomendado"] = aceitos_fam == 0 or (fam in ("implantes", "componentes") and aceitos_fam < 2)
            selecionados.append(item)
            aceitos_fam += 1

    out: list[dict[str, Any]] = []
    for i, item in enumerate(selecionados, 1):
        rec_item = {k: v for k, v in item.items() if k not in ("rel", "eh_unitario", "sha256")}
        rec_item["codigo"] = f"C{i:02d}"
        out.append(rec_item)
    return out


def _listar_candidatos(proj: Path, whitelist_fam: dict[str, list[str]] | None = None) -> tuple[list[dict[str, Any]], bool]:
    cat_p = proj / "01-selecao-ativos" / "catalogo-candidatos.json"
    if cat_p.is_file():
        return json.loads(cat_p.read_text(encoding="utf-8")).get("candidatos", []), False

    prod_dir = proj / "01-selecao-ativos" / "produtos"
    cands = []
    if prod_dir.is_dir():
        for i, arq in enumerate(sorted(prod_dir.glob("*.png")), 1):
            cands.append(
                {
                    "codigo": f"A{i:02d}",
                    "arquivo": str(arq.relative_to(proj)).replace("\\", "/"),
                    "nome": arq.stem,
                    "pixel_sha256": C.sha256_pixels(arq),
                    "recomendado": i <= 6,
                }
            )
    if cands:
        return cands, False
    if Path(C.CATALOGO_PROD_DEFAULT).is_file():
        cat_sqlite = Path(C.CATALOGO_PROD_DEFAULT)
        raiz_acervo = cat_sqlite.parent.parent
        familias_req, tem_comp_multi = _extrair_necessidades_briefing(proj)
        conn = sqlite3.connect(str(cat_sqlite))
        try:
            _garantir_unitarios_necessarios(proj, conn, raiz_acervo, cat_sqlite, familias_req, whitelist_fam)
            cands = _selecionar_por_familia_briefing(conn, raiz_acervo, familias_req, tem_comp_multi, whitelist_fam)
        except sqlite3.Error:
            cands = []
        finally:
            conn.close()
        return cands, True
    return cands, False


def _renderizar_folha(
    proj: Path,
    cands: list[dict[str, Any]],
    escolhidos: set[str],
    sugeridos: set[str],
    out_png: Path,
    titulo: str,
) -> None:
    cols = 6 if len(cands) > 20 else 4
    cw, ch, gap, pad = 340, 320, 28, 60
    rows = max(1, (len(cands) + cols - 1) // cols)
    W = pad * 2 + cols * cw + (cols - 1) * gap
    H = 180 + rows * ch + max(0, rows - 1) * gap + pad
    bg = (14, 21, 34)  # #0E1522 mantido em toda folha
    img = Image.new("RGB", (W, H), bg)
    draw = ImageDraw.Draw(img)

    f_tit = ImageFont.truetype(C._fonte_path("r"), 38)
    f_cod = ImageFont.truetype(C._fonte_path("m"), 22)
    f_sub = ImageFont.truetype(C._fonte_path("r"), 18)

    draw.text((pad, 52), titulo, font=f_tit, fill=(255, 255, 255))
    draw.text((pad, 108), "Fundo padrão #0E1522 · destaque verde #22C55E indica seleção aprovada", font=f_sub, fill=(180, 194, 212))

    modo_aprovado = len(escolhidos) > 0
    for idx, item in enumerate(cands):
        r, col = divmod(idx, cols)
        x = pad + col * (cw + gap)
        y = 160 + r * (ch + gap)
        cod = item["codigo"]
        selecionado = cod in escolhidos
        sugerido = cod in sugeridos

        borda = (34, 197, 94) if selecionado else ((217, 188, 110) if sugerido and not modo_aprovado else (51, 65, 85))
        espessura = 4 if selecionado else 2
        draw.rounded_rectangle((x, y, x + cw, y + ch), radius=14, fill=(20, 30, 48), outline=borda, width=espessura)

        img_path = Path(item["arquivo"])
        if not img_path.is_absolute():
            img_path = proj / item["arquivo"]
        if img_path.is_file():
            with Image.open(img_path) as raw:
                rgba = raw.convert("RGBA")
                if modo_aprovado and not selecionado:
                    alpha = rgba.getchannel("A").point(lambda v: int(v * 0.45))
                    cinza = ImageOps.grayscale(rgba.convert("RGB")).convert("RGBA")
                    cinza.putalpha(alpha)
                    rgba = cinza
                rgba.thumbnail((cw - 48, ch - 96), Image.LANCZOS)
                px = x + (cw - rgba.width) // 2
                py = y + 54 + (ch - 108 - rgba.height) // 2
                img.paste(rgba, (px, py), rgba)

        # Tag de código + badge de aprovação/sugestão
        tag_fill = (34, 197, 94) if selecionado else ((217, 188, 110) if sugerido and not modo_aprovado else (36, 50, 74))
        tag_txt = (11, 27, 58) if (selecionado or (sugerido and not modo_aprovado)) else (255, 255, 255)
        draw.rounded_rectangle((x + 16, y + 14, x + 98, y + 48), radius=8, fill=tag_fill)
        draw.text((x + 57, y + 31), cod, font=f_cod, fill=tag_txt, anchor="mm")
        if selecionado:
            draw.rounded_rectangle((x + cw - 138, y + 14, x + cw - 16, y + 48), radius=8, fill=(34, 197, 94))
            draw.text((x + cw - 77, y + 31), "ESCOLHIDO", font=ImageFont.truetype(C._fonte_path("m"), 16), fill=(11, 27, 58), anchor="mm")
        elif sugerido and not modo_aprovado:
            draw.text((x + cw - 20, y + 31), "SUGERIDO", font=ImageFont.truetype(C._fonte_path("m"), 16), fill=(217, 188, 110), anchor="rm")

        draw.text((x + 16, y + ch - 34), item.get("nome", cod)[:30], font=f_sub, fill=(220, 227, 236))

    out_png.parent.mkdir(parents=True, exist_ok=True)
    img.save(out_png)


def _inferir_familia_ativo(nome: str, arquivo: str) -> str:
    txt = f"{nome} {arquivo}".lower().replace("\\", "/")
    if "start" in txt:
        return "kit_start_flex"
    if "master" in txt:
        return "kit_master_flex"
    if "protetico" in txt or "protético" in txt:
        return "kit_protetico"
    termos_comp = (
        "02-componentes",
        "completos-componentes",
        "componente",
        "pilar",
        "munhao",
        "ucla",
        "analogo",
        "ti-base",
        "ti-cement",
        "multi-base",
        "scan-body",
        "scan-reverso",
        "parafuso",
        "esteticone",
        "cicatrizador",
        "he-rd",
        "fit-01",
    )
    if any(t in txt for t in termos_comp) or nome.lower() == "mu":
        return "componentes"
    termos_imp = ("01-implantes", "implante", "01--flex", "flex-gold", "familia-flex", "flex-0", "flex-3", "flex_", "familia-fast", "fast-ptery", "ips-fast", "double-he", "flex-cm")
    if any(t in txt for t in termos_imp):
        return "implantes"
    return "outros"


def _familias_da_peca(pid: str, pdata: dict[str, Any]) -> list[str]:
    if pid == "00_capa":
        return ["implantes", "kit_start_flex", "kit_master_flex", "kit_protetico", "componentes"]
    partes = [pid, str(pdata.get("titulo_oferta", "")), str(pdata.get("grupo", ""))]
    for it in (pdata.get("itens") or []) + (pdata.get("faixas") or []):
        if isinstance(it, dict):
            partes.append(str(it.get("item") or ""))
        else:
            partes.append(str(it))
    txt = " ".join(partes).lower()
    fams: list[str] = []
    if "implante" in txt or "conjunto" in txt:
        fams.append("implantes")
    if "start" in txt:
        fams.append("kit_start_flex")
    if "master" in txt:
        fams.append("kit_master_flex")
    if "kit protetico" in txt or "kit protético" in txt or ("protetico" in pid.lower() and "componente" not in txt) or ("+ protético" in txt) or ("+ protetico" in txt):
        fams.append("kit_protetico")
    if "componente" in txt or "comp." in txt or "conjunto" in txt:
        fams.append("componentes")
    return fams or ["implantes"]


def _construir_mapa_pecas(
    proj: Path,
    ativos_base: list[dict[str, Any]],
    espec_ofertas: dict[str, Any] | None = None,
) -> dict[str, list[str]]:
    copy_p = proj / "00-briefing" / "copy-aprovada.json"
    pecas_cfg: dict[str, Any] = {}
    if copy_p.is_file():
        pecas_cfg = json.loads(copy_p.read_text(encoding="utf-8")).get("pecas") or {}
    if not pecas_cfg:
        pecas_cfg = {"00_capa": {"tipo": "capa"}}

    for a in ativos_base:
        a.setdefault("familia", _inferir_familia_ativo(a.get("nome", ""), a.get("arquivo", "")))

    ofertas_wl = (espec_ofertas or {}).get("ofertas") or {}
    mapa: dict[str, list[str]] = {}
    for pid, pdata in pecas_cfg.items():
        fams = _familias_da_peca(pid, pdata if isinstance(pdata, dict) else {})
        wl_peca = (ofertas_wl.get(pid) or {}).get("whitelist_patterns") or {}
        cods: list[str] = []
        for fam in fams:
            pats = wl_peca.get(fam) or []
            match_fam = [a for a in ativos_base if a.get("familia") == fam]
            if pats:
                filtrados = [a["codigo"] for a in match_fam if _casa_whitelist(a.get("arquivo", ""), a.get("nome", ""), pats)]
                match = filtrados or [a["codigo"] for a in match_fam]
            else:
                match = [a["codigo"] for a in match_fam]
            if match:
                cods.extend(match[:2] if pid != "00_capa" else match[:1])
        if not cods and ativos_base:
            cods = [ativos_base[0]["codigo"]]
        mapa[pid] = list(dict.fromkeys(cods))
    return mapa


def main() -> int:
    if len(sys.argv) < 2:
        print("Uso: 2026-12-05_gerar-folha-ativos.py <pasta-do-projeto>", file=sys.stderr)
        return 2

    proj = C.garantir_scaffold(sys.argv[1])
    data = C.resolver_data_projeto(proj)
    espec_ofertas = _carregar_especificacao_briefing(proj)
    if espec_ofertas and not espec_ofertas.get("completa", True):
        erro = {
            "ok": False,
            "erro": "termos_genericos_pendentes",
            "mensagem": "Existem ofertas no briefing sem especificação positiva de linha/produto.",
            "ofertas_pendentes": espec_ofertas.get("ofertas_pendentes", []),
        }
        print(json.dumps(erro, ensure_ascii=False), file=sys.stderr)
        return 3

    wl_fam = (espec_ofertas or {}).get("whitelist_campanha_patterns") or {}
    cands, via_catalogo = _listar_candidatos(proj, wl_fam)
    for c in cands:
        c.setdefault("familia", _inferir_familia_ativo(c.get("nome", ""), c.get("arquivo", "")))
    if via_catalogo:
        violacoes = [
            c["nome"]
            for c in cands
            if not str(c.get("familia", "")).startswith("kit_")
            and (
                int(c.get("qtd_caixas") or 1) > 1
                or float(c.get("borda_opaca") or 0.0) > 0.05
                or bool(c.get("fundo_opaco"))
            )
        ]
        if violacoes:
            print(json.dumps({"ok": False, "erro": "ativos_nao_unitarios_ou_fundo_opaco", "itens": violacoes}, ensure_ascii=False), file=sys.stderr)
            return 4
    sugeridos = {c["codigo"] for c in cands if c.get("recomendado")}
    if not sugeridos and cands:
        sugeridos = {c["codigo"] for c in cands[:6]}

    folha_cand = proj / "01-selecao-ativos" / f"{data}_folha-selecao-candidatos.png"
    _renderizar_folha(proj, cands, set(), sugeridos, folha_cand, "Folha de Seleção de Ativos · Candidatos")

    sel_p = proj / "01-selecao-ativos" / "selecao-produtos.json"
    escolhidos_exist: list[str] = []
    if sel_p.is_file():
        sel_antigo = json.loads(sel_p.read_text(encoding="utf-8"))
        escolhidos_exist = list(sel_antigo.get("escolhidos_codigos") or [])
    if sel_p.is_file() and escolhidos_exist:
        sel = sel_antigo
        ativos_salvos = sel.get("ativos") or cands
        ativos_mapa_base = [c for c in ativos_salvos if c.get("codigo") in sugeridos] or ativos_salvos
    else:
        ativos_mapa_base = [c for c in cands if c["codigo"] in sugeridos] or cands
        sel = {
            "esquema": "legoloop-conexao-artes/selecao/v3",
            "status": "aguardando_p3",
            "sugestao_tecnica": {
                "codigos": sorted(sugeridos),
                "justificativa": "Ativos únicos sem duplicação visual/hash e sem diagramas, cobrindo todas as peças do briefing.",
            },
            "escolhidos_codigos": [],
            "ativos": cands,
        }

    escolhidos = set(sel.get("escolhidos_codigos") or [])
    ativos_mapa = [c for c in (sel.get("ativos") or cands) if c["codigo"] in escolhidos] if escolhidos else ativos_mapa_base
    sel["esquema"] = "legoloop-conexao-artes/selecao/v3"
    sel["mapa_pecas"] = _construir_mapa_pecas(proj, ativos_mapa, espec_ofertas)
    sel_p.write_text(json.dumps(sel, ensure_ascii=False, indent=2), encoding="utf-8")
    if escolhidos:
        folha_ok = proj / "01-selecao-ativos" / f"{data}_folha-selecao-aprovada.png"
        _renderizar_folha(proj, cands, escolhidos, sugeridos, folha_ok, "Folha de Seleção de Ativos · Aprovada")
        dest_ent = proj / "04-entrega" / "01-folha-selecao" / folha_ok.name
        dest_ent.parent.mkdir(parents=True, exist_ok=True)
        dest_ent.write_bytes(folha_ok.read_bytes())

    C.rodar_leia_me(proj, data)
    status_mem = "concluido" if escolhidos else "aguardando_p3"
    C.atualizar_memoria(
        proj,
        "n02_selecao_ativos",
        status_mem,
        "Validar códigos em 01-selecao-ativos/selecao-produtos.json (P3 · Ativos) e avançar para n03a_anatomia_arte.",
        artefatos={"folha_candidatos": str(folha_cand.relative_to(proj)), "selecao": "01-selecao-ativos/selecao-produtos.json"},
    )
    print(json.dumps({"ok": True, "candidatos": len(cands), "escolhidos": sorted(escolhidos), "folha": str(folha_cand)}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
