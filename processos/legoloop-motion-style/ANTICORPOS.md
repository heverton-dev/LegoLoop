---
schema: anticorpos.v1
processo: legoloop-motion-style
total_anticorpos: 5
globais: 0
dominio: 5
regras_inviolaveis:
  - pacote: "internal/motion"
    antidoto: "teto rígido de 2 rodadas de correção cirúrgica com retorno de ErrMaxRoundsExceeded quando VisualScore < 8.0"
  - pacote: "internal/motion"
    antidoto: "validar cabeçalho RIFF/WAVE em ValidateAudioSpec exigindo taxa de amostragem exatamente 48000Hz para música e SFX sep..."
  - pacote: "internal/motion"
    antidoto: "VideoRenderer injetavel com remotionRenderer real (npm install, npx remotion render, mux AAC) e registerRoot no Root...."
  - pacote: "internal/motion"
    antidoto: "FONT_FAMILY limpo dedicado, modulos gerados a partir de todos os textos do bloco e palavra-chave pela palavra mais lo..."
  - pacote: "processos"
    antidoto: "migrar os manifestos para o schema vigente preservando o conteudo e derivando assinatura sha256 do erro; teste TestPr..."
---

# 🛡️ Banco de Anticorpos — legoloop-motion-style

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json`.

## Regras de Domínio (5)

### `internal/motion`
- **Antídoto:** teto rígido de 2 rodadas de correção cirúrgica com retorno de ErrMaxRoundsExceeded quando VisualScore < 8.0
- **Erro Evitado:** auditoria visual sem limite de rodadas entra em ciclo infinito
- **Causa Raiz:** correções sucessivas sem contador determinístico desperdiçavam recursos e degradavam o layout
- **Assinatura:** `sha256:5fbae9a3c55060cbf4dc3ac15a869b0dd4363bf51e3f31202d8dbc68a44eb5d4`

### `internal/motion`
- **Antídoto:** validar cabeçalho RIFF/WAVE em ValidateAudioSpec exigindo taxa de amostragem exatamente 48000Hz para música e SFX separados
- **Erro Evitado:** stems de áudio fora do padrão WAV PCM 16-bit 48000Hz
- **Causa Raiz:** taxa de amostragem divergente causava dessincronização no Remotion e no ffmpeg
- **Assinatura:** `sha256:58eed2ad50a29ab50e698348898bd1b7904dd98edd33cc7f94559b317e813b9a`

### `internal/motion`
- **Antídoto:** VideoRenderer injetavel com remotionRenderer real (npm install, npx remotion render, mux AAC) e registerRoot no Root.tsx com dependencias declaradas; testes Red TestEngineNaoGravaMP4Placeholder e TestRenderRootTSXRegistraRoot
- **Erro Evitado:** output.mp4 gravava placeholder de 23 bytes e Root.tsx gerado nao chamava registerRoot
- **Causa Raiz:** writeRenderManifestArtifact fabricava bytes de video e renderRootTSX/renderRemotionPackageJSON emitiam bundle nao renderizavel, sem dependencias declaradas
- **Assinatura:** `sha256:be586938bdd1f06a72882b69c57d5b42029d0f25e9f50352687cb55600f1c37b`

### `internal/motion`
- **Antídoto:** FONT_FAMILY limpo dedicado, modulos gerados a partir de todos os textos do bloco e palavra-chave pela palavra mais longa; teste Red TestCompositionImportaFonteComNomeLimpo
- **Erro Evitado:** fonte da marca nao carregava, faixa de cards vazia e palavra-chave virava artigo
- **Causa Raiz:** URL do @import recebia o nome da familia entre aspas, modulos descartavam a primeira cena e a palavra-chave usava a primeira palavra da frase
- **Assinatura:** `sha256:d404d31215c33680ce93fe4b4bc95d62a6389d117de8b363e1a9a8145518ffc9`

### `processos`
- **Antídoto:** migrar os manifestos para o schema vigente preservando o conteudo e derivando assinatura sha256 do erro; teste TestProcessosCincoPorCinco passa
- **Erro Evitado:** manifestos 5 por 5 em schema legado nao validam contra anticorpos.v1 e memoria_execucao.v1
- **Causa Raiz:** processos gravados antes da virada de schema ainda usavam versao mais anticorpos e execucoes em vez de schema_version, globais, dominio e sessoes
- **Assinatura:** `sha256:d4baa839e0e30e689081a62106ac6592f6d8b94c500acb1661bb3aea66c32007`

## Regras Globais (0)

_Nenhuma regra cadastrada nesta seção._

