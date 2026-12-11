---
name: legoloop-layers-extract
description: Extrai todas as camadas e grupos de arquivos PSD (único ou em lote) para PNGs com transparência, preview completo e manifest.json estruturado. Use quando o usuário pedir extração de camadas de PSD para landing pages ou Processos visuais.
consumes: Artifact:PSDFileOrDir
produces: Artifact:ExtractedLayersManifest
artifact: out/03_validacao.json
gate: file_exists('out/03_validacao.json') && has_pattern('out/03_validacao.json', '"exit_code":\s*0')
suggested_model: sonnet
load: lazy
execution_modes: [cli, agente, estudio]
os_support: [windows, linux, macos]
harness_support: [any]
---

# legoloop-layers-extract — Extração Determinística de Camadas PSD

> **Autor:** LegoLoop  
> **Versão:** 1.1.0  
> **Template:** TEMPLATE_PIECE_SKILL.md v2.0.0  

---

## 1. Contexto & Contratos de I/O

**Quando usar:** quando houver necessidade de extrair todas as camadas (visíveis e ocultas) de um arquivo `.psd` ou de um lote de `.psd` para PNGs individuais com transparência, preview completo e `manifest.json`.  
**Quando NÃO usar:** para editar arquivos PSD originais, converter formatos sem extração de camadas ou gerar HTML/CSS diretamente sem os assets extraídos.

* **Consumes (Entradas Obrigatórias):**
  - `--input`: caminho absoluto de um arquivo `.psd` ou pasta contendo arquivos `.psd`
  - `--output`: caminho absoluto da pasta de destino
  - `--workers`: número de processos paralelos em modo lote (opcional, padrão `4`)
* **Produces (Saídas Mecânicas):**
  - PNGs individuais por camada e compostos de grupo (`__group.png`)
  - `_preview_completo.png` na raiz de saída de cada PSD
  - `manifest.json` com dimensões do canvas, hierarquia, coordenadas (`bbox`), opacidade, `blend_mode`, textos e estatísticas
  - `out/03_validacao.json` com o veredito do gate final
* **Target Files (escopo de escrita permitido):**
  - Apenas dentro do diretório informado em `--output` e da pasta `out/`

### Posição no Macro Processo

Esta é a peça 2 do macro processo de artes. Ela consome o PSD entregue pela peça `legoloop-conexao-artes`.
Ela entrega o `manifest.json` e os PNGs para a peça `legoloop-layers-to-landing`.

### Schema de Saída (`manifest.json`)

```json
{
  "source": "string",
  "canvas": { "width": 1080, "height": 1920, "color_mode": "3" },
  "full_preview": "_preview_completo.png",
  "stats": {
    "total_nodes": 202,
    "exported_pngs": 202,
    "non_empty_pngs": 202,
    "skipped_empty": 0,
    "errors": 0
  },
  "layers": []
}
```

No modo lote, cada PSD gera uma subpasta com o seu `manifest.json`. A raiz recebe também `batch_manifest.json`.

### Procedimento (passos determinísticos)

1. **Verificação de Dependências (Stop-Gate 1):**
   - Execute `scripts/check_deps.py --saida out/01_deps.json` com `uv run --with psd-tools --with aggdraw --with pillow --with numpy`.
   - Se `exit_code` for diferente de 0, pare. Instale a dependência que falta e rode de novo.
2. **Inspeção de Destino (Stop-Gate 2):**
   - Se `--clean` for usado em pasta já populada, peça aprovação humana antes. É ação destrutiva.
3. **Execução do Motor:**
   - Para um PSD: `extract_psd.py --input "<arquivo.psd>" --output "<destino>" --saida out/02_extracao.json`
   - Para lote: `extract_psd.py --input "<pasta_psds>" --output "<destino_lote>" --workers 4 --saida out/02_extracao.json`
4. **Validação Pós-Extração (Stop-Gate 3):**
   - Execute `scripts/validate_extract.py "<destino>" --saida out/03_validacao.json`.
   - O script confere `errors == 0`, `non_empty_pngs > 0` e a presença de `_preview_completo.png` em cada manifest.

---

## 2. Invariantes & Regras Negativas (Negative Guardrails)

> [!CAUTION]
> **REGRAS NEGATIVAS INVIOLÁVEIS (Zero Stubs):**
> 1. **NEVER** execute `layer.composite()` sem `layer_filter=lambda _: True` e `force=True`: grupos raiz ocultos (`visible=False`) produzem PNGs transparentes vazios que parecem pretos.
> 2. **NEVER** rode o motor sem `aggdraw` instalado: formas vetoriais e traçados falham com `ImportError` durante a renderização forçada.
> 3. **NEVER** altere ou sobrescreva os arquivos `.psd` de origem.
> 4. **NEVER** considere a extração concluída sem validar `non_empty_pngs > 0` e `errors == 0`.
> 5. **NEVER** deixe um stub ou resultado simulado no lugar da extração real.

---

## 3. Comandos de Verificação & Testes de Terminal

- `uv run --with psd-tools --with aggdraw --with pillow --with numpy python -I skills/legoloop-layers-extract/scripts/check_deps.py --saida out/01_deps.json` (esperado `exit code 0`)
- `uv run python -I skills/legoloop-layers-extract/scripts/extract_psd.py --help` (esperado `exit code 0`)
- `extract_psd.py --input "<arquivo.psd>" --output "<destino>" --saida out/02_extracao.json` (esperado `exit code 0` e `"exit_code": 0` no JSON)
- `uv run python -I skills/legoloop-layers-extract/scripts/validate_extract.py "<destino>" --saida out/03_validacao.json` (esperado `exit code 0`)
- `legoloop validate "$DAG_DO_PROCESSO"` (esperado `exit code 0`)

---

## 4. Stop-Gates

- **Aprovação humana** antes de qualquer `--clean` em pasta populada.
- **Critério de parada:** qualquer gate com `exit_code` diferente de 0 interrompe o Processo. Corrija a causa e rode o nó de novo.

---

## 5. Contrato de I/O do Processo

```json
{
  "consumes": "Artifact:PSDFileOrDir",
  "produces": "Artifact:ExtractedLayersManifest",
  "variaveis": ["PSD_INPUT", "OUT_DIR"],
  "artefatos": ["out/01_deps.json", "out/02_extracao.json", "out/03_validacao.json"],
  "gate_final": "out/03_validacao.json com exit_code 0"
}
```

---

## 6. Mapa de Nós do DAG Canônico

- `n01_e01_deps` (script): verifica `psd_tools`, `aggdraw`, `PIL` e `numpy`. Produz `out/01_deps.json`.
- `n02_e02_extrair` (script): roda `extract_psd.py` em PSD único ou em lote. Produz `out/02_extracao.json`.
- `n03_e03_validar` (script): roda `validate_extract.py` sobre a pasta de saída. Produz `out/03_validacao.json`.
