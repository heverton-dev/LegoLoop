#!/usr/bin/env python3
"""Contratos IR da Capa (v3): 01_anatomia_capa, 02_brand_constitution, 03_scene_blueprint_capa."""
from __future__ import annotations

import importlib.util
import json
import re
import sys
import time
from pathlib import Path
from typing import Any

from google import genai
from google.genai import types
from PIL import Image

SCRIPTS_DIR = Path(__file__).resolve().parent
MODELOS_IR = [
    "gemini-3.5-flash-lite",
    "gemini-flash-latest",
    "gemini-3.5-flash",
    "gemini-3.1-flash-lite",
    "gemini-3-flash-preview",
]

LOGO_OFICIAL = Path(
    r"F:\02--imagens-de-produtos\00--biblioteca-oficial\logos\2026-12-04_logo-horizontal-negativo.png"
)
SIMBOLO_OFICIAL = Path(
    r"F:\02--imagens-de-produtos\00--biblioteca-oficial\logos\2026-12-04_simbolo-conexao.png"
)


def _carregar_mod(nome: str, arquivo: str):
    spec = importlib.util.spec_from_file_location(nome, SCRIPTS_DIR / arquivo)
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    sys.modules[nome] = mod
    spec.loader.exec_module(mod)
    return mod


ANAT_V2 = _carregar_mod("anatomia_vlm_v2_base", "2026-12-08_anatomia_vlm.py")

PROMPT_ANATOMIA_IR = ANAT_V2.PROMPT_VLM + """

EXTENSÃO OBRIGATÓRIA IR (v3) — inclua também estes 4 blocos descritivos telegráficos na raiz do JSON:
- "scene_lighting_ir": {
    "key_light_angle_deg": float (ex: -42.0 para top-left),
    "ambient_mood": string telegráfica (ex: "warm_dramatic_studio"),
    "has_orbital_halo_behind_title": {"present": boolean, "rect_norm": [x0, y0, x1, y1] ou null},
    "floor_contact_y_norm": float (0.0..1.0),
    "depth_vignette": string telegráfica (ex: "radial_edge_darkening")
  }
- "hero_blocking_ir": {
    "cluster_archetype": string (ex: "triangular_pyramid_grounded"),
    "camera_elevation": "heroic_slight_low" | "eye_level",
    "overlap_choreography": string telegráfica explicando âncora na base, oclusão entre planos e interação com pílulas,
    "has_hard_photo_frame": boolean (false se recorte 3D integrado à cena, true apenas se houver moldura polaroid real)
  }
- "typography_ir": {
    "h1_cap_height_norm": float (ex: 0.14),
    "h1_visual_weight": "heavy_3d_extruded" | "bold_flat",
    "hierarchy_ratios": {"h1_to_lead": float, "lead_to_body": float, "h1_to_pill": float},
    "pill_angles_deg": [float, ...] (ângulos reais das pílulas na referência, ex: [-8.0, -3.5])
  }
- "peripheral_ornaments_ir": [
    {
      "id": string,
      "rect_norm": [x0, y0, x1, y1],
      "angulo_deg": float,
      "dof_blur_px": float,
      "flow_3d_prompt": string técnica curta para render PBR 3D
    }
  ]
"""

