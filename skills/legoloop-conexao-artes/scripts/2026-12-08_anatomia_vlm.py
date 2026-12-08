#!/usr/bin/env python3
"""Estágio 1: Extração Semântica VLM + Refino CV + Overlay de Prova (1 referência por vez)."""
from __future__ import annotations

import json
import os
import re
import time
from pathlib import Path
from typing import Any

import cv2
import numpy as np
from google import genai
from google.genai import types
from PIL import Image, ImageDraw, ImageFont
from rapidocr_onnxruntime import RapidOCR

MODELOS_VLM = ["gemini-3.5-flash-lite", "gemini-3.5-flash", "gemini-flash-latest"]

CORES_PAPEL: dict[str, tuple[int, int, int]] = {
    "fundo_atmosfera": (70, 120, 200),
    "halo_fundo": (100, 175, 255),
    "adornos_perifericos": (0, 225, 255),
    "placa_kicker": (255, 200, 40),
    "titulo_display": (255, 235, 59),
    "frame_fundo": (200, 120, 255),
    "herois": (255, 64, 160),
    "bloco_editorial": (64, 235, 130),
    "pilulas_beneficio": (255, 136, 40),
    "cards_oferta": (255, 110, 64),
    "rodape": (120, 180, 255),
}

PROMPT_VLM = """Atue como Diretor de Arte Editorial B2B e Engenheiro de Tipometria. Analise esta imagem de referência publicitária e extraia sua árvore semântica composicional completa em JSON estrito, já carregada com diagnóstico de Direção de Arte e Filtro 0R.
Use coordenadas normalizadas [x0, y0, x1, y1] entre 0.0 e 1.0 relativas à largura e altura da imagem (x0 < x1, y0 < y1; adornos nos cantos podem ir de -0.05 a 1.05 se cortados na borda).

Regras obrigatórias:
1. Retorne APENAS JSON válido, sem markdown ou texto extra.
2. Inclua no topo o objeto "arquitetura_visual_observada":
   - "ordem_leitura_ocular": lista ordenada das âncoras visuais na referência (ex.: ["placa_kicker", "titulo_display", "herois", ...])
   - "divisao_tercos_e_respiro": string com diagnóstico de densidade e áreas de respiro na peça original
   - "fisica_luz_e_piso_referencia": string descrevendo direção da luz, tipo de apoio de chão/mesa, e existência de halos/ruído
   - "patologias_varejo_detectadas": lista objetiva de vícios presentes na referência que violam sobriedade clínica B2B (ex.: "WordArt 3D com sombra", "confetes/moedas nas bordas", "pílula inclinada sobre herói", "logo preso em container")
3. Papéis composicionais permitidos:
   - "fundo_atmosfera": objeto único descrevendo o fundo base.
   - "halo_fundo": objeto opcional (ou null) se houver círculo/coroa/halo central atrás do título/herói.
   - "adornos_perifericos": lista de objetos (moedas, ícones, bolas, enfeites nos cantos/bordas).
   - "placa_kicker": objeto único opcional (máx 1) para placa/faixa/etiqueta superior de kicker acima do título.
   - "titulo_display": objeto único (máx 1) para o título principal gigante (incluindo letras 3D estilizadas como "Natal", "Black", etc.). ATENÇÃO: rect_norm de "titulo_display" DEVE cobrir TODA a palavra/frase da primeira à última letra.
   - "frame_fundo": objeto único opcional (ou null) para quadro/moldura geométrica inclinada atrás do herói.
   - "herois": lista de sujeitos/produtos/objetos principais e de apoio, cada um com:
     - "papel": "principal" | "apoio_base" | "apoio_lateral"
     - "apresentacao": "recorte_livre" | "em_moldura_polaroid"
     - "usa_frame_fundo": boolean
   - "bloco_editorial": objeto único (ou null) agrupando lead + corpo de texto na coluna livre. Inclua "lead_rect" e "corpo_rect" se houver lead + corpo distintos.
   - "pilulas_beneficio": lista de pílulas/badges/cards de oferta. CADA pílula DEVE ter "contem_texto_para" e "container_id". Nunca crie pílula sem papel textual.
   - "rodape": lista com até 3 blocos distintos do rodapé: papel_rodape em ["logo", "legal_contato", "cta"].
4. Para CADA elemento com caixa, inclua obrigatoriamente:
   - "id": string única em snake_case
   - "papel_composicional": um dos papéis acima
   - "rect_norm": [x0, y0, x1, y1]
   - "z_order": inteiro (1 = fundo, crescendo para frente)
   - "angulo_deg": float (graus, negativo = inclinado anti-horário, 0 = reto)
   - "alinhamento": "left" | "center" | "right"
   - "estilo_tipografico": "display_3d" | "editorial" | "mono" | "pill_label" | "none"
   - "papel_cromatico": "fundo_escuro" | "destaque_quente" | "destaque_frio" | "neutro_claro" | "neutro_escuro"
   - "contem_texto_para": string ou null
   - "container_id": string ou null
   - "funcao_direcao_arte": "fundo_atmosferico" | "ancora_marca_topo" | "manchete_display_hierarquica" | "palco_vitrine_principal" | "produto_apoio_primeiro_plano" | "selo_oferta_comercial" | "ornamento_ruido_varejo" | "cta_conversao" | "fechamento_legal"
   - "tipometria_observada": {"peso_estimado": string, "contraste_estimado": string, "tratamento": string, "risco_viuva": boolean, "instrucao_conversao": string}
   - "fisica_e_escala_no_palco": {"plano_z": "plano_fundo" | "plano_principal_MACRO" | "primeiro_plano_MICRO" | "plano_ui", "apoio_piso": "apoiado_com_sombra" | "flutuante_proibido" | "nao_aplicavel", "agrupamento_profundidade": boolean}
   - "diagnostico_0r_na_origem": {"acao": "PRESERVAR_ZONA" | "TRADUZIR_LINGUAGEM_VISUAL" | "VETAR_ORNAMENTO", "anticorpos_acionados": ["AC-001"], "diretiva_transpilacao": string}
5. Seja extremamente preciso nas caixas: NÃO faça uma caixa gigante cobrindo outra coluna. Separe claramente a coluna do herói da coluna editorial e da barra de rodapé.

Formato JSON esperado:
{
  "proporcao_estimada": "3:4",
  "direcao_luz_vlm": "top_left",
  "arquitetura_visual_observada": {
    "ordem_leitura_ocular": ["..."],
    "divisao_tercos_e_respiro": "...",
    "fisica_luz_e_piso_referencia": "...",
    "patologias_varejo_detectadas": ["..."]
  },
  "fundo_atmosfera": { ... },
  "halo_fundo": { ... } ou null,
  "adornos_perifericos": [ ... ],
  "placa_kicker": { ... } ou null,
  "titulo_display": { ... },
  "frame_fundo": { ... } ou null,
  "herois": [ ... ],
  "bloco_editorial": { ... } ou null,
  "pilulas_beneficio": [ ... ],
  "rodape": [ ... ]
}"""


