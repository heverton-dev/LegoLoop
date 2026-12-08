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

## R-07 · Arquitetura IR Generativa (Capa IR v1..v7 + Rota A IR v1)

- **Evolução completa (`2026-12-08`):**
  1. **v1/v2 (Protótipo VLM+CV+Solver):** extração inicial VLM+CV e solver heurístico (`2026-12-08_solver_capa_vlm.py` + `test_capa_vlm_v2.py`), sem separação formal entre anatomia, constituição de marca e blueprint.
  2. **v3 (Contratos IR iniciais):** introdução dos 3 contratos IR separados (`2026-12-08_contratos_ir.py` + `2026-12-08_compilador_ir.py` + `test_capa_ir_v3.py`), ainda acoplado a helpers pontuais de compilação.
  3. **v4 (Pipeline IR v4 modular):** separação limpa em 3 camadas tipadas (`2026-12-08_contratos_ir_v4.py`), transpilador com decisões explícitas de Filtro 0R (`2026-12-08_transpilador_0r.py`), compilador com auditoria pixel-a-pixel (`2026-12-08_compilador_ir_v4.py`) e suíte `test_capa_ir_v4.py`.
  4. **v5 (Anatomia VLM+CV auto-ativadora + kit 3D angulado):** `2026-12-08_anatomia_vlm.py` passa a exigir extração ao vivo (sem fallback CV cego quando VLM falha), com `protocolo_ativacao_direcao_arte`, overlay validado e `test_capa_ir_v5.py`.
  5. **v6 (Topologia fiel + N planos Z dinâmicos + PSD editável):** `compute_depth_planes` calcula N planos de profundidade crescentes sem hardcode (`1_de_N`..`N_de_N`) e `2026-12-08_exportar_psd_ir.py` gera PSDs nativos editáveis via `photocraft-cli.exe` (`04_capa_v6_nativo_3x4.psd` com 33.344.057 bytes validado em `test_capa_ir_v6.py`).
  6. **Diff humano em `04_capa_v6_nativo_3x4.psd` -> Capa IR v7 (`AC-077..AC-080`):** a edição humana sobre o PSD da v6 revelou 4 melhorias absorvidas no transpilador e registradas como anticorpos:
     - `AC-077` (vitrine horizontal ampla): unificação do palco dos heróis (`x=70..986`, kit `03_KIT-STARTFLEX` amplo, `03_IMPLANTE-FLEX` e `03_COMPONENTE-TIBASE` ancorados à direita em planos Z1..Z3 distintos) e `02_LUZ-AZUL` ampliada.
     - `AC-078` (topo dourado e escalado): `05_EYEBROW-TOPO` em `#D9BC6E` e escalonamento de `04_TITULO` (`>= 62 pt` no 3:4) e `05_SUBTITULO` (`>= 26 pt` no 3:4) centralizados em `x=540`.
     - `AC-079` (faixa editorial inferior em 2 colunas): `05_OFERTA-TAG` centralizada exatamente acima de `05_PILULA-BENEFICIO` à esquerda (`abs(x_tag - x_pilula) <= 2 px`), e `05_OFERTA-IMPACTO` (`>= 67 pt`, percentual `77% OFF` em `#D9BC6E` via dual-run no PSD) + `05_OFERTA-APOIO` (`>= 25 pt`) à direita (`x=609`).
     - `AC-080` (rodapé e CTA): maior respiro vertical, `07_CTA-PILULA` ampliada à direita e alinhamento vertical exato ao centro Y de `06_LOGO-CONEXAO` (`<= 2.0 px`), validado em `test_capa_ir_v7.py`.
  7. **Rota A IR v1 (`AC-081..AC-083`):** generalização do mesmo pipeline para peça promocional (`01_combo_start_flex`, ref `2026-12-07_promo-ref-04-14071000.jpg`) com detecção automática da topologia `split_assim_esq_dir`, coluna editorial à esquerda (`x=96`, `align=left`, `max_w=400.0`), vitrine à direita (`vis_box[0] >= 524` com 2 planos Z), faixa de oferta bipartida horizontal em 2 `card_surface` (`05_CARD-OFERTA-ESQ` + `05_CARD-OFERTA-DIR`) e CTA único no rodapé (`test_rota_a_ir_v1.py`).

