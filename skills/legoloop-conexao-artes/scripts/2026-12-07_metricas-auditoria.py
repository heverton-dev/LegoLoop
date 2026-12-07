#!/usr/bin/env python3
"""Auditoria e métricas por etapa e consolidado do macroprocesso legoloop-conexao-artes.

Gera e mantém atualizados desde a invocação inicial do processo:
- 05-processo/<data>_metricas-auditoria.json
- 05-processo/<data>_METRICAS_AUDITORIA.md
"""
from __future__ import annotations

import argparse
import datetime
import json
import os
import sys
from pathlib import Path
from typing import Any

ETAPAS_MACRO: tuple[dict[str, Any], ...] = (
    {"id": "n00_entrevista", "ordem": 1, "nome": "Entrevista e insumos iniciais", "natureza": "probabilistica", "stop_gate": "P1 · Entrada"},
    {"id": "n01_briefing", "ordem": 2, "nome": "Pré-voo, 0R, planilha e capa", "natureza": "deterministica", "stop_gate": "P2 · Briefing"},
    {"id": "n02_selecao_ativos", "ordem": 3, "nome": "Folha visual e seleção de ativos", "natureza": "deterministica", "stop_gate": "P3 · Ativos"},
    {"id": "n03a_anatomia_arte", "ordem": 4, "nome": "Anatomia da arte e plantas 9:16", "natureza": "deterministica", "stop_gate": "P4 · Anatomia"},
    {"id": "n03_conceito", "ordem": 5, "nome": "Conceito visual (3 rotas PhotoCraft)", "natureza": "deterministica", "stop_gate": "P5 · Conceito"},
    {"id": "n04_arte_final", "ordem": 6, "nome": "Produção integral PSD 3 pranchetas", "natureza": "deterministica", "stop_gate": None},
    {"id": "n05_refinamento", "ordem": 7, "nome": "Refinamento e comparação antes/depois", "natureza": "deterministica", "stop_gate": "P6 · Refinamento"},
    {"id": "n06_exportacao_entrega", "ordem": 8, "nome": "Exportação, storyboard e PDF 7 págs", "natureza": "deterministica", "stop_gate": "P7 · Entrega"},
    {"id": "n07_retrospectiva_processo", "ordem": 9, "nome": "Retrospectiva, auditoria e inventário FTS5", "natureza": "deterministica", "stop_gate": None},
)

TARIFA_PADRAO = {
    "modelo_referencia": "previsao-media-padrao",
    "usd_por_1m_entrada": 1.25,
    "usd_por_1m_saida": 10.00,
    "cotacao_usd_brl": 5.80,
}


def _agora_utc() -> str:
    return datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def _resolver_data(proj: Path, data_iso: str | None = None) -> str:
    if data_iso:
        return data_iso
    for padrao in ("*_metricas-auditoria.json", "*_memoria-execucao.json"):
        arqs = sorted(proj.glob(padrao) if padrao.startswith("*_mem") else (proj / "05-processo").glob(padrao))
        if arqs:
            pref = arqs[-1].name[:10]
            if len(pref) == 10 and pref[4] == "-" and pref[7] == "-":
                return pref
    return datetime.date.today().isoformat()


def _tarifas_config(tarifas: dict[str, Any] | None = None) -> dict[str, Any]:
    cfg = dict(TARIFA_PADRAO)
    env_map = {
        "usd_por_1m_entrada": "CONEXAO_USD_IN_1M",
        "usd_por_1m_saida": "CONEXAO_USD_OUT_1M",
        "cotacao_usd_brl": "CONEXAO_USD_BRL",
    }
    for chave, var in env_map.items():
        if os.environ.get(var):
            try:
                cfg[chave] = float(os.environ[var])
            except ValueError:
                pass
    if tarifas:
        for k in ("modelo_referencia", "usd_por_1m_entrada", "usd_por_1m_saida", "cotacao_usd_brl"):
            if tarifas.get(k) is not None:
                cfg[k] = tarifas[k]
    return cfg


