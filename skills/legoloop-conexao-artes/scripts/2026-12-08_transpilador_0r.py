#!/usr/bin/env python3
"""Camada 3: Transpilador genérico AnatomiaIR + BrandConstitutionIR -> SceneBlueprintIR com Filtro 0R."""
from __future__ import annotations

import importlib.util
import sys
from pathlib import Path
from typing import Any

SCRIPTS_DIR = Path(__file__).resolve().parent


def _load_contracts():
    spec = importlib.util.spec_from_file_location(
        "contratos_ir_v4", SCRIPTS_DIR / "2026-12-08_contratos_ir_v4.py"
    )
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    sys.modules["contratos_ir_v4"] = mod
    spec.loader.exec_module(mod)
    return mod


C4 = _load_contracts()


def _sanitize_separator(text: str) -> str:
    """Garante conformidade AC-076 substituindo travessões por bullet oficial."""
    return text.replace("—", "•").replace(" - ", " • ")


def _find_nodes_by_role(anatomia_ir: Any, roles: tuple[str, ...]) -> list[Any]:
    return [n for n in anatomia_ir.nos if n.papel_composicional in roles]


def _get_node_by_id_or_role(anatomia_ir: Any, role: str, node_id: str | None = None) -> Any | None:
    nodes = _find_nodes_by_role(anatomia_ir, (role,))
    if node_id:
        for n in nodes:
            if n.id == node_id:
                return n
    return nodes[0] if nodes else None


def _detectar_topologia(anatomia_ir: Any) -> dict[str, Any]:
    """Detecta a topologia composicional a partir das coordenadas reais da AnatomiaIR."""
    title_node = _get_node_by_id_or_role(anatomia_ir, "titulo_display")
    hero_nodes = _find_nodes_by_role(anatomia_ir, ("herois",))
    pill_nodes = _find_nodes_by_role(anatomia_ir, ("pilulas_beneficio",))

    title_xc = 0.5
    if title_node and len(title_node.rect_norm) == 4:
        title_xc = (title_node.rect_norm[0] + title_node.rect_norm[2]) / 2.0

    hero_xcs = [
        (h.rect_norm[0] + h.rect_norm[2]) / 2.0
        for h in hero_nodes
        if len(h.rect_norm) == 4
    ]
    hero_avg_xc = sum(hero_xcs) / len(hero_xcs) if hero_xcs else 0.5

    oferta_bipartida = False
    for i in range(len(pill_nodes)):
        for j in range(i + 1, len(pill_nodes)):
            b1, b2 = pill_nodes[i].rect_norm, pill_nodes[j].rect_norm
            if len(b1) == 4 and len(b2) == 4:
                yc1, yc2 = (b1[1] + b1[3]) / 2.0, (b2[1] + b2[3]) / 2.0
                xc1, xc2 = (b1[0] + b1[2]) / 2.0, (b2[0] + b2[2]) / 2.0
                if 0.55 <= yc1 <= 0.85 and 0.55 <= yc2 <= 0.85 and abs(yc1 - yc2) < 0.08 and abs(xc1 - xc2) > 0.20:
                    oferta_bipartida = True
                    break

    is_split = title_xc < 0.45 and hero_avg_xc >= 0.45
    return {
        "modo": "split_assim_esq_dir" if is_split else "capa_centrada",
        "title_xc": round(title_xc, 3),
        "hero_avg_xc": round(hero_avg_xc, 3),
        "oferta_bipartida": oferta_bipartida,
    }


def _resolve_asset_aspect(path_str: str, role: str, explicit_aspect: float | None = None) -> float:
    """Retorna razão largura/altura do bounding box útil do ativo."""
    if explicit_aspect and explicit_aspect > 0:
        return float(explicit_aspect)
    p = Path(path_str)
    if p.is_file():
        from PIL import Image

        with Image.open(p) as im:
            im = im.convert("RGBA")
            bbox = im.getchannel("A").getbbox()
            if bbox:
                w = max(1, bbox[2] - bbox[0])
                h = max(1, bbox[3] - bbox[1])
                return w / float(h)
            return im.width / float(max(1, im.height))
    low = path_str.lower()
    if "start-flex-frontal" in low:
        return 2498.0 / 1450.0
    if "kit-startflex-02" in low or "kit" in low:
        return 3665.0 / 2139.0
    if "flex-01" in low or "impl" in low:
        return 792.0 / 2174.0
    if "ti-base" in low or "comp" in low:
        return 358.0 / 741.0
    return 1.5 if role == "MACRO_BENCH" else 0.45


def _normalize_ativos_heroi(campaign_content: dict[str, Any]) -> list[dict[str, Any]]:
    """Normaliza ativos do herói para lista ordenada (suporta lista dinâmica ou dict legado)."""
    if "ativos_heroi" in campaign_content and isinstance(campaign_content["ativos_heroi"], list):
        out: list[dict[str, Any]] = []
        for idx, item in enumerate(campaign_content["ativos_heroi"]):
            d = dict(item)
            d.setdefault("role", "MACRO_BENCH" if idx == 0 else "MICRO_CLINICAL")
            d.setdefault("nome", f"03_PRODUTO-PLANO-{idx + 1}")
            out.append(d)
        return out

    ativos = campaign_content.get("ativos", {})
    out = []
    if "kit" in ativos:
        out.append({"nome": "03_KIT-STARTFLEX", "role": "MACRO_BENCH", **ativos["kit"]})
    if "implante" in ativos:
        out.append({"nome": "03_IMPLANTE-FLEX", "role": "MICRO_CLINICAL", **ativos["implante"]})
    if "componente" in ativos:
        out.append({"nome": "03_COMPONENTE-TIBASE", "role": "MICRO_CLINICAL", **ativos["componente"]})
    return out