def construir_protocolo_ativacao_direcao_arte() -> dict[str, Any]:
    """Emite o cabeçalho determinístico auto-ativador de Direção de Arte Editorial B2B."""
    return {
        "papel_cognitivo": "Diretor de Arte Editorial B2B e Engenheiro de Tipometria",
        "ancoras_oficiais": {
            "constituicao": "02_brand_constitution.ir.json (Constituição Visual v0.2)",
            "padrao_ouro": r"F:\03--campanhas-e-design\artes--combos-scanner\03-arte-final\2026-12-04_spec-capa-preco.json",
            "previa_padrao_ouro": r"F:\03--campanhas-e-design\artes--combos-scanner\03-arte-final\2026-12-04_previa-capa.png",
            "tokens_marca": r"F:\03--campanhas-e-design\00--manual-de-marca\tokens\2026-12-04_tokens-marca.json",
            "anticorpos_jsonl": r"C:\Users\trcnologia\Desktop\LegoLoop\skills\legoloop-conexao-artes\referencias\2026-12-04_anticorpos.jsonl",
            "faixa_anticorpos": "AC-001..AC-076",
        },
        "invariantes_nao_negociaveis": [
            "Grade editorial x=96..984 (largura útil 888 px) com respiro livre >= 40%",
            "Hierarquia tipográfica plana em 2 runs (Roboto Light 300 #DCE3EC + Bold 700 #FFFFFF, zero dropShadow)",
            "Centralização óptica por cap_height/ink_bbox (erro <= 1.5 px na pílula CTA)",
            "Composição de vitrine multiplanos coesa em profundidade Z (sem fila reta artificial)",
            "Escala clínica real MACRO_BENCH > MICRO_CLINICAL (kit_width > 2.2x implante)",
            "Luz difusa única atrás do cluster + sombra de contato Multiply por objeto apoiado no piso",
            "Zero filtros nos pixels dos produtos (AC-044)",
            "Contraste mínimo G22 >= 8.0:1 (exceto 08_LEGAL)",
            "Orçamento dourado G12 <= 5.0%",
            "Crítica visual obrigatória sobre os PNGs renderizados antes de aprovar",
        ],
    }


