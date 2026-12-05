---
id: INTENT-CONEXAO-ARTES
status: APPROVED
date: 2026-12-04
schema_version: 2
upstream: [DESKTOP-SKILL-ESTEIRA-ARTES-PREMIUM]
covers: [Q1]
---
# INTENT: Canonização da Esteira de Artes Premium Conexão Implantes (legoloop-conexao-artes)

> **Status:** APPROVED
> **Data:** 2026-12-04
> **Autor:** Operador & Ecossistema LegoLoop
> **Iniciativa:** Canonização do pacote `esteira-artes-premium.skill` como Processo oficial
> **Alvo:** `processos/legoloop-conexao-artes`, `skills/legoloop-conexao-artes`, `docs/manuals`, `docs/books/legoloop-conexao-artes`
> **Sessão:** faa8608a-0441-437f-975a-7747978a6f31
> **Confiança da Entrevista:** 100%
> **Template:** TEMPLATE_INTENT.md v2.0.0

## 1. Contexto e Motivação

* **O Problema Real:** O pacote `esteira-artes-premium.skill` contém 26 arquivos funcionais (scripts Python/Shell, referências, tokens de marca, gates G01-G22 e anticorpos), mas ainda está fora do catálogo e do grafo DAG oficial do LegoLoop.
* **Quem Sofre:** O operador que precisa executar a produção de artes promocionais da Conexão Implantes dentro do padrão LegoLoop com Stop-Gates auditáveis e fechamento 9/9.
* **O Porquê:** Canonizar o pacote como `legoloop-conexao-artes` tal como está, validar o funcionamento real com o manual e produtos da Conexão Implantes e deixar a generalização multi-marca para refatoração posterior.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** Skill isolada em `.skill` no Desktop sem manifesto 5 de 5, sem DAG v2 validado e sem fechamento no LegoLoop.
  * **Amanhã:** Processo `legoloop-conexao-artes` canonizado, validado com `legoloop validate`, com manual operacional, livro LegoPress, `SKILL.md` referenciando todos os nós e fechamento 9/9 verde.

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):

* [X]  Objetivo 1: Manter os 26 arquivos originais da esteira em `skills/legoloop-conexao-artes/` preservando os scripts Python/Shell, tokens de marca (`tokens-marca.json`) e regras de gates (G01-G22).
* [X]  Objetivo 2: Materializar o manifesto 5 de 5 em `processos/legoloop-conexao-artes/` (`pipeline.dag.json` schema v2 com `upstream_signatures`, `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`).
* [X]  Objetivo 3: Mapear os gates humanos (H1, H2, H3, H4, H8) como Stop-Gates e as etapas determinísticas (04, 06, 07, 08) para os scripts do pacote.
* [X]  Objetivo 4: Entregar manual operacional em `docs/manuals/2026-12-04_MANUAL_CONEXAO_ARTES.md` e livro didático em `docs/books/legoloop-conexao-artes/livro.json` para aprovação em `legoloop fechar "legoloop-conexao-artes"`.

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):

* Não refatorar ainda os scripts para suportar múltiplas marcas ou design systems personalizados (será feito em ciclo posterior após validação).
* Não alterar a biblioteca oficial de imagens em `F:\02--imagens-de-produtos\00--biblioteca-oficial` nem o binário externo PhotoCraft CLI.

## 3. Mapeamento Preliminar de Peças


| Identificador | Tipo da Peça | Especialidade / Skill                    | Papel no Processo                                                               |
| :------------ | :------------ | :--------------------------------------- | :------------------------------------------------------------------------------ |
| `PECA-01`     | `human_gate`  | `skills/legoloop-conexao-artes/SKILL.md` | Gates humanos H1 (Briefing), H2 (Conceito), H3 (Key visual) e H4 (Refinamento). |
| `PECA-02`     | `script`      | `2026-12-04_lote-combos.sh`              | Geração de spec, montagem PSD 9:16 via PhotoCraft e auditoria G01-G22.        |
| `PECA-03`     | `script`      | `2026-12-04_exportar-canais.sh`          | Desdobramento para 4:5 e 1:1 com exportação por canal e auditoria G01-G22.    |
| `PECA-04`     | `script`      | `2026-12-04_empacotar-entrega.py`        | Empacotamento final em `07-entrega/` com manifesto e leia-me.                   |
| `PECA-05`     | `script`      | `2026-12-04_montar-apresentacao.py`      | Geração do PDF de 6 páginas para diretoria e Stop-Gate H8.                   |

## 4. Governança Operacional e Restrições Inegociáveis

* **Gatilho Operacional de Disparo (Trigger):** `manual` (`legoloop run processos/legoloop-conexao-artes/pipeline.dag.json`).
* **Nível de Risco & Blast Radius:** Baixo (apenas adição de skill, processo, documentação e grafo no repositório).
* **Contrato de Evidência Factual:** `legoloop validate processos/legoloop-conexao-artes/pipeline.dag.json` retorna exit 0 e `legoloop fechar "legoloop-conexao-artes" --dry-run` fecha 9/9 etapas.
* **Premissas Assumidas:** Python 3 (Pillow, openpyxl), fontes em `ESTEIRA_FONTES` e `photocraft-cli.exe` são pré-requisitos do host em tempo de execução.

## 5. Critérios de Sucesso de Alto Nível


| # | Critério                                | Como se prova        | Comando / Evidência                                                   |
| :- | :--------------------------------------- | :------------------- | :--------------------------------------------------------------------- |
| 1 | DAG v2 válido com `upstream_signatures` | Exit code 0          | `legoloop validate processos/legoloop-conexao-artes/pipeline.dag.json` |
| 2 | Fechamento 9/9 aprovado                  | Todas as 9 etapas OK | `legoloop fechar "legoloop-conexao-artes"`                             |
