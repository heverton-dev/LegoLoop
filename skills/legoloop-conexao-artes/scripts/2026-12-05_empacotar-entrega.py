#!/usr/bin/env python3
"""Etapa n06_exportacao_entrega: exporta pranchetas (PNG lossless + JPG Q90) para com-preco/ e sem-preco/
nas subpastas 9x16, 4x5 e 1x1, monta storyboard ampliado legível, grava manifesto único datado e gera
PDF executivo de 7 páginas (checklist pág. 6 + folha pautada inteira pág. 7).
Uso: uv run python 2026-12-05_empacotar-entrega.py <pasta-do-projeto>
"""
from __future__ import annotations

import importlib.util
import json
import os
import shutil
import sys
from pathlib import Path
from typing import Any

from PIL import Image, ImageDraw, ImageFont

SCRIPT_DIR = Path(__file__).resolve().parent


def _carregar_comum():
    spec = importlib.util.spec_from_file_location("comum_esteira", SCRIPT_DIR / "2026-12-05_comum.py")
    mod = importlib.util.module_from_spec(spec)
    assert spec and spec.loader
    spec.loader.exec_module(mod)
    return mod


C = _carregar_comum()

W, H = 2480, 1754
NAVY = (11, 27, 58)
TXT = (13, 13, 13)
SEC = (51, 65, 85)
GOLD = (201, 166, 85)


def _identificar_formato(png_path: Path) -> str:
    with Image.open(png_path) as im:
        w, h = im.size
    if h >= 1700:
        return "9x16"
    if h >= 1200:
        return "4x5"
    return "1x1"


def _coletar_entregas(proj: Path, data: str) -> dict[str, Any]:
    ent = proj / "04-entrega"
    prod = proj / "03-producao"
    manifesto_itens = []

    for versao in C.descobrir_versoes_producao(prod):
        slug_v = C.versao_slug(versao)
        vdir = prod / versao
        if not vdir.is_dir():
            continue
        for peca_dir in sorted(p for p in vdir.iterdir() if p.is_dir()):
            for psd in sorted(peca_dir.glob("*.psd")):
                dest_psd = ent / "02-psd" / f"{slug_v}_{peca_dir.name}_{psd.name}"
                shutil.copy2(psd, dest_psd)
            aud = peca_dir / "auditoria.json"
            aud_data: dict[str, Any] = {}
            if aud.is_file():
                aud_data = json.loads(aud.read_text(encoding="utf-8"))
                shutil.copy2(aud, ent / "04-auditoria" / f"{slug_v}_{peca_dir.name}_auditoria.json")
            for png in sorted(peca_dir.glob("*.png")):
                if "comparativo-p6" in png.name or "comparativo-h4" in png.name:
                    continue
                fmt = _identificar_formato(png)
                alvo_dir = ent / versao / fmt
                alvo_dir.mkdir(parents=True, exist_ok=True)
                base = f"{data}_{peca_dir.name}-{slug_v}-{fmt}"
                png_out = alvo_dir / f"{base}.png"
                jpg_out = alvo_dir / f"{base}.jpg"
                shutil.copy2(png, png_out)
                with Image.open(png) as im:
                    im.convert("RGB").save(jpg_out, "JPEG", quality=90, optimize=True)
                manifesto_itens.append(
                    {
                        "peca": peca_dir.name,
                        "versao": versao,
                        "versao_slug": slug_v,
                        "formato": fmt,
                        "arquetipo_grid": aud_data.get("arquetipo_grid", ""),
                        "ativos_usados": aud_data.get("ativos_usados", []),
                        "png": str(png_out.relative_to(proj)).replace("\\", "/"),
                        "jpg": str(jpg_out.relative_to(proj)).replace("\\", "/"),
                        "png_bytes": png_out.stat().st_size,
                        "jpg_bytes": jpg_out.stat().st_size,
                    }
                )

    folhas = sorted((proj / "01-selecao-ativos").glob("*folha-selecao-aprovada*.png"))
    if folhas:
        shutil.copy2(folhas[-1], ent / "01-folha-selecao" / folhas[-1].name)

    return {"itens": manifesto_itens}


