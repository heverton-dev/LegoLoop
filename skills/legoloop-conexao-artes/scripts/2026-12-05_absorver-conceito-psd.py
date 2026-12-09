#!/usr/bin/env python3
"""Absorve edicoes manuais feitas no PSD multi-prancheta de n03_conceito (<data>_conceito-3-rotas.psd)
para <data>_<rota>-spec.json e registra ajustes_h2 em 02-conceito/rota-escolhida.json."""
from __future__ import annotations

import argparse
import datetime
import json
import shutil
import subprocess
import sys
from pathlib import Path
from typing import Any

SCRIPT_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(SCRIPT_DIR))
import importlib

C = importlib.import_module("2026-12-05_comum")

DX_POR_ROTA = {"capa": 0, "rota-A": 1160, "rota-B": 2320, "rota-C": 3480}


def _achatar_camadas(nos: list[dict[str, Any]], grupo: str | None = None) -> list[dict[str, Any]]:
    res: list[dict[str, Any]] = []
    for n in nos:
        item = dict(n)
        item["_grupo"] = grupo
        res.append(item)
        res.extend(_achatar_camadas(n.get("children") or [], n.get("name")))
    return res


def _extrair_detalhes_prancheta(psd: Path, cli: str, camadas_ab: list[dict[str, Any]]) -> dict[int, dict[str, Any]]:
    cmds: list[str] = []
    for l in camadas_ab:
        lid = l.get("id")
        if lid is None or l.get("artboard"):
            continue
        kind = l.get("kind")
        if kind == "Type":
            cmds += ["--cmd", "layer.select", "--params", json.dumps({"layer": lid}), "--cmd", "type.info", "--params", "{}"]
        elif kind == "Fill":
            cmds += ["--cmd", "layer.select", "--params", json.dumps({"layer": lid}), "--cmd", "gradient.fill.get", "--params", "{}"]
    if not cmds:
        return {}
    proc = subprocess.run([cli, "run", "--approve-high-memory", str(psd), *cmds], capture_output=True, text=True)
    extra: dict[int, dict[str, Any]] = {}
    atual: int | None = None
    for ln in proc.stdout.splitlines():
        if not ln.startswith("{"):
            continue
        obj = json.loads(ln)
        if obj.get("command") == "layer.select":
            sel = (obj.get("result") or {}).get("selected") or []
            atual = sel[0] if sel else None
        elif atual is not None:
            extra.setdefault(atual, {})[obj["command"]] = obj.get("result")
    return extra


def _normalizar_nome(nome: str, rota_id: str) -> str:
    pref = f"{rota_id}_"
    return nome[len(pref):] if nome.startswith(pref) else nome


def _cor_hex_de_type(run_style: dict[str, Any]) -> str | None:
    col = (run_style.get("color") or {}).get("c")
    if isinstance(col, list) and len(col) >= 3:
        return "#{:02X}{:02X}{:02X}".format(*(max(0, min(255, round(v * 255))) for v in col[:3]))
    return None


def _bounds_esperado(cam: dict[str, Any]) -> list[int] | None:
    cmd = cam.get("cmd")
    p = cam.get("params") or {}
    if cmd == "shape.create" and "rect" in p:
        return [int(round(v)) for v in p["rect"]]
    return None


def _aplicar_ajuste_no_spec(cam: dict[str, Any], base: dict[str, Any], alt: dict[str, Any], pos_map: dict[str, Any], nome: str) -> None:
    if "bounds" in alt:
        (x0, y0, w0, h0), (x1, y1, w1, h1) = alt["bounds"]["antes"], alt["bounds"]["depois"]
        dx = (x1 + w1 / 2.0) - (x0 + w0 / 2.0)
        dy = (y1 + h1 / 2.0) - (y0 + h0 / 2.0)
        p = cam["params"]
        if cam["cmd"] == "file.placeEmbedded" and w0 > 0:
            p["scale"] = round(p["scale"] * (w1 / w0), 4)
            p["center"] = [round(p["center"][0] + dx, 1), round(p["center"][1] + dy, 1)]
        elif cam["cmd"] == "type.create":
            p["x"] = round(p["x"] + (x1 - x0), 1)
            p["y"] = round(p["y"] + (y1 - y0), 1)
        elif cam["cmd"] == "shape.create" and "rect" in p:
            p["rect"] = list(alt["bounds"]["depois"])
        elif cam["cmd"] == "gradient.fill.create":
            p["from"] = [round(p["from"][0] + dx, 1), round(p["from"][1] + dy, 1)]
            p["to"] = [round(p["to"][0] + dx, 1), round(p["to"][1] + dy, 1)]
        base["bounds"] = list(alt["bounds"]["depois"])
    if "opacity" in alt:
        cam.setdefault("props", {})["opacity"] = alt["opacity"][1]
        base["opacity"] = alt["opacity"][1]
    if "visible" in alt:
        cam.setdefault("props", {})["visible"] = alt["visible"][1]
        base["visible"] = alt["visible"][1]
    if "texto" in alt:
        txt_now = alt["texto"][1]
        cam["params"]["text"] = txt_now
        base["text"] = txt_now
        if nome in pos_map:
            pos_map[nome]["runs"] = [
                r for r in pos_map[nome]["runs"]
                if isinstance(r.get("range"), list) and r["range"][1] <= len(txt_now)
            ]
    if "size" in alt:
        cam["params"]["size"] = alt["size"][1]
    if "color" in alt:
        cam["params"]["color"] = alt["color"][1]


