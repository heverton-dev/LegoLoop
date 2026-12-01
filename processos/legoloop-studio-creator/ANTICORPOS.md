---
schema: anticorpos.v1
processo: legoloop-studio-creator
total_anticorpos: 2
globais: 0
dominio: 2
regras_inviolaveis:
  - pacote: "internal/geminicreator"
    antidoto: "remover sufixo a partir do primeiro parentese em preencherIdentidade"
  - pacote: "internal/geminicreator"
    antidoto: "sempre navegar para URL de nova conversa limpa antes de ativar modo executor e enviar arquivos"
---

# 🛡️ Banco de Anticorpos — legoloop-studio-creator

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json`.

## Regras de Domínio (2)

### `internal/geminicreator`
- **Antídoto:** remover sufixo a partir do primeiro parentese em preencherIdentidade
- **Erro Evitado:** nome do app extraido com texto entre parenteses do bastao
- **Causa Raiz:** linha Nome visivel no bastao inclui observacao normativa entre parenteses
- **Assinatura:** `sha256:eb1360801f83a001458db547db390f79a9e376dab47a05ee610f415f309e2ec5`

### `internal/geminicreator`
- **Antídoto:** sempre navegar para URL de nova conversa limpa antes de ativar modo executor e enviar arquivos
- **Erro Evitado:** duas aplicacoes criadas na mesma conversa
- **Causa Raiz:** reuso da aba CDP sem navegar para nova conversa limpa
- **Assinatura:** `sha256:c3954e84afd80edb1d08727176aba644504f69f5d1b9a90a25dbd4acbe487dfe`

## Regras Globais (0)

_Nenhuma regra cadastrada nesta seção._