def _nova_etapa(defn: dict[str, Any]) -> dict[str, Any]:
    det = 100.0 if defn["natureza"] == "deterministica" else 0.0
    return {
        "id": defn["id"],
        "ordem": defn["ordem"],
        "nome": defn["nome"],
        "natureza_nominal": defn["natureza"],
        "stop_gate": defn["stop_gate"],
        "status": "pendente",
        "iniciado_em": None,
        "atualizado_em": None,
        "execucoes": 0,
        "erros_quantidade": 0,
        "erros": [],
        "tokens": {
            "entrada": 0,
            "saida": 0,
            "total": 0,
            "fonte": "zero_deterministico" if defn["natureza"] == "deterministica" else "estimado",
        },
        "operacoes": {"deterministicas": 0, "probabilisticas": 0},
        "percentual_determinismo": det,
        "percentual_probabilismo": round(100.0 - det, 1),
        "custo_estimado": {"usd": 0.0, "brl": 0.0},
        "notas": [],
    }


def _recalcular_etapa(et: dict[str, Any], cfg: dict[str, Any]) -> None:
    tok = et["tokens"]
    tok["total"] = int(tok.get("entrada", 0)) + int(tok.get("saida", 0))
    usd = (
        (tok["entrada"] / 1_000_000.0) * float(cfg["usd_por_1m_entrada"])
        + (tok["saida"] / 1_000_000.0) * float(cfg["usd_por_1m_saida"])
    )
    brl = usd * float(cfg["cotacao_usd_brl"])
    et["custo_estimado"] = {"usd": round(usd, 6), "brl": round(brl, 4)}

    ops = et["operacoes"]
    det_n = int(ops.get("deterministicas", 0))
    prob_n = int(ops.get("probabilisticas", 0))
    tot_ops = det_n + prob_n
    if tot_ops > 0:
        pct_det = round(det_n / tot_ops * 100.0, 1)
    else:
        pct_det = 100.0 if et.get("natureza_nominal") == "deterministica" else 0.0
    et["percentual_determinismo"] = pct_det
    et["percentual_probabilismo"] = round(100.0 - pct_det, 1)


def recalcular_resumo(doc: dict[str, Any]) -> dict[str, Any]:
    """Recalcula custos, tokens, determinismo/probabilismo e percentual do macroprocesso."""
    cfg = _tarifas_config(doc.get("parametros_custo"))
    doc["parametros_custo"] = cfg
    etapas = doc.get("etapas", [])

    erros_tot = 0
    tok_in_tot = 0
    tok_out_tot = 0
    usd_tot = 0.0
    brl_tot = 0.0
    det_ops_tot = 0
    prob_ops_tot = 0
    concluidas = 0
    ativas: list[dict[str, Any]] = []
    ultima_ativa = "pendente"

    mapa_gates = {d["id"]: d["stop_gate"] for d in ETAPAS_MACRO}
    for et in etapas:
        if et.get("id") in mapa_gates:
            et["stop_gate"] = mapa_gates[et["id"]]
        _recalcular_etapa(et, cfg)
        erros_tot += int(et.get("erros_quantidade", 0))
        tok_in_tot += int(et["tokens"].get("entrada", 0))
        tok_out_tot += int(et["tokens"].get("saida", 0))
        usd_tot += float(et["custo_estimado"].get("usd", 0.0))
        brl_tot += float(et["custo_estimado"].get("brl", 0.0))
        det_ops_tot += int(et["operacoes"].get("deterministicas", 0))
        prob_ops_tot += int(et["operacoes"].get("probabilisticas", 0))

        st = et.get("status", "pendente")
        if st != "pendente":
            ultima_ativa = f"{et['id']} ({st})"
            ativas.append(et)
        if st == "concluido":
            concluidas += 1
        elif st == "aguardando_gate":
            concluidas += 0.5

    total_etapas = len(etapas) or len(ETAPAS_MACRO)
    pct_macro = round(min(100.0, (concluidas / total_etapas) * 100.0), 1)

    if (det_ops_tot + prob_ops_tot) > 0:
        pct_det_macro = round(det_ops_tot / (det_ops_tot + prob_ops_tot) * 100.0, 1)
    elif ativas:
        pct_det_macro = round(sum(e["percentual_determinismo"] for e in ativas) / len(ativas), 1)
    else:
        pct_det_macro = round(sum(e["percentual_determinismo"] for e in etapas) / total_etapas, 1)

    resumo = {
        "estado_atual": ultima_ativa,
        "etapas_concluidas": sum(1 for e in etapas if e.get("status") == "concluido"),
        "etapas_total": total_etapas,
        "percentual_macroprocesso": pct_macro,
        "quantidade_erros": erros_tot,
        "tokens_entrada": tok_in_tot,
        "tokens_saida": tok_out_tot,
        "tokens_total": tok_in_tot + tok_out_tot,
        "previsao_gasto_usd": round(usd_tot, 6),
        "previsao_gasto_brl": round(brl_tot, 4),
        "percentual_determinismo": pct_det_macro,
        "percentual_probabilismo": round(100.0 - pct_det_macro, 1),
        "operacoes_deterministicas": det_ops_tot,
        "operacoes_probabilisticas": prob_ops_tot,
        "finalizado": all(e.get("status") == "concluido" for e in etapas),
    }
    doc["resumo_macroprocesso"] = resumo
    doc["atualizado_em"] = _agora_utc()
    return doc