def _propagar_ajustes_psd(
    proj: Path,
    psd: Path,
    cli: str,
    rid_origem: str,
    ajustes: list[dict[str, Any]],
    rota_esc: dict[str, Any],
    data: str,
) -> list[str]:
    ignoradas = {"FUNDO-GRADIENTE", "ROTA-LABEL"}
    elegiveis = [a for a in ajustes if a["camada"] not in ignoradas]
    if not elegiveis:
        return []

    cmds: list[str] = []
    propagadas: list[str] = []
    for outra in ("rota-A", "rota-B", "rota-C"):
        if outra == rid_origem:
            continue
        spec_rel = (rota_esc.get("specs_rotas") or {}).get(outra) or f"02-conceito/{data}_{outra}-spec.json"
        spec_p = proj / spec_rel
        if not spec_p.is_file():
            continue
        spec_o = json.loads(spec_p.read_text(encoding="utf-8"))
        cam_o = {c["nome"]: c for c in spec_o.get("camadas", [])}
        pos_o = {t["camada"]: t for t in spec_o.get("pos_texto", [])}
        base_o = spec_o.setdefault("bounds_referencia", {})

        for aj in elegiveis:
            nome = aj["camada"]
            alt = aj["alteracoes"]
            c = cam_o.get(nome)
            if not c:
                continue
            alvo_layer = f"{outra}_{nome}"
            cmds += ["--cmd", "layer.select", "--params", json.dumps({"name": alvo_layer})]
            if "texto" in alt:
                txt_ant = str(c["params"].get("text", ""))
                cmds += ["--cmd", "type.insertText", "--params", json.dumps({"text": alt["texto"][1], "range": [0, len(txt_ant) + 16]}, ensure_ascii=False)]
            if "size" in alt or "color" in alt:
                st: dict[str, Any] = {}
                if "size" in alt:
                    st["size"] = alt["size"][1]
                if "color" in alt:
                    st["color"] = alt["color"][1]
                cmds += ["--cmd", "type.setStyle", "--params", json.dumps(st, ensure_ascii=False)]
            if "bounds" in alt:
                (x0, y0, w0, h0), (x1, y1, w1, h1) = alt["bounds"]["antes"], alt["bounds"]["depois"]
                dx = round((x1 + w1 / 2.0) - (x0 + w0 / 2.0), 1)
                dy = round((y1 + h1 / 2.0) - (y0 + h0 / 2.0), 1)
                tf: dict[str, Any] = {"dx": dx, "dy": dy, "reference": "center"}
                if w0 > 0 and h0 > 0 and (abs(w1 - w0) > 2 or abs(h1 - h0) > 2):
                    tf["scaleX"] = round((w1 / w0) * 100.0, 2)
                    tf["scaleY"] = round((h1 / h0) * 100.0, 2)
                cmds += ["--cmd", "edit.transform", "--params", json.dumps(tf)]
            if "opacity" in alt or "visible" in alt:
                pr: dict[str, Any] = {}
                if "opacity" in alt:
                    pr["opacity"] = alt["opacity"][1]
                if "visible" in alt:
                    pr["visible"] = alt["visible"][1]
                cmds += ["--cmd", "layer.setProps", "--params", json.dumps(pr)]

            _aplicar_ajuste_no_spec(c, base_o.setdefault(nome, {}), alt, pos_o, nome)

        shutil.copyfile(spec_p, spec_p.with_suffix(".json.bak"))
        spec_p.write_text(json.dumps(spec_o, ensure_ascii=False, indent=2), encoding="utf-8")
        propagadas.append(outra)

    if cmds:
        tmp_psd = psd.with_name(f".tmp_prop_{psd.name}")
        proc = subprocess.run([cli, "run", "--approve-high-memory", str(psd), *cmds, "--out", str(tmp_psd)], capture_output=True, text=True)
        if proc.returncode == 0 and tmp_psd.is_file():
            tmp_psd.replace(psd)
        else:
            if tmp_psd.is_file():
                tmp_psd.unlink(missing_ok=True)
            raise RuntimeError(f"Falha ao propagar ajustes no PSD: {proc.stdout}\n{proc.stderr}")
    return propagadas


