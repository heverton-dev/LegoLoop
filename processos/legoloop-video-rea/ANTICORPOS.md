---
schema: anticorpos.v1
processo: legoloop-video-rea
total_anticorpos: 3
globais: 0
dominio: 3
regras_inviolaveis:
  - pacote: "internal/videorea"
    antidoto: "chamar ingestVideo no run, retry no-certifi em erro SSL, aceitar audio.m4a e transcrever via faster-whisper"
  - pacote: "internal/videorea"
    antidoto: "compilar PDF real via pandoc+typst em bundle_pdf.go e gerar governanca/skill/livro ricos em bundle_content.go"
  - pacote: "internal/videorea"
    antidoto: "V2: DetectPlatform universal, assets_collect, vault_match com matriz.Rank, custo somado real, dag_dynamic+triagem e -..."
---

# 🛡️ Banco de Anticorpos — legoloop-video-rea

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json`.

## Regras de Domínio (3)

### `internal/videorea`
- **Antídoto:** chamar ingestVideo no run, retry no-certifi em erro SSL, aceitar audio.m4a e transcrever via faster-whisper
- **Erro Evitado:** video-rea run pulava ingest e falhava em SSL/m4a
- **Causa Raiz:** runProcessoCompleto ignorava ingest, DownloadWithRunner só aceitava audio.aac e falhava em SSL no Windows
- **Assinatura:** `sha256:71227a9955565d3d4968f65bcbae3b211e61ebbaabc2787b7b6f0a579cfc1144`

### `internal/videorea`
- **Antídoto:** compilar PDF real via pandoc+typst em bundle_pdf.go e gerar governanca/skill/livro ricos em bundle_content.go
- **Erro Evitado:** PDF gerado por writeLocalBook era stub com bytes nulos
- **Causa Raiz:** bundle_factory.go gravava 55KB de zeros com cabecalho PDF-1.4 e ignorava brain e dossier
- **Assinatura:** `sha256:ec04ed88f2cf019d8212f924cda70a0deea1e14af49c849de4d6cc2ffb65659c`

### `internal/videorea`
- **Antídoto:** V2: DetectPlatform universal, assets_collect, vault_match com matriz.Rank, custo somado real, dag_dynamic+triagem e --stop-gate
- **Erro Evitado:** video-rea V1 ignorava matriz, LinkedIn/Web/local, coleta de links e gerava DAG video-motion fixo
- **Causa Raiz:** curator sem internal/matriz, DetectPlatform restrito, calculateTotalCost fixo 180 e buildCanonicalDAG hardcoded
- **Assinatura:** `sha256:b5e128b5e8015cddb94a60d371f21732a38821c4e87370cf600973778fc208ad`

## Regras Globais (0)

_Nenhuma regra cadastrada nesta seção._

