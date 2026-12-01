---
schema: anticorpos.v1
processo: legoloop-studio-discovery
total_anticorpos: 5
globais: 0
dominio: 5
regras_inviolaveis:
  - pacote: "internal/studiodiscovery"
    antidoto: "AC-INGEST-001: ingerir contratos normativos exclusivamente por arquivos locais em Markdown no disco, proibindo leitura de URLs privadas de conversas compartilhadas"
  - pacote: "internal/studiodiscovery"
    antidoto: "AC-DIFF-SPEC-001: filtrar repeticoes de candidatos contra o catalogo existente e gerar cada especificacao diferencial com identidade unica normalizada por AC-TAXONOMY-001"
  - pacote: "internal/studiodiscovery"
    antidoto: "AC-PALETTE-LOCK-001: validar contraste sRGB WCAG AAA >= 7.0 contra #111827, #18181B, #FFFFFF e #F8F9FA e rejeitar qualquer hex presente na paleta bloqueada global"
  - pacote: "internal/studiodiscovery"
    antidoto: "AC-BATCH-001: fatiar a geracao em sub-lotes de no maximo 5 especificacoes por rodada mais 1 sub-lote isolado para o bastao de handoff, auditando contagem exata N+1"
  - pacote: "internal/studiodiscovery"
    antidoto: "AC-RESEARCH-001: exigir universo de 50 candidatos com metricas explicitas de Adocao, Paywall, Dor e Gratuidade antes de aplicar a formula deterministica 30/30/20/20"
---

# 🛡️ Banco de Anticorpos — legoloop-studio-discovery

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json`.

## Regras de Domínio (5)

### `internal/studiodiscovery` — `AC-INGEST-001`
- **Antídoto:** AC-INGEST-001: ingerir contratos normativos exclusivamente por arquivos locais em Markdown no disco, proibindo leitura de URLs privadas de conversas compartilhadas
- **Erro Evitado:** falha de ingestao normativa por URL privada inacessivel (AC-INGEST-001)
- **Causa Raiz:** dependencia de links privados de chat web que expiram ou bloqueiam automacao
- **Assinatura:** `sha256:6b2e9b3f1a8d4c7e0f5a2b1c9d8e7f6a5b4c3d2e1f0a9b8c7d6e5f4a3b2c1d01`

### `internal/studiodiscovery` — `AC-DIFF-SPEC-001`
- **Antídoto:** AC-DIFF-SPEC-001: filtrar repeticoes de candidatos contra o catalogo existente e gerar cada especificacao diferencial com identidade unica normalizada por AC-TAXONOMY-001
- **Erro Evitado:** especificacao duplicada ou conflitante com app existente no catalogo (AC-DIFF-SPEC-001)
- **Causa Raiz:** sobreposicao funcional com aplicacoes ja existentes na Suite Studio sem filtro diferencial
- **Assinatura:** `sha256:7c3f0c4a2b9e5d8f1a6b3c2d0e9f8a7b6c5d4e3f2a1b0c9d8e7f6a5b4c3d2e02`

### `internal/studiodiscovery` — `AC-PALETTE-LOCK-001`
- **Antídoto:** AC-PALETTE-LOCK-001: validar contraste sRGB WCAG AAA >= 7.0 contra #111827, #18181B, #FFFFFF e #F8F9FA e rejeitar qualquer hex presente na paleta bloqueada global
- **Erro Evitado:** colisao de cor entre apps ou contraste abaixo do padrao WCAG AAA 7.0 (AC-PALETTE-LOCK-001)
- **Causa Raiz:** escolha manual de cores sem calculo matematico sRGB nem conferencia da paleta global
- **Assinatura:** `sha256:8d4a1d5b3c0f6e9a2b7c4d3e1f0a9b8c7d6e5f4a3b2c1d0e9f8a7b6c5d4e3f03`

### `internal/studiodiscovery` — `AC-BATCH-001`
- **Antídoto:** AC-BATCH-001: fatiar a geracao em sub-lotes de no maximo 5 especificacoes por rodada mais 1 sub-lote isolado para o bastao de handoff, auditando contagem exata N+1
- **Erro Evitado:** ruido, colisao de nomes ou truncamento na geracao simultanea de lote completo (AC-BATCH-001)
- **Causa Raiz:** tentativa de sintetizar 11 arquivos simultaneamente em uma unica rodada provocando truncamento e ruido
- **Assinatura:** `sha256:9e5b2e6c4d1a7f0b3c8d5e4f2a1b0c9d8e7f6a5b4c3d2e1f0a9b8c7d6e5f4a04`

### `internal/studiodiscovery` — `AC-RESEARCH-001`
- **Antídoto:** AC-RESEARCH-001: exigir universo de 50 candidatos com metricas explicitas de Adocao, Paywall, Dor e Gratuidade antes de aplicar a formula deterministica 30/30/20/20
- **Erro Evitado:** selecao arbitraria sem evidencias de mercado ou pontuacao reproduzivel (AC-RESEARCH-001)
- **Causa Raiz:** selecao subjetiva de apps sem proxies mensuraveis nem criterio matematico reproduzivel
- **Assinatura:** `sha256:0f6c3f7d5e2b8a1c4d9e6f5a3b2c1d0e9f8a7b6c5d4e3f2a1b0c9d8e7f6a5b05`

## Regras Globais (0)

_Nenhuma regra cadastrada nesta seção._