def _gerar_storyboard_ampliado(proj: Path, data: str, itens: list[dict[str, Any]]) -> list[str]:
    sb_dir = proj / "04-entrega" / "03-storyboard"
    sb_dir.mkdir(parents=True, exist_ok=True)
    if not itens:
        return []
    cols = 4
    cell_w = 430
    gap = 36
    pad = 50
    paginas = []
    lotes = [itens[i : i + 8] for i in range(0, len(itens), 8)]
    f_tit = ImageFont.truetype(C._fonte_path("r"), 36)
    f_lab = ImageFont.truetype(C._fonte_path("m"), 18)

    for p_idx, lote in enumerate(lotes, 1):
        rows = max(1, (len(lote) + cols - 1) // cols)
        cell_h = 760
        W_sb = pad * 2 + cols * cell_w + (cols - 1) * gap
        H_sb = 140 + rows * (cell_h + 60) + pad
        canvas = Image.new("RGB", (W_sb, H_sb), (248, 250, 252))
        draw = ImageDraw.Draw(canvas)
        draw.text((pad, 42), f"Storyboard da Campanha · Página {p_idx}/{len(lotes)}", font=f_tit, fill=TXT)
        for idx, it in enumerate(lote):
            r, c = divmod(idx, cols)
            x = pad + c * (cell_w + gap)
            y = 130 + r * (cell_h + 60)
            draw.text((x, y), f"{C.versao_slug(it['versao'])} · {it['peca']} ({it['formato']})"[:38], font=f_lab, fill=SEC)
            with Image.open(proj / it["png"]) as im:
                rgb = im.convert("RGB")
                rgb.thumbnail((cell_w, cell_h), Image.LANCZOS)
                canvas.paste(rgb, (x, y + 28))
        paginas.append(canvas)

    jpg_p = sb_dir / f"{data}_storyboard-entrega.jpg"
    pdf_p = sb_dir / f"{data}_storyboard-entrega.pdf"
    paginas[0].save(jpg_p, "JPEG", quality=92)
    paginas[0].save(pdf_p, "PDF", resolution=200, save_all=True, append_images=paginas[1:])
    return [str(jpg_p.relative_to(proj)).replace("\\", "/"), str(pdf_p.relative_to(proj)).replace("\\", "/")]


def _f(s: float, peso: int = 400, fam: str = "r") -> ImageFont.FreeTypeFont:
    f = ImageFont.truetype(C._fonte_path(fam), s)
    try:
        f.set_variation_by_axes([peso, 100] if fam == "r" else [peso])
    except Exception:
        pass
    return f


def _pagina_exec(cab: str, titulo: str, n: int, total: int = 7) -> tuple[Image.Image, ImageDraw.ImageDraw]:
    p = Image.new("RGB", (W, H), (248, 250, 252))
    d = ImageDraw.Draw(p)
    d.rectangle((0, 0, W, 14), fill=GOLD)
    d.rectangle((0, H - 22, W, H), fill=GOLD)
    d.text((140, 110), cab.upper(), font=_f(24, 500, "m"), fill=SEC)
    d.text((W - 140, 110), f"{n:02d} / {total:02d}", font=_f(24, 500, "m"), fill=SEC, anchor="ra")
    d.text((140, 170), titulo, font=_f(70, 300, "r"), fill=TXT)
    d.line((140, 290, W - 140, 290), fill=(216, 220, 227), width=2)
    return p, d


def _bloco_txt(d: ImageDraw.ImageDraw, x: int, y: int, rot: str, txt: str, w: int = 1000, size: int = 32) -> int:
    d.text((x, y), rot.upper(), font=_f(22, 500, "m"), fill=SEC)
    y += 44
    for par in str(txt).split("\n"):
        linha = ""
        for pal in par.split(" "):
            t = (linha + " " + pal).strip()
            if d.textlength(t, font=_f(size)) > w:
                d.text((x, y), linha, font=_f(size), fill=TXT)
                y += round(size * 1.45)
                linha = pal
            else:
                linha = t
        d.text((x, y), linha, font=_f(size), fill=TXT)
        y += round(size * 1.45)
    return y + 28


def _st_altura(path: Path, h: int) -> Image.Image:
    with Image.open(path) as im:
        rgb = im.convert("RGB")
        return rgb.resize((round(rgb.width * h / rgb.height), h), Image.LANCZOS)


def _gerar_pdf_7paginas(proj: Path, data: str, briefing: dict[str, Any], itens: list[dict[str, Any]]) -> Path:
    ent = proj / "04-entrega"
    campanha = briefing.get("campanha", "CAMPANHA CONEXÃO")
    slogan = briefing.get("slogan", "")
    validade = briefing.get("validade", "")
    cab = f"{campanha} · APRESENTAÇÃO PARA DIRETORIA"

    def achar_peca(versao_alvos: tuple[str, ...], fmt: str, prefixo: str = "") -> Path | None:
        cands = [
            proj / i["png"]
            for i in itens
            if i["versao"] in versao_alvos and i["formato"] == fmt and (not prefixo or i["peca"].startswith(prefixo))
        ]
        return cands[0] if cands else None

    v_cheio = ("com-preco/com-preco-cheio", "com-preco")
    v_parc = ("com-preco/com-preco-parcelado",)
    v_sem = ("sem-preco",)
    capa_p_st = achar_peca(v_cheio, "9x16", "00_capa") or achar_peca(v_parc, "9x16", "00_capa") or achar_peca(v_sem, "9x16", "00_capa")
    capa_s_st = achar_peca(v_sem, "9x16", "00_capa") or achar_peca(v_parc, "9x16", "00_capa")
    capa_p_fd = achar_peca(v_cheio, "4x5", "00_capa") or achar_peca(v_parc, "4x5", "00_capa") or achar_peca(v_sem, "4x5", "00_capa")
    capa_p_qd = achar_peca(v_cheio, "1x1", "00_capa") or achar_peca(v_parc, "1x1", "00_capa") or achar_peca(v_sem, "1x1", "00_capa")
    promo_p_st = next((proj / i["png"] for i in itens if i["versao"] in v_cheio and i["formato"] == "9x16" and not i["peca"].startswith("00_capa")), capa_p_st)
    promo_parc_st = next((proj / i["png"] for i in itens if i["versao"] in v_parc and i["formato"] == "9x16" and not i["peca"].startswith("00_capa")), None)
    promo_s_st = next((proj / i["png"] for i in itens if i["versao"] in v_sem and i["formato"] == "9x16" and not i["peca"].startswith("00_capa")), capa_s_st)
    promo_p_fd = next((proj / i["png"] for i in itens if i["versao"] in v_cheio and i["formato"] == "4x5" and not i["peca"].startswith("00_capa")), capa_p_fd)
    promo_p_qd = next((proj / i["png"] for i in itens if i["versao"] in v_cheio and i["formato"] == "1x1" and not i["peca"].startswith("00_capa")), capa_p_qd)
    folhas = sorted((ent / "01-folha-selecao").glob("*.png"))
    folha_ok = folhas[-1] if folhas else None

    pags: list[Image.Image] = []

    # Pag 1: Abertura executiva
    p1 = Image.new("RGB", (W, H), NAVY)
    d1 = ImageDraw.Draw(p1)
    d1.rectangle((0, 0, W, 14), fill=GOLD)
    d1.rectangle((0, H - 22, W, H), fill=GOLD)
    d1.text((160, 480), "CONEXÃO IMPLANTES · APROVAÇÃO DE CAMPANHA", font=_f(30, 500, "m"), fill=GOLD)
    d1.text((160, 565), campanha.upper()[:24], font=_f(108, 900, "r"), fill=GOLD)
    d1.text((160, 740), slogan[:72], font=_f(36, 400, "r"), fill=(220, 227, 236))
    d1.text((160, 825), f"Apresentação para aprovação da diretoria · vigência {validade}", font=_f(30, 400, "r"), fill=(180, 195, 215))
    if capa_p_st and capa_p_st.is_file():
        c = _st_altura(capa_p_st, 1340)
        p1.paste(c, (W - 180 - c.width, 200))
    pags.append(p1)

    # Pag 2: A campanha (linguagem 100% executiva)
    p2, d2 = _pagina_exec(cab, "A campanha", 2)
    y = _bloco_txt(d2, 140, 340, "Nome da campanha", campanha)
    y = _bloco_txt(d2, 140, y, "Slogan / Copy-mãe", slogan)
    y = _bloco_txt(d2, 140, y, "Direção visual", "Editorial Minimalista Escuro · fundo azul profundo de alto contraste e dourado restrito a destaques.")
    _bloco_txt(d2, 140, y, "Formatos", "9:16 (WhatsApp e Stories) · 4:5 (Instagram Feed) · 1:1 (Feed e LinkedIn)")
    y2 = _bloco_txt(d2, 1300, 340, "Versão com preço cheio", "Foco direto nos valores à vista e descontos oficiais da planilha comercial.", 1040)
    y2 = _bloco_txt(d2, 1300, y2, "Versão com preço parcelado", "Destaque tipográfico nas parcelas calculadas conforme condições do briefing.", 1040)
    y2 = _bloco_txt(d2, 1300, y2, "Versão sem preço (benefício)", "Foco clínico e institucional para geração de conversas qualificadas.", 1040)
    _bloco_txt(d2, 1300, y2, "Volume entregue", f"{len(itens)} artes exportadas (PNG e JPG) organizadas por versão e formato.", 1040)
    pags.append(p2)

    # Pag 3: Capas e ativos oficiais
    p3, d3 = _pagina_exec(cab, "Capas da campanha e ativos oficiais", 3)
    if capa_p_st and capa_p_st.is_file():
        d3.text((140, 340), "CAPA COM PREÇO (9:16)", font=_f(22, 500, "m"), fill=SEC)
        p3.paste(_st_altura(capa_p_st, 980), (140, 385))
    if capa_s_st and capa_s_st.is_file():
        d3.text((760, 340), "CAPA SEM PREÇO (9:16)", font=_f(22, 500, "m"), fill=SEC)
        p3.paste(_st_altura(capa_s_st, 980), (760, 385))
    if folha_ok and folha_ok.is_file():
        d3.text((1400, 340), "ATIVOS OFICIAIS SELECIONADOS", font=_f(22, 500, "m"), fill=SEC)
        with Image.open(folha_ok) as fh:
            rgb = fh.convert("RGB")
            rgb = rgb.resize((940, round(rgb.height * 940 / rgb.width)), Image.LANCZOS)
            p3.paste(rgb, (1400, 385))
    pags.append(p3)

    # Pag 4: Peças promocionais piloto
    p4, d4 = _pagina_exec(cab, "Peças promocionais da campanha", 4)
    pares = [("9:16 CHEIO", promo_p_st, 140), ("9:16 PARCELADO", promo_parc_st or promo_p_fd, 720), ("9:16 BENEFÍCIO", promo_s_st, 1300), ("1:1 / 4:5", promo_p_qd or promo_p_fd, 1860)]
    for lab, arq, xx in pares:
        if arq and arq.is_file():
            d4.text((xx, 345), lab, font=_f(22, 500, "m"), fill=SEC)
            p4.paste(_st_altura(arq, 860 if "9:16" in lab and arq == promo_p_st or "9:16" in lab and (arq == promo_parc_st or arq == promo_s_st) else 660), (xx, 390))
    pags.append(p4)

    # Pag 5: Formatos 9:16, 4:5 e 1:1
    p5, d5 = _pagina_exec(cab, "Formatos · 9:16 · 4:5 · 1:1", 5)
    for r, (rot, grupo) in enumerate((
        ("Capa da campanha · Com preço", ((capa_p_st, "9:16 · Story"), (capa_p_fd, "4:5 · Feed"), (capa_p_qd, "1:1 · Quadrado"))),
        ("Peça promocional · Com preço", ((promo_p_st, "9:16 · Story"), (promo_p_fd, "4:5 · Feed"), (promo_p_qd, "1:1 · Quadrado"))),
    )):
        yy = 340 + r * 675
        d5.text((140, yy), rot.upper(), font=_f(24, 500, "m"), fill=SEC)
        xx = 140
        for fpath, lab in grupo:
            if fpath and fpath.is_file():
                t = _st_altura(fpath, 550)
                p5.paste(t, (xx, yy + 45))
                d5.text((xx, yy + 605), lab, font=_f(24), fill=SEC)
                xx += t.width + 130
    pags.append(p5)

    # Pag 6: Conferência de qualidade + Parecer + Assinaturas
    p6, d6 = _pagina_exec(cab, "Conferência e aprovação final", 6)
    d6.text((140, 335), "CHECKLIST DE CONFERÊNCIA PARA APROVAÇÃO", font=_f(22, 500, "m"), fill=SEC)
    itens_chk = [
        ("Preços, parcelas e descontos", "Valores idênticos à planilha comercial oficial."),
        ("Textos, slogan e validade", "Ortografia, condições comerciais e rodapé legal conferidos."),
        ("Fotos oficiais dos produtos", "Ativos correspondem aos produtos aprovados sem cortes."),
        ("Leitura nos três formatos", "Hierarquia visual preservada em 9:16, 4:5 e 1:1."),
        ("Versões preço e benefício", "Pacotes completos separados entre com preço e sem preço."),
        ("Capas e peças promocionais", "Conjunto integral aprovado para veiculação nos canais."),
    ]
    for idx, (tit, desc) in enumerate(itens_chk):
        col, row = idx % 2, idx // 2
        bx, by = 140 + col * 1110, 390 + row * 175
        d6.rounded_rectangle((bx, by, bx + 1090, by + 150), radius=12, fill=(255, 255, 255), outline=(210, 218, 228), width=2)
        d6.rounded_rectangle((bx + 32, by + 48, bx + 78, by + 94), radius=8, fill=(248, 250, 252), outline=NAVY, width=3)
        d6.text((bx + 106, by + 32), tit, font=_f(32, 700), fill=TXT)
        d6.text((bx + 106, by + 82), desc, font=_f(25, 400), fill=SEC)

    d6.line((140, 955, W - 140, 955), fill=(216, 220, 227), width=2)
    d6.text((140, 995), "PARECER FINAL DA APROVAÇÃO", font=_f(22, 500, "m"), fill=SEC)
    for idx, (op, sub) in enumerate((
        ("Aprovado", "Liberar campanha integral"),
        ("Aprovado com ajustes", "Detalhar correções na pág. 07"),
        ("Reprovado", "Registrar motivo na pág. 07"),
    )):
        bx = 140 + idx * 745
        d6.rounded_rectangle((bx, 1045, bx + 710, 1180), radius=12, fill=(255, 255, 255), outline=NAVY, width=2)
        d6.rounded_rectangle((bx + 28, 1087, bx + 74, 1133), radius=8, fill=(248, 250, 252), outline=NAVY, width=3)
        d6.text((bx + 100, 1073), op, font=_f(34, 700), fill=TXT)
        d6.text((bx + 100, 1123), sub, font=_f(24, 400), fill=SEC)

    d6.text((140, 1235), "ASSINATURAS E DATA DE VALIDAÇÃO", font=_f(22, 500, "m"), fill=SEC)
    for i, rot in enumerate(("Diretoria", "Marketing", "Comercial")):
        xx = 140 + i * 760
        d6.line((xx, 1475, xx + 640, 1475), fill=TXT, width=2)
        d6.text((xx, 1500), f"{rot} · nome, data e assinatura", font=_f(26), fill=SEC)
    pags.append(p6)

    # Pag 7: Folha pautada inteira estilo caderno
    p7, d7 = _pagina_exec(cab, "Anotações de revisão, ajustes ou reprovação", 7)
    d7.text((140, 330), "REGISTRO POR PEÇA / FORMATO (SE NECESSÁRIO, DETALHAR AJUSTES OU MOTIVO DA REPROVAÇÃO)", font=_f(22, 500, "m"), fill=SEC)
    d7.rounded_rectangle((140, 385, W - 140, 1605), radius=14, fill=(255, 255, 255), outline=(203, 213, 225), width=2)
    d7.line((220, 385, 220, 1605), fill=(241, 180, 180), width=2)
    ly = 457
    while ly < 1577:
        d7.line((165, ly, W - 165, ly), fill=(216, 222, 232), width=2)
        ly += 66
    d7.text((140, 1640), "Responsável pela revisão: _____________________________________________     Data: ____ / ____ / ________", font=_f(26), fill=SEC)
    pags.append(p7)

    prev_dir = ent / "05-apresentacao-preview"
    prev_dir.mkdir(parents=True, exist_ok=True)
    for idx, pg in enumerate(pags, 1):
        pg.save(prev_dir / f"pag-{idx:02d}.png")

    out_pdf = ent / "apresentacao-diretoria.pdf"
    out_datado = ent / f"{data}_apresentacao-diretoria.pdf"
    pags[0].save(out_pdf, "PDF", resolution=300, save_all=True, append_images=pags[1:])
    shutil.copy2(out_pdf, out_datado)
    return out_pdf


def main() -> int:
    if len(sys.argv) < 2:
        print("Uso: 2026-12-05_empacotar-entrega.py <pasta-do-projeto>", file=sys.stderr)
        return 2

    proj = C.garantir_scaffold(sys.argv[1])
    data = C.resolver_data_projeto(proj)
    briefing = json.loads((proj / "00-briefing" / "briefing.json").read_text(encoding="utf-8"))

    dados_ent = _coletar_entregas(proj, data)
    sb_arqs = _gerar_storyboard_ampliado(proj, data, dados_ent["itens"])
    pdf_path = _gerar_pdf_7paginas(proj, data, briefing, dados_ent["itens"])

    arquetipos_distintos = sorted({it["arquetipo_grid"] for it in dados_ent["itens"] if it.get("arquetipo_grid")})
    versoes_entregues = sorted({it["versao"] for it in dados_ent["itens"] if it.get("versao")})
    tem_elegivel_parc = bool(briefing.get("pecas_parcelado_elegiveis"))
    versoes_possiveis = [v for v in C.VERSOES_OFICIAIS if not C.eh_versao_parcelada(v) or tem_elegivel_parc]
    versoes_pendentes = [v for v in versoes_possiveis if v not in versoes_entregues]
    versoes_nao_aplicaveis = [v for v in C.VERSOES_OFICIAIS if v not in versoes_possiveis]
    manifesto = {
        "esquema": "legoloop-conexao-artes/entrega/v3",
        "data": data,
        "campanha": briefing.get("campanha"),
        "fio_condutor": briefing.get("fio_condutor", ""),
        "gatilhos_mentais": briefing.get("gatilhos_mentais", []),
        "versoes_entregues": versoes_entregues,
        "versoes_pendentes": versoes_pendentes,
        "versoes_nao_aplicaveis": versoes_nao_aplicaveis,
        "arquetipos_distintos": arquetipos_distintos,
        "organizacao": "com-preco/{com-preco-cheio,com-preco-parcelado}/{9x16,4x5,1x1} e sem-preco/{9x16,4x5,1x1} (PNG + JPG Q90)",
        "total_arquivos_arte": len(dados_ent["itens"]) * 2,
        "storyboard": sb_arqs,
        "apresentacao_pdf": str(pdf_path.relative_to(proj)).replace("\\", "/"),
        "itens": dados_ent["itens"],
    }
    man_path = proj / "04-entrega" / f"{data}_manifesto-entrega.json"
    man_path.write_text(json.dumps(manifesto, ensure_ascii=False, indent=2), encoding="utf-8")

    C.rodar_leia_me(proj, data)
    C.atualizar_memoria(
        proj,
        "n06_exportacao_entrega",
        "aguardando_p7",
        "Apresentar 04-entrega/apresentacao-diretoria.pdf (P7 · Entrega) e após aprovação rodar n07_retrospectiva_processo.",
        artefatos={"manifesto": str(man_path.relative_to(proj)), "apresentacao_pdf": str(pdf_path.relative_to(proj))},
    )
    print(json.dumps({"ok": True, "manifesto": str(man_path), "pdf": str(pdf_path), "itens": len(dados_ent["itens"])}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
