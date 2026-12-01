#!/usr/bin/env python3
"""Calcula os movimentos de câmera (zoom e pan) sem nunca cortar o conteúdo.

Uso:
  aplicar_camera.py <intencoes.json> <saida.json> [--copiar <outro.json>]

Entrada (`intencoes.json`): lista `cams`. Cada item traz:
  id, cena, de, ate (frames absolutos), entra, sai (frames de rampa),
  escala (pedida), alvo [x,y] em px 1920x1080, bbox [x0,y0,x1,y1] do conteúdo na cena,
  janela [x0,y0,x1,y1] onde o conteúdo pode aparecer, corte (true só para captura de tela).

Regra de ouro: com `corte=false`, o conteúdo escalado precisa caber na janela.
O script reduz a escala até caber e desloca o quadro (pan) só dentro da folga.
Curva: power2.inOut por frame inteiro, calculada em ponto flutuante (sem tremor).
Saída: `escala`, `tx`, `ty` finais. O Remotion aplica `translate(tx*p, ty*p) scale(1+(escala-1)*p)`.
"""

from __future__ import annotations

import argparse
import json
import shutil
from pathlib import Path


def clamp(v: float, lo: float, hi: float) -> float:
    return max(lo, min(hi, v))


def calcular(c: dict) -> dict:
    x0, y0, x1, y1 = c["bbox"]
    jx0, jy0, jx1, jy1 = c["janela"]
    s = float(c["escala"])
    corte = bool(c.get("corte", False))
    aviso = []
    if not corte:
        s_max = min((jx1 - jx0) / (x1 - x0), (jy1 - jy0) / (y1 - y0))
        if s > s_max:
            aviso.append(f"escala {s:.3f} reduzida para {s_max:.3f} (o conteúdo não cabe na janela)")
            s = s_max
    tx_alvo, ty_alvo = c["alvo"]
    cx = c.get("centro", [(jx0 + jx1) / 2, (jy0 + jy1) / 2])
    tx = cx[0] - s * tx_alvo
    ty = cx[1] - s * ty_alvo
    if not corte:
        tx = clamp(tx, jx0 - s * x0, jx1 - s * x1)
        ty = clamp(ty, jy0 - s * y0, jy1 - s * y1)
    else:
        # captura: o alvo tem de ficar visível, com folga de 12% da janela
        mx, my = 0.12 * (jx1 - jx0), 0.12 * (jy1 - jy0)
        px, py = s * tx_alvo + tx, s * ty_alvo + ty
        tx += clamp(px, jx0 + mx, jx1 - mx) - px
        ty += clamp(py, jy0 + my, jy1 - my) - py
    out = dict(c)
    out.update({"escala": round(s, 4), "tx": round(tx, 2), "ty": round(ty, 2)})
    # verificação final: o bbox escalado cabe na janela?
    bx0, bx1 = s * x0 + tx, s * x1 + tx
    by0, by1 = s * y0 + ty, s * y1 + ty
    out["bbox_final"] = [round(bx0, 1), round(by0, 1), round(bx1, 1), round(by1, 1)]
    cabe = bx0 >= jx0 - 0.5 and bx1 <= jx1 + 0.5 and by0 >= jy0 - 0.5 and by1 <= jy1 + 0.5
    out["corta_conteudo"] = (not cabe)
    if (not cabe) and not corte:
        aviso.append("ERRO: o conteúdo sai da janela")
    if (not cabe) and corte:
        aviso.append("captura recortada nas bordas do mockup (alvo e folga visíveis)")
    out["avisos"] = aviso
    return out


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("intencoes")
    ap.add_argument("saida")
    ap.add_argument("--copiar", default=None)
    a = ap.parse_args()
    dados = json.loads(Path(a.intencoes).read_text(encoding="utf-8"))
    cams = [calcular(c) for c in dados["cams"]]
    res = {"fps": dados.get("fps", 30), "curva": "power2.inOut", "cams": cams}
    Path(a.saida).write_text(json.dumps(res, ensure_ascii=False, indent=1), encoding="utf-8")
    if a.copiar:
        shutil.copyfile(a.saida, a.copiar)
    erros = 0
    for c in cams:
        marca = "ERRO" if (c["corta_conteudo"] and not c.get("corte")) else "ok"
        print(f"{c['id']} {c['cena']:<11} {c['de']}-{c['ate']} s={c['escala']:.3f} t=({c['tx']},{c['ty']}) bbox'={c['bbox_final']} {marca}")
        for v in c["avisos"]:
            print(f"   - {v}")
        erros += marca == "ERRO"
    raise SystemExit(1 if erros else 0)


if __name__ == "__main__":
    main()
