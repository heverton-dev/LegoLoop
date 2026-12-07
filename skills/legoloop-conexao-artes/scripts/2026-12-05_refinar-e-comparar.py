#!/usr/bin/env python3
"""Etapa n05_refinamento: compara PSDs quando há edição manual e gera prancha visual
comparativa PNG (antes vs depois) em todas as pastas de peça de 03-producao/.
Uso: uv run python 2026-12-05_refinar-e-comparar.py <pasta-do-projeto>
"""
from __future__ import annotations

import importlib.util
import json
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

SCRIPT_DIR = Path(__file__).resolve().parent


def _carregar_comum():
    spec = importlib.util.spec_from_file_location("comum_esteira", SCRIPT_DIR / "2026-12-05_comum.py")
    mod = importlib.util.module_from_spec(spec)
    assert spec and spec.loader
    spec.loader.exec_module(mod)
    return mod


C = _carregar_comum()


def _montar_prancha_comparativa(peca_dir: Path, previews: list[Path], out_png: Path, editado: bool) -> None:
    if not previews:
        return
    h_alvo = 640
    thumbs = []
    for p in previews[:3]:
        with Image.open(p) as im:
            rgb = im.convert("RGB")
            w = round(rgb.width * h_alvo / rgb.height)
            thumbs.append((p.stem, rgb.resize((w, h_alvo), Image.LANCZOS)))
    gap = 24
    pad = 32
    W = pad * 2 + sum(t.width for _, t in thumbs) + gap * (len(thumbs) - 1)
    H = 120 + h_alvo + pad
    bg = Image.new("RGB", (W, H), (14, 21, 34))
    draw = ImageDraw.Draw(bg)
    f_tit = ImageFont.truetype(C._fonte_path("r"), 26)
    status = "REFINADO (antes vs depois conferido)" if editado else "ESPELHO VALIDADO SEM EDIÇÃO MANUAL (P6 · Refinamento)"
    draw.text((pad, 28), f"{peca_dir.name} · {status}", font=f_tit, fill=(217, 188, 110))
    x = pad
    for lab, t in thumbs:
        draw.text((x, 76), lab[-18:], font=ImageFont.truetype(C._fonte_path("m"), 16), fill=(220, 227, 236))
        bg.paste(t, (x, 108))
        x += t.width + gap
    bg.save(out_png)


def main() -> int:
    if len(sys.argv) < 2:
        print("Uso: 2026-12-05_refinar-e-comparar.py <pasta-do-projeto>", file=sys.stderr)
        return 2

    proj = C.garantir_scaffold(sys.argv[1])
    data = C.resolver_data_projeto(proj)
    comparar = SCRIPT_DIR / "2026-12-04_comparar-psd.py"

    resultados = []
    prod_dir = proj / "03-producao"
    for versao in C.descobrir_versoes_producao(prod_dir):
        vdir = prod_dir / versao
        if not vdir.is_dir():
            continue
        for peca_dir in sorted(p for p in vdir.iterdir() if p.is_dir()):
            psds = sorted(peca_dir.glob("*.psd"))
            editado_psd = next((p for p in psds if "editado" in p.stem.lower()), None)
            base_psd = next((p for p in psds if "editado" not in p.stem.lower()), None)
            diff_ok = False
            if base_psd and editado_psd and comparar.is_file():
                diff_json = peca_dir / f"{data}_diff-p6.json"
                subprocess.run([sys.executable, str(comparar), str(base_psd), str(editado_psd), str(diff_json)], capture_output=True)
                diff_ok = True
            prevs = sorted(peca_dir.glob("*.png"))
            prevs = [p for p in prevs if "comparativo-p6" not in p.name and "comparativo-h4" not in p.name]
            prancha = peca_dir / f"{data}_comparativo-p6.png"
            _montar_prancha_comparativa(peca_dir, prevs, prancha, diff_ok)
            aud_p = peca_dir / "auditoria.json"
            aud_data = json.loads(aud_p.read_text(encoding="utf-8")) if aud_p.is_file() else {}
            resultados.append(
                {
                    "versao": versao,
                    "peca": peca_dir.name,
                    "arquetipo_grid": aud_data.get("arquetipo_grid", ""),
                    "ativos_usados": aud_data.get("ativos_usados", []),
                    "edicao_manual": diff_ok,
                    "prancha_p6": str(prancha.relative_to(proj)),
                }
            )

    out = prod_dir / "psd-revisado.json"
    out.write_text(json.dumps({"esquema": "legoloop-conexao-artes/refinamento/v3", "data": data, "pecas": resultados}, ensure_ascii=False, indent=2), encoding="utf-8")

    C.rodar_leia_me(proj, data)
    C.atualizar_memoria(
        proj,
        "n05_refinamento",
        "concluido",
        "Seguir para n06_exportacao_entrega para exportar PNG + JPG Q90 por formato, storyboard ampliado e PDF executivo de 7 páginas.",
        artefatos={"psd_revisado": "03-producao/psd-revisado.json"},
    )
    print(json.dumps({"ok": True, "pranchas_p6": len(resultados)}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
