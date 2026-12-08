#!/usr/bin/env python3
"""Contratos IR da Capa v4: AnatomiaIR, BrandConstitutionIR, Filtro0RDecision e SceneBlueprintIR."""
from __future__ import annotations

import json
from dataclasses import asdict, dataclass, field
from pathlib import Path
from typing import Any


@dataclass
class AnatomiaNodeIR:
    """Nó semântico extraído da referência visual por VLM + CV."""

    id: str
    papel_composicional: str
    rect_norm: list[float]
    z_order: int = 0
    angulo_deg: float = 0.0
    alinhamento: str = "center"
    estilo_tipografico: str = "none"
    papel_cromatico: str = "neutro_claro"
    contem_texto_para: str | None = None
    container_id: str | None = None
    luminancia_media: float = 0.0
    funcao_direcao_arte: str = ""
    tipometria_observada: dict[str, Any] = field(default_factory=dict)
    fisica_e_escala_no_palco: dict[str, Any] = field(default_factory=dict)
    diagnostico_0r_na_origem: dict[str, Any] = field(default_factory=dict)
    extra: dict[str, Any] = field(default_factory=dict)

    @classmethod
    def from_dict(cls, data: dict[str, Any]) -> AnatomiaNodeIR:
        known = {
            "id",
            "papel_composicional",
            "rect_norm",
            "z_order",
            "angulo_deg",
            "alinhamento",
            "estilo_tipografico",
            "papel_cromatico",
            "contem_texto_para",
            "container_id",
            "luminancia_media",
            "funcao_direcao_arte",
            "tipometria_observada",
            "fisica_e_escala_no_palco",
            "diagnostico_0r_na_origem",
        }
        extra = {k: v for k, v in data.items() if k not in known}
        return cls(
            id=str(data.get("id", "")),
            papel_composicional=str(data.get("papel_composicional", "")),
            rect_norm=[float(x) for x in data.get("rect_norm", [0.0, 0.0, 1.0, 1.0])],
            z_order=int(data.get("z_order", 0)),
            angulo_deg=float(data.get("angulo_deg", 0.0)),
            alinhamento=str(data.get("alinhamento", "center")),
            estilo_tipografico=str(data.get("estilo_tipografico", "none")),
            papel_cromatico=str(data.get("papel_cromatico", "neutro_claro")),
            contem_texto_para=data.get("contem_texto_para"),
            container_id=data.get("container_id"),
            luminancia_media=float(data.get("luminancia_media", 0.0)),
            funcao_direcao_arte=str(data.get("funcao_direcao_arte", "")),
            tipometria_observada=dict(data.get("tipometria_observada") or {}),
            fisica_e_escala_no_palco=dict(data.get("fisica_e_escala_no_palco") or {}),
            diagnostico_0r_na_origem=dict(data.get("diagnostico_0r_na_origem") or {}),
            extra=extra,
        )


@dataclass
class AnatomiaIR:
    """Camada 1: Engenharia Reversa preservada da referência."""

    esquema: str
    referencia_arquivo: str
    proporcao_estimada: str
    direcao_luz_vlm: str
    vlm_usado: bool
    modelo_vlm: str
    nos: list[AnatomiaNodeIR]
    protocolo_ativacao_direcao_arte: dict[str, Any] = field(default_factory=dict)
    arquitetura_visual_observada: dict[str, Any] = field(default_factory=dict)
    scene_lighting_ir: dict[str, Any] = field(default_factory=dict)
    hero_blocking_ir: dict[str, Any] = field(default_factory=dict)
    typography_ir: dict[str, Any] = field(default_factory=dict)
    peripheral_ornaments_ir: list[dict[str, Any]] = field(default_factory=list)
    cv_refino: dict[str, Any] = field(default_factory=dict)
    raw_data: dict[str, Any] = field(default_factory=dict)

    @classmethod
    def from_json_file(cls, path: Path) -> AnatomiaIR:
        data = json.loads(path.read_text(encoding="utf-8"))
        nos: list[AnatomiaNodeIR] = []
        single_keys = (
            "fundo_atmosfera",
            "halo_fundo",
            "placa_kicker",
            "titulo_display",
            "frame_fundo",
            "bloco_editorial",
        )
        list_keys = (
            "adornos_perifericos",
            "herois",
            "pilulas_beneficio",
            "rodape",
        )
        for key in single_keys:
            if isinstance(data.get(key), dict):
                nos.append(AnatomiaNodeIR.from_dict(data[key]))
        for key in list_keys:
            if isinstance(data.get(key), list):
                for item in data[key]:
                    if isinstance(item, dict):
                        nos.append(AnatomiaNodeIR.from_dict(item))
        return cls(
            esquema=str(data.get("esquema", "legoloop-conexao-artes/anatomia-ir/v3")),
            referencia_arquivo=str(data.get("referencia_arquivo", "")),
            proporcao_estimada=str(data.get("proporcao_estimada", "3:4")),
            direcao_luz_vlm=str(data.get("direcao_luz_vlm", "top_left")),
            vlm_usado=bool(data.get("vlm_usado", True)),
            modelo_vlm=str(data.get("modelo_vlm", "gemini-3.5-flash")),
            nos=nos,
            protocolo_ativacao_direcao_arte=dict(data.get("protocolo_ativacao_direcao_arte") or {}),
            arquitetura_visual_observada=dict(data.get("arquitetura_visual_observada") or {}),
            scene_lighting_ir=dict(data.get("scene_lighting_ir", {})),
            hero_blocking_ir=dict(data.get("hero_blocking_ir", {})),
            typography_ir=dict(data.get("typography_ir", {})),
            peripheral_ornaments_ir=list(data.get("peripheral_ornaments_ir", [])),
            cv_refino=dict(data.get("cv_refino", {})),
            raw_data=data,
        )

    def to_dict(self) -> dict[str, Any]:
        out = dict(self.raw_data)
        if not out.get("esquema"):
            out["esquema"] = "legoloop-conexao-artes/anatomia-ir/v4"
        out["total_nos_semanticos"] = len(self.nos)
        out["papeis_presentes"] = sorted({n.papel_composicional for n in self.nos})
        return out


