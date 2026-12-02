# Manual Operacional — `legoloop-studio-architect`

**Data:** 2026-12-02  
**Processo:** `legoloop-studio-architect` (canoniza a skill externa `studio-apps-go-architect` v8.0)  
**Motor:** `internal/studioarchitect` e a CLI `legoloop studio-architect`  
**Natureza:** híbrida. Os nós n01, n03 e n05 são determinísticos (zero LLM). Os nós n02 e n04 usam LLM.

## 1. Quando usar
- Criar um app novo da Suíte Studio em Go 1.22 ou mais novo, com Monolito Modular e Vertical Slice Architecture.
- Evoluir ou auditar um app Go da Suíte.
- Refatorar um sistema legado para Go (use `--legado`).
- Para deploy, use `legoloop-studio-deploy`. Para criar apps no Gemini, use `legoloop-studio-creator`.

## 2. Entradas do operador
| Entrada | Flag ou variável | Regra |
| :--- | :--- | :--- |
| Palavra do app | `--slug` ou `SLUG` | Uma palavra minúscula de a a z. O pacote final é `studio-<palavra>.zip`. |
| Porte | `--porte` ou `PORTE` | O operador declara. O porte decide o motor: Tier 1 JSON atômico, Tier 2 SQLite WAL, Tier 3 PostgreSQL. |
| Refatoração legada | `--legado` ou `LEGADO` | Exige a Matriz de Rastreabilidade na especificação. |
| Domínio base | `--dominio-base` ou `DOMINIO_BASE` | Opcional. Troca o domínio de exemplo do template de stack. |
| Dispensas | `--sem-vuln` e `--sem-visual` | Cada uma exige um motivo escrito. |

## 3. Passo a passo

### n01 — Classificar o porte
```bash
legoloop studio-architect classificar --slug agenda --porte medio --dest .
```
Grava `porte.json` com o tier, o motor e a lista de referências que cada nó lê.

### n02 — Especificar (LLM e Stop-Gate)
1. O agente grava `especificacao.md` com 4 seções: árvore VSA; entidades, erros e interfaces; persistência e migrações; rotas HTTP e `studio-app.json`.
2. Com `--legado`, a especificação traz também a Matriz de Rastreabilidade. O status é Migrado, Edge PWA, Adiado ou Descartado. Adiado e Descartado exigem justificativa.
3. O agente pede `[1] seguir | [2] personalizar | [0] cancelar`.
4. Com `[1]`, o agente grava `especificacao.json` com `aprovado: true` e a data em RFC 3339.
5. Confira com `legoloop studio-architect especificacao --dest .`.

### n03 — Fundação
```bash
legoloop studio-architect fundacao --slug agenda --dest .
```
Valida a especificação e cria `AGENTS.md`, `arch_test.go`, `docker-stack.yml`, `studio-app.json`, `web/tokens/tokens.css` e `internal/platform/`. O comando recusa sobrescrever. Use `--force` só quando quiser trocar os arquivos. Grava `fundacao.json` com o hash de cada arquivo.

### n04 — Fatias (LLM)
O agente cria uma fatia `internal/<dominio>/` por vez, com `handler.go`, `service.go`, `repository.go`, `model.go` e `service_test.go`. Depois de cada fatia:
```bash
legoloop studio-architect fatia --fatia pedidos --dest .
```
O comando roda `go vet`, `go test -race` e o `arch_test`. O resultado acumula em `fatias.json`. A próxima fatia só começa com a anterior verde.

Antes do n05, o projeto precisa de `go.mod`, `cmd/server/main.go`, `Dockerfile`, `.env.example`, `build.bat`, `build.sh` e `COMO_INSTALAR.md`.

### n05 — Quality Gate e pacote
```bash
legoloop studio-architect gate --slug agenda --dest . --empacotar
```
O gate roda 13 checks e grava `gate.json`. Com o gate aprovado, `--empacotar` grava `studio-agenda.zip`.

| Check | O que prova |
| :--- | :--- |
| `go-vet`, `go-test-race`, `arch-vsa` | Código limpo, testes sem corrida e isolamento entre fatias. |
| `web-modais`, `web-emoji`, `web-hex` | Zero `alert`, `confirm` e `prompt`, zero emoji e zero cor hexadecimal fora de `tokens.css`. |
| `manifesto` | `studio-app.json` sem campos extras na raiz e com a taxonomia correta. |
| `stack` | Labels Traefik em `deploy.labels`, um `Host(...)` literal, `tls=true` e `network_conexao`. |
| `dockerfile` | Último `USER 65532:65532` e `EXPOSE 8080`. |
| `arquivos-proibidos` | Nenhum `.env`, `*.key`, `*.pem`, `*.pfx` nem `*_data.json`. |
| `http-raiz` | O app compila, sobe em porta livre e responde 200 em `GET /`, sem redirecionamento. |
| `govulncheck` | Sem vulnerabilidade conhecida. Ferramenta ausente reprova. |
| `visual-1280-390` | `visual.json` aprovado em 1280 e 390 px depois do `legoloop web-qa`. |

## 4. Dispensas
- `--sem-vuln "<motivo>"` dispensa o `govulncheck` só quando a ferramenta está ausente.
- `--sem-visual "<motivo>"` dispensa o check visual.
- O motivo entra no `gate.json`. O empacotamento recusa dispensa sem motivo.

## 5. Pacote
- O zip não tem pasta wrapper. `Dockerfile` e `docker-stack.yml` ficam na raiz.
- O zip não leva `porte.json`, `especificacao.md`, `especificacao.json`, `fundacao.json`, `fatias.json`, `gate.json`, `visual.json`, `.git` nem `node_modules`.
- O zip é determinístico: mesma entrada gera os mesmos bytes.
- Arquivo alterado depois do gate gera `ErrGateDesatualizado`. Rode o gate de novo.

## 6. Códigos de saída
- `0`: ok.
- `1`: reprovado ou falha.
- `2`: uso incorreto, como porte, slug ou domínio inválido.

## 7. Segurança e erros aprendidos
- Todo comando roda com `timeout` e `< /dev/null`. O gate não sobe servidor pelo shell: o `http-raiz` usa `exec.CommandContext` e mata o processo no fim.
- Nunca use `--yes` no runner. Ele aprova os Stop-Gates sem o operador.
- Erro novo vira anticorpo: `legoloop anticorpos registrar legoloop-studio-architect --pacote <pacote> --erro <erro>`.
- O `//go:embed web` só enxerga pastas abaixo do pacote que o declara. Declare o embed em um pacote na raiz ou dentro de `web/`.