def renderizar_markdown(doc: dict[str, Any]) -> str:
    """Gera o espelho legível em Markdown das métricas e auditoria."""
    r = doc["resumo_macroprocesso"]
    cfg = doc["parametros_custo"]
    linhas = [
        f"# Auditoria e Métricas · {doc.get('campanha') or doc.get('projeto')} ({doc['data']})",
        "",
        f"- **Projeto:** `{doc['projeto']}`",
        f"- **Estado atual:** `{r['estado_atual']}`",
        f"- **Progresso do macroprocesso:** **{r['percentual_macroprocesso']:.1f}%** ({r['etapas_concluidas']}/{r['etapas_total']} etapas concluídas)",
        f"- **Erros acumulados:** {r['quantidade_erros']}",
        f"- **Tokens totais:** {r['tokens_total']:,} (entrada: {r['tokens_entrada']:,} | saída: {r['tokens_saida']:,})",
        f"- **Previsão média de gasto:** US$ {r['previsao_gasto_usd']:.4f} | R$ {r['previsao_gasto_brl']:.2f}",
        f"- **Perfil de execução:** **{r['percentual_determinismo']:.1f}% determinístico** / **{r['percentual_probabilismo']:.1f}% probabilístico** ({r['operacoes_deterministicas']} ops det. vs {r['operacoes_probabilisticas']} ops prob.)",
        f"- **Parâmetros de previsão:** US$ {cfg['usd_por_1m_entrada']}/1M in, US$ {cfg['usd_por_1m_saida']}/1M out, câmbio R$ {cfg['cotacao_usd_brl']:.2f}/US$",
        "",
        "## Métricas por Etapa",
        "",
        "| Ordem | Etapa | Status | Erros | Tokens In | Tokens Out | Tokens Total | Gasto US$ | Gasto R$ | Det % | Prob % | Fonte |",
        "|---:|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|",
    ]
    for e in doc["etapas"]:
        t = e["tokens"]
        c = e["custo_estimado"]
        linhas.append(
            f"| {e['ordem']} | `{e['id']}` ({e['nome']}) | `{e['status']}` | {e['erros_quantidade']} | "
            f"{t['entrada']:,} | {t['saida']:,} | {t['total']:,} | "
            f"{c['usd']:.4f} | {c['brl']:.2f} | {e['percentual_determinismo']:.1f}% | {e['percentual_probabilismo']:.1f}% | `{t['fonte']}` |"
        )
    erros_reg = [
        (e["id"], err)
        for e in doc["etapas"]
        for err in e.get("erros", [])
    ]
    linhas.extend(["", "## Registro de Erros", ""])
    if not erros_reg:
        linhas.append("- Nenhum erro registrado até este ponto.")
    else:
        for eid, err in erros_reg:
            linhas.append(f"- `{err['em']}` · **{eid}** [{err.get('tipo', 'execucao')}]: {err['mensagem']}")
    linhas.append("")
    return "\n".join(linhas)