def compute_depth_planes(
    ativos_heroi: list[dict[str, Any]],
    hero_region: dict[str, Any],
) -> list[dict[str, Any]]:
    """
    Calcula N planos de profundidade dinâmicos (N ativos = N planos Z).

    Cada ativo recebe seu próprio plano_profundidade ('{i+1}_de_{N}'), z_order crescente,
    y_piso progressivamente avançado para frente da bancada, sombra individual e escala clínica real.
    """
    n_total = len(ativos_heroi)
    if n_total < 1:
        raise ValueError("ativos_heroi deve conter ao menos 1 ativo.")

    x0 = int(hero_region["x0"])
    x1 = int(hero_region["x1"])
    y_top = int(hero_region["y_top"])
    is_story = bool(hero_region.get("is_story", False))
    region_w = max(120, x1 - x0)

    # Modo vitrine horizontal ampla v7 para os 3 ativos oficiais (AC-077)
    nomes_set = {str(a.get("nome", "")) for a in ativos_heroi}
    if (
        n_total == 3
        and region_w >= 850
        and {"03_KIT-STARTFLEX", "03_IMPLANTE-FLEX", "03_COMPONENTE-TIBASE"}.issubset(nomes_set)
    ):
        by_name = {str(a["nome"]): a for a in ativos_heroi}
        dy = y_top - 416
        presets = [
            {
                "ativo": by_name["03_IMPLANTE-FLEX"],
                "role": "MICRO_CLINICAL",
                "vis_box": [884, 576 + dy, 986, 846 + dy],
                "y_piso": 846 + dy,
                "z_shadow": 20,
                "z_order": 21,
                "shadow_params": {
                    "center": [934.5, 846.0 + dy],
                    "width": 147,
                    "height": 50,
                    "blur_radius": 7,
                    "opacity": 0.68,
                    "blend": "Multiply",
                },
            },
            {
                "ativo": by_name["03_KIT-STARTFLEX"],
                "role": "MACRO_BENCH",
                "vis_box": [70, 416 + dy, 871, 885 + dy],
                "y_piso": 885 + dy,
                "z_shadow": 22,
                "z_order": 23,
                "shadow_params": {
                    "center": [396.0, 891.0 + dy],
                    "width": 712,
                    "height": 104,
                    "blur_radius": 7,
                    "opacity": 0.53,
                    "blend": "Multiply",
                },
            },
            {
                "ativo": by_name["03_COMPONENTE-TIBASE"],
                "role": "MICRO_CLINICAL",
                "vis_box": [749, 655 + dy, 862, 886 + dy],
                "y_piso": 886 + dy,
                "z_shadow": 24,
                "z_order": 25,
                "shadow_params": {
                    "center": [805.0, 890.0 + dy],
                    "width": 150,
                    "height": 50,
                    "blur_radius": 7,
                    "opacity": 0.62,
                    "blend": "Multiply",
                },
            },
        ]
        return [
            {
                "plano_index": idx + 1,
                "total_planos": 3,
                "plano_profundidade": f"{idx + 1}_de_3",
                "nome": str(pr["ativo"]["nome"]),
                "shadow_name": f"03_SOMBRA-PLANO-{idx + 1}",
                "path": str(pr["ativo"]["path"]),
                "role": pr["role"],
                "z_shadow": pr["z_shadow"],
                "z_order": pr["z_order"],
                "y_piso": pr["y_piso"],
                "vis_box": pr["vis_box"],
                "shadow_params": pr["shadow_params"],
            }
            for idx, pr in enumerate(presets)
        ]

    # Ordenar mantendo MACRO_BENCH nos planos traseiros e MICRO_CLINICAL à frente
    ordered = sorted(
        enumerate(ativos_heroi),
        key=lambda pair: (0 if pair[1].get("role") == "MACRO_BENCH" else 1, pair[0]),
    )

    macro_w_target = min(int(round(region_w * 0.88)), 801 if region_w >= 850 else (505 if is_story else 490))
    micro_h_base = 220 if is_story else 190
    micro_idx = 0
    macro_w_ref = macro_w_target

    sized_items: list[dict[str, Any]] = []
    for _, ativo in ordered:
        role = str(ativo.get("role", "MICRO_CLINICAL"))
        aspect = _resolve_asset_aspect(
            str(ativo["path"]),
            role,
            ativo.get("aspect_ratio"),
        )
        if role == "MACRO_BENCH":
            vw = macro_w_target
            vh = max(20, int(round(vw / aspect)))
            macro_w_ref = vw
        else:
            scale_decay = max(0.55, 0.84 ** micro_idx)
            vh = max(24, int(round(micro_h_base * scale_decay)))
            vw = max(16, int(round(vh * aspect)))
            if macro_w_ref <= 2.25 * vw:
                vw = max(16, int(macro_w_ref / 2.35))
                vh = max(24, int(round(vw / aspect)))
            micro_idx += 1
        sized_items.append({"ativo": ativo, "role": role, "vw": vw, "vh": vh})

    first_h = sized_items[0]["vh"]
    y_piso_base = int(hero_region.get("y_piso_base") or (y_top + first_h))
    default_passo = 148 if is_story else 120
    if n_total > 3:
        max_span = int(hero_region.get("max_depth_span", 360 if is_story else 270))
        passo_z = max(34, min(default_passo, max_span // max(1, n_total - 1)))
    else:
        passo_z = int(hero_region.get("passo_z", default_passo))

    planes: list[dict[str, Any]] = []
    n_micro_total = max(1, sum(1 for it in sized_items if it["role"] != "MACRO_BENCH"))
    micro_pos_idx = 0

    for idx, item in enumerate(sized_items):
        ativo = item["ativo"]
        vw = item["vw"]
        vh = item["vh"]
        y_piso = y_piso_base + idx * passo_z
        z_shadow = 20 + idx * 2
        z_product = 21 + idx * 2

        if idx == 0:
            px0 = x0
        else:
            # Distribuir planos frontais da direita para a esquerda em diagonal frontal dentro de x0..x1
            if n_micro_total == 1:
                px0 = x1 - vw
            else:
                # Primeiro micro na borda direita do palco, seguintes recuando suavemente em X para não colidirem
                right_anchor = x1 - vw
                left_anchor = max(x0 + int(round(region_w * 0.42)), x1 - int(round(region_w * 0.52)))
                frac = micro_pos_idx / float(max(1, n_micro_total - 1))
                # Alternar ou escalonar sem sobrepor > 25%
                if n_micro_total == 2:
                    px0 = right_anchor if micro_pos_idx == 0 else max(x0, right_anchor - vw - 14)
                else:
                    px0 = int(round(right_anchor - frac * max(0, right_anchor - left_anchor)))
                px0 = max(x0, min(x1 - vw, px0))
            micro_pos_idx += 1

        shadow_w = round(vw * (0.96 if item["role"] == "MACRO_BENCH" else 1.40))
        shadow_h = round(vw * (0.14 if item["role"] == "MACRO_BENCH" else 0.32))
        shadow_y = y_piso - 2 if item["role"] == "MACRO_BENCH" else y_piso + 4
        shadow_opacity = max(0.45, 0.66 - idx * 0.04)

        planes.append(
            {
                "plano_index": idx + 1,
                "total_planos": n_total,
                "plano_profundidade": f"{idx + 1}_de_{n_total}",
                "nome": str(ativo.get("nome") or f"03_PRODUTO-PLANO-{idx + 1}"),
                "shadow_name": f"03_SOMBRA-PLANO-{idx + 1}",
                "path": str(ativo["path"]),
                "role": item["role"],
                "z_shadow": z_shadow,
                "z_order": z_product,
                "y_piso": y_piso,
                "vis_box": [px0, y_piso - vh, px0 + vw, y_piso],
                "shadow_params": {
                    "center": [round(px0 + vw / 2.0, 1), shadow_y],
                    "width": shadow_w,
                    "height": shadow_h,
                    "blur_radius": 7,
                    "opacity": round(shadow_opacity, 2),
                    "blend": "Multiply",
                },
            }
        )
    return planes


def _append_footer_layers(
    anatomia_ir: Any,
    brand_ir: Any,
    campaign_content: dict[str, Any],
    is_story: bool,
    x_left: int,
    x_right: int,
    decisoes: list[Any],
    camadas: list[Any],
) -> None:
    """Anexa o rodapé tripartido padrão (06_LOGO-CONEXAO, 07_CTA-PILULA, 08_LEGAL)."""
    rodape_nodes = _find_nodes_by_role(anatomia_ir, ("rodape",))
    logo_nodes = [n for n in rodape_nodes if "logo" in n.id]
    footer_other = [n for n in rodape_nodes if "logo" not in n.id]

    for node in logo_nodes:
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="PRESERVAR_ANCORA_REMOVER_CONTAINER",
                acao="TRANSPILAR",
                anticorpos=["AC-017"],
                justificativa="Preserva logotipo no rodapé esquerdo (x=96) removendo container da referência.",
                rect_origem_norm=node.rect_norm,
                destino_camadas=["06_LOGO-CONEXAO"],
            )
        )

    for node in footer_other:
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="TRADUZIR_FECHAMENTO_CTA_E_LEGAL",
                acao="TRANSPILAR",
                anticorpos=["AC-025", "AC-033", "AC-035", "AC-076", "AC-080"],
                justificativa="Posiciona CTA único #D9BC6E no rodapé direito (x=984, align=right) alinhado ao eixo vertical do logo e rodapé 08_LEGAL #393939 centralizado em x=540.",
                rect_origem_norm=node.rect_norm,
                destino_camadas=[
                    "07_CTA-PILULA",
                    "05_CTA-TEXTO",
                    "08_LEGAL-DISCLAIMER",
                    "08_LEGAL-LINHA2",
                ],
            )
        )

    cta_h = 72 if is_story else 67
    cta_r = cta_h // 2
    cta_sz = 20 if is_story else 19
    cta_text = _sanitize_separator(str(campaign_content.get("cta", "CONHECER AS CONDIÇÕES"))).upper()

    logo_w = 270 if is_story else 258
    logo_h = round(logo_w * (815.0 / 3344.0))
    y_footer_center = 1620 if is_story else 1219.5

    camadas.append(
        C4.SceneLayerIR(
            nome="06_LOGO-CONEXAO",
            tipo="logo",
            z_order=60,
            params={
                "path": brand_ir.ativos_oficiais["logo_negativo"],
                "x": x_left,
                "y": round(y_footer_center - logo_h / 2.0),
                "width": logo_w,
                "height": logo_h,
                "container": "FORBIDDEN",
            },
        )
    )

    camadas.append(
        C4.SceneLayerIR(
            nome="07_CTA-PILULA",
            tipo="pill_cta",
            z_order=70,
            params={
                "x": x_right,
                "y": round(y_footer_center - cta_h / 2.0),
                "align": "right",
                "height": cta_h,
                "radius": cta_r,
                "padding_x": 38 if is_story else 36,
                "fill": "#D9BC6E",
                "text": cta_text,
                "font_weight": 700,
                "font_size": cta_sz,
                "text_color": "#0B1B3A",
                "tracking": 160,
                "text_layer_name": "05_CTA-TEXTO",
            },
        )
    )

    y_legal_1 = 1796 if is_story else 1326
    y_legal_2 = y_legal_1 + 26
    camadas.append(
        C4.SceneLayerIR(
            nome="08_LEGAL-DISCLAIMER",
            tipo="text_legal",
            z_order=80,
            params={
                "text": "Imagens meramente ilustrativas. Condições válidas durante a campanha ou enquanto durarem os estoques.",
                "x": 540,
                "y": y_legal_1,
                "align": "center",
                "weight": 400,
                "size": 16,
                "color": "#393939",
                "italic": False,
            },
        )
    )
    camadas.append(
        C4.SceneLayerIR(
            nome="08_LEGAL-LINHA2",
            tipo="text_legal_composite",
            z_order=81,
            params={
                "data_text": _sanitize_separator(str(campaign_content.get("data_legal", "nov • 2026"))),
                "copy_text": brand_ir.tipografia["legal"]["copyright"],
                "x_center": 540,
                "y": y_legal_2,
                "size": 16,
                "color": "#393939",
            },
        )
    )


