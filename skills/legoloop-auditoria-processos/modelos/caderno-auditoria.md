# Caderno de Auditoria de Processo — `<PROCESSO>`

> **Data:** AAAA-MM-DD
> **Processo auditado:** `<PROCESSO>` (`processos/<PROCESSO>/`)
> **Caso real de teste:** `<CAMINHO_PROJETO>`
> **Objetivo:** Registrar passo a passo o rito da auditoria assistida para refatoração em lote e consolidação de anticorpos.

## 1. Visão Geral (Passo 0)
- **Resumo aprovado pelo operador:** ...

## 2. Diário por Nó
- **Nó `<id>` — Pré-execução / Execução / Auditoria:**
  - Artefatos gerados: `...`
  - `[CORRECAO]` ...
  - `[APRENDIZADO]` ...
  - `[ANTICORPO]` ...
  - `[BLOQUEANTE]` ...
  - `[DECISAO]` ...

## 3. Lote de Fechamento
- [ ] DAG atualizada e validada (`legoloop validate`)
- [ ] Scripts portáveis sem hardcodes testados no host
- [ ] Anticorpos promovidos em `anticorpos.json` e `ANTICORPOS.md`
- [ ] Skill e manual atualizados
- [ ] Portões finais (`legoloop espinha verificar`, `taxlinter`, `legoloop fechar`)
