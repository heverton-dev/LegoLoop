# Caderno de Refatoração · legoloop-conexao-artes

## R-01 · 3 Versões Oficiais (`com-preco-cheio`, `com-preco-parcelado`, `sem-preco`) + Geração Incremental

- **Origem validada:** `F:\03--campanhas-e-design\artes--combos-scanner` (`03-arte-final/`, `07-entrega/` e `06-processo/ferramentas/2026-12-04_gerar-spec-combo.py` + `2026-12-04_empacotar-entrega.py`).
- **Estrutura de pastas alvo:**
  1. `com-preco/com-preco-cheio/` — exibe preço cheio com condição de pagamento secundária.
  2. `com-preco/com-preco-parcelado/` — exibe parcelas calculadas em destaque tipográfico principal quando houver parcelamento no briefing.
  3. `sem-preco/` — foco em benefício clínico e condições especiais sem preço numérico.
- **Modo incremental e otimização de execução:**
  - Em `n00_entrevista` (`inputs-entrevista.json`) e via flag `--versoes`, o usuário escolhe gerar `todas` ou apenas um subconjunto (ex.: só `sem-preco` para entrega rápida).
  - O projeto registra `versoes_geradas` e `versoes_pendentes` em `AAAA-MM-DD_memoria-execucao.json` e `05-processo/AAAA-MM-DD_metricas-auditoria.json`.
  - Em qualquer momento posterior, o usuário pode pedir a geração das versões pendentes no mesmo projeto sem refazer `H1`, `H3`, `H2a` e `H2`.
  - O empacotador (`2026-12-05_empacotar-entrega.py`) descobre dinamicamente as subpastas existentes em `03-producao/` (igual ao padrão de `artes--combos-scanner`) e atualiza `04-entrega/`.
- **Sugestões complementares:**
  - Regra estrita de elegibilidade: `com-preco/com-preco-parcelado` **nunca presume parcelamento padrão**; só é gerado para os promocionais específicos onde o parcelamento é **explícito** no briefing/planilha (se de 10 promocionais apenas 1 tiver parcelamento explícito, somente aquele 1 é gerado; onde não há especificação, nada é gerado).
  - Em `n06_exportacao_entrega`, gerar storyboard e página de resumo no PDF refletindo apenas as versões já produzidas no projeto, mantendo o manifesto incremental atualizado.
- **Status:** Implementação imediata concluída e validada em `2026-12-07` (`com-preco/com-preco-cheio`, `com-preco/com-preco-parcelado` seletivo por elegibilidade explícita, `sem-preco` + seleção sob demanda + geração incremental).

## R-02 · Jornada Estratégica: Skill -> Processo Canonizado LegoLoop -> Aplicação Studio Apps

- **Macrofluxo definido pelo usuário (`2026-12-07`):**
  1. `Skill` (origem) -> **Processo Canonizado LegoLoop** (*estágio atual de refino e consistência com Stop-Gates e métricas*) -> **Aplicação padrão `legoloop-studio-apps`**.
- **Referência obrigatória para a próxima fase:** `C:\Users\trcnologia\Desktop\LegoLoop\docs\references\ref-legoloop-studio-apps`.
- **Meta de saída desta etapa:** deixar `legoloop-conexao-artes` com contratos de entrada/saída, Stop-Gates e artefatos 100% fechados para conversão em aplicação via `studio-apps`.

## R-03 · Modelo Padrão de Planilha para o Solicitante

- **Objetivo:** disponibilizar um arquivo modelo padrão `.xlsx` (e instruções claras de colunas obrigatórias e opcionais: `codigo`, `titulo`, `preco`, `bruto`, `desconto`, `parcelas_boleto`, `parcelas_cartao`, `beneficio_clinico`, `versoes_solicitadas`) para o solicitante preencher antes da `n00_entrevista`.
- **Benefício direto:** alimenta de forma determinística `00-briefing/dados/`, viabiliza validação automática pré-P2 (`Briefing`) e prepara o formulário estruturado da futura aplicação `Studio Apps`.

## R-04 · Taxonomia Canônica de Paradas Humanas (`P1` a `P7`)

- **Motivo (`2026-12-07`):** a sequência anterior (`Confirmação inicial`, `H1`, `H3`, `H2a`, `H2`, `H4`, `H8`) estava fora de ordem numérica e sem nome descritivo, causando confusão ao usuário.
- **Mapeamento oficial em ordem cronológica (fonte única em `2026-12-05_comum.py` · `PARADAS_HUMANAS`):**
  1. `P1 · Entrada` (`n00_entrevista`) — antes `Confirmação inicial`
  2. `P2 · Briefing` (`n01_briefing`) — antes `H1`
  3. `P3 · Ativos` (`n02_selecao_ativos`) — antes `H3`
  4. `P4 · Anatomia` (`n03a_anatomia_arte`) — antes `H2a`
  5. `P5 · Conceito` (`n03_conceito`) — antes `H2`
  6. `P6 · Refinamento` (`n05_refinamento`) — antes `H4`
  7. `P7 · Entrega` (`n06_exportacao_entrega`) — antes `H8`
- **Regra ASD-STE100:** exibir sempre código + nome explícito (`PX · Nome`) em UI, relatórios e conversas guiadas; nunca usar sigla isolada sem rótulo.

## R-05 · Seleção Curada Sem Duplicatas e Cobertura Integral do Briefing (P3 · Ativos)
- **Problema observado:** `2026-12-05_gerar-folha-ativos.py` trazia cópias exatas (`A--drive` vs `classificadas`), mapas/diagramas (`mapa-kit-*`), fresas isoladas fora de contexto e omitia kits/peças citados no briefing.
- **Solução aplicada:** dedupe por `sha256` + `dHash` + `RMSE` entre miniaturas RGB, filtro de prefixos técnicos/diagramas, cobertura obrigatória de todas as famílias extraídas do briefing e fix no mapeamento de `05_componentes`.

## R-06 · Funil Positivo Interativo (Lote ou Oferta) e Blindagem Unitária Rígida (P2/P3)
- **Problema observado:** (1) `_garantir_unitarios_necessarios` abortava ao detectar qualquer item antigo em `00--unitarios-desmembrados`, deixando agrupamentos como `ti-base-s-e-l-juntos.png` e imagens com fundo opaco (`mu.png`, `borda_opaca=0.40`) na folha P3; (2) termos genéricos nas ofertas (`Implantes`, `Componentes`) puxavam linhas fora da campanha (ex.: Ptery NP, Fast).
- **Solução definitiva:**
  1. `auditar_especificacao_ofertas` em `2026-12-05_comum.py` + `2026-12-05_preparar-briefing.py` identifica termos vagos por oferta, gera `00-briefing/especificacao-ofertas.json` com opções reais do catálogo SQLite e habilita sessão interativa em **dois modos**: definição em **lote por termo** ou **oferta a oferta**.
  2. **Stop Gate Rígido em `2026-12-05_gerar-folha-ativos.py`:** aborta com `exit_code = 3` se restarem ofertas genéricas em aberto, busca estritamente pela whitelist positiva aprovada, recorta e persiste todos os compostos pendentes via `2026-12-05_desmembrar-ativos.py` e bloqueia (`exit_code = 4`) qualquer ativo não-kit com fundo opaco (`borda_opaca > 0.05`) ou `qtd_caixas > 1`.
