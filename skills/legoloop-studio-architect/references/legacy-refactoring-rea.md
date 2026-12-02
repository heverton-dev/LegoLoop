# Protocolo de Refatoracao de Aplicacoes Legadas (REA Bit-a-Bit + Strangler Fig)

Modulo `[REFACTOR]` da Especificacao Mestre Studio Apps v8.0 Gold Master. Carregue somente ao migrar ou refatorar aplicacoes existentes (Node.js, Python, Java, PHP, C# ou Go legado).

---

## 1. Auditoria Reversa Bit-a-Bit (`AC-REA-001`)

Nunca comece a reescrever um sistema lendo apenas `README.md`, `package.json` ou o topo do schema.

Antes de escrever a primeira linha de codigo em Go:

1. **Inventario Completo:** Liste e leia 100% dos arquivos de rotas/endpoints, controladores, servicos, middlewares, schemas/migrations, jobs agendados, integracoes externas e componentes de tela do projeto original.
2. **Matriz de Rastreabilidade Obrigatoria:** Entregue ao usuario a tabela completa antes de iniciar a implementacao:

| Modulo / Rota / Tela Legada | Regra de Negocio & Dados | Fatia Go Destino (`internal/<dominio>`) | Status (`Migrado` / `Edge PWA` / `Adiado` / `Descartado`) | Justificativa |
| :--- | :--- | :--- | :--- | :--- |
| Ex.: `POST /api/orders` | Calcula frete e baixa estoque | `internal/pedidos` | Migrado | Paridade 100% |

3. **Declaracao Honesta de Escopo:** Nunca entregue um recorte parcial chamando de "MVP completo". Tudo o que ficar de fora ou adiado deve constar explicitamente na matriz com motivo tecnico.

---

## 2. Migracao Incremental Strangler Fig (`AC-REA-002`)

Para Macro Apps legados em producao que nao podem sofrer virada big-bang:

1. **Proxy Reverso Nativo:** Coloque o servidor Go na frente do legado usando `net/http/httputil.ReverseProxy` (stdlib) para encaminhar automaticamente rotas ainda nao migradas.
2. **Extracao por Fatia Vertical:** Migre um dominio de negocio por vez (`internal/<dominio>`), registrando suas rotas no `http.ServeMux` do Go enquanto o restante continua atendido pelo proxy.
3. **Remocao do Legado:** Quando 100% das rotas da matriz estiverem em Go e validadas em producao, remova o `ReverseProxy` e desative o servico legado.

---

## 3. Testes de Paridade de Contrato (Shadow / Golden Diff)

- Capture payloads JSON reais (requisicoes e respostas, status HTTP e casos de borda) do sistema legado e salve como fixtures anonimizadas em `testdata/golden/`.
- Escreva testes em Go (`parity_test.go`) que executam os novos handlers contra as fixtures e comprovam identidade estrutural, calculos exatos (convertidos para `int64` centavos) e regras de autorizacao.
- **Fuzzing Obrigatorio (`testing.F`):** Crie testes `Fuzz*` para parsers criticos migrados (CSV, chaves fiscais NFC-e/NF-e, telefones BR, expressoes de filtro, importadores JSON).

---

## 4. Migracao de Dados Legados

- Construa uma rotina ou subcomando CLI idempotente (`cmd/migrate` ou flag `--migrate-from`) para importar dados de PostgreSQL, MySQL, MongoDB, Supabase ou SQLite legado.
- Preserve IDs originais (ou mapeie de forma deterministica para `UUIDv7` mantendo tabela de correspondencia durante a transicao).
- Converta valores decimais/float financeiros para `int64` centavos com arredondamento bancario explicito e datas locais para UTC RFC 3339.
- Valide contagens de registros, somatorios financeiros e `ownerId`/`tenantId` ao fim da migracao (relatorio de reconciliacao).

---

## 5. Mapa Vivo de Modulos (`MAPA_MODULOS.md`)

Obrigatorio na raiz de qualquer Macro App ou Refatoracao Legada. Mantem uma visao enxuta (<= 100 linhas) atualizada a cada fatia concluida:
- Lista de fatias em `internal/<dominio>/` e sua responsabilidade.
- Contratos/interfaces expostos entre fatias e eventos publicados no `eventbus`.
- Mapa de rotas HTTP e status de migracao.

Isso permite que qualquer novo agente ou harness retome o projeto instantaneamente sem reler o repositorio inteiro.