def _build_split_assim_body(
    anatomia_ir: Any,
    brand_ir: Any,
    campaign_content: dict[str, Any],
    is_story: bool,
    x_left: int,
    x_right: int,
    decisoes: list[Any],
    camadas: list[Any],
    topo: dict[str, Any],
) -> list[dict[str, Any]]:
    """Transpila topologia split assimétrica (coluna esquerda editorial + vitrine direita + oferta bipartida)."""
    # 1. Coluna Esquerda Superior: Eyebrow (#DCE3EC para G22 >= 8.0), Título 2-runs e Subtítulo/Editorial
    y_eyebrow = 160 if is_story else 112
    eyebrow_text = _sanitize_separator(str(campaign_content.get("eyebrow", "BLACK FRIDAY NOVEMBRO • CLIENTES NOVOS")))
    eyebrow_sz = 15 if is_story else 13
    camadas.append(
        C4.SceneLayerIR(
            nome="05_EYEBROW-TOPO",
            tipo="text_mono",
            z_order=61,
            params={
                "text": eyebrow_text.upper(),
                "x": x_left,
                "y_top": y_eyebrow,
                "align": "left",
                "weight": 500,
                "size": eyebrow_sz,
                "color": "#FFFFFF",
                "tracking": 100,
            },
        )
    )

    for node in _find_nodes_by_role(anatomia_ir, ("titulo_display",)):
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="TRADUZIR_WORDART_SPLIT_ESQUERDA_2_RUNS",
                acao="TRANSPILAR",
                anticorpos=["AC-036", "AC-042", "AC-032", "AC-078"],
                justificativa="Preserva ancoragem à esquerda da topologia split convertendo escudo 3D para manchete plana 2-runs (zero dropShadow, zero viúvas).",
                rect_origem_norm=node.rect_norm,
                destino_camadas=["05_EYEBROW-TOPO", "04_TITULO"],
            )
        )

    y_titulo = 216 if is_story else 158
    titulo_sz = 56 if is_story else 52
    titulo_leading = round(titulo_sz * 1.15)
    titulo_runs = campaign_content.get(
        "titulo_runs",
        [
            {"text": "Economia real\n", "weight": 300, "color": "#E8EEF5"},
            {"text": "para começar\n", "weight": 300, "color": "#E8EEF5"},
            {"text": "com precisão.", "weight": 700, "color": "#FFFFFF"},
        ],
    )
    camadas.append(
        C4.SceneLayerIR(
            nome="04_TITULO",
            tipo="text_2runs",
            z_order=50,
            params={
                "x": x_left,
                "y": y_titulo,
                "align": "left",
                "max_w": 400.0,
                "size": titulo_sz,
                "leading": titulo_leading,
                "tracking": -4,
                "runs": titulo_runs,
                "shadow": None,
            },
        )
    )

    for node in _find_nodes_by_role(anatomia_ir, ("bloco_editorial",)):
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="PRESERVAR_EDITORIAL_COLUNA_ESQUERDA",
                acao="TRANSPILAR",
                anticorpos=["AC-032", "AC-036", "AC-076"],
                justificativa="Preserva bloco editorial na coluna esquerda (x=96) com texto clínico fiel à oferta e sem clichês festivos.",
                rect_origem_norm=node.rect_norm,
                destino_camadas=["05_SUBTITULO"],
            )
        )

    y_subtitulo = 472 if is_story else 390
    sub_sz = 25 if is_story else 23
    sub_text = _sanitize_separator(
        str(
            campaign_content.get(
                "subtitulo",
                "30 implantes Conexão + 1 Kit Cirúrgico Start Flex com condição estratégica de novembro.",
            )
        )
    )
    camadas.append(
        C4.SceneLayerIR(
            nome="05_SUBTITULO",
            tipo="text_2runs",
            z_order=51,
            params={
                "x": x_left,
                "y": y_subtitulo,
                "align": "left",
                "max_w": 390.0,
                "min_words_per_line": 2,
                "size": sub_sz,
                "leading": round(sub_sz * 1.32),
                "tracking": 0,
                "runs": [{"text": sub_text, "weight": 400, "color": "#DCE3EC"}],
                "shadow": None,
            },
        )
    )

    # 2. Coluna Direita: Vitrine em N planos dinâmicos (sem polaroid, sem colisão com coluna esquerda)
    ativos_heroi = _normalize_ativos_heroi(campaign_content)
    y_stage_top = 230 if is_story else 160
    hero_region = {
        "x0": 524,
        "x1": x_right,
        "y_top": y_stage_top,
        "is_story": is_story,
        "passo_z": 135 if is_story else 115,
    }
    planos_profundidade = compute_depth_planes(ativos_heroi, hero_region)

    hero_dest_layers: list[str] = []
    for pl in planos_profundidade:
        hero_dest_layers.extend([pl["shadow_name"], pl["nome"]])

    for node in _find_nodes_by_role(anatomia_ir, ("herois",)):
        diag = getattr(node, "diagnostico_0r_na_origem", {}) or {}
        acs = list(diag.get("anticorpos_acionados") or [])
        for ac in ("AC-015", "AC-022", "AC-023", "AC-028", "AC-044", "AC-045", "AC-046", "AC-070"):
            if ac not in acs:
                acs.append(ac)
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="VETAR_POLAROID_VITRINE_DIREITA_N_PLANOS",
                acao="TRANSPILAR",
                anticorpos=acs,
                justificativa=f"Remove moldura polaroid inclinada e posiciona vitrine direita (x=524..984) com {len(planos_profundidade)} planos dinâmicos e sombra de contato real.",
                rect_origem_norm=node.rect_norm,
                destino_camadas=hero_dest_layers,
            )
        )

    luz_cy = 440.0 if is_story else 340.0
    camadas.append(
        C4.SceneLayerIR(
            nome="02_LUZ-AZUL",
            tipo="light_fx",
            z_order=10,
            params={
                "path": brand_ir.ativos_oficiais["luz_azul_suave"],
                "center": [754.0, luz_cy],
                "width": 780,
                "height": 640,
                "blur_radius": 28,
                "opacity": 0.85,
            },
        )
    )

    for pl in planos_profundidade:
        sp = pl["shadow_params"]
        camadas.append(
            C4.SceneLayerIR(
                nome=pl["shadow_name"],
                tipo="shadow_contact",
                z_order=pl["z_shadow"],
                params={
                    "path": brand_ir.ativos_oficiais["sombra_contato"],
                    "center": sp["center"],
                    "width": sp["width"],
                    "height": sp["height"],
                    "blur_radius": sp["blur_radius"],
                    "opacity": sp["opacity"],
                    "blend": sp["blend"],
                },
            )
        )
        camadas.append(
            C4.SceneLayerIR(
                nome=pl["nome"],
                tipo="product",
                z_order=pl["z_order"],
                params={
                    "path": pl["path"],
                    "role": pl["role"],
                    "plano_profundidade": pl["plano_profundidade"],
                    "y_piso": pl["y_piso"],
                    "vis_box": pl["vis_box"],
                    "filters": "NONE",
                },
            )
        )

    # 3. Faixa de Oferta Bipartida Horizontal (cards sobrios B2B, sem caixas brancas)
    for node in _find_nodes_by_role(anatomia_ir, ("pilulas_beneficio",)):
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="TRADUZIR_OFERTA_BIPARTIDA_SOBRIA_B2B",
                acao="TRANSPILAR",
                anticorpos=["AC-032", "AC-033", "AC-035", "AC-040", "AC-076"],
                justificativa="Traduz blocos de oferta horizontais da referência para 2 superfícies escuras (#0D1B36 / #121E33) com destaque #D9BC6E e pílula discreta.",
                rect_origem_norm=node.rect_norm,
                destino_camadas=[
                    "05_CARD-OFERTA-ESQ",
                    "05_OFERTA-ESQ-IMPACTO",
                    "05_OFERTA-ESQ-LEGENDA",
                    "05_CARD-OFERTA-DIR",
                    "05_OFERTA-DIR-DE",
                    "05_OFERTA-DIR-POR",
                    "05_PILULA-BENEFICIO",
                ],
            )
        )

    card_y = 980 if is_story else 740
    card_h = 250 if is_story else 230
    card_gap = 20
    card_w = (x_right - x_left - card_gap) // 2  # 434 px
    esq_x0 = x_left
    esq_cx = esq_x0 + card_w // 2
    dir_x0 = x_left + card_w + card_gap
    dir_cx = dir_x0 + card_w // 2

    camadas.append(
        C4.SceneLayerIR(
            nome="05_CARD-OFERTA-ESQ",
            tipo="card_surface",
            z_order=52,
            params={
                "rect": [esq_x0, card_y, card_w, card_h],
                "radius": 18,
                "fill": "#0D1B36",
                "stroke_color": "#2A4365",
                "stroke_width": 2,
            },
        )
    )
    camadas.append(
        C4.SceneLayerIR(
            nome="05_CARD-OFERTA-DIR",
            tipo="card_surface",
            z_order=52,
            params={
                "rect": [dir_x0, card_y, card_w, card_h],
                "radius": 18,
                "fill": "#121E33",
                "stroke_color": "#2A4365",
                "stroke_width": 2,
            },
        )
    )

    desconto_txt = _sanitize_separator(str(campaign_content.get("desconto", "77% OFF")))
    titulo_oferta_txt = _sanitize_separator(str(campaign_content.get("titulo_oferta", "30 IMPLANTES + START FLEX")))
    bruto_txt = _sanitize_separator(str(campaign_content.get("bruto_total", "R$ 16.782,00")))
    preco_txt = _sanitize_separator(str(campaign_content.get("preco", "R$ 3.900,00")))
    pilula_txt = _sanitize_separator(str(campaign_content.get("pilula_beneficio", "KIT CIRÚRGICO + IMPLANTES"))).upper()

    camadas.append(
        C4.SceneLayerIR(
            nome="05_OFERTA-ESQ-IMPACTO",
            tipo="text_2runs",
            z_order=54,
            params={
                "x": esq_cx,
                "y": card_y + (52 if is_story else 44),
                "align": "center",
                "max_w": float(card_w - 40),
                "size": 68 if is_story else 64,
                "leading": 76,
                "tracking": -4,
                "container_name": "05_CARD-OFERTA-ESQ",
                "runs": [{"text": desconto_txt, "weight": 700, "color": "#D9BC6E"}],
                "shadow": None,
            },
        )
    )
    camadas.append(
        C4.SceneLayerIR(
            nome="05_OFERTA-ESQ-LEGENDA",
            tipo="text_mono",
            z_order=55,
            params={
                "text": titulo_oferta_txt.upper(),
                "x": esq_cx,
                "y_top": card_y + (152 if is_story else 138),
                "align": "center",
                "weight": 500,
                "size": 15 if is_story else 14,
                "color": "#DCE3EC",
                "tracking": 80,
                "container_name": "05_CARD-OFERTA-ESQ",
            },
        )
    )

    camadas.append(
        C4.SceneLayerIR(
            nome="05_OFERTA-DIR-DE",
            tipo="text_mono",
            z_order=54,
            params={
                "text": f"DE {bruto_txt}",
                "x": dir_cx,
                "y_top": card_y + (36 if is_story else 30),
                "align": "center",
                "weight": 400,
                "size": 16 if is_story else 15,
                "color": "#DCE3EC",
                "tracking": 100,
                "container_name": "05_CARD-OFERTA-DIR",
            },
        )
    )
    camadas.append(
        C4.SceneLayerIR(
            nome="05_OFERTA-DIR-POR",
            tipo="text_2runs",
            z_order=55,
            params={
                "x": dir_cx,
                "y": card_y + (76 if is_story else 66),
                "align": "center",
                "max_w": float(card_w - 36),
                "size": 42 if is_story else 38,
                "leading": 48,
                "tracking": -2,
                "container_name": "05_CARD-OFERTA-DIR",
                "runs": [
                    {"text": "POR ", "weight": 300, "color": "#DCE3EC"},
                    {"text": preco_txt, "weight": 700, "color": "#D9BC6E"},
                ],
                "shadow": None,
            },
        )
    )
    camadas.append(
        C4.SceneLayerIR(
            nome="05_PILULA-BENEFICIO",
            tipo="pill_outline",
            z_order=58,
            params={
                "x": dir_cx,
                "y": card_y + (164 if is_story else 148),
                "align": "center",
                "height": 40 if is_story else 36,
                "radius": 20 if is_story else 18,
                "padding_x": 20,
                "stroke_color": "#DCE3EC",
                "stroke_width": 1,
                "text": pilula_txt,
                "font_weight": 500,
                "font_size": 13 if is_story else 12,
                "text_color": "#FFFFFF",
                "tracking": 120,
                "text_layer_name": "05_PILULA-BENEFICIO-TEXTO",
                "container_name": "05_CARD-OFERTA-DIR",
            },
        )
    )
    return planos_profundidade