def ler_chave_api(env_path: Path = Path(r"C:\Users\trcnologia\Desktop\LegoLoop\.env")) -> str:
    """Lê GOOGLE_AI_STUDIO_PESSOAL_CHAVE_API do .env sem logar ou expor a chave."""
    if os.environ.get("GOOGLE_AI_STUDIO_PESSOAL_CHAVE_API"):
        return os.environ["GOOGLE_AI_STUDIO_PESSOAL_CHAVE_API"].strip()
    if not env_path.is_file():
        raise RuntimeError(f"Arquivo .env não encontrado em {env_path}")
    for linha in env_path.read_text(encoding="utf-8").splitlines():
        linha = linha.strip()
        if not linha or linha.startswith("#") or "=" not in linha:
            continue
        k, v = linha.split("=", 1)
        if k.strip() == "GOOGLE_AI_STUDIO_PESSOAL_CHAVE_API":
            chave = v.strip().strip('"').strip("'")
            if chave:
                return chave
    raise RuntimeError("Chave GOOGLE_AI_STUDIO_PESSOAL_CHAVE_API ausente no .env")


def _limpar_json_texto(texto: str) -> dict[str, Any]:
    t = texto.strip()
    m = re.search(r"```(?:json)?\s*(\{.*\})\s*```", t, flags=re.DOTALL)
    if m:
        t = m.group(1)
    else:
        i0 = t.find("{")
        i1 = t.rfind("}")
        if i0 != -1 and i1 != -1 and i1 > i0:
            t = t[i0 : i1 + 1]
    return json.loads(t)


def _chamar_vlm_com_retry(imagem_path: Path, api_key: str) -> tuple[dict[str, Any], str]:
    """Chama VLM via google.genai com retry/backoff exponencial. Aborta se todos falharem."""
    client = genai.Client(api_key=api_key)
    img_bytes = imagem_path.read_bytes()
    ext = imagem_path.suffix.lower()
    mime = "image/jpeg" if ext in (".jpg", ".jpeg") else "image/png"

    erros: list[str] = []
    for modelo in MODELOS_VLM:
        for tentativa in range(3):
            try:
                resp = client.models.generate_content(
                    model=modelo,
                    contents=[
                        types.Part.from_bytes(data=img_bytes, mime_type=mime),
                        PROMPT_VLM,
                    ],
                    config=types.GenerateContentConfig(
                        temperature=0.1,
                        response_mime_type="application/json",
                    ),
                )
                if not resp.text:
                    raise RuntimeError("Resposta vazia do VLM")
                dados = _limpar_json_texto(resp.text)
                if "titulo_display" not in dados or not isinstance(dados.get("herois"), list):
                    raise RuntimeError("JSON VLM incompleto: faltam campos estruturais")
                return dados, modelo
            except Exception as exc:
                erros.append(f"{modelo}[t{tentativa+1}]: {type(exc).__name__}: {exc}")
                if tentativa < 2:
                    time.sleep(1.5 * (2**tentativa))
    raise RuntimeError(
        "Falha explícita: todos os modelos VLM falharam (fallback CV cego proibido). Detalhes: "
        + " | ".join(erros)
    )


