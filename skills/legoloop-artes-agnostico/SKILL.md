---
name: legoloop-artes-agnostico
description: Produz artes promocionais para qualquer marca. O design system entra como BrandSpec congelado por hash, o contraste AAA é calculado, o conceito é aprovado antes do PSD, o cache usa chave por conteúdo e o QA roda em 4 frentes. Use quando o usuário pedir artes de campanha, posts ou stories para uma marca, com a Conexão Implantes como piloto.
consumes: Artifact:IntakeIR
produces: Artifact:RetrospectivaIR
artifact: out/09_retrospectiva.json
gate: file_exists('out/09_retrospectiva.json') && has_pattern('out/09_retrospectiva.json', '"exit_code":\s*0')
suggested_model: sonnet
load: lazy
execution_modes: [cli, agente, estudio]
os_support: [windows, linux, macos]
harness_support: [any]
---

# legoloop-artes-agnostico — Artes de qualquer marca com contratos IR

> **Autor:** LegoLoop  
> **Versão:** 1.0.0  
> **Origem:** sessão 49cbd42c (motor v2 do projeto de artes, DAG v3 de 23 nós e entrevista do `legoloop-fabricar`) e skill `legoloop-conexao-artes`.  

---

## 1. Contexto & Contratos de I/O

**Quando usar:** quando o usuário quiser artes promocionais de uma campanha para qualquer marca, com design system como entrada, no formato 9:16 por padrão.  
**Quando NÃO usar:** para a campanha da Conexão com as regras e o PhotoCraft já fechados, use `legoloop-conexao-artes`. Para vídeo, use `legoloop-video-generativo`.

* **Consumes (Entradas Obrigatórias):**
  - `--ir-dir`: pasta de trabalho com os contratos IR da campanha
  - `intake.ir.json`: marca, campanha, peças com `copy` e formatos
  - `brandspec.ir.json`: cores `fundo`, `texto` e `destaque`, fontes e logo
* **Produces (Saídas Mecânicas):**
  - `out/01_intake.json` e `out/02_brandspec.json`: veredito, contrastes e `brandspec_hash`
  - `out/03_ativos.json` e `out/04_conceito.json`: inventário e conceito validados
  - `out/06_producao.json`: cobertura de peça e formato, com a chave de cache conferida
  - `out/07_qa.json` e `out/08_exportar.json`: QA das 4 frentes e entrega com hash
  - `out/09_retrospectiva.json`: lições da campanha
* **Target Files (escopo de escrita permitido):**
  - A pasta `--ir-dir` (IR, prévias, PSD e entrega) e a pasta `out/`.

### Posição no Macro Processo

Esta peça gera as artes. O `legoloop-layers-extract` e o `legoloop-layers-to-landing` podem consumir os PSDs. O `legoloop-conexao-artes` é a especialização piloto da Conexão.

### Os 8 clusters

- **0. Briefing:** o Analista de Briefing valida marca, peças, copy e formatos.
- **1. Marca:** o Guardião do Design System congela o BrandSpec por hash e calcula o contraste AAA.
- **2. Ativos:** o Curador de Ativos inventaria cada imagem com SHA-256.
- **3. Conceito:** o Diretor de Arte propõe 3 rotas e uma prévia, presas ao BrandSpec congelado.
- **4. Produção:** o Produtor de PSD gera uma arte por peça e formato, com cache por conteúdo.
- **5. QA:** o Auditor confere 4 frentes: visual, marca, técnico e copy.
- **6. Entrega:** o Editor empacota PNG com dimensão e hash conferidos.
- **7. Aprendizado:** o Arquivista registra as lições da campanha.

### Procedimento (passos determinísticos)

1. **Intake:** o agente escreve `intake.ir.json`. O script barra peça sem `copy`, id repetido e formato desconhecido.
2. **BrandSpec:** o agente escreve `brandspec.ir.json`. O script calcula o contraste WCAG e o hash que congela o design system.
3. **Ativos:** o agente escreve `assets.ir.json`. O script confere o arquivo e o SHA-256 de cada ativo.
4. **Conceito:** o agente escreve `concept.ir.json` com 3 rotas, a rota escolhida e a prévia. O script confere o hash do BrandSpec.
5. **Aprovação do conceito:** o humano aprova BrandSpec, ativos e rota antes do PSD.
6. **Produção:** o agente gera os PSDs, no máximo 3 ao mesmo tempo, e escreve `production.ir.json`. O script recalcula cada chave de cache.
7. **QA:** o agente escreve `qa.ir.json` com as 4 frentes. O script recusa frente reprovada.
8. **Exportação:** o agente escreve `export.ir.json`. O script confere dimensão e hash de cada arquivo.
9. **Retrospectiva:** o agente escreve `retro.ir.json` com ao menos uma lição.
10. **Aprovação da entrega:** o humano confere as artes e aprova.

