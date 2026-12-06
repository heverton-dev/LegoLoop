#!/usr/bin/env python3
"""Etapa n02_selecao_ativos (antes do Conceito): consulta catálogo FTS5 + biblioteca de design,
monta folha visual com sugestão técnica e persiste folha aprovada H3 (borda/tag verde + P&B nos demais).
Uso: uv run python 2026-12-05_gerar-folha-ativos.py <pasta-do-projeto>
"""
from __future__ import annotations

import importlib.util
import json
import os
import sqlite3
import sys
from pathlib import Path
from typing import Any

from PIL import Image, ImageDraw, ImageFont, ImageOps

SCRIPT_DIR = Path(__file__).resolve().parent


def _carregar_comum():
    spec = importlib.util.spec_from_file_location("comum_esteira", SCRIPT_DIR / "2026-12-05_comum.py")
    mod = importlib.util.module_from_spec(spec)
    assert spec and spec.loader
    spec.loader.exec_module(mod)
    return mod


C = _carregar_comum()


def _listar_candidatos(proj: Path) -> list[dict[str, Any]]:
    cat_p = proj / "01-selecao-ativos" / "catalogo-candidatos.json"
    if cat_p.is_file():
        return json.loads(cat_p.read_text(encoding="utf-8")).get("candidatos", [])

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
    if not cands and Path(C.CATALOGO_PROD_DEFAULT).is_file():
        raiz_acervo = Path(C.CATALOGO_PROD_DEFAULT).parent.parent
        conn = sqlite3.connect(C.CATALOGO_PROD_DEFAULT)
        try:
            termos_busca = ['"start" "flex"', '"master" "flex"', '"protetico"', '"implantes"', '"componentes"']
            vistos: set[str] = set()
            rows: list[tuple[str, int, int, int]] = []
            for q in termos_busca:
                try:
                    achados = conn.execute(
                        "SELECT a.caminho, coalesce(a.largura,0), coalesce(a.altura,0), coalesce(a.recortado,0) "
                        "FROM busca b JOIN arquivo a ON a.caminho=b.caminho "
                        "WHERE busca MATCH ? AND a.recortado=1 AND lower(a.caminho) LIKE '%.png' "
                        "ORDER BY rank, a.largura*a.altura DESC LIMIT 4",
                        (q,),
                    ).fetchall()
                    for r in achados:
                        if r[0] not in vistos:
                            vistos.add(r[0])
                            rows.append(r)
                except sqlite3.Error:
                    pass
            if len(rows) < 12:
                extras = conn.execute(
                    "SELECT caminho, coalesce(largura,0), coalesce(altura,0), coalesce(recortado,0) "
                    "FROM arquivo WHERE recortado=1 AND lower(caminho) LIKE '%.png' "
                    "ORDER BY largura*altura DESC LIMIT ?",
                    (16 - len(rows),),
                ).fetchall()
                for r in extras:
                    if r[0] not in vistos:
                        vistos.add(r[0])
                        rows.append(r)
            for i, (caminho, w, h, rec) in enumerate(rows[:16], 1):
                arq_abs = raiz_acervo / caminho
                if not arq_abs.is_file():
                    continue
                cands.append(
                    {
                        "codigo": f"C{i:02d}",
                        "arquivo": str(arq_abs),
                        "nome": arq_abs.stem,
                        "dimensoes": f"{w}x{h}",
                        "recortado": bool(rec),
                        "recomendado": i <= 6,
                    }
                )
        except sqlite3.Error:
            pass
        finally:
            conn.close()
    return cands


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
    txt = f"{nome} {arquivo}".lower()
    if "start" in txt:
        return "kit_start_flex"
    if "master" in txt:
        return "kit_master_flex"
    if "protetico" in txt or "protético" in txt:
        return "kit_protetico"
    if "componente" in txt or "pilar" in txt or "munhao" in txt or "ucla" in txt or "analogo" in txt:
        return "componentes"
    if "implante" in txt or "familia-flex" in txt or "he" in txt or "cm" in txt or "fit" in txt or "gmf" in txt:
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
    if "protetico" in txt or "protético" in txt:
        fams.append("kit_protetico")
    if "componente" in txt or "comp." in txt or "conjunto" in txt:
        fams.append("componentes")
    return fams or ["implantes"]