def _clamp_rect(r: list[float], permitir_sangria: bool = False) -> list[float]:
    lo, hi = (-0.06, 1.06) if permitir_sangria else (0.0, 1.0)
    x0, y0, x1, y1 = [float(v) for v in r[:4]]
    x0 = max(lo, min(hi, x0))
    y0 = max(lo, min(hi, y0))
    x1 = max(lo, min(hi, x1))
    y1 = max(lo, min(hi, y1))
    if x1 <= x0:
        x1 = min(hi, x0 + 0.02)
    if y1 <= y0:
        y1 = min(hi, y0 + 0.02)
    return [round(x0, 4), round(y0, 4), round(x1, 4), round(y1, 4)]


def _iou_ou_intersecao(a: list[float], b: list[float]) -> float:
    ix0 = max(a[0], b[0])
    iy0 = max(a[1], b[1])
    ix1 = min(a[2], b[2])
    iy1 = min(a[3], b[3])
    if ix1 <= ix0 or iy1 <= iy0:
        return 0.0
    inter = (ix1 - ix0) * (iy1 - iy0)
    area_b = max(1e-6, (b[2] - b[0]) * (b[3] - b[1]))
    return inter / area_b


def _refinar_cv_nas_zonas(imagem_path: Path, vlm_dados: dict[str, Any]) -> dict[str, Any]:
    """Refino CV dentro das zonas apontadas pelo VLM: RapidOCR + luminância + luz + ângulo."""
    img_bgr = cv2.imread(str(imagem_path))
    if img_bgr is None:
        raise RuntimeError(f"Não foi possível abrir imagem para refino CV: {imagem_path}")
    H, W = img_bgr.shape[:2]
    gray = cv2.cvtColor(img_bgr, cv2.COLOR_BGR2GRAY)

    # Direção de luz global por quadrantes de luminância
    q_tl = float(np.mean(gray[: H // 2, : W // 2]))
    q_tr = float(np.mean(gray[: H // 2, W // 2 :]))
    q_bl = float(np.mean(gray[H // 2 :, : W // 2]))
    q_br = float(np.mean(gray[H // 2 :, W // 2 :]))
    if (q_tl + q_bl) > (q_tr + q_br) + 4.0:
        dir_luz = "left"
    elif (q_tr + q_br) > (q_tl + q_bl) + 4.0:
        dir_luz = "right"
    else:
        dir_luz = "top"

    # RapidOCR para validar e refinar zonas textuais
    ocr = RapidOCR()
    ocr_res, _ = ocr(str(imagem_path))
    caixas_ocr: list[dict[str, Any]] = []
    if ocr_res:
        for item in ocr_res:
            pts, txt, conf = item[0], item[1], float(item[2])
            xs = [p[0] / W for p in pts]
            ys = [p[1] / H for p in pts]
            caixas_ocr.append({
                "texto": txt,
                "conf": round(conf, 3),
                "rect_norm": [round(min(xs), 4), round(min(ys), 4), round(max(xs), 4), round(max(ys), 4)],
            })

    def _enriquecer_no(no: dict[str, Any] | None, sangria: bool = False) -> dict[str, Any] | None:
        if not isinstance(no, dict) or "rect_norm" not in no:
            return no
        rn = _clamp_rect(no["rect_norm"], permitir_sangria=sangria)
        no["rect_norm"] = rn
        x0 = max(0, min(W - 1, int(rn[0] * W)))
        y0 = max(0, min(H - 1, int(rn[1] * H)))
        x1 = max(x0 + 1, min(W, int(rn[2] * W)))
        y1 = max(y0 + 1, min(H, int(rn[3] * H)))
        roi = gray[y0:y1, x0:x1]
        no["luminancia_media"] = round(float(np.mean(roi)) / 255.0, 3) if roi.size else 0.5

        # Se for zona textual/pílula/editorial, anexa textos OCR contidos (sem expandir para outra coluna)
        papel = str(no.get("papel_composicional") or "")
        if papel in ("placa_kicker", "titulo_display", "bloco_editorial", "pilulas_beneficio", "cards_oferta", "rodape"):
            matches = [c for c in caixas_ocr if _iou_ou_intersecao(rn, c["rect_norm"]) >= 0.45]
            if matches:
                no["ocr_detectado"] = [m["texto"] for m in matches]
                # Refinamento conservador para bloco_editorial e pilulas_beneficio (apenas dentro de margem de 2%)
                if papel == "bloco_editorial":
                    ux0 = min(rn[0], min(m["rect_norm"][0] for m in matches) - 0.01)
                    uy0 = min(rn[1], min(m["rect_norm"][1] for m in matches) - 0.01)
                    ux1 = max(rn[2], max(m["rect_norm"][2] for m in matches) + 0.01)
                    uy1 = max(rn[3], max(m["rect_norm"][3] for m in matches) + 0.01)
                    # Garante que não invadiu mais que 4% além do VLM
                    no["rect_norm"] = _clamp_rect([
                        max(rn[0] - 0.03, ux0),
                        max(rn[1] - 0.03, uy0),
                        min(rn[2] + 0.03, ux1),
                        min(rn[3] + 0.03, uy1),
                    ])

        # Refino de ângulo via Hough/minAreaRect apenas em frame_fundo se VLM deu ângulo ~0
        if papel == "frame_fundo" and roi.size > 100:
            edges = cv2.Canny(roi, 50, 150)
            lines = cv2.HoughLinesP(edges, 1, np.pi / 180.0, threshold=40, minLineLength=max(20, roi.shape[1] // 4), maxLineGap=10)
            if lines is not None and len(lines) > 0:
                angulos = []
                for lx0, ly0, lx1, ly1 in lines.reshape(-1, 4)[:12]:
                    ang = np.degrees(np.arctan2(ly1 - ly0, lx1 - lx0))
                    if -35.0 <= ang <= 35.0 and abs(ang) > 1.5:
                        angulos.append(ang)
                if angulos and abs(float(no.get("angulo_deg", 0.0))) < 1.0:
                    no["angulo_deg"] = round(float(np.median(angulos)), 1)

        # Garantir preenchimento dos metadados de Direção de Arte por nó
        _garantir_metadados_direcao_arte(no, papel)
        return no

    vlm_dados["fundo_atmosfera"] = _enriquecer_no(vlm_dados.get("fundo_atmosfera"))
    vlm_dados["halo_fundo"] = _enriquecer_no(vlm_dados.get("halo_fundo"))
    vlm_dados["placa_kicker"] = _enriquecer_no(vlm_dados.get("placa_kicker"))
    vlm_dados["titulo_display"] = _enriquecer_no(vlm_dados.get("titulo_display"))
    vlm_dados["frame_fundo"] = _enriquecer_no(vlm_dados.get("frame_fundo"))
    vlm_dados["bloco_editorial"] = _enriquecer_no(vlm_dados.get("bloco_editorial"))
    vlm_dados["adornos_perifericos"] = [
        _enriquecer_no(a, sangria=True) for a in (vlm_dados.get("adornos_perifericos") or []) if isinstance(a, dict)
    ]
    vlm_dados["herois"] = [
        _enriquecer_no(h) for h in (vlm_dados.get("herois") or []) if isinstance(h, dict)
    ]
    vlm_dados["pilulas_beneficio"] = [
        p for p in (_enriquecer_no(x) for x in (vlm_dados.get("pilulas_beneficio") or []))
        if isinstance(p, dict) and (p.get("contem_texto_para") or p.get("ocr_detectado"))
    ]
    vlm_dados["rodape"] = [
        _enriquecer_no(r) for r in (vlm_dados.get("rodape") or []) if isinstance(r, dict)
    ]
    vlm_dados["cv_refino"] = {
        "dimensoes_ref": [W, H],
        "direcao_luz_cv": dir_luz,
        "qtd_ocr_blocos": len(caixas_ocr),
    }
    if not isinstance(vlm_dados.get("arquitetura_visual_observada"), dict):
        vlm_dados["arquitetura_visual_observada"] = {
            "ordem_leitura_ocular": ["placa_kicker", "titulo_display", "herois", "bloco_editorial", "pilulas_beneficio", "rodape"],
            "divisao_tercos_e_respiro": "Extraído por VLM+CV sem bloco macro explícito.",
            "fisica_luz_e_piso_referencia": f"Luz dominante detectada via CV: {dir_luz}.",
            "patologias_varejo_detectadas": [],
        }
    return vlm_dados


def _garantir_metadados_direcao_arte(no: dict[str, Any], papel: str) -> None:
    """Garante presença dos 4 campos do Schema Auto-Ativador de Direção de Arte no nó."""
    mapa_funcao = {
        "fundo_atmosfera": "fundo_atmosferico",
        "halo_fundo": "fundo_atmosferico",
        "placa_kicker": "ancora_marca_topo",
        "titulo_display": "manchete_display_hierarquica",
        "herois": "palco_vitrine_principal" if no.get("papel") == "principal" else "produto_apoio_primeiro_plano",
        "bloco_editorial": "manchete_display_hierarquica",
        "pilulas_beneficio": "selo_oferta_comercial",
        "adornos_perifericos": "ornamento_ruido_varejo",
        "frame_fundo": "ornamento_ruido_varejo",
        "rodape": "fechamento_legal",
    }
    if not no.get("funcao_direcao_arte"):
        if papel == "rodape" and "logo" in str(no.get("id", "")):
            no["funcao_direcao_arte"] = "ancora_marca_topo"
        elif papel == "rodape" and "cta" in str(no.get("id", "")):
            no["funcao_direcao_arte"] = "cta_conversao"
        else:
            no["funcao_direcao_arte"] = mapa_funcao.get(papel, "fundo_atmosferico")

    if not isinstance(no.get("tipometria_observada"), dict):
        no["tipometria_observada"] = {
            "peso_estimado": "bold" if papel in ("titulo_display", "pilulas_beneficio") else "regular",
            "contraste_estimado": ">= 8.0:1" if papel != "fundo_atmosfera" else "n/a",
            "tratamento": str(no.get("estilo_tipografico", "none")),
            "risco_viuva": False,
            "instrucao_conversao": "Converter para Roboto 2-runs (300/700) ou JetBrains Mono na grade 96..984.",
        }

    if not isinstance(no.get("fisica_e_escala_no_palco"), dict):
        plano = "plano_fundo"
        apoio = "nao_aplicavel"
        if papel == "herois":
            plano = "plano_principal_MACRO" if no.get("papel") == "principal" else "primeiro_plano_MICRO"
            apoio = "apoiado_com_sombra"
        elif papel in ("placa_kicker", "titulo_display", "bloco_editorial", "pilulas_beneficio", "rodape"):
            plano = "plano_ui"
        no["fisica_e_escala_no_palco"] = {
            "plano_z": plano,
            "apoio_piso": apoio,
            "agrupamento_profundidade": papel == "herois",
        }

    if not isinstance(no.get("diagnostico_0r_na_origem"), dict):
        if papel in ("adornos_perifericos", "frame_fundo"):
            acao, acs = "VETAR_ORNAMENTO", ["AC-017", "AC-032"]
            diretiva = "Descartar ornamento periférico/moldura para preservar grade 96..984 e respiro >= 40%."
        elif papel in ("rodape",) and "logo" in str(no.get("id", "")):
            acao, acs = "PRESERVAR_ZONA", ["AC-017"]
            diretiva = "Preservar âncora de marca no topo esquerdo livre de container."
        else:
            acao, acs = "TRADUZIR_LINGUAGEM_VISUAL", ["AC-036", "AC-044"]
            diretiva = "Transpilar para linguagem clínica B2B sob Constituição v0.2."
        no["diagnostico_0r_na_origem"] = {
            "acao": acao,
            "anticorpos_acionados": acs,
            "diretiva_transpilacao": diretiva,
        }


def listar_elementos_planos(anatomia: dict[str, Any]) -> list[dict[str, Any]]:
    """Converte a árvore semântica em lista ordenada por z_order."""
    lista: list[dict[str, Any]] = []
    for chave in ("fundo_atmosfera", "halo_fundo", "placa_kicker", "titulo_display", "frame_fundo", "bloco_editorial"):
        item = anatomia.get(chave)
        if isinstance(item, dict) and "rect_norm" in item:
            if not item.get("papel_composicional"):
                item["papel_composicional"] = chave
            lista.append(item)
    for chave in ("adornos_perifericos", "herois", "pilulas_beneficio", "rodape"):
        for item in anatomia.get(chave) or []:
            if isinstance(item, dict) and "rect_norm" in item:
                if not item.get("papel_composicional"):
                    item["papel_composicional"] = chave
                lista.append(item)
    lista.sort(key=lambda x: int(x.get("z_order", 0)))
    return lista


def renderizar_overlay_anatomia(imagem_path: Path, anatomia: dict[str, Any], out_png: Path) -> Path:
    """Desenha cada caixa extraída (cor por papel + ID + z_order) sobre a referência original."""
    with Image.open(imagem_path) as im:
        base = im.convert("RGBA")
    W, H = base.size
    overlay = Image.new("RGBA", (W, H), (0, 0, 0, 0))
    draw = ImageDraw.Draw(overlay)

    fonte_dir = Path(r"C:\Users\trcnologia\AppData\Local\Microsoft\Windows\Fonts")
    f_path = fonte_dir / "Roboto-Bold.ttf"
    font = ImageFont.truetype(str(f_path), max(11, int(W * 0.022))) if f_path.is_file() else ImageFont.load_default()

    for el in listar_elementos_planos(anatomia):
        papel = str(el.get("papel_composicional") or "fundo_atmosfera")
        if papel == "fundo_atmosfera":
            continue  # Não poluir o overlay inteiro com a caixa [0,0,1,1] do fundo
        cor = CORES_PAPEL.get(papel, (255, 255, 255))
        x0, y0, x1, y1 = el["rect_norm"]
        px0 = max(2, min(W - 4, int(round(x0 * W))))
        py0 = max(2, min(H - 4, int(round(y0 * H))))
        px1 = max(px0 + 4, min(W - 2, int(round(x1 * W))))
        py1 = max(py0 + 4, min(H - 2, int(round(y1 * H))))

        draw.rectangle([px0, py0, px1, py1], fill=(*cor, 36), outline=(*cor, 240), width=max(2, int(W * 0.005)))
        label = f"z{el.get('z_order', '?')} {el.get('id', papel)}"
        tb = draw.textbbox((0, 0), label, font=font)
        tw, th = tb[2] - tb[0], tb[3] - tb[1]
        lx = max(2, min(W - tw - 8, px0))
        ly = max(2, py0 - th - 6) if py0 > th + 8 else py0 + 2
        draw.rectangle([lx, ly, lx + tw + 6, ly + th + 4], fill=(12, 16, 28, 220))
        draw.text((lx + 3, ly + 2), label, font=font, fill=(*cor, 255))

    combinado = Image.alpha_composite(base, overlay).convert("RGB")
    out_png.parent.mkdir(parents=True, exist_ok=True)
    combinado.save(out_png)
    return out_png


def extrair_anatomia_vlm_cv(
    imagem_path: str | Path,
    saida_json: str | Path | None = None,
    saida_overlay: str | Path | None = None,
) -> dict[str, Any]:
    """Pipeline completo do Estágio 1 para 1 única imagem de referência."""
    img_p = Path(imagem_path)
    if not img_p.is_file():
        raise FileNotFoundError(f"Referência não encontrada: {img_p}")
    api_key = ler_chave_api()
    vlm_dados, modelo_usado = _chamar_vlm_com_retry(img_p, api_key)
    anatomia = _refinar_cv_nas_zonas(img_p, vlm_dados)
    anatomia["esquema"] = "legoloop-conexao-artes/anatomia-ir/v5-auto-ativador"
    anatomia["vlm_usado"] = True
    anatomia["modelo_vlm"] = modelo_usado
    anatomia["referencia_arquivo"] = img_p.name
    anatomia["protocolo_ativacao_direcao_arte"] = construir_protocolo_ativacao_direcao_arte()

    if saida_json:
        jp = Path(saida_json)
        jp.parent.mkdir(parents=True, exist_ok=True)
        jp.write_text(json.dumps(anatomia, ensure_ascii=False, indent=2), encoding="utf-8")
    if saida_overlay:
        renderizar_overlay_anatomia(img_p, anatomia, Path(saida_overlay))
    return anatomia


if __name__ == "__main__":
    import sys
    if len(sys.argv) < 4:
        print("Uso: 2026-12-08_anatomia_vlm.py <ref_img> <out_json> <out_overlay_png>", file=sys.stderr)
        raise SystemExit(2)
    res = extrair_anatomia_vlm_cv(sys.argv[1], sys.argv[2], sys.argv[3])
    print(json.dumps({"ok": True, "vlm_usado": res["vlm_usado"], "modelo_vlm": res["modelo_vlm"], "elementos": len(listar_elementos_planos(res))}, ensure_ascii=False))
