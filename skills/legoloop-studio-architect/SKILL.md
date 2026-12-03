---
name: legoloop-studio-architect
description: Use quando o usuário pedir para criar, evoluir, auditar ou refatorar um app Go da Suíte Studio com Monolito Modular e Vertical Slice Architecture. O Processo tem 5 nós: classificar o porte, especificar com pausa de aprovação, criar a fundação, implementar por fatia vertical e executar o Quality Gate com empacotamento de studio-<palavra>.zip. NÃO use para deploy (use legoloop-studio-deploy) nem para criar apps no Gemini (use legoloop-studio-creator).
consumes: Artifact:Home
produces: Artifact:Package
artifact: studio-<palavra>.zip
gate: file_exists('gate.json')
---

# Skill `legoloop-studio-architect`

Origem: skill externa `studio-apps-go-architect` v8.0, canonizada como Processo em 2026-12-02. As referências em `references/` e os modelos em `templates/` seguem o conteúdo original.

## Quando usar
- Criar um app novo da Suíte Studio em Go 1.24 ou mais novo.
- Evoluir ou auditar um app Go da Suíte.
- Refatorar um sistema legado (Node, Python, Java, PHP, C# ou Go antigo) para Go.

## Os 5 nós
| Nó | Tipo | O que faz | Gate |
| :--- | :--- | :--- | :--- |
| `n01_classificar` | script | Grava `porte.json`. O operador declara o porte; o porte decide o motor de persistência. | `exit_code == 0` |
| `n02_especificar` | LLM e Stop-Gate | Grava `especificacao.md` com 4 seções. Pede `[1] seguir \| [2] personalizar \| [0] cancelar`. Depois de `[1]`, grava `especificacao.json`. | `legoloop studio-architect especificacao` |
| `n03_fundacao` | script | Cria `AGENTS.md`, `arch_test.go`, `gate_test.go` (Quality Gate em Go, `go test -tags=gate ./...`), `docker-stack.yml`, `studio-app.json`, `web/tokens/tokens.css` e `internal/platform/`. Nos Tiers 2 e 3 e nas refatorações cria também `MAPA_MODULOS.md`. O hash de cada arquivo entra em `fundacao.json`. | `exit_code == 0` |
| `n04_fatias` | LLM | Implementa uma fatia `internal/<dominio>/` por vez, com teste. | `legoloop studio-architect fatia` |
| `n05_gate_e_pacote` | script | Roda o Quality Gate e grava `studio-<palavra>.zip`. | `exit_code == 0` |

Os nós n01, n03 e n05 não usam LLM.

## Porte e motor
O porte vai em `--porte`. Os dois primeiros valores são `micro` e `medio`. O valor de maior porte aparece em `legoloop studio-architect classificar --help`.
- `micro`: Tier 1, JSON atômico.
- `medio`: Tier 2, SQLite WAL.
- Valor de maior porte: Tier 3, PostgreSQL com `pgx/v5`, e `MAPA_MODULOS.md` obrigatório.
- `--legado`: refatoração de sistema legado. Exige a Matriz de Rastreabilidade na especificação e informa também o porte do alvo.

## Carga lazy das referências
Cada nó lê só as referências dele. O n01 grava a lista em `porte.json`.
| Nó | Referências |
| :--- | :--- |
| n02 | `[CORE-GO]` e `[CORE-OPS]`, mais `[TIER-DB]` nos portes `medio` e de maior porte e `[REFACTOR]` com `--legado` |
| n04 | `[CORE-GO]` e `[CORE-UI]`, mais `[TIER-DB]` nos portes `medio` e de maior porte e `[EDGE-OFFLINE]` com `--edge` |
| n05 | `[QUALITY]` |

Arquivos:
- `[CORE-GO]` `references/go-vsa-architecture.md`
- `[CORE-UI]` `references/design-system-pwa.md`
- `[REFACTOR]` `references/legacy-refactoring-rea.md`
- `[QUALITY]` `references/antibodies-and-gates.md`
- `[TIER-DB]` `references/go-vsa-architecture.md`, seção 5 (persistência e migrações). Carregue só essa seção.
- `[EDGE-OFFLINE]` `references/design-system-pwa.md`, seção 5 (hardware, mídia e offline-first). Use `--edge` para apps PWA de mobilidade, com hardware local ou sem conexão contínua.
- `[CORE-OPS]` `references/platform-sso-deploy.md`: cópia fiel do original, mantida por decisão do operador em 2026-12-02. O hook de vazamento marca a leitura desse arquivo, e o operador aceitou a exposição da chave que ele contém. As regras de manifesto e de stack que o gate aplica estão em `internal/studioarchitect/gate_manifesto.go`.

## Comandos oficiais
Todo comando roda com `timeout` e `< /dev/null` (AC-PROC-003).
```bash
legoloop studio-architect classificar --slug agenda --porte medio --dest . [--edge] [--spec-app spec_01_agenda.md --bastao bastao.md]
legoloop studio-architect especificacao --dest .
legoloop studio-architect fundacao --slug agenda --dest . --dominio-base exemplo.org
legoloop studio-architect fatia --fatia pedidos --dest .
legoloop studio-architect gate --slug agenda --dest . --empacotar
```
Pelo Processo: `legoloop exec legoloop-studio-architect --workdir <pasta do projeto> --var SLUG=agenda --var PORTE=medio --var LEGADO=false --var SPEC_APP= --var BASTAO= --var SPEC_MESTRE= --var DOMINIO_BASE= --var SEM_VULN= --var SEM_VISUAL= --var APROVADO_POR=operador --allow-scripts --allow-unit-no`. Use `APROVADO_POR=operador` só depois do sim do operador. Sem a variável, o n03 recusa: não há aprovo. No modo harness, passe os caminhos em `SPEC_APP`, `BASTAO` e `SPEC_MESTRE`; o n01 grava o SHA-256 de cada um em `porte.json`, e `legoloop studio-architect especificacao --harness` só aprova com os três presentes e com o hash conferido.

## Como executar os nós com LLM
**n02, especificar:**
1. Escreva `especificacao.md` com 4 títulos de nível 2: árvore VSA; entidades, erros de domínio e interfaces; persistência e migrações; rotas HTTP e `studio-app.json`. Cada seção precisa de texto.
2. Com `--legado`, inclua a seção Matriz de Rastreabilidade. A tabela traz origem, destino, status e justificativa. O status é Migrado, Edge PWA, Adiado ou Descartado. Adiado e Descartado exigem justificativa.
3. **Dentro do Processo (`legoloop exec`), pare aqui.** Você roda sem humano: não espere resposta e nunca grave `aprovado: true`. O aprovo do operador entra no n03 pela variável `APROVADO_POR`, e o n03 grava `especificacao.json` por cima de qualquer coisa que você escrever.
4. **Fora do Processo (sessão interativa com o operador):** mostre a especificação e peça `[1] seguir | [2] personalizar | [0] cancelar`. Com `[1]`, grave `especificacao.json` com `{"aprovado": true, "data": "<UTC em RFC 3339>"}`.

**n04, fatias:** implemente uma fatia por vez com `handler.go`, `service.go`, `repository.go`, `model.go` e `service_test.go`. Rode `legoloop studio-architect fatia --fatia <dominio>` e só siga com a fatia verde. O resultado acumula em `fatias.json`.

Antes do n05, o projeto precisa de `go.mod`, `cmd/server/main.go`, `Dockerfile`, `.env.example`, `build.bat`, `build.sh` e `COMO_INSTALAR.md`.

## Quality Gate do n05
O gate roda 23 checks e grava `gate.json`: `go-vet`, `go-test-race`, `arch-vsa`, `web-modais`, `web-emoji`, `web-hex`, `manifesto`, `stack`, `dockerfile`, `arquivos-proibidos`, `http-raiz`, `govulncheck`, `visual-1280-390`, `go-versao`, `web-cabecalho-sem-badge`, `web-rodape-sem-botao`, `web-botnav-svg-palavra`, `web-scrollbar`, `web-border-left`, `web-aria-live`, `rotas-manifesto`, `saude-pronto` e `pdf-cinza-estatico`.
- `govulncheck` ausente reprova. Use `--sem-vuln "<motivo>"` para dispensar.
- O check visual exige `visual.json` depois do `legoloop web-qa`: `{"aprovado": true, "larguras": [1280, 390], "data": "<UTC em RFC 3339>"}`. Sem ele, use `--sem-visual "<motivo>"`.
- Um check dispensado guarda o motivo no `gate.json`.
- O `--empacotar` só grava o zip com o gate aprovado e atual. Arquivo alterado depois do gate reprova o empacotamento.

## Invariantes
1. **Taxonomia:** nome `Studio <Palavra>`, slug `studio-<palavra>`, pacote `studio-<palavra>.zip`, cookie `studio_<palavra>_session`, categoria de uma palavra.
2. **Arquitetura:** negócio em `internal/<dominio>/`, infraestrutura em `internal/platform/`. Import direto entre domínios é proibido. O `arch_test.go` vigia isso.
3. **Go idiomático:** `net/http` da stdlib, `//go:embed`, `CGO_ENABLED=0`, `log/slog`, `context.Context` como primeiro parâmetro e encerramento gracioso.
4. **Dados:** dinheiro em `int64` centavos, datas em UTC RFC 3339, chaves `UUIDv7` e `actor auth.Actor` contra IDOR.
5. **Visual:** tokens `--kf-*` sem hex solto, zero emoji, zero `alert`, `confirm` e `prompt`, tela em `100dvh`.
6. **Contratos:** `studio-app.json` sem campos extras na raiz, labels Traefik em `deploy.labels` e contêiner com `USER 65532:65532`.
7. **Shell seguro:** `timeout` e `< /dev/null` em todo comando. Nenhum servidor sobe em segundo plano pelo shell.

## Armadilhas
- Não renomeie identificadores legados: tokens `--kf-*`, headers `X-KF-*`, variáveis `KF_*`, cookie `kf_launcher_session` e `window.KF`.
- Não reescreva `/` para `/index.html` antes do `http.FileServer`. Sirva `index.html` com `fs.ReadFile` (AC-HTTP-001).
- Use `HOST` (padrão `127.0.0.1`) e `net.JoinHostPort(host, port)` no `http.Server` (e `ENV HOST=0.0.0.0` no `Dockerfile`) para nunca disparar pop-up do Firewall do Windows localmente.
- O `//go:embed web` só enxerga pastas abaixo do pacote que o declara. Em `cmd/server/` ele não alcança o `web/` da raiz. Declare o embed em um pacote na raiz ou dentro de `web/`.
- O template de stack traz o domínio de exemplo `vpsconexao.org`. Use `--dominio-base` para trocar.
- Guarde estado volátil fora desta skill e do `AGENTS.md`: cores em `PALETA_CORES_SUITE.md`, progresso no arquivo de handoff.
- Rode `go doc` antes de usar API incomum e justifique todo `go get`.

## Relatos de erro
Erro novo vira anticorpo: `legoloop anticorpos registrar legoloop-studio-architect --pacote <pacote> --erro <erro> --causa <causa> --antidoto <antidoto>`. O catálogo de regras `AC-*` fica em `references/antibodies-and-gates.md`.
