---
name: legoloop-auditoria-processos
description: Rito estruturado de auditoria humana passo a passo para Processos do LegoLoop em processos/<slug>/, registrando achados com tags em caderno vivo e aplicando correções em lote com validação final. Use quando o usuário pedir para auditar, homologar nó a nó ou refatorar um Processo usando um caso real.
---

# Auditoria Assistida de Processos — LegoLoop

Conduz a homologação de qualquer Processo (`processos/<slug>/`) executando um caso real nó a nó com participação humana, inspeção real de contratos e artefatos visuais, registro em caderno vivo e refatoração completa ao final.

## Idioma e Regras Base
- Operar 100% em **português do Brasil (pt-BR)**.
- Abrir o caderno da sessão em `docs/sessions/AAAA-MM-DD_CADERNO_AUDITORIA_<SLUG>.md` a partir de `modelos/caderno-auditoria.md`.
- Toda arte ou PDF gerado em um nó deve ser inspecionado visualmente antes de declarar entrega.

## Rito de Execução

### Passo 0 · Visão Geral do Processo
1. Ler o grafo DAG, `triagem.json`, `anticorpos.json` e o `SKILL.md` do Processo auditado.
2. Explicar em prosa clara: objetivo do Processo, problema resolvido, entradas esperadas e diagrama Mermaid limpo das etapas (sem HTML, rótulos entre aspas duplas, sem `/` em rótulos de aresta).
3. Pausar para autorização explícita do operador antes de iniciar o primeiro nó.

### Etapa por Nó (um nó por vez)
1. **Explicação pré-execução:** Descrever dependências, `context_in`, script/comando real, `context_out`, gate, executor, isolamento, timeout e parâmetros. **Pausar aguardando autorização.**
2. **Execução unitária:** Executar exclusivamente o nó autorizado no caso real (sem simular saídas nem pular para o nó seguinte).
3. **Inspeção e registro pós-execução:** Conferir exit code, contratos JSON e abrir cada imagem/PDF produzido; resumir os artefatos com caminhos exatos e anotar achados no caderno. **Pausar para auditoria do operador.**
4. **Tratamento de reprovação no Stop-Gate:** Quando o operador reprovar ou apontar ajuste, registrar o feedback com tag `[ANTICORPO]` ou `[CORRECAO]` no caderno e **re-executar o mesmo nó** até obter aprovação antes de avançar.

## Tags do Caderno Vivo
- `[CORRECAO]`: falha estrutural na DAG, contrato de arquivos, script, caminho hardcoded ou ausência de automação dedicada. Se não impedir o próximo passo imediato, entra no lote final.
- `[APRENDIZADO]`: melhoria de método, ordem operacional, ergonomia de pastas ou qualidade visual.
- `[ANTICORPO]`: regra preventiva permanente para promover a `anticorpos.json`, `ANTICORPOS.md` e referências do Processo.
- `[DECISAO]`: alteração arquitetural aprovada durante a auditoria (ordem dos nós, estrutura de diretórios, consolidação de formatos).
- `[BLOQUEANTE]`: falha que impede o avanço seguro ou falseia o resultado do próximo nó; **corrigir na hora**, registrar e só então prosseguir.

## Checklist de Auditoria em Cada Nó
- **Entradas iniciais explícitas:** Verificar se há nó inicial (`n00_entrevista`) documentado para CLI, Chat e Studio alimentando o primeiro processamento.
- **Memória viva:** Conferir se o nó grava estado e `proximo_passo` em `memoria_execucao.json` (no projeto e no Processo).
- **Ordem causal dos nós:** Confirmar se nenhuma etapa gera síntese antes de possuir seus insumos reais (ex.: selecionar ativos antes de desenhar conceito).
- **Aderência de contrato:** Comparar `context_in`/`context_out` da DAG contra os argumentos e arquivos realmente lidos/gravados pelo script.
- **Portabilidade e ambiente:** Eliminar caminhos fixos de Linux/Windows, verificar dependências de fontes no SO e garantir runtime compatível com `legoloop espinha verificar` (`uv run python` ou `bash`).
- **Organização cronológica de pastas:** Verificar se entregas finais ficam limpas e separadas de pastas técnicas auxiliares (`05-processo` sempre ao final).
- **Artefatos para público executivo:** Confirmar ausência de termos internos em PDFs de aprovação e presença de espaço estruturado para checklist, decisão e anotações de revisão.

## Encerramento e Aplicação em Lote
1. Após aprovar o último nó, revisar todas as linhas do caderno (`[CORRECAO]`, `[APRENDIZADO]`, `[ANTICORPO]`, `[DECISAO]`).
2. Aplicar todas as refatorações no Processo (DAG, `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`), nos scripts em `skills/<slug>/scripts/`, no `SKILL.md` e nos manuais em `docs/manuals/`.
3. Executar testes reais dos scripts atualizados e rodar todos os portões obrigatórios:
   - `legoloop validate` sobre o arquivo DAG do Processo
   - `legoloop espinha verificar`
   - ferramenta de taxonomia (`go run ./tools/taxlinter`) sobre as pastas alteradas
4. Fechar o ciclo com `legoloop fechar "<slug>"` e atualizar documentação viva + grafo de código.

## Nós do processo

- n01_visao_geral (Leitura estrutural e abertura do caderno de auditoria), skill. Gate: `file_exists('docs/sessions/${DATA}_CADERNO_AUDITORIA_${TEMA}.md')`.
- n02_auditoria_nos (Inspeção real nó a nó com registro de achados e anticorpos), skill. Gate: `file_exists('out/02_achados_nos.md')`.
- n03_refatoracao_lote (Aplicação em lote de correções, anticorpos e documentação), skill. Gate: `file_exists('out/03_lote_aplicado.md')`.
- n04_gates_validacao (Execução dos portões mecânicos da espinha e validação final), script. Gate: `exit_code == 0`.