def absorver_conceito_psd(
    proj: Path,
    rota_id: str | None = None,
    psd_override: Path | None = None,
    propagar: bool = True,
) -> dict[str, Any]:
    data = C.resolver_data_projeto(proj)
    conceito_dir = proj / "02-conceito"
    rota_esc_p = conceito_dir / "rota-escolhida.json"
    if not rota_esc_p.is_file():
        return {"ok": False, "motivo": "rota-escolhida.json ausente"}

    rota_esc = json.loads(rota_esc_p.read_text(encoding="utf-8"))
    rid = rota_id or rota_esc.get("rota_aprovada") or rota_esc.get("rota_recomendada") or "rota-C"
    psd = psd_override or (conceito_dir / f"{data}_conceito-3-rotas.psd")
    if not psd.is_file():
        return {"ok": False, "motivo": f"PSD ausente: {psd}"}

    spec_rel = (rota_esc.get("specs_rotas") or {}).get(rid) or f"02-conceito/{data}_{rid}-spec.json"
    spec_p = proj / spec_rel
    if not spec_p.is_file():
        return {"ok": False, "motivo": f"Spec ausente: {spec_p}"}

    cli = C.achar_cli()
    info = json.loads(subprocess.check_output([cli, "info", "--approve-high-memory", str(psd)]).decode("utf-8-sig"))
    artboard = next((l for l in info.get("layers", []) if l.get("artboard") and l.get("name") == rid), None)
    if not artboard:
        return {"ok": False, "motivo": f"Prancheta {rid} nao encontrada em {psd.name}"}

    dx_ab = int((artboard.get("artboard") or {}).get("rect", [DX_POR_ROTA.get(rid, 0)])[0])
    camadas_ab = _achatar_camadas(artboard.get("children") or [], rid)
    extra = _extrair_detalhes_prancheta(psd, cli, camadas_ab)
    por_nome = {_normalizar_nome(l["name"], rid): dict(l, **extra.get(l["id"], {})) for l in camadas_ab if not l.get("artboard")}

    spec = json.loads(spec_p.read_text(encoding="utf-8"))
    ref_baseline = spec.get("bounds_referencia") or {}
    if not ref_baseline:
        # Grava baseline na primeira leitura se ainda nao existir
        baseline: dict[str, Any] = {}
        for nome, l in por_nome.items():
            b = l.get("bounds")
            ti = l.get("type.info")
            baseline[nome] = {
                "bounds": [b[0] - dx_ab, b[1], b[2], b[3]] if isinstance(b, list) and len(b) == 4 else None,
                "opacity": round(float(l.get("opacity", 1.0)), 3),
                "visible": bool(l.get("visible", True)),
                "text": ti.get("text") if isinstance(ti, dict) else None,
            }
        spec["bounds_referencia"] = baseline
        ref_baseline = baseline

    ajustes: list[dict[str, Any]] = []
    cam_map = {c["nome"]: c for c in spec.get("camadas", [])}
    pos_map = {t["camada"]: t for t in spec.get("pos_texto", [])}

    for nome, cam in cam_map.items():
        l = por_nome.get(nome)
        if not l:
            continue
        base = ref_baseline.get(nome) or {}
        mudancas_cam: dict[str, Any] = {}

        b_now = l.get("bounds")
        b_now_norm = [b_now[0] - dx_ab, b_now[1], b_now[2], b_now[3]] if isinstance(b_now, list) and len(b_now) == 4 else None
        b_old = base.get("bounds")
        if b_now_norm and b_old and any(abs(a - b) > 1 for a, b in zip(b_now_norm, b_old)):
            (x0, y0, w0, h0), (x1, y1, w1, h1) = b_old, b_now_norm
            dx = (x1 + w1 / 2.0) - (x0 + w0 / 2.0)
            dy = (y1 + h1 / 2.0) - (y0 + h0 / 2.0)
            p = cam["params"]
            if cam["cmd"] == "file.placeEmbedded" and w0 > 0:
                p["scale"] = round(p["scale"] * (w1 / w0), 4)
                p["center"] = [round(p["center"][0] + dx, 1), round(p["center"][1] + dy, 1)]
            elif cam["cmd"] == "type.create":
                p["x"] = round(p["x"] + (x1 - x0), 1)
                p["y"] = round(p["y"] + (y1 - y0), 1)
            elif cam["cmd"] == "shape.create" and "rect" in p:
                p["rect"] = b_now_norm
            elif cam["cmd"] == "gradient.fill.create":
                p["from"] = [round(p["from"][0] + dx, 1), round(p["from"][1] + dy, 1)]
                p["to"] = [round(p["to"][0] + dx, 1), round(p["to"][1] + dy, 1)]
            mudancas_cam["bounds"] = {"antes": b_old, "depois": b_now_norm}
            base["bounds"] = b_now_norm

        op_now = round(float(l.get("opacity", 1.0)), 3)
        op_old = round(float(base.get("opacity", op_now)), 3)
        if abs(op_now - op_old) > 0.01:
            cam.setdefault("props", {})["opacity"] = op_now
            mudancas_cam["opacity"] = [op_old, op_now]
            base["opacity"] = op_now

        vis_now = bool(l.get("visible", True))
        vis_old = bool(base.get("visible", True))
        if vis_now != vis_old:
            cam.setdefault("props", {})["visible"] = vis_now
            mudancas_cam["visible"] = [vis_old, vis_now]
            base["visible"] = vis_now

        ti = l.get("type.info")
        if cam["cmd"] == "type.create" and isinstance(ti, dict):
            txt_now = str(ti.get("text", "")).replace("\r", "\n").rstrip("\n")
            txt_old = str(cam["params"].get("text", "")).replace("\r", "\n").rstrip("\n")
            if txt_now and txt_now != txt_old:
                cam["params"]["text"] = txt_now
                mudancas_cam["texto"] = [txt_old, txt_now]
                base["text"] = txt_now
                if nome in pos_map:
                    pos_map[nome]["runs"] = [
                        r for r in pos_map[nome]["runs"]
                        if isinstance(r.get("range"), list) and r["range"][1] <= len(txt_now)
                    ]
            runs_ti = ti.get("runs") or []
            if runs_ti:
                st0 = runs_ti[0].get("style") or {}
                if st0.get("size_pt"):
                    sz_now = round(float(st0["size_pt"]), 1)
                    if abs(sz_now - float(cam["params"].get("size", sz_now))) > 0.4:
                        mudancas_cam["size"] = [cam["params"].get("size"), sz_now]
                        cam["params"]["size"] = sz_now
                cor_now = _cor_hex_de_type(st0)
                if cor_now and len(runs_ti) == 1 and cor_now.upper() != str(cam["params"].get("color", "")).upper():
                    mudancas_cam["color"] = [cam["params"].get("color"), cor_now]
                    cam["params"]["color"] = cor_now

        if mudancas_cam:
            ajustes.append({"camada": nome, "rota": rid, "alteracoes": mudancas_cam})

    shutil.copyfile(spec_p, spec_p.with_suffix(".json.bak"))
    spec_p.write_text(json.dumps(spec, ensure_ascii=False, indent=2), encoding="utf-8")

    diff_p = conceito_dir / f"{data}_diff-conceito-p5.json"
    diff_reg = {
        "esquema": "legoloop-conexao-artes/diff-conceito/v1",
        "rota": rid,
        "psd_origem": str(psd),
        "registrado_em": datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "total_ajustes": len(ajustes),
        "ajustes": ajustes,
    }
    diff_p.write_text(json.dumps(diff_reg, ensure_ascii=False, indent=2), encoding="utf-8")

    propagadas: list[str] = []
    if ajustes:
        rota_esc["ajustes_p5"] = ajustes
        rota_esc["psd_absorvido_em"] = diff_reg["registrado_em"]
        if propagar:
            propagadas = _propagar_ajustes_psd(proj, psd, cli, rid, ajustes, rota_esc, data)
            rota_esc["rotas_propagadas"] = propagadas
        rota_esc_p.write_text(json.dumps(rota_esc, ensure_ascii=False, indent=2), encoding="utf-8")
        C.atualizar_memoria(
            proj,
            "n03_conceito",
            rota_esc.get("status", "aguardando_p5"),
            rota_esc.get("proximo_passo") or "Validar rota e avancar a n04_arte_final.",
            decisao={"tipo": "absorcao_psd_conceito", "rota": rid, "total_ajustes": len(ajustes), "propagadas": propagadas, "diff": str(diff_p.relative_to(proj))},
        )

    return {"ok": True, "rota": rid, "total_ajustes": len(ajustes), "propagadas": propagadas, "ajustes": ajustes, "diff": str(diff_p)}


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("projeto")
    ap.add_argument("--rota", default=None)
    ap.add_argument("--psd", default=None)
    ap.add_argument("--sem-propagar", action="store_true")
    args = ap.parse_args()
    proj = C.garantir_scaffold(args.projeto)
    res = absorver_conceito_psd(proj, args.rota, Path(args.psd) if args.psd else None, propagar=not args.sem_propagar)
    print(json.dumps(res, ensure_ascii=False, indent=2))
    return 0 if res.get("ok") else 1


if __name__ == "__main__":
    raise SystemExit(main())