PROMPT_BLUEPRINT_TEMPLATE = """Você é o Diretor de Arte Sênior e Arquiteto de Cena 3D da marca odontológica Conexão.
Sua missão é traduzir a anatomia da referência + a constituição inviolável da marca + os ativos reais para um contrato JSON estrito `03_scene_blueprint_capa.ir.json`.

REGRAS INVIOLÁVEIS:
1. Retorne APENAS JSON válido, sem markdown ou texto extra.
2. NUNCA crie `frame_fundo` retangular chapado atrás do herói (`has_hard_photo_frame: false`). Use profundidade de estúdio: `orbital_halo` sutil atrás do H1 + `studio_pedestal_glow` radial atrás do cluster + piso escuro ancorado.
3. Cluster 3D coeso dos 3 produtos na coluna esquerda (`x: 0.04..0.53`):
   - `base_anchor` (estojo `start-flex-frontal`): ancorado na base esquerda acima do rodapé (`y_bottom ~ 0.855` em 3:4), rotação ~ `+1.5` graus, com sombra de contato no piso.
   - `protagonist_vertical` (implante `flex-01_u02`): ergue-se atrás/acima do estojo, rotação ~ `-4.5` graus, com extremidade inferior sobreposta pelo topo traseiro do estojo em `10%..18%` (`overlap_ratio_vertical` entre 0.10 e 0.18), SEM cobrir os itens coloridos nem o texto `START FLEX`.
   - `lateral_balance` (componente `ti-base-s-e-l-juntos_u04`): flanco direito do implante, rotação ~ `+5.0` graus, escala subordinada, recuado em profundidade, formando silhueta piramidal triangular.
4. Pílulas de benefício (exatamente 2):
   - Textos: `"ATÉ 77% DE DESCONTO"` e `"SOLICITE SUA PROPOSTA"`.
   - Ângulos vivos derivados da referência (`typography_ir.pill_angles_deg`, ex: `-8.0` e `-3.5`), cruzando sutilmente a cintura/lateral do cluster sem tapar `START FLEX`.
   - Preenchimento marinho profundo `#071636` com borda dourada `#D9BC6E` 2px (NUNCA preenchimento dourado chapado!).
5. Logo oficial no rodapé: `container: "FORBIDDEN"` (100% livre, sem caixa ou pílula).
6. Tipografia mobile-first (1080w): H1 >= 96px (`"BLACK FRIDAY\\nNOVEMBRO"`), Kicker >= 22px (`"BLACK FRIDAY • CONEXÃO"`), Lead >= 38px, Corpo >= 26px, Pílulas/CTA >= 21px.

DADOS DE ENTRADA:
- Anatomia IR da Referência:
{anatomia_json}

- Constituição da Marca:
{brand_json}

- Ativos Reais da Capa (dimensões e zonas protegidas):
{ativos_json}

- Copy Oficial da Capa:
{copy_json}

FORMATO JSON OBRIGATÓRIO DE SAÍDA:
{{
  "esquema": "legoloop-conexao-artes/scene-blueprint-ir/v3",
  "peca": "00_capa",
  "hero_cluster_3d": {{
    "archetype": "triangular_pyramid_grounded",
    "has_hard_photo_frame": false,
    "cluster_zone_norm": [0.04, 0.34, 0.54, 0.87],
    "overlap_ratio_vertical": 0.14,
    "studio_pedestal_glow": {{"center_norm": [0.27, 0.60], "radius_norm": 0.34, "color": "#1B56B5", "opacity": 0.55}},
    "orbital_halo": {{"present": true, "center_norm": [0.50, 0.24], "radius_norm": 0.24, "opacity": 0.28}},
    "pbr_lighting": {{
      "key_light_angle_deg": -42.0,
      "core_shadow_opacity": 0.42,
      "rim_light_color": "#8CC0FF",
      "rim_specular_color": "#E8D48B",
      "rim_light_opacity": 0.62
    }},
    "products": {{
      "base_anchor": {{"asset_key": "apoio_base", "x_center_norm": 0.25, "y_bottom_norm": 0.86, "width_norm": 0.39, "height_norm": 0.27, "rotation_deg": 1.5, "z_order": 42}},
      "protagonist_vertical": {{"asset_key": "principal", "x_center_norm": 0.25, "y_top_norm": 0.345, "width_norm": 0.24, "height_norm": 0.42, "rotation_deg": -4.5, "z_order": 40}},
      "lateral_balance": {{"asset_key": "apoio_lat", "x_center_norm": 0.43, "y_center_norm": 0.51, "width_norm": 0.12, "height_norm": 0.16, "rotation_deg": 5.0, "z_order": 41}}
    }}
  }},
  "typography_layout": {{
    "kicker": {{"text": "BLACK FRIDAY • CONEXÃO", "y_top_norm": 0.068, "font_px_1080w": 24, "tracking": 80}},
    "h1_display": {{"text": "BLACK FRIDAY\\nNOVEMBRO", "y_top_norm": 0.132, "font_px_1080w": 106, "tracking": -20, "leading_ratio": 0.93, "extrusion_color": "#020611"}},
    "editorial_column": {{
      "x_left_norm": 0.555,
      "x_right_norm": 0.948,
      "y_top_norm": 0.41,
      "lead_text": "CONDIÇÕES EXCLUSIVAS\\nNO SEU CONSULTÓRIO!",
      "lead_px_1080w": 40,
      "body_text": "Condições especiais em implantes, kits cirúrgicos e componentes.",
      "body_px_1080w": 27
    }},
    "pills": [
      {{"id": "pilula_1", "text": "ATÉ 77% DE DESCONTO", "center_norm": [0.31, 0.585], "width_norm": 0.39, "height_px_1080w": 56, "angle_deg": -8.0, "font_px_1080w": 22}},
      {{"id": "pilula_2", "text": "SOLICITE SUA PROPOSTA", "center_norm": [0.34, 0.652], "width_norm": 0.40, "height_px_1080w": 56, "angle_deg": -3.5, "font_px_1080w": 22}}
    ],
    "footer": {{
      "y_top_norm": 0.895,
      "logo_container": "FORBIDDEN",
      "logo_center_norm": [0.19, 0.935],
      "logo_width_norm": 0.27,
      "legal_center_norm": [0.50, 0.935],
      "legal_text": "nov • 2026 • Imagens ilustrativas.\\n© Conexão Sistema de Próteses LTDA.",
      "cta_center_norm": [0.81, 0.935],
      "cta_width_norm": 0.29,
      "cta_text": "CONHECER AS CONDIÇÕES",
      "cta_px_1080w": 21
    }}
  }},
  "peripheral_ornaments": [
    {{"id": "adorno_sup_esq", "asset_key": "moeda_topo_esq_3d", "center_norm": [0.09, 0.08], "size_norm": 0.19, "angle_deg": -14.0, "dof_blur_px": 2.5}},
    {{"id": "adorno_sup_dir", "asset_key": "moeda_topo_dir_3d", "center_norm": [0.91, 0.075], "size_norm": 0.17, "angle_deg": 18.0, "dof_blur_px": 2.0}},
    {{"id": "adorno_meio_dir", "asset_key": "moeda_foco_3d", "center_norm": [0.89, 0.37], "size_norm": 0.125, "angle_deg": -8.0, "dof_blur_px": 1.0}}
  ]
}}
"""