- **Motores oficiais ativos (`skills/legoloop-conexao-artes/scripts/`):**
  - `2026-12-08_anatomia_vlm.py`: extração VLM+CV com `construir_protocolo_ativacao_direcao_arte`, `_chamar_vlm_com_retry`, `_refinar_cv_nas_zonas`, `renderizar_overlay_anatomia` e `extrair_anatomia_vlm_cv`.
  - `2026-12-08_contratos_ir_v4.py`: contratos formais das 3 camadas (`AnatomiaNodeIR`, `AnatomiaIR`, `BrandConstitutionIR`, `Filtro0RDecision`, `TextRunIR`, `SceneLayerIR`, `SceneBlueprintIR`) e `build_brand_constitution_v02`.
  - `2026-12-08_transpilador_0r.py`: Filtro 0R e transpilação genérica (`_detectar_topologia` entre `capa_centrada` e `split_assim_esq_dir`, `compute_depth_planes`, `_build_split_assim_body`, `_append_footer_layers`, `transpile_anatomy_to_blueprint`).
  - `2026-12-08_compilador_ir_v4.py`: compilação determinística para PNG (`compile_blueprint`, `_wrap_text_no_widows`, `_render_pill_layer` com `ink_box`, `_run_pixel_audit`, `build_comparative_board`) e runners `run_pipeline_capa_v4..v7` e `run_pipeline_rota_a_v1`.
  - `2026-12-08_exportar_psd_ir.py`: tradução para spec PhotoCraft (`blueprint_to_photocraft_spec`) e exportação PSD nativo editável via `photocraft-cli.exe` (`exportar_blueprint_para_psd`) com SmartObjects, `_export_text_2runs` (dual-run dourado) e `_export_pill_pair`.

- **Protótipos intermediários superados (mantidos para rastreabilidade histórica):**
  - `2026-12-08_solver_capa_vlm.py` e `test_capa_vlm_v2.py` (substituídos por `transpilador_0r.py` + `compilador_ir_v4.py`).
  - `2026-12-08_contratos_ir.py`, `2026-12-08_compilador_ir.py` e `test_capa_ir_v3.py` (substituídos por `contratos_ir_v4.py` + `compilador_ir_v4.py`).

- **Métodos implementados e invariantes:**
  - Extração VLM+CV com fail-fast (zero fallback CV cego) e overlay visual validado.
  - Detecção automática de topologia (`capa_centrada` vs `split_assim_esq_dir`) em `_detectar_topologia` pelas coordenadas normalizadas reais.
  - Planos Z dinâmicos crescentes sem hardcode (`compute_depth_planes`: `z_order` e `y_piso` estritamente crescentes, N ativos = N planos distintos).
  - Sombra colada pelo contorno alfa real (sem elipse genérica desconectada).
  - Wrapping tipográfico sem viúvas (`_wrap_text_no_widows`).
  - Centralização ótica de texto em pílulas por `ink_box` real (`getchannel("A").getbbox()`).
  - Auditoria pixel-a-pixel (`_run_pixel_audit`) e exportação PSD nativo via `photocraft-cli.exe` com dual-run dourado (`pos_texto`) e validação de fidelidade preview vs PNG nativo (`MAE < 18.0`).

- **Leis e gates verificados:**
  - `G12`: percentual de pixels dourados `<= 5.0%`.
  - `G22`: contraste WCAG mínimo `>= 8.0` para camadas não-legais, com exceção documentada para `05_EYEBROW-TOPO` em `#D9BC6E` na Capa v7 (`>= 5.0` na suíte `test_capa_ir_v7.py`; nota `>= 6.0` no código de auditoria).
  - Colisões: `colisoes_qtd == 0` (`colisoes_texto_texto == 0` e `colisoes_texto_heroi == 0`; sobreposição intra-cluster de heróis permitida `<= 25%`).
  - `AC-076`: zero travessão `—` (usar `•`).
  - `AC-074`: filetes metálicos dourados com gradiente linear 4 stops (`#A8873A` -> `#E8D48B` -> `#A8873A` -> `#C9A655`).
  - Margem e respiro: `margem_min_px >= 96` e `respiro_pct >= 40.0`.
  - Alinhamentos: `alinhamento_logo_cta_y_px <= 2.0` (`<= 1.0` na Rota A) e `alinhamento_tag_pilula_x_px <= 2.0` (Capa v7); erro de centro da pílula CTA `<= 1.0 px` na Rota A (limite `1.5 px` na Constituição v0.2).
  - Proporção física real: `kit_width / implante_width > 2.2` e `area_kit > area_implante > area_componente`.

- **Suítes de teste determinísticas:**
  - `test_capa_ir_v4.py` (5 testes), `test_capa_ir_v5.py` (5 testes), `test_capa_ir_v6.py` (6 testes), `test_capa_ir_v7.py` (5 testes) e `test_rota_a_ir_v1.py` (4 testes), totalizando 25 testes automatizados.