def caminhos_metricas(proj: Path, data_iso: str | None = None) -> tuple[Path, Path]:
    proc = proj / "05-processo"
    proc.mkdir(parents=True, exist_ok=True)
    data = _resolver_data(proj, data_iso)
    return proc / f"{data}_metricas-auditoria.json", proc / f"{data}_METRICAS_AUDITORIA.md"


def _salvar(doc: dict[str, Any], json_p: Path, md_p: Path) -> tuple[Path, Path]:
    recalcular_resumo(doc)
    json_p.write_text(json.dumps(doc, ensure_ascii=False, indent=2), encoding="utf-8")
    md_p.write_text(renderizar_markdown(doc), encoding="utf-8")
    return json_p, md_p


def garantir_documento_metricas(
    projeto: str | Path,
    campanha: str | None = None,
    data_iso: str | None = None,
    tarifas: dict[str, Any] | None = None,
) -> tuple[Path, Path]:
    """Cria o documento de métricas desde a invocação inicial caso ainda não exista."""
    proj = Path(projeto).resolve()
    json_p, md_p = caminhos_metricas(proj, data_iso)
    if json_p.is_file():
        if campanha or tarifas:
            doc = json.loads(json_p.read_text(encoding="utf-8"))
            if campanha:
                doc["campanha"] = campanha
            if tarifas:
                doc["parametros_custo"] = _tarifas_config(tarifas)
            _salvar(doc, json_p, md_p)
        return json_p, md_p

    data = json_p.name[:10]
    agora = _agora_utc()
    doc = {
        "esquema": "legoloop-conexao-artes/metricas-auditoria/v1",
        "projeto": proj.name,
        "campanha": campanha or proj.name,
        "data": data,
        "iniciado_em": agora,
        "atualizado_em": agora,
        "parametros_custo": _tarifas_config(tarifas),
        "etapas": [_nova_etapa(defn) for defn in ETAPAS_MACRO],
        "resumo_macroprocesso": {},
    }
    return _salvar(doc, json_p, md_p)


def registrar_evento_etapa(
    projeto: str | Path,
    etapa_id: str,
    *,
    status: str | None = None,
    tokens_entrada: int = 0,
    tokens_saida: int = 0,
    fonte_tokens: str | None = None,
    op_deterministicas: int = 0,
    op_probabilisticas: int = 0,
    erro: str | None = None,
    tipo_erro: str = "execucao",
    nota: str | None = None,
    campanha: str | None = None,
    incrementar_execucao: bool = True,
) -> tuple[Path, Path]:
    """Atualiza contadores de erros, tokens, ops determinísticas/probabilísticas e estado da etapa."""
    proj = Path(projeto).resolve()
    json_p, md_p = garantir_documento_metricas(proj, campanha=campanha)
    doc = json.loads(json_p.read_text(encoding="utf-8"))
    if campanha:
        doc["campanha"] = campanha

    et = next((e for e in doc["etapas"] if e["id"] == etapa_id), None)
    if et is None:
        et = _nova_etapa(
            {"id": etapa_id, "ordem": len(doc["etapas"]) + 1, "nome": etapa_id, "natureza": "deterministica", "stop_gate": None}
        )
        doc["etapas"].append(et)

    agora = _agora_utc()
    if et["iniciado_em"] is None:
        et["iniciado_em"] = agora
    et["atualizado_em"] = agora
    if incrementar_execucao:
        et["execucoes"] = int(et.get("execucoes", 0)) + 1
    if status:
        et["status"] = status

    et["tokens"]["entrada"] = int(et["tokens"].get("entrada", 0)) + max(0, int(tokens_entrada))
    et["tokens"]["saida"] = int(et["tokens"].get("saida", 0)) + max(0, int(tokens_saida))
    if fonte_tokens:
        et["tokens"]["fonte"] = fonte_tokens
    elif et["tokens"]["entrada"] + et["tokens"]["saida"] > 0 and et["tokens"]["fonte"] == "zero_deterministico":
        et["tokens"]["fonte"] = "estimado"

    et["operacoes"]["deterministicas"] = int(et["operacoes"].get("deterministicas", 0)) + max(0, int(op_deterministicas))
    et["operacoes"]["probabilisticas"] = int(et["operacoes"].get("probabilisticas", 0)) + max(0, int(op_probabilisticas))

    if erro:
        et["erros_quantidade"] = int(et.get("erros_quantidade", 0)) + 1
        et.setdefault("erros", []).append({"em": agora, "tipo": tipo_erro, "mensagem": erro})
    if nota:
        et.setdefault("notas", []).append({"em": agora, "texto": nota})

    return _salvar(doc, json_p, md_p)


