#!/usr/bin/env python3
"""Motor de desmembramento de ativos compostos por componentes conexos no canal alpha.
Recorta produtos unitários em resolução original, persiste no inventário oficial e indexa no SQLite FTS5.
"""
from __future__ import annotations

import hashlib
import sqlite3
import sys
from collections import deque
from pathlib import Path
from typing import Any

import numpy as np
from PIL import Image

Image.MAX_IMAGE_PIXELS = None


def _sha256_arquivo(p: Path) -> str:
    h = hashlib.sha256()
    with p.open("rb") as f:
        for bloco in iter(lambda: f.read(65536), b""):
            h.update(bloco)
    return h.hexdigest()


def detectar_caixas_unitarias(
    img_path: Path,
    alpha_limiar: int = 20,
    margem_px: int = 24,
    mesclar_colunas: bool = False,
) -> list[tuple[int, int, int, int]]:
    """Detecta caixas (x0, y0, x1, y1) de cada produto unitário na imagem RGBA."""
    with Image.open(img_path) as raw:
        rgba = raw.convert("RGBA")
        w, h = rgba.size
        alpha = np.array(rgba)[:, :, 3] > alpha_limiar

    step = max(1, max(w, h) // 900)
    sub = alpha[::step, ::step]
    sh, sw = sub.shape
    vis = np.zeros_like(sub, dtype=bool)
    brutos: list[tuple[int, int, int, int]] = []

    for y in range(sh):
        for x in range(sw):
            if sub[y, x] and not vis[y, x]:
                q = deque([(y, x)])
                vis[y, x] = True
                miny = maxy = y
                minx = maxx = x
                cnt = 0
                while q:
                    cy, cx = q.popleft()
                    cnt += 1
                    if cy < miny:
                        miny = cy
                    if cy > maxy:
                        maxy = cy
                    if cx < minx:
                        minx = cx
                    if cx > maxx:
                        maxx = cx
                    for dy, dx in ((-1, 0), (1, 0), (0, -1), (0, 1)):
                        ny, nx = cy + dy, cx + dx
                        if 0 <= ny < sh and 0 <= nx < sw and sub[ny, nx] and not vis[ny, nx]:
                            vis[ny, nx] = True
                            q.append((ny, nx))
                if cnt >= 20:
                    x0 = max(0, minx * step - step)
                    y0 = max(0, miny * step - step)
                    x1 = min(w, (maxx + 1) * step + step)
                    y1 = min(h, (maxy + 1) * step + step)
                    brutos.append((x0, y0, x1, y1))

    brutos.sort(key=lambda b: (b[0], b[1]))
    if mesclar_colunas and len(brutos) > 1:
        mesclados: list[list[int]] = [list(brutos[0])]
        for x0, y0, x1, y1 in brutos[1:]:
            ax0, ay0, ax1, ay1 = mesclados[-1]
            inter = max(0, min(ax1, x1) - max(ax0, x0))
            menor_w = max(1, min(ax1 - ax0, x1 - x0))
            if inter / menor_w >= 0.35:
                mesclados[-1] = [min(ax0, x0), min(ay0, y0), max(ax1, x1), max(ay1, y1)]
            else:
                mesclados.append([x0, y0, x1, y1])
        brutos = [tuple(m) for m in mesclados]  # type: ignore[misc]

    # Refinar bbox em resolução original e aplicar margem
    refinados: list[tuple[int, int, int, int]] = []
    for x0, y0, x1, y1 in brutos:
        rec = alpha[y0:y1, x0:x1]
        ys, xs = np.where(rec)
        if len(xs) == 0 or len(ys) == 0:
            continue
        rx0 = max(0, int(x0 + xs.min()) - margem_px)
        ry0 = max(0, int(y0 + ys.min()) - margem_px)
        rx1 = min(w, int(x0 + xs.max() + 1) + margem_px)
        ry1 = min(h, int(y0 + ys.max() + 1) + margem_px)
        refinados.append((rx0, ry0, rx1, ry1))
    return refinados


def eh_unitario_valido(rgba: Image.Image) -> bool:
    """Garante produto real (nao retangulo uniforme/ruido) com fundo transparente nos 4 cantos."""
    w, h = rgba.size
    if min(w, h) < 130:
        return False
    arr = np.array(rgba)
    alpha = arr[:, :, 3]
    cantos = (int(alpha[0, 0]), int(alpha[0, -1]), int(alpha[-1, 0]), int(alpha[-1, -1]))
    if max(cantos) >= 15:
        return False
    if float((alpha < 20).mean()) < 0.12:
        return False
    opacos = arr[alpha >= 20][:, :3]
    if len(opacos) < 500:
        return False
    if float(opacos.std()) < 12.0:
        return False
    return True


def inspecionar_ativo_unitario(
    img_path: Path,
    alpha_limiar: int = 20,
    borda_px: int = 4,
    mesclar_colunas: bool = False,
) -> dict[str, Any]:
    """Mede transparência das bordas, cantos e quantidade de objetos conexos na imagem."""
    with Image.open(img_path) as raw:
        rgba = raw.convert("RGBA")
        w, h = rgba.size
        alpha = np.array(rgba)[:, :, 3]
        bp = min(borda_px, max(1, min(w, h) // 4))
        borda_mask = np.zeros_like(alpha, dtype=bool)
        borda_mask[:bp, :] = True
        borda_mask[-bp:, :] = True
        borda_mask[:, :bp] = True
        borda_mask[:, -bp:] = True
        borda_opaca = float((alpha[borda_mask] >= alpha_limiar).mean())
        fracao_nevoa = float(((alpha >= 1) & (alpha <= 80)).mean())
        max_cantos = max(int(alpha[0, 0]), int(alpha[0, -1]), int(alpha[-1, 0]), int(alpha[-1, -1]))
        eh_retangulo = eh_unitario_valido(rgba)

    fundo_opaco = borda_opaca > 0.05 or max_cantos >= 15 or fracao_nevoa > 0.10
    caixas = [] if borda_opaca > 0.25 else detectar_caixas_unitarias(img_path, alpha_limiar=alpha_limiar, mesclar_colunas=mesclar_colunas)
    return {
        "largura": w,
        "altura": h,
        "borda_opaca": round(borda_opaca, 4),
        "fracao_nevoa": round(fracao_nevoa, 4),
        "max_cantos": max_cantos,
        "fundo_opaco": fundo_opaco,
        "unitario_valido": eh_retangulo,
        "qtd_caixas": len(caixas),
        "composto": len(caixas) > 1,
        "caixas": caixas,
    }


def desmembrar_e_persistir(
    img_path: Path,
    dest_proj: Path,
    dest_acervo: Path | None = None,
    catalogo_sqlite: Path | None = None,
    mesclar_colunas: bool = False,
) -> list[dict[str, Any]]:
    """Recorta e salva cada produto unitário no projeto, no acervo e no catálogo SQLite."""
    caixas = detectar_caixas_unitarias(img_path, mesclar_colunas=mesclar_colunas)
    if len(caixas) <= 1:
        return []

    slug = img_path.stem.lower()
    pasta_proj = dest_proj / slug
    pasta_proj.mkdir(parents=True, exist_ok=True)
    pasta_acervo = (dest_acervo / slug) if dest_acervo else None
    if pasta_acervo:
        pasta_acervo.mkdir(parents=True, exist_ok=True)

    gerados: list[dict[str, Any]] = []
    with Image.open(img_path) as raw:
        rgba = raw.convert("RGBA")
        seq = 0
        for box in caixas:
            rec = rgba.crop(box)
            if not eh_unitario_valido(rec):
                continue
            seq += 1
            nome_arq = f"{slug}_u{seq:02d}.png"
            out_p = pasta_proj / nome_arq
            rec.save(out_p, format="PNG")

            caminho_final = out_p
            if pasta_acervo:
                out_a = pasta_acervo / nome_arq
                rec.save(out_a, format="PNG")
                caminho_final = out_a

            gerados.append(
                {
                    "nome": f"{slug}_u{seq:02d}",
                    "arquivo": str(out_p),
                    "arquivo_acervo": str(caminho_final),
                    "largura": rec.width,
                    "altura": rec.height,
                    "origem": img_path.name,
                }
            )

    if catalogo_sqlite and catalogo_sqlite.is_file() and dest_acervo:
        raiz_acervo = catalogo_sqlite.parent.parent
        conn = sqlite3.connect(catalogo_sqlite)
        try:
            for item in gerados:
                p_abs = Path(item["arquivo_acervo"])
                try:
                    rel = str(p_abs.relative_to(raiz_acervo)).replace("\\", "/")
                except ValueError:
                    continue
                sha = _sha256_arquivo(p_abs)
                st = p_abs.stat()
                tags = f"{item['nome']} unitario desmembrado {item['origem']}".replace("-", " ").replace("_", " ")
                conn.execute(
                    "INSERT OR REPLACE INTO arquivo (caminho, nome, ext, bytes, mtime, sha256, largura, altura, modo, transparente, recortado, area_util, tags, erro) "
                    "VALUES (?, ?, '.png', ?, ?, ?, ?, ?, 'RGBA', 1, 1, NULL, ?, NULL)",
                    (rel, p_abs.name, st.st_size, st.st_mtime, sha, item["largura"], item["altura"], tags),
                )
                conn.execute("DELETE FROM busca WHERE caminho = ?", (rel,))
                conn.execute(
                    "INSERT INTO busca (caminho, tags) VALUES (?, ?)",
                    (rel, tags),
                )
            conn.commit()
        finally:
            conn.close()

    return gerados


if __name__ == "__main__":
    if len(sys.argv) < 3:
        print("Uso: 2026-12-05_desmembrar-ativos.py <imagem.png> <pasta-destino>", file=sys.stderr)
        raise SystemExit(2)
    res = desmembrar_e_persistir(Path(sys.argv[1]), Path(sys.argv[2]))
    print(f"Gerados {len(res)} unitarios em {sys.argv[2]}")