def _limpar_json(texto: str) -> dict[str, Any]:
    t = texto.strip()
    m = re.search(r"```(?:json)?\s*(\{.*\})\s*```", t, flags=re.DOTALL)
    if m:
        t = m.group(1)
    else:
        i0, i1 = t.find("{"), t.rfind("}")
        if i0 != -1 and i1 > i0:
            t = t[i0 : i1 + 1]
    return json.loads(t)


def _chamar_gemini_json(contents: list[Any], api_key: str, validador) -> tuple[dict[str, Any], str]:
    """Chama Gemini com retry/backoff e Fail-Fast explícito."""
    client = genai.Client(api_key=api_key, http_options=types.HttpOptions(timeout=90000))
    erros: list[str] = []
    for modelo in MODELOS_IR:
        for tentativa in range(3):
            try:
                print(f"[IR] Chamando {modelo} (tentativa {tentativa+1})...", flush=True)
                resp = client.models.generate_content(
                    model=modelo,
                    contents=contents,
                    config=types.GenerateContentConfig(
                        temperature=0.12,
                        response_mime_type="application/json",
                    ),
                )
                if not resp.text:
                    raise RuntimeError("Resposta vazia do modelo")
                dados = _limpar_json(resp.text)
                validador(dados)
                print(f"[IR] OK via {modelo}", flush=True)
                return dados, modelo
            except Exception as exc:
                msg = f"{modelo}[t{tentativa+1}]: {type(exc).__name__}: {exc}"
                print(f"[IR] Erro: {msg[:180]}", flush=True)
                erros.append(msg)
                if tentativa < 2:
                    time.sleep(1.5 * (2**tentativa))
    raise RuntimeError("Fail-Fast Gemini IR (fallback CV proibido): " + " | ".join(erros))


def _validar_anatomia_ir(d: dict[str, Any]) -> None:
    obrigatorios = (
        "titulo_display",
        "herois",
        "scene_lighting_ir",
        "hero_blocking_ir",
        "typography_ir",
        "peripheral_ornaments_ir",
    )
    faltantes = [k for k in obrigatorios if k not in d]
    if faltantes:
        raise RuntimeError(f"Anatomia IR incompleta, faltam: {faltantes}")