def consolidar_metricas(projeto: str | Path) -> dict[str, Any]:
    """Consolida o documento de métricas e devolve o resumo atualizado."""
    proj = Path(projeto).resolve()
    json_p, md_p = garantir_documento_metricas(proj)
    doc = json.loads(json_p.read_text(encoding="utf-8"))
    _salvar(doc, json_p, md_p)
    return {"json": str(json_p), "markdown": str(md_p), "resumo": doc["resumo_macroprocesso"]}


def _parser() -> argparse.ArgumentParser:
    p = argparse.ArgumentParser(description="Métricas e auditoria do macroprocesso legoloop-conexao-artes")
    sub = p.add_subparsers(dest="cmd", required=True)

    p_ini = sub.add_parser("iniciar", help="Inicializa documento de métricas do projeto")
    p_ini.add_argument("projeto")
    p_ini.add_argument("--campanha", default=None)
    p_ini.add_argument("--usd-in", type=float, default=None)
    p_ini.add_argument("--usd-out", type=float, default=None)
    p_ini.add_argument("--usd-brl", type=float, default=None)

    p_reg = sub.add_parser("registrar", help="Registra métricas/erros de uma etapa")
    p_reg.add_argument("projeto")
    p_reg.add_argument("--etapa", required=True)
    p_reg.add_argument("--status", default=None)
    p_reg.add_argument("--tokens-in", type=int, default=0)
    p_reg.add_argument("--tokens-out", type=int, default=0)
    p_reg.add_argument("--fonte", default=None, choices=["exato", "estimado", "zero_deterministico"])
    p_reg.add_argument("--det", type=int, default=0)
    p_reg.add_argument("--prob", type=int, default=0)
    p_reg.add_argument("--erro", default=None)
    p_reg.add_argument("--tipo-erro", default="execucao")
    p_reg.add_argument("--nota", default=None)
    p_reg.add_argument("--campanha", default=None)

    for nm in ("consolidar", "resumo"):
        ps = sub.add_parser(nm, help=f"Comando {nm}")
        ps.add_argument("projeto")
    return p


def main(argv: list[str] | None = None) -> int:
    args = _parser().parse_args(argv)
    if args.cmd == "iniciar":
        tar = {
            k: v
            for k, v in (
                ("usd_por_1m_entrada", args.usd_in),
                ("usd_por_1m_saida", args.usd_out),
                ("cotacao_usd_brl", args.usd_brl),
            )
            if v is not None
        }
        jp, mp = garantir_documento_metricas(args.projeto, campanha=args.campanha, tarifas=tar or None)
        res = consolidar_metricas(args.projeto)
        print(json.dumps({"ok": True, "json": str(jp), "markdown": str(mp), "resumo": res["resumo"]}, ensure_ascii=False))
        return 0
    if args.cmd == "registrar":
        jp, mp = registrar_evento_etapa(
            args.projeto,
            args.etapa,
            status=args.status,
            tokens_entrada=args.tokens_in,
            tokens_saida=args.tokens_out,
            fonte_tokens=args.fonte,
            op_deterministicas=args.det,
            op_probabilisticas=args.prob,
            erro=args.erro,
            tipo_erro=args.tipo_erro,
            nota=args.nota,
            campanha=args.campanha,
        )
        doc = json.loads(jp.read_text(encoding="utf-8"))
        print(json.dumps({"ok": True, "json": str(jp), "markdown": str(mp), "resumo": doc["resumo_macroprocesso"]}, ensure_ascii=False))
        return 0
    res = consolidar_metricas(args.projeto)
    print(json.dumps({"ok": True, **res}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