@dataclass
class BrandConstitutionIR:
    """Camada 2: Constituição Visual Homologada v0.2."""

    esquema: str
    versao_manual: str
    tokens_cor: dict[str, str]
    gradiente_fundo: dict[str, Any]
    filete_dourado: dict[str, Any]
    ativos_oficiais: dict[str, str]
    grade: dict[str, Any]
    tipografia: dict[str, Any]
    fisica_palco: dict[str, Any]
    gates: dict[str, Any]
    anticorpos_criticos: dict[str, str]

    def to_dict(self) -> dict[str, Any]:
        return asdict(self)


@dataclass
class Filtro0RDecision:
    """Decisão explícita do Filtro 0R sobre um nó da anatomia."""

    node_id: str
    papel_anatomia: str
    regra_0r: str
    acao: str
    anticorpos: list[str]
    justificativa: str
    rect_origem_norm: list[float]
    destino_camadas: list[str]


@dataclass
class TextRunIR:
    """Trecho tipográfico com peso e cor específicos."""

    text: str
    weight: int
    color: str
    italic: bool = False


@dataclass
class SceneLayerIR:
    """Camada genérica renderizável no compilador v4."""

    nome: str
    tipo: str  # gradient_bg, watermark, grain, light_fx, shadow_contact, product, logo, text_2runs, text_mono, text_legal, pill_cta, pill_tag, gold_bar
    z_order: int
    params: dict[str, Any] = field(default_factory=dict)


@dataclass
class SceneBlueprintIR:
    """Camada 3: Blueprint final transpilado e pronto para compilação."""

    esquema: str
    peca: str
    formato: str
    width: int
    height: int
    referencia_origem: str
    campanha: str
    decisoes_filtro_0r: list[Filtro0RDecision]
    camadas: list[SceneLayerIR]
    metricas_alvo: dict[str, Any] = field(default_factory=dict)
    planos_profundidade: list[dict[str, Any]] = field(default_factory=list)

    def to_dict(self) -> dict[str, Any]:
        out = {
            "esquema": self.esquema,
            "peca": self.peca,
            "formato": self.formato,
            "documento": {
                "width": self.width,
                "height": self.height,
                "background": "#0D0D0D",
                "name": f"2026-12-08_capa-v4-{self.formato}",
                "resolution": 72,
            },
            "referencia_origem": self.referencia_origem,
            "campanha": self.campanha,
            "decisoes_filtro_0r": [asdict(d) for d in self.decisoes_filtro_0r],
            "camadas": [asdict(c) for c in sorted(self.camadas, key=lambda x: x.z_order)],
            "metricas_alvo": self.metricas_alvo,
        }
        if self.planos_profundidade:
            out["planos_profundidade"] = self.planos_profundidade
        return out