def _construir_mapa_pecas(proj: Path, ativos_base: list[dict[str, Any]]) -> dict[str, list[str]]:
    copy_p = proj / "00-briefing" / "copy-aprovada.json"
    pecas_cfg: dict[str, Any] = {}
    if copy_p.is_file():
        pecas_cfg = json.loads(copy_p.read_text(encoding="utf-8")).get("pecas") or {}
    if not pecas_cfg:
        pecas_cfg = {"00_capa": {"tipo": "capa"}}

    for a in ativos_base:
        a.setdefault("familia", _inferir_familia_ativo(a.get("nome", ""), a.get("arquivo", "")))

    mapa: dict[str, list[str]] = {}
    for pid, pdata in pecas_cfg.items():
        fams = _familias_da_peca(pid, pdata if isinstance(pdata, dict) else {})
        cods: list[str] = []
        for fam in fams:
            match = [a["codigo"] for a in ativos_base if a.get("familia") == fam]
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
    cands = _listar_candidatos(proj)
    for c in cands:
        c.setdefault("familia", _inferir_familia_ativo(c.get("nome", ""), c.get("arquivo", "")))
    sugeridos = {c["codigo"] for c in cands if c.get("recomendado")}
    if not sugeridos and cands:
        sugeridos = {c["codigo"] for c in cands[:6]}

    folha_cand = proj / "01-selecao-ativos" / f"{data}_folha-selecao-candidatos.png"
    _renderizar_folha(proj, cands, set(), sugeridos, folha_cand, "Folha de Seleção de Ativos · Candidatos")

    sel_p = proj / "01-selecao-ativos" / "selecao-produtos.json"
    if sel_p.is_file():
        sel = json.loads(sel_p.read_text(encoding="utf-8"))
        ativos_base = sel.get("ativos") or cands
    else:
        ativos_base = [c for c in cands if c["codigo"] in sugeridos] or cands
        sel = {
            "esquema": "legoloop-conexao-artes/selecao/v3",
            "status": "aguardando_h3",
            "sugestao_tecnica": {
                "codigos": sorted(sugeridos),
                "justificativa": "Preferir ativos individuais recortados para preservar planos, sombra individual e pixel-hash G11.",
            },
            "escolhidos_codigos": [],
            "ativos": ativos_base,
        }

    escolhidos = set(sel.get("escolhidos_codigos") or [])
    ativos_mapa = [c for c in cands if c["codigo"] in escolhidos] if escolhidos else ativos_base
    sel["esquema"] = "legoloop-conexao-artes/selecao/v3"
    sel["mapa_pecas"] = _construir_mapa_pecas(proj, ativos_mapa)
    sel_p.write_text(json.dumps(sel, ensure_ascii=False, indent=2), encoding="utf-8")
    if escolhidos:
        folha_ok = proj / "01-selecao-ativos" / f"{data}_folha-selecao-aprovada.png"
        _renderizar_folha(proj, cands, escolhidos, sugeridos, folha_ok, "Folha de Seleção de Ativos · Aprovada")
        dest_ent = proj / "04-entrega" / "01-folha-selecao" / folha_ok.name
        dest_ent.parent.mkdir(parents=True, exist_ok=True)
        dest_ent.write_bytes(folha_ok.read_bytes())

    C.rodar_leia_me(proj, data)
    status_mem = "concluido" if escolhidos else "aguardando_h3"
    C.atualizar_memoria(
        proj,
        "n02_selecao_ativos",
        status_mem,
        "Validar códigos em 01-selecao-ativos/selecao-produtos.json (H3) e avançar para n03_conceito.",
        artefatos={"folha_candidatos": str(folha_cand.relative_to(proj)), "selecao": "01-selecao-ativos/selecao-produtos.json"},
    )
    print(json.dumps({"ok": True, "candidatos": len(cands), "escolhidos": sorted(escolhidos), "folha": str(folha_cand)}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