def transpile_anatomy_to_blueprint(
    anatomia_ir: Any,
    brand_ir: Any,
    campaign_content: dict[str, Any],
    canvas_format: str = "9x16",
) -> Any:
    """
    Transpila qualquer AnatomiaIR para SceneBlueprintIR aplicando a Constituição v0.2 e o Filtro 0R.

    Governa O QUÊ entra e ONDE cada zona fica a partir dos nós da anatomia,
    convertendo ornamentos de varejo e wordarts 3D para a sobriedade clínica B2B.
    """
    if canvas_format not in ("3x4", "9x16"):
        raise ValueError(f"Formato não suportado: {canvas_format}")

    is_story = canvas_format == "9x16"
    width = 1080
    height = 1920 if is_story else 1440

    x_left = int(brand_ir.grade["x_left"])
    x_right = int(brand_ir.grade["x_right"])
    safe_content_top, safe_content_bottom = brand_ir.grade["zona_segura_y"][canvas_format]["conteudo"]
    safe_legal_top, safe_legal_bottom = brand_ir.grade["zona_segura_y"][canvas_format]["legal"]

    decisoes: list[Any] = []
    camadas: list[Any] = []

    # 1. Fundo, Marca-d'água, Grão e Filetes Dourados (a partir de fundo_atmosfera)
    bg_nodes = _find_nodes_by_role(anatomia_ir, ("fundo_atmosfera",))
    for node in bg_nodes:
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="TRADUZIR_FUNDO_PARA_GRADIENTE_V02",
                acao="TRANSPILAR",
                anticorpos=["AC-001", "AC-048", "AC-049", "AC-052", "AC-074"],
                justificativa="Substitui fundo festivo da referência pelo gradiente v0.2 (#0A3A7A -> #0D0D0D) com dithering, marca-d'água e filetes metálicos 4-stops.",
                rect_origem_norm=node.rect_norm,
                destino_camadas=[
                    "01_FUNDO",
                    "01_MARCA-DAGUA",
                    "01_TEXTURA-GRAO",
                    "07_FILETE-TOPO",
                    "07_FILETE-DOURADO",
                ],
            )
        )

    camadas.append(
        C4.SceneLayerIR(
            nome="01_FUNDO",
            tipo="gradient_bg",
            z_order=1,
            params={
                "stops": brand_ir.gradiente_fundo["stops"],
                "dither": True,
            },
        )
    )

    wm_cfg = brand_ir.gradiente_fundo["marca_dagua"]
    scale_wm = wm_cfg["scale_pct_1920"] * (height / 1920.0)
    camadas.append(
        C4.SceneLayerIR(
            nome="01_MARCA-DAGUA",
            tipo="watermark",
            z_order=2,
            params={
                "path": wm_cfg["path"],
                "scale_pct": round(scale_wm, 2),
                "center": [wm_cfg["center_x_1080"], round(height * wm_cfg["center_y_ratio"], 1)],
                "rotate_deg": wm_cfg["rotate_deg"],
                "opacity": wm_cfg["opacity"],
            },
        )
    )

    camadas.append(
        C4.SceneLayerIR(
            nome="01_TEXTURA-GRAO",
            tipo="grain",
            z_order=3,
            params={
                "path": brand_ir.ativos_oficiais["textura_grao"],
            },
        )
    )

    esp = brand_ir.filete_dourado["espessuras"][canvas_format]
    camadas.append(
        C4.SceneLayerIR(
            nome="07_FILETE-TOPO",
            tipo="gold_bar",
            z_order=90,
            params={
                "rect": [0, 0, width, esp["topo_px"]],
                "stops": brand_ir.filete_dourado["stops"],
                "angle": 0,
            },
        )
    )
    camadas.append(
        C4.SceneLayerIR(
            nome="07_FILETE-DOURADO",
            tipo="gold_bar",
            z_order=91,
            params={
                "rect": [0, height - esp["base_px"], width, esp["base_px"]],
                "stops": brand_ir.filete_dourado["stops"],
                "angle": 0,
            },
        )
    )

    # 2. Vetar adornos periféricos e molduras inclinadas (Filtro 0R)
    for node in _find_nodes_by_role(anatomia_ir, ("adornos_perifericos",)):
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="VETAR_ORNAMENTO_VAREJO_FORA_DA_GRADE",
                acao="DESCARTAR",
                anticorpos=["AC-017", "AC-032"],
                justificativa="Ornamentos soltos nos cantos violam a grade 96..984, reduzem respiro >= 40% e quebram sobriedade clínica B2B.",
                rect_origem_norm=node.rect_norm,
                destino_camadas=[],
            )
        )

    for node in _find_nodes_by_role(anatomia_ir, ("frame_fundo",)):
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="VETAR_MOLDURA_INCLINADA",
                acao="DESCARTAR",
                anticorpos=["AC-044"],
                justificativa="Moldura branca inclinada é descartada para manter palco escuro limpo sem recorte artificial.",
                rect_origem_norm=node.rect_norm,
                destino_camadas=[],
            )
        )

    # Detectar topologia real a partir da AnatomiaIR (sem hardcode de rota)
    topo = _detectar_topologia(anatomia_ir)
    if topo["modo"] == "split_assim_esq_dir":
        planos_profundidade = _build_split_assim_body(
            anatomia_ir=anatomia_ir,
            brand_ir=brand_ir,
            campaign_content=campaign_content,
            is_story=is_story,
            x_left=x_left,
            x_right=x_right,
            decisoes=decisoes,
            camadas=camadas,
            topo=topo,
        )
        _append_footer_layers(
            anatomia_ir=anatomia_ir,
            brand_ir=brand_ir,
            campaign_content=campaign_content,
            is_story=is_story,
            x_left=x_left,
            x_right=x_right,
            decisoes=decisoes,
            camadas=camadas,
        )
        return C4.SceneBlueprintIR(
            esquema="legoloop-conexao-artes/scene-blueprint-ir/v7",
            peca=campaign_content.get("peca", "01_combo_start_flex"),
            formato=canvas_format,
            width=width,
            height=height,
            referencia_origem=anatomia_ir.referencia_arquivo,
            campanha=campaign_content.get("campanha", "BLACK FRIDAY NOVEMBRO"),
            decisoes_filtro_0r=decisoes,
            camadas=camadas,
            planos_profundidade=planos_profundidade,
            metricas_alvo={
                "contraste_min_wcag": brand_ir.gates["contraste_min_wcag"],
                "dourado_max_pct": brand_ir.gates["dourado_max_pct"],
                "pilula_erro_centro_max_px": brand_ir.gates["pilula_erro_centro_max_px"],
                "respiro_min_pct": brand_ir.grade["respiro_min_pct"],
                "margem_min_px": x_left,
            },
        )
    # 3. Topo Centralizado (placa_kicker -> 05_EYEBROW-TOPO)
    kicker_nodes = _find_nodes_by_role(anatomia_ir, ("placa_kicker",))
    kicker_node = kicker_nodes[0] if kicker_nodes else None
    kicker_align = getattr(kicker_node, "alinhamento", "center") if kicker_node else "center"
    for node in kicker_nodes:
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="TRANSPILAR_KICKER_CENTRALIZADO_TOPO",
                acao="TRANSPILAR",
                anticorpos=["AC-003", "AC-076"],
                justificativa="Converte placa kicker 3D para eyebrow técnico plano em JetBrains Mono centralizado no topo da zona segura.",
                rect_origem_norm=node.rect_norm,
                destino_camadas=["05_EYEBROW-TOPO"],
            )
        )

    y_eyebrow = 160 if is_story else 112
    eyebrow_text = _sanitize_separator(str(campaign_content.get("eyebrow", "CIRURGIA GUIADA • BLACK FRIDAY")))
    eyebrow_sz = 18 if is_story else 15
    camadas.append(
        C4.SceneLayerIR(
            nome="05_EYEBROW-TOPO",
            tipo="text_mono",
            z_order=61,
            params={
                "text": eyebrow_text.upper(),
                "x": width // 2 if kicker_align == "center" else x_left,
                "y_top": y_eyebrow,
                "align": kicker_align,
                "weight": 500,
                "size": eyebrow_sz,
                "color": "#D9BC6E",
                "tracking": 200,
            },
        )
    )

    # 4. Manchete Editorial Centralizada em 2 Runs + Subtítulo (titulo_display)
    title_nodes = _find_nodes_by_role(anatomia_ir, ("titulo_display",))
    title_node = title_nodes[0] if title_nodes else None
    title_align = getattr(title_node, "alinhamento", "center") if title_node else "center"
    for node in title_nodes:
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="TRADUZIR_WORDART_PARA_EDITORIAL_2_RUNS",
                acao="TRANSPILAR",
                anticorpos=["AC-036", "AC-042", "AC-032", "AC-078"],
                justificativa="Converte wordart 3D inflado para manchete editorial plana 2-runs centralizada em x=540 escalada ~1.20x (zero dropShadow, zero viúvas).",
                rect_origem_norm=node.rect_norm,
                destino_camadas=["04_TITULO", "05_SUBTITULO"],
            )
        )

    y_titulo = 224 if is_story else 168
    titulo_sz = 68 if is_story else 62
    titulo_leading = round(titulo_sz * 1.13)
    titulo_runs = campaign_content.get(
        "titulo_runs",
        [
            {"text": "Precisão ", "weight": 300, "color": "#DCE3EC"},
            {"text": "clínica", "weight": 700, "color": "#FFFFFF"},
            {"text": " com\ncondições de ", "weight": 300, "color": "#DCE3EC"},
            {"text": "novembro.", "weight": 700, "color": "#FFFFFF"},
        ],
    )
    title_x = width // 2 if title_align == "center" else x_left
    camadas.append(
        C4.SceneLayerIR(
            nome="04_TITULO",
            tipo="text_2runs",
            z_order=50,
            params={
                "x": title_x,
                "y": y_titulo,
                "align": title_align,
                "max_w": round((x_right - x_left) * 0.92, 1),
                "size": titulo_sz,
                "leading": titulo_leading,
                "tracking": -5,
                "runs": titulo_runs,
                "shadow": None,
            },
        )
    )

    titulo_h_est = titulo_leading * 2
    y_subtitulo = 400 if is_story else 313
    sub_sz = 28 if is_story else 26
    sub_text = _sanitize_separator(
        str(campaign_content.get("subtitulo", "Condições especiais em implantes, kits e componentes"))
    )
    camadas.append(
        C4.SceneLayerIR(
            nome="05_SUBTITULO",
            tipo="text_2runs",
            z_order=51,
            params={
                "x": title_x,
                "y": y_subtitulo,
                "align": title_align,
                "max_w": round((x_right - x_left) * 0.92, 1),
                "size": sub_sz,
                "leading": round(sub_sz * 1.25),
                "tracking": 0,
                "runs": [{"text": sub_text, "weight": 500, "color": "#FFFFFF"}],
                "shadow": None,
            },
        )
    )

    # 5. Halo de fundo -> Luz de palco azul ampla atrás da vitrine horizontal
    for node in _find_nodes_by_role(anatomia_ir, ("halo_fundo",)):
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="SUBSTITUIR_HALO_FESTIVO_POR_LUZ_PALCO_AZUL",
                acao="TRANSPILAR",
                anticorpos=["AC-032", "AC-044", "AC-077"],
                justificativa="Remove halo natalino atrás do título e aplica luz azul ampla atrás da vitrine horizontal.",
                rect_origem_norm=node.rect_norm,
                destino_camadas=["02_LUZ-AZUL"],
            )
        )

    # 6. Vitrine Horizontal Ampla (x=70..986): N Planos de Profundidade Dinâmicos (N ativos = N planos Z)
    ativos_heroi = _normalize_ativos_heroi(campaign_content)
    y_stage_top = 540 if is_story else 416
    hero_region = {
        "x0": 70,
        "x1": 986,
        "y_top": y_stage_top,
        "is_story": is_story,
    }
    planos_profundidade = compute_depth_planes(ativos_heroi, hero_region)

    hero_dest_layers: list[str] = []
    for pl in planos_profundidade:
        hero_dest_layers.extend([pl["shadow_name"], pl["nome"]])

    hero_nodes = _find_nodes_by_role(anatomia_ir, ("herois",))
    for node in hero_nodes:
        diag = getattr(node, "diagnostico_0r_na_origem", {}) or {}
        acs = list(diag.get("anticorpos_acionados") or [])
        for ac in ("AC-015", "AC-022", "AC-023", "AC-028", "AC-044", "AC-045", "AC-046", "AC-077"):
            if ac not in acs:
                acs.append(ac)
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="TRADUZIR_VITRINE_HORIZONTAL_ESCALA_CLINICA_REAL",
                acao="TRANSPILAR",
                anticorpos=acs,
                justificativa=f"Vitrine horizontal ampla (x=70..986) com {len(planos_profundidade)} planos de profundidade dinâmicos (N ativos = N planos Z) e sombras Multiply individuais.",
                rect_origem_norm=node.rect_norm,
                destino_camadas=hero_dest_layers,
            )
        )

    luz_cy = 740.0 if is_story else 620.0
    camadas.append(
        C4.SceneLayerIR(
            nome="02_LUZ-AZUL",
            tipo="light_fx",
            z_order=10,
            params={
                "path": brand_ir.ativos_oficiais["luz_azul_suave"],
                "center": [382.0, luz_cy],
                "width": 1216,
                "height": 760,
                "blur_radius": 28,
                "opacity": 0.95,
            },
        )
    )

    for pl in planos_profundidade:
        sp = pl["shadow_params"]
        camadas.append(
            C4.SceneLayerIR(
                nome=pl["shadow_name"],
                tipo="shadow_contact",
                z_order=pl["z_shadow"],
                params={
                    "path": brand_ir.ativos_oficiais["sombra_contato"],
                    "center": sp["center"],
                    "width": sp["width"],
                    "height": sp["height"],
                    "blur_radius": sp["blur_radius"],
                    "opacity": sp["opacity"],
                    "blend": sp["blend"],
                },
            )
        )
        camadas.append(
            C4.SceneLayerIR(
                nome=pl["nome"],
                tipo="product",
                z_order=pl["z_order"],
                params={
                    "path": pl["path"],
                    "role": pl["role"],
                    "plano_profundidade": pl["plano_profundidade"],
                    "y_piso": pl["y_piso"],
                    "vis_box": pl["vis_box"],
                    "filters": "NONE",
                },
            )
        )

    # 6b. Faixa Inferior do Miolo em 2 Colunas Equilibradas (AC-079)
    # Coluna esquerda: 05_OFERTA-TAG centralizada exatamente acima de 05_PILULA-BENEFICIO
    for node in _find_nodes_by_role(anatomia_ir, ("pilulas_beneficio",)):
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="TRADUZIR_BADGE_OFERTA_PARA_GRADE",
                acao="TRANSPILAR",
                anticorpos=["AC-032", "AC-033", "AC-035", "AC-040", "AC-076", "AC-079"],
                justificativa="Posiciona 05_PILULA-BENEFICIO na coluna esquerda abaixo da vitrine com 05_OFERTA-TAG centralizada exatamente acima.",
                rect_origem_norm=node.rect_norm,
                destino_camadas=["05_PILULA-BENEFICIO"],
            )
        )

    left_col_cx = 321
    y_tag_left = 1230 if is_story else 975
    y_pilula_tag = 1272 if is_story else 1013
    pill_tag_h = 44 if is_story else 39
    pill_tag_text = _sanitize_separator(
        str(campaign_content.get("pilula_beneficio", "LINHA CIRÚRGICA • IMPLANTES E KITS"))
    ).upper()
    camadas.append(
        C4.SceneLayerIR(
            nome="05_PILULA-BENEFICIO",
            tipo="pill_outline",
            z_order=58,
            params={
                "x": left_col_cx,
                "y": y_pilula_tag,
                "align": "center",
                "height": pill_tag_h,
                "radius": pill_tag_h // 2,
                "padding_x": 24 if is_story else 20,
                "stroke_color": "#DCE3EC",
                "stroke_width": 1,
                "text": pill_tag_text,
                "font_weight": 500,
                "font_size": 15 if is_story else 13,
                "text_color": "#FFFFFF",
                "tracking": 160,
                "text_layer_name": "05_PILULA-BENEFICIO-TEXTO",
            },
        )
    )

    # 7. Coluna Direita (x=609..984, max_w=375): 05_OFERTA-IMPACTO + 05_OFERTA-APOIO
    editorial_nodes = _find_nodes_by_role(anatomia_ir, ("bloco_editorial",))
    for node in editorial_nodes:
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="TRANSPILAR_BLOCO_EDITORIAL_2_COLUNAS_INFERIOR",
                acao="TRANSPILAR",
                anticorpos=["AC-032", "AC-036", "AC-076", "AC-079"],
                justificativa="Faixa inferior em 2 colunas: tag à esquerda centralizada sobre a pílula e oferta impacto/apoio à direita (x=609..984) com destaque dourado #D9BC6E.",
                rect_origem_norm=node.rect_norm,
                destino_camadas=["05_OFERTA-TAG", "05_OFERTA-IMPACTO", "05_OFERTA-APOIO"],
            )
        )

    ed_x = 609
    ed_max_w = x_right - ed_x  # 375 px dentro de 609..984
    y_impacto = 1200 if is_story else 949
    tag_color = "#D9BC6E"

    oferta_eyebrow = _sanitize_separator(
        str(campaign_content.get("oferta_eyebrow", "CONDIÇÕES DE NOVEMBRO"))
    )
    oferta_impacto_runs = campaign_content.get(
        "oferta_impacto_runs",
        [
            {"text": "Até ", "weight": 300, "color": "#DCE3EC"},
            {"text": "77% OFF", "weight": 700, "color": "#D9BC6E"},
        ],
    )
    oferta_apoio = _sanitize_separator(
        str(
            campaign_content.get(
                "oferta_apoio",
                "Combos cirúrgicos completos e reposição programada para sua clínica.",
            )
        )
    )
    tag_sz = 17 if is_story else 15
    impacto_sz = 67
    apoio_sz = 28 if is_story else 25

    camadas.append(
        C4.SceneLayerIR(
            nome="05_OFERTA-TAG",
            tipo="text_mono",
            z_order=55,
            params={
                "text": oferta_eyebrow.upper(),
                "x": left_col_cx,
                "y_top": y_tag_left,
                "align": "center",
                "weight": 700,
                "size": tag_sz,
                "color": tag_color,
                "tracking": 160,
            },
        )
    )
    camadas.append(
        C4.SceneLayerIR(
            nome="05_OFERTA-IMPACTO",
            tipo="text_2runs",
            z_order=56,
            params={
                "x": ed_x,
                "y": y_impacto,
                "align": "left",
                "max_w": ed_max_w,
                "size": impacto_sz,
                "leading": round(impacto_sz * 1.15),
                "tracking": -4,
                "runs": oferta_impacto_runs,
                "shadow": None,
            },
        )
    )
    y_apoio = 1296 if is_story else 1030
    camadas.append(
        C4.SceneLayerIR(
            nome="05_OFERTA-APOIO",
            tipo="text_2runs",
            z_order=57,
            params={
                "x": ed_x,
                "y": y_apoio,
                "align": "left",
                "max_w": ed_max_w,
                "min_words_per_line": 2,
                "size": apoio_sz,
                "leading": round(apoio_sz * 1.30),
                "tracking": 0,
                "runs": [{"text": oferta_apoio, "weight": 400, "color": "#DCE3EC"}],
                "shadow": None,
            },
        )
    )

    # 8. Rodapé Tripartido (rodape_logo ESQ + rodape_cta DIR + rodape_legal BASE/CENTRO)
    rodape_nodes = _find_nodes_by_role(anatomia_ir, ("rodape",))
    logo_nodes = [n for n in rodape_nodes if "logo" in n.id]
    footer_other = [n for n in rodape_nodes if "logo" not in n.id]

    for node in logo_nodes:
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="PRESERVAR_ANCORA_REMOVER_CONTAINER",
                acao="TRANSPILAR",
                anticorpos=["AC-017"],
                justificativa="Preserva logotipo no rodapé esquerdo (x=96) removendo container verde da referência.",
                rect_origem_norm=node.rect_norm,
                destino_camadas=["06_LOGO-CONEXAO"],
            )
        )

    for node in footer_other:
        decisoes.append(
            C4.Filtro0RDecision(
                node_id=node.id,
                papel_anatomia=node.papel_composicional,
                regra_0r="TRADUZIR_FECHAMENTO_CTA_E_LEGAL",
                acao="TRANSPILAR",
                anticorpos=["AC-025", "AC-033", "AC-035", "AC-076"],
                justificativa="Posiciona CTA #D9BC6E no rodapé direito (x=984, align=right) alinhado ao eixo vertical do logo e rodapé 08_LEGAL #393939 centralizado em x=540.",
                rect_origem_norm=node.rect_norm,
                destino_camadas=[
                    "07_CTA-PILULA",
                    "05_CTA-TEXTO",
                    "08_LEGAL-DISCLAIMER",
                    "08_LEGAL-LINHA2",
                ],
            )
        )

    cta_h = 72 if is_story else 67
    cta_r = cta_h // 2
    cta_sz = 20 if is_story else 19
    cta_text = _sanitize_separator(str(campaign_content.get("cta", "CONHECER AS CONDIÇÕES"))).upper()

    logo_w = 270 if is_story else 258
    logo_h = round(logo_w * (815.0 / 3344.0))

    y_footer_center = 1620 if is_story else 1219.5

    camadas.append(
        C4.SceneLayerIR(
            nome="06_LOGO-CONEXAO",
            tipo="logo",
            z_order=60,
            params={
                "path": brand_ir.ativos_oficiais["logo_negativo"],
                "x": x_left,
                "y": round(y_footer_center - logo_h / 2.0),
                "width": logo_w,
                "height": logo_h,
                "container": "FORBIDDEN",
            },
        )
    )

    camadas.append(
        C4.SceneLayerIR(
            nome="07_CTA-PILULA",
            tipo="pill_cta",
            z_order=70,
            params={
                "x": x_right,
                "y": round(y_footer_center - cta_h / 2.0),
                "align": "right",
                "height": cta_h,
                "radius": cta_r,
                "padding_x": 38 if is_story else 36,
                "fill": "#D9BC6E",
                "text": cta_text,
                "font_weight": 700,
                "font_size": cta_sz,
                "text_color": "#0B1B3A",
                "tracking": 160,
                "text_layer_name": "05_CTA-TEXTO",
            },
        )
    )

    # Rodapé Legal (08_LEGAL) abaixo da barra logo+CTA e acima do filete dourado
    y_legal_1 = 1796 if is_story else 1326
    y_legal_2 = y_legal_1 + 26
    camadas.append(
        C4.SceneLayerIR(
            nome="08_LEGAL-DISCLAIMER",
            tipo="text_legal",
            z_order=80,
            params={
                "text": "Imagens meramente ilustrativas. Condições válidas durante a campanha ou enquanto durarem os estoques.",
                "x": 540,
                "y": y_legal_1,
                "align": "center",
                "weight": 400,
                "size": 16,
                "color": "#393939",
                "italic": False,
            },
        )
    )
    camadas.append(
        C4.SceneLayerIR(
            nome="08_LEGAL-LINHA2",
            tipo="text_legal_composite",
            z_order=81,
            params={
                "data_text": _sanitize_separator(str(campaign_content.get("data_legal", "nov • 2026"))),
                "copy_text": brand_ir.tipografia["legal"]["copyright"],
                "x_center": 540,
                "y": y_legal_2,
                "size": 16,
                "color": "#393939",
            },
        )
    )

    return C4.SceneBlueprintIR(
        esquema="legoloop-conexao-artes/scene-blueprint-ir/v7",
        peca=campaign_content.get("peca", "00_capa"),
        formato=canvas_format,
        width=width,
        height=height,
        referencia_origem=anatomia_ir.referencia_arquivo,
        campanha=campaign_content.get("campanha", "BLACK FRIDAY NOVEMBRO"),
        decisoes_filtro_0r=decisoes,
        camadas=camadas,
        planos_profundidade=planos_profundidade,
        metricas_alvo={
            "contraste_min_wcag": brand_ir.gates["contraste_min_wcag"],
            "dourado_max_pct": brand_ir.gates["dourado_max_pct"],
            "pilula_erro_centro_max_px": brand_ir.gates["pilula_erro_centro_max_px"],
            "respiro_min_pct": brand_ir.grade["respiro_min_pct"],
            "margem_min_px": x_left,
        },
    )
