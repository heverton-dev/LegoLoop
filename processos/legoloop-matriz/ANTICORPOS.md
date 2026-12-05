---
schema: anticorpos.v1
processo: legoloop-matriz
total_anticorpos: 1
globais: 1
dominio: 0
regras_inviolaveis:
  - pacote: "roteamento/gemini-cota"
    antidoto: "Ao ver 429 do Gemini: ler quotaId no corpo; se for PerDay, trocar de modelo (gemini-3.5-flash respondeu 200) ou de pr..."
---

# 🛡️ Banco de Anticorpos — legoloop-matriz

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json`.

## Regras de Domínio (0)

_Nenhuma regra cadastrada nesta seção._

## Regras Globais (1)

### `roteamento/gemini-cota`
- **Antídoto:** Ao ver 429 do Gemini: ler quotaId no corpo; se for PerDay, trocar de modelo (gemini-3.5-flash respondeu 200) ou de projeto (chaves DEV_NN_APIS_GEMINI) em vez de esperar; nunca imprimir chaves ao diagnosticar; mascarar tambem linhas de comentario do .env.
- **Erro Evitado:** Erro 429 de cota do Gemini (gemini-3.6-flash) tratado como transitório; o aviso reset after Ns engana.
- **Causa Raiz:** A camada gratuita do Google AI Studio limita 20 requisicoes por dia por projeto e por modelo (GenerateRequestsPerDayPerProjectPerModel-FreeTier, retryDelay 52355s); a cota nao se renova em segundos.
- **Assinatura:** `sha256:235537e7f37eb2884c8d016d9601cb1d71bdae5d1e379acaaf34d91697df2c07`