---

## 2. Invariantes & Regras Negativas (Negative Guardrails)

> [!CAUTION]
> **REGRAS NEGATIVAS INVIOLÁVEIS (Zero Stubs):**
> 1. **NEVER** ponha cor, fonte ou logo de marca no código ou na skill. A marca entra só pelo BrandSpec (`AC-AGN-001`).
> 2. **NEVER** aceite contraste menor que 7:1 entre texto ou destaque e o fundo (`AC-AGN-002`).
> 3. **NEVER** produza PSD antes da aprovação humana do conceito (`AC-AGN-004`).
> 4. **NEVER** use `run_id` ou data na chave de cache. A chave vem do conteúdo (`AC-AGN-005`).
> 5. **NEVER** rode mais de 3 PSDs ao mesmo tempo (`AC-AGN-006`).
> 6. **NEVER** entregue com uma frente de QA ausente ou reprovada (`AC-AGN-007`).
> 7. **NEVER** entregue arquivo sem largura, altura e SHA-256 conferidos (`AC-AGN-008`).

---

## 3. Comandos de Verificação & Testes de Terminal

- `uv run python -I skills/legoloop-artes-agnostico/scripts/artes_ir_gate.py --help` (esperado `exit code 0`)
- `... artes_ir_gate.py --saida out/01_intake.json intake --ir-dir <pasta>` (esperado `exit code 0`)
- `... artes_ir_gate.py --saida out/02_brandspec.json validar brandspec --ir-dir <pasta>` (esperado `exit code 0`)
- `... artes_ir_gate.py --saida out/03_ativos.json validar assets --ir-dir <pasta>` (esperado `exit code 0`)
- `... artes_ir_gate.py --saida out/04_conceito.json validar concept --ir-dir <pasta>` (esperado `exit code 0`)
- `... artes_ir_gate.py --saida out/06_producao.json validar production --ir-dir <pasta>` (esperado `exit code 0`)
- `... artes_ir_gate.py --saida out/07_qa.json validar qa --ir-dir <pasta>` (esperado `exit code 0`)
- `... artes_ir_gate.py --saida out/08_exportar.json validar export --ir-dir <pasta>` (esperado `exit code 0`)
- `... artes_ir_gate.py --saida out/09_retrospectiva.json validar retro --ir-dir <pasta>` (esperado `exit code 0`)
- `legoloop validate "$DAG_DO_PROCESSO"` (esperado `exit code 0`)

Os anticorpos ficam em `processos/legoloop-artes-agnostico/ANTICORPOS.md`.

---

## 4. Stop-Gates

- **Aprovação do conceito** antes do PSD (nó `e05_aprovar_rascunho`).
- **Aprovação da entrega** depois do QA (nó `e10_aprovar_entrega`).
- **Critério de parada:** qualquer gate com `exit_code` diferente de 0 interrompe o Processo. Corrija o contrato IR e rode o nó de novo.

---

## 5. Contrato de I/O do Processo

```json
{
  "consumes": "Artifact:IntakeIR",
  "produces": "Artifact:RetrospectivaIR",
  "variaveis": ["IR_DIR"],
  "artefatos": ["out/01_intake.json", "out/02_brandspec.json", "out/03_ativos.json", "out/04_conceito.json", "out/06_producao.json", "out/07_qa.json", "out/08_exportar.json", "out/09_retrospectiva.json"],
  "gate_final": "out/09_retrospectiva.json com exit_code 0"
}
```

---

## 6. Mapa de Nós do DAG Canônico

- `n01_e01_intake` (script): roda `intake`. Produz `out/01_intake.json`.
- `n02_e02_brandspec` (script): roda `validar brandspec`. Produz `out/02_brandspec.json`.
- `n03_e03_ativos` (script): roda `validar assets`. Produz `out/03_ativos.json`.
- `n04_e04_conceito` (script): roda `validar concept`. Produz `out/04_conceito.json`.
- `n05_e05_aprovar_rascunho` (stop_gate): o humano aprova o conceito antes do PSD.
- `n06_e06_producao` (script): roda `validar production`. Produz `out/06_producao.json`.
- `n07_e07_qa` (script): roda `validar qa`. Produz `out/07_qa.json`.
- `n08_e08_exportar` (script): roda `validar export`. Produz `out/08_exportar.json`.
- `n09_e09_retrospectiva` (script): roda `validar retro`. Produz `out/09_retrospectiva.json`.
- `n10_e10_aprovar_entrega` (stop_gate): o humano aprova a entrega.
