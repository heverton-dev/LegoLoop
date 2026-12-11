---
name: legoloop-layers-extract
description: Extrai todas as camadas e grupos de arquivos PSD (único ou em lote) para PNGs com transparência, preview completo e manifest.json estruturado. Use quando o usuário pedir extração de camadas de PSD para landing pages ou Processos visuais.
consumes: Artifact:PSDFileOrDir
produces: Artifact:ExtractedLayersManifest
artifact: manifest.json
gate: file_exists('manifest.json') && has_pattern('manifest.json', '"errors":\s*0')
suggested_model: sonnet
---

# legoloop-layers-extract — Extração Determinística de Camadas PSD

> **Autor:** LegoLoop  
> **Versão:** 1.0.0  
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
* **Target Files (escopo de escrita permitido):**
  - Apenas dentro do diretório informado em `--output`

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

### Procedimento (passos determinísticos)

1. **Verificação de Dependências (Stop-Gate 1):**
   - Execute `python -c "import psd_tools, aggdraw, PIL, numpy; print('OK')"`.
   - Se falhar, instale com `pip install psd-tools aggdraw pillow numpy` e pare até validar `OK`.
2. **Inspeção de Destino (Stop-Gate 2):**
   - Se `--clean` for usado em pasta já populada, confirme antes com o usuário (ação destrutiva).
3. **Execução do Motor:**
   - Para um PSD: `python skills/legoloop-layers-extract/scripts/extract_psd.py --input "<arquivo.psd>" --output "<destino>"`
   - Para lote (ex.: 80 PSDs): `python skills/legoloop-layers-extract/scripts/extract_psd.py --input "<pasta_psds>" --output "<destino_lote>" --workers 4`
4. **Validação Pós-Extração (Stop-Gate 3):**
   - Confirme `"errors": 0` e `"non_empty_pngs" > 0` no `manifest.json` gerado.
   - Confirme que `empty_alpha == 0` nos PNGs exportados antes de avançar para a próxima etapa.

---

## 2. Invariantes & Regras Negativas (Negative Guardrails)

> [!CAUTION]
> **REGRAS NEGATIVAS INVIOLÁVEIS:**
> 1. **NUNCA** execute `layer.composite()` sem `layer_filter=lambda _: True` e `force=True`: grupos raiz ocultos (`visible=False`) produzem PNGs transparentes vazios que parecem pretos.
> 2. **NUNCA** rode o motor sem `aggdraw` instalado: formas vetoriais e traçados falham com `ImportError` durante a renderização forçada.
> 3. **NUNCA** altere ou sobrescreva os arquivos `.psd` de origem.
> 4. **NUNCA** considere a extração concluída sem validar `non_empty_pngs > 0` e `errors == 0`.

---

## 3. Comandos de Verificação & Testes de Terminal

- `python -c "import psd_tools, aggdraw, PIL, numpy; print('OK')"` (esperado `exit code 0`)
- `python skills/legoloop-layers-extract/scripts/extract_psd.py --help` (esperado `exit code 0`)
- `python skills/legoloop-layers-extract/scripts/extract_psd.py --input "<arquivo.psd>" --output "<destino>"` (esperado `exit code 0` e `"errors": 0`)
- `python skills/legoloop-layers-extract/scripts/extract_psd.py --input "<pasta_psds>" --output "<destino_lote>" --workers 4` (esperado `exit code 0`)