def _validar_blueprint_ir(d: dict[str, Any]) -> None:
    for k in ("hero_cluster_3d", "typography_layout", "peripheral_ornaments"):
        if k not in d:
            raise RuntimeError(f"Blueprint IR incompleto, falta: {k}")
    hc = d["hero_cluster_3d"]
    if hc.get("has_hard_photo_frame") is not False:
        raise RuntimeError("Blueprint IR violou regra: has_hard_photo_frame deve ser false")
    ft = d["typography_layout"].get("footer") or {}
    if ft.get("logo_container") != "FORBIDDEN":
        raise RuntimeError("Blueprint IR violou regra: logo_container deve ser FORBIDDEN")


def gerar_anatomia_ir(
    ref_img: str | Path,
    out_json: str | Path,
    out_overlay: str | Path,
) -> dict[str, Any]:
    """Gera Artefato 1: 01_anatomia_capa.ir.json + 01_overlay_anatomia_capa.png."""
    img_p = Path(ref_img)
    if not img_p.is_file():
        raise FileNotFoundError(f"Referência não encontrada: {img_p}")
    api_key = ANAT_V2.ler_chave_api()
    mime = "image/jpeg" if img_p.suffix.lower() in (".jpg", ".jpeg") else "image/png"
    vlm_dados, modelo = _chamar_gemini_json(
        [types.Part.from_bytes(data=img_p.read_bytes(), mime_type=mime), PROMPT_ANATOMIA_IR],
        api_key,
        _validar_anatomia_ir,
    )
    anatomia = ANAT_V2._refinar_cv_nas_zonas(img_p, vlm_dados)
    anatomia["esquema"] = "legoloop-conexao-artes/anatomia-ir/v3"
    anatomia["vlm_usado"] = True
    anatomia["modelo_vlm"] = modelo
    anatomia["referencia_arquivo"] = img_p.name

    jp = Path(out_json)
    jp.parent.mkdir(parents=True, exist_ok=True)
    jp.write_text(json.dumps(anatomia, ensure_ascii=False, indent=2), encoding="utf-8")
    ANAT_V2.renderizar_overlay_anatomia(img_p, anatomia, Path(out_overlay))
    return anatomia


def gerar_brand_constitution_ir(tokens_path: str | Path, out_json: str | Path) -> dict[str, Any]:
    """Gera Artefato 2: 02_brand_constitution.ir.json determinístico."""
    tokens = json.loads(Path(tokens_path).read_text(encoding="utf-8"))
    cor = tokens["cor"]
    lim = tokens["limites"]
    stops_filete = cor["filete"]

    brand = {
        "esquema": "legoloop-conexao-artes/brand-constitution-ir/v3",
        "marca": "Conexão Sistema de Próteses",
        "signature_bars": {
            "top": {"height_px": 10, "stops": stops_filete},
            "bottom": {"height_px": 18, "stops": stops_filete},
        },
        "background_signature": {
            "vertical_gradient": [[0.0, "#0A3A7A"], [0.54, "#0B1B3A"], [1.0, "#080C18"]],
            "key_atmosphere_glow": {"blend": "screen", "color": "#1B56B5", "opacity": 0.45},
            "watermark": {
                "path": str(SIMBOLO_OFICIAL),
                "rotacao_graus": lim["marca_dagua"]["rotacao_graus"],
                "opacidade": lim["marca_dagua"]["opacidade"],
            },
            "film_grain_pct": lim["grao_pct"],
        },
        "gold_governance": {
            "max_area_pct": float(lim["dourado_max_pct"]),
            "surface_fill_forbidden": True,
            "pill_and_cta_fill": "#071636",
            "pill_and_cta_fill_alt": "#0A214F",
            "pill_and_cta_stroke": cor["texto_dourado"],
            "pill_and_cta_stroke_alt": cor["dourado_claro"],
            "pill_and_cta_stroke_px": 2,
        },
        "logo_governance": {
            "container": "FORBIDDEN",
            "clearspace_min_px": 24,
            "logo_path": str(LOGO_OFICIAL),
        },
        "mobile_typography_floors_1080w": {
            "h1_display_min_px": 96,
            "h1_target_range_px": [102, 116],
            "h1_font": "Roboto",
            "h1_weight": 900,
            "h1_tracking": -20,
            "h1_leading_ratio": 0.93,
            "h1_extrusion_color": "#020611",
            "kicker_min_px": 22,
            "kicker_font": "JetBrains Mono",
            "kicker_weight": 800,
            "kicker_tracking": 80,
            "kicker_text": "BLACK FRIDAY • CONEXÃO",
            "editorial_lead_min_px": 38,
            "editorial_lead_color": cor["dourado_claro"],
            "editorial_body_min_px": 26,
            "editorial_body_color": "#EEF4FC",
            "editorial_min_words_per_line": 3,
            "pill_and_cta_min_px": 21,
            "pill_and_cta_text_colors": ["#FFFFFF", "#F5E4A8"],
            "wcag_aaa_min": 8.1,
            "validade_text": "nov • 2026",
            "copyright_text": tokens["legal"]["copyright"],
        },
    }
    jp = Path(out_json)
    jp.parent.mkdir(parents=True, exist_ok=True)
    jp.write_text(json.dumps(brand, ensure_ascii=False, indent=2), encoding="utf-8")
    return brand