def build_brand_constitution_v02(
    tokens_path: Path,
    regras_gate_path: Path,
    anticorpos_path: Path,
) -> BrandConstitutionIR:
    """Constrói a Constituição Visual v0.2 diretamente das fontes oficiais homologadas."""
    tokens_raw = json.loads(tokens_path.read_text(encoding="utf-8"))
    color_tokens = {
        t["name"]: t["value"]
        for t in tokens_raw.get("color", {}).get("tokens", [])
        if "name" in t and "value" in t
    }
    regras_gate = json.loads(regras_gate_path.read_text(encoding="utf-8"))

    target_ac = {
        "AC-001", "AC-015", "AC-017", "AC-022", "AC-023", "AC-025",
        "AC-028", "AC-032", "AC-033", "AC-035", "AC-036", "AC-037",
        "AC-038", "AC-040", "AC-044", "AC-045", "AC-046", "AC-048",
        "AC-049", "AC-052", "AC-074", "AC-076",
    }
    anticorpos: dict[str, str] = {}
    for line in anticorpos_path.read_text(encoding="utf-8").splitlines():
        if not line.strip():
            continue
        item = json.loads(line)
        ac_id = item.get("id", "")
        if ac_id in target_ac:
            anticorpos[ac_id] = item.get("vacina") or item.get("sintoma", "")

    return BrandConstitutionIR(
        esquema="legoloop-conexao-artes/brand-constitution-ir/v4",
        versao_manual="v0.2",
        tokens_cor={
            "campaign_top": color_tokens.get("color-campaign-mid", "#0A3A7A"),
            "campaign_bottom": color_tokens.get("color-black", "#0D0D0D"),
            "text_primary": color_tokens.get("color-white", "#FFFFFF"),
            "text_secondary": "#DCE3EC",
            "gold_text_and_cta": "#D9BC6E",
            "gold_brand": color_tokens.get("color-gold", "#C9A655"),
            "gold_light": color_tokens.get("color-gold-light", "#E8D48B"),
            "gold_deep": color_tokens.get("color-gold-deep", "#A8873A"),
            "navy": color_tokens.get("color-navy", "#0B1B3A"),
            "legal": "#393939",
        },
        gradiente_fundo={
            "stops": [[0.0, "#0A3A7A"], [1.0, "#0D0D0D"]],
            "dither": True,
            "halo_topo_proibido": True,
            "marca_dagua": {
                "path": r"F:\02--imagens-de-produtos\00--biblioteca-oficial\logos\2026-12-04_simbolo-conexao.png",
                "scale_pct_1920": 591.6,
                "center_x_1080": 1180.5,
                "center_y_ratio": 0.43,
                "rotate_deg": -9.1,
                "opacity": 0.039,
            },
            "textura_grao": {
                "path": r"F:\03--campanhas-e-design\artes--combos-scanner\02-key-visual\elementos\2026-12-04_textura-grao.png",
            },
        },
        filete_dourado={
            "stops": [
                [0.0, "#A8873A"],
                [0.4, "#E8D48B"],
                [0.7, "#A8873A"],
                [1.0, "#C9A655"],
            ],
            "angle": 0,
            "espessuras": {
                "9x16": {"topo_px": 9, "base_px": 19},
                "3x4": {"topo_px": 7, "base_px": 14},
            },
        },
        ativos_oficiais={
            "logo_negativo": r"F:\02--imagens-de-produtos\00--biblioteca-oficial\logos\2026-12-04_logo-horizontal-negativo.png",
            "simbolo_conexao": r"F:\02--imagens-de-produtos\00--biblioteca-oficial\logos\2026-12-04_simbolo-conexao.png",
            "textura_grao": r"F:\03--campanhas-e-design\artes--combos-scanner\02-key-visual\elementos\2026-12-04_textura-grao.png",
            "luz_azul_suave": r"F:\03--campanhas-e-design\artes--combos-scanner\02-key-visual\elementos\2026-12-04_luz-azul-suave.png",
            "sombra_contato": r"F:\03--campanhas-e-design\artes--combos-scanner\02-key-visual\elementos\2026-12-04_sombra-contato.png",
        },
        grade={
            "width": 1080,
            "x_left": 96,
            "x_right": 984,
            "largura_util": 888,
            "zona_segura_y": {
                "9x16": {"conteudo": [96, 1720], "legal": [1800, 1885]},
                "3x4": {"conteudo": [68, 1285], "legal": [1335, 1405]},
            },
            "respiro_min_pct": 40.0,
        },
        tipografia={
            "familia_editorial": "Roboto",
            "familia_tecnica": "JetBrains Mono",
            "titulo_2_runs": {
                "base_weight": 300,
                "base_color": "#DCE3EC",
                "destaque_weight": 700,
                "destaque_color": "#FFFFFF",
                "shadow": None,
                "viuvas_min_palavras": 2,
                "max_largura_pct": 0.92,
            },
            "subtitulo_viuvas_min": 3,
            "separador_obrigatorio": "•",
            "separadores_proibidos": ["—", " - "],
            "legal": {
                "color": "#393939",
                "size_px": 16,
                "copyright": "© Todos os direitos reservados a Conexão Sistema de Próteses LTDA.",
            },
        },
        fisica_palco={
            "hierarquia": "MACRO_BENCH > MICRO_CLINICAL",
            "kit_width_min_ratio_vs_implant": 2.2,
            "component_height_ratio_vs_implant": [0.70, 0.80],
            "micro_gap_min_px": 36,
            "produto_puro_zero_filtros": True,
            "luz_azul_blur_radius": 30,
            "luz_azul_opacity": 0.70,
            "sombra_blur_radius": 7,
            "sombra_blend": "Multiply",
            "sombra_opacity_range": [0.55, 0.70],
        },
        gates={
            "contraste_min_wcag": float(regras_gate.get("contraste_min", 8.0)),
            "contraste_isentas": list(regras_gate.get("contraste_isentas", ["08_LEGAL"])),
            "dourado_max_pct": 5.0,
            "pilula_erro_centro_max_px": 1.5,
            "colisoes_max": 0,
        },
        anticorpos_criticos=anticorpos,
    )


def save_json(path: Path, payload: dict[str, Any]) -> None:
    """Grava JSON formatado em UTF-8 garantindo criação da pasta pai."""
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(payload, ensure_ascii=False, indent=2), encoding="utf-8")