def _inspecionar_ativos_capa(selecao_json: Path) -> dict[str, Any]:
    sel = json.loads(selecao_json.read_text(encoding="utf-8"))
    por_cod = {a["codigo"]: a for a in sel["ativos"]}
    mapa = {
        "principal": Path(por_cod["C07"]["arquivo"]),
        "apoio_base": Path(por_cod["C01"]["arquivo"]),
        "apoio_lat": Path(por_cod["C13"]["arquivo"]),
    }
    info: dict[str, Any] = {}
    for k, p in mapa.items():
        with Image.open(p) as im:
            w, h = im.size
            bbox = im.convert("RGBA").getchannel("A").getbbox() or (0, 0, w, h)
        info[k] = {
            "arquivo": str(p),
            "nome": p.name,
            "dimensoes_orig": [w, h],
            "alfa_bbox": list(bbox),
            "aspect_visivel": round((bbox[2] - bbox[0]) / max(1, bbox[3] - bbox[1]), 3),
        }
    return info


def gerar_scene_blueprint_ir(
    anatomia_ir: dict[str, Any],
    brand_ir: dict[str, Any],
    projeto_dir: str | Path,
    out_json: str | Path,
) -> dict[str, Any]:
    """Gera Artefato 3: 03_scene_blueprint_capa.ir.json via LLM Diretor de Arte."""
    proj = Path(projeto_dir)
    ativos_info = _inspecionar_ativos_capa(proj / "01-selecao-ativos" / "selecao-produtos.json")
    copy_capa = json.loads((proj / "00-briefing" / "copy-aprovada.json").read_text(encoding="utf-8"))["pecas"]["00_capa"]

    anat_resumo = {
        k: anatomia_ir.get(k)
        for k in (
            "proporcao_estimada",
            "direcao_luz_vlm",
            "scene_lighting_ir",
            "hero_blocking_ir",
            "typography_ir",
            "peripheral_ornaments_ir",
            "titulo_display",
            "bloco_editorial",
            "pilulas_beneficio",
            "rodape",
        )
    }
    prompt = PROMPT_BLUEPRINT_TEMPLATE.format(
        anatomia_json=json.dumps(anat_resumo, ensure_ascii=False, indent=2),
        brand_json=json.dumps(brand_ir, ensure_ascii=False, indent=2),
        ativos_json=json.dumps(ativos_info, ensure_ascii=False, indent=2),
        copy_json=json.dumps(copy_capa, ensure_ascii=False, indent=2),
    )
    api_key = ANAT_V2.ler_chave_api()
    bp, modelo = _chamar_gemini_json([prompt], api_key, _validar_blueprint_ir)
    bp["llm_blueprint_ok"] = True
    bp["modelo_llm"] = modelo
    bp["ativos_resolvidos"] = ativos_info

    # Normaliza o texto das pílulas caso o LLM varie
    pills = bp["typography_layout"].get("pills") or []
    if len(pills) >= 2:
        pills[0]["text"] = "ATÉ 77% DE DESCONTO"
        pills[1]["text"] = "SOLICITE SUA PROPOSTA"

    jp = Path(out_json)
    jp.parent.mkdir(parents=True, exist_ok=True)
    jp.write_text(json.dumps(bp, ensure_ascii=False, indent=2), encoding="utf-8")
    return bp
