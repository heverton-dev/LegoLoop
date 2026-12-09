# Análise • processo `legoloop-triagem`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-triagem/` (`pipeline.dag.json` 5 nós, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json` nem `README.md`.
- `skills/legoloop-triagem/SKILL.md` e `comandos/legoloop-legoloop-triagem.md`.
- Código: `cmd/legoloop/main.go`, `triagem.go`, `migrar.go`, `triagem_test.go`; `internal/triagem/motor.go`, `triagem.go`, `catalogo.go`; `internal/dag/types.go` (`EffectiveMode`), `internal/orchestrix/unit_retention.go`; os 75 arquivos `processos/*/triagem.json` (como catálogo).

Comandos executados (só leitura):
- `legoloop validate processos/legoloop-triagem/pipeline.dag.json` → `✓ legoloop-triagem v — 5 nós válidos, sem ciclos` (a versão sai vazia).
- `go test -count=1 ./internal/triagem/...` → `ok ... 0.429s`.
- `legoloop triagem "quero planejar uma feature" --workspace . --json` (ordem do SKILL) → saída em texto, `Camada: ambiguidade`.
- `legoloop triagem --json "legoloop-ciclo"` e outros → `"camada": "ambiguidade"`.
- Laço: `legoloop triagem --json <slug>` para os 75 processos → `ok=24 ambiguo=51 errado=0`.
- `legoloop migrar-processos --dry-run` → lista JSON de processos válidos (sem gravar).

Limite: não executei `legoloop exec legoloop-triagem` (o nó t4 roda `--apply` sobre `processos/` e o t5 reescreve `bin/legoloop.exe`). Isso está em G02 e G03 por leitura de código.

## 1. Como o processo funciona hoje (resumo)

Existem duas coisas com o mesmo nome:
1. O comando `legoloop triagem "<entrada>"` (`cmd/legoloop/triagem.go:18`), que lê `processos/*/triagem.json` e decide o processo. Ele não passa por `cli.Run`: `cmd/legoloop/main.go:16` o desvia antes.
2. O DAG `legoloop-triagem` com 5 nós `script` em fila: t1 `go test ./internal/triagem/...`, t2 `go test ./internal/fabricar/... ./internal/processo/...`, t3 `go test ./cmd/legoloop/... ./internal/studio/...`, t4 `go run ./cmd/legoloop migrar-processos --apply`, t5 `go build -o bin/legoloop.exe ./cmd/legoloop`. Todos com gate `exit_code == 0`, `max_attempts: 3`, 300 s.

O motor de decisão (`internal/triagem/motor.go:36`) tem 4 camadas no texto do SKILL, mas na prática usa: (a) match de etapa por substring, (b) match de comando/slug por substring, (c) exigência de exatamente 1 match, (d) `ResolvedorLLM` que a CLI passa como `nil`.

```mermaid
flowchart LR
  E[entrada] --> M{match por substring em 75 triagem.json}
  M -->|1 match| R[processo + etapa]
  M -->|0 ou mais de 1| A[ambiguidade, sem processo]
```

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • A triagem não roteia 51 dos 75 processos nem pelo próprio nome
O gap encontrado: o motor exige exatamente 1 match. As palavras-chave de outros processos são substrings genéricas, então o slug exato casa com 2 ou mais processos e vira ambiguidade.
Onde está: `internal/triagem/motor.go:46-62` (`tentarDeterministico`, `len(matches) == 1`); `motor.go:93-107` (`strings.Contains`); `processos/legoloop-cadeia-fabricacao/triagem.json:29` (`"ciclo"`); `internal/triagem/triagem.go:61-90` (`GerarTriagemPadrao`).
Evidência real:
- Laço sobre `processos/*/`: `ok=24 ambiguo=51 errado=0` (75 slugs digitados como entrada).
- Dos 12 processos desta análise, 9 saem ambiguos: ciclo, concepcao, especificacao, planejamento, fechar, canonizar, matriz, listar, homologacao. Só triagem, dissecar e forjar rotearam.
- Causa: `grep -il '"ciclo"' processos/*/triagem.json` aponta `legoloop-cadeia-fabricacao`; o mesmo ocorre com `concepcao` (cadeia-fabricacao, ciclo, fabricar, mega-pipeline), `fechar` (canonizar), `matriz` (fabricar, studio-architect) e `listar` (browser-automation, motion-audit).
- `GerarTriagemPadrao` cria `palavras_chave` a partir do nome da etapa (`frase := strings.ReplaceAll(limpa, "-", " ")`). Etapas com nome de outro processo (`n01_ciclo`) poluem o catálogo.
- `Prioridade` existe no JSON (`triagem.go:16`, valor 100) mas nenhum código a usa na decisão (`grep -rn Prioridade internal/triagem` só acha definição e `:86`).
Como interfere no resultado final: o roteamento prometido pela SKILL ("nunca adivinhe") devolve `precisa_confirmacao: true` e nenhum processo para a maioria dos pedidos, inclusive comandos inequívocos como `legoloop-fechar`.
Como eliminar, passo a passo:
1. Em `motor.go`, dar precedência ao match exato de `padrao_slug` ou de `comandos_cli` (comparação por igualdade ou por token inteiro) sobre `palavras_chave`; só entra em empate se houver mais de um match do MESMO nível.
2. Usar `Prioridade` como desempate (maior vence) antes de declarar ambiguidade.
3. Trocar `strings.Contains` por limite de palavra para `palavras_chave`.
4. Teste de catálogo real em `cmd/legoloop/triagem_test.go`: para cada `processos/*/triagem.json`, a triagem do próprio slug devolve esse processo. Rode `go test ./cmd/legoloop/...`; deve cair de 51 para 0 ambiguidades.
5. Verificar com o laço de 75 slugs acima.

### G02 • CRÍTICO • O nó t4 aplica uma migração em `processos/` vivo, sem isolamento nem simulação
O gap encontrado: `legoloop exec legoloop-triagem` roda `migrar-processos --apply` sobre os 75 processos do repositório.
Onde está: `processos/legoloop-triagem/pipeline.dag.json:149-155`; `internal/dag/types.go:182-187`; `cmd/legoloop/migrar.go:17-23`.
Evidência real:
- O nó não declara `execution.mode`. `EffectiveMode` devolve `ExecInline` quando vazio, então o comando roda no `workdir` real.
- `migrar.go:22`: `efetivo := *apply && !*dryRun`; `migrar.MigrarProcessos(*dir, efetivo)` grava em disco.
- O gate é só `exit_code == 0`. Não há nó `--dry-run` antes, nem `stop_gate`, nem backup.
- `legoloop migrar-processos --dry-run` (rodado agora) lista os processos que seriam tocados.
- O nó usa `go run`, que compila a cada execução e prende o canal de ferramenta (regra AC-PROC-002 do operador).
Como interfere no resultado final: o processo muta arquivos de todos os outros processos, inclusive os que outras pessoas editam em paralelo, e não há como desfazer além do `git`.
Como eliminar, passo a passo:
1. Dividir t4 em dois nós: `t4a_simular` (`legoloop migrar-processos --dry-run`, artefato `out/migracao_simulada.json`) e `t4b_aplicar` (`--apply`) depois de um `stop_gate`.
2. Trocar `go run ./cmd/legoloop` por `legoloop` (binário já compilado).
3. Definir `execution.mode: isolated` ou exigir `git status` limpo em `processos/` como pré-condição.
4. Verificar: `legoloop validate` e `git diff --stat processos/` após o `--apply` num clone.

### G03 • CRÍTICO • O DAG não é o processo de triagem; é o roteiro de construção do motor
O gap encontrado: executar `legoloop-triagem` não roteia nada. Roda testes Go de outros pacotes, migra processos e recompila o binário.
Onde está: `pipeline.dag.json:7-194`; `skills/legoloop-triagem/SKILL.md` (comando `legoloop triagem ...`).
Evidência real: os 5 nós têm `output.artifact` iguais a diretórios (`internal/triagem`, `internal/fabricar`, `cmd/legoloop`, `processos/`) ou ao binário, e `command` igual a `go test` ou `go build`. A SKILL descreve a triagem de pedidos em linguagem natural ("Antes de rotear qualquer pedido..."), sem relação com esses nós. O `context_in` de todos é `docs/specs/` (pasta inteira, sem arquivo de SPEC concreto).
Como interfere no resultado final: quem roda o processo espera um roteamento e recebe uma suite de testes. A triagem real vive só no comando, fora do motor DAG, sem recibo de rastreio.
Como eliminar, passo a passo:
1. Decidir o papel: (a) o processo `legoloop-triagem` passa a ser o roteador (um nó `script` `legoloop triagem "${ENTRADA}" --json` que grava `out/${DATA}_TRIAGEM_${TEMA}.json`), ou (b) o DAG atual vira `legoloop-triagem-forja` (construção) e o nome `legoloop-triagem` fica para o roteador.
2. Reescrever o SKILL pelo DAG escolhido.
3. Atualizar `triagem.json` do processo com as etapas reais.
4. Verificar: `legoloop validate` e um teste que roda o nó do roteador com entrada fictícia.

### G04 • ALTO • O nó t5 não executa os portões que o nome promete; `verification.command` é campo morto
O gap encontrado: o t5 "Portões e Fechamento" roda só `go build`. O comando `go test -count=1 ./... && go vet ./... && go build ...` está em `verification.command` e nenhum código o executa.
Onde está: `pipeline.dag.json:170-172` (verification) e `:187-193` (command).
Evidência real: `grep -n "Verification" internal/runner/*.go internal/orchestrix/*.go` (sem testes) só acha `unit_retention.go:32-52`, que lê `Verification["diagnostic_command"]`. O campo `command` de `verification` não é lido (`types.go:169` é `map[string]any`). O mesmo vale para t1..t4 (`verification.command` igual ao `command`, então só o t5 diverge).
Como interfere no resultado final: o fechamento aprova um build sem `go test ./...` nem `go vet ./...`. O processo declara fechar com portões que não rodou.
Como eliminar, passo a passo:
1. Trocar o `command` do t5 para o que o `verification.command` diz, em 3 nós: `t5a_test` (`go test -count=1 ./...`), `t5b_vet` (`go vet ./...`), `t5c_build` (`go build -o bin/legoloop.exe ./cmd/legoloop`), cada um com `depends_on` do anterior (nó `script` não aceita `&&`; `command` é uma lista de argumentos, sem shell).
2. Remover `verification.command` dos nós (campo morto) ou fazer o motor lê-lo.
3. Verificar: `legoloop validate` e `grep -n verification processos/legoloop-triagem/pipeline.dag.json`.

### G05 • ALTO • A CLI de triagem não liga nenhum resolvedor LLM; linguagem natural nunca roteia
O gap encontrado: `decidirComFallback` passa `nil` como `ResolvedorLLM`. Qualquer entrada que não case por substring vira ambiguidade.
Onde está: `cmd/legoloop/triagem.go:52-60`; `internal/triagem/motor.go:39-41`.
Evidência real: `legoloop triagem "quero planejar uma feature" --json` devolve `processo: ""`, `camada: "ambiguidade"`, `justificativa: "resolvedor LLM ausente para entrada ambígua"`. O SKILL diz que a triagem roteia "requests em linguagem natural".
Como interfere no resultado final: a camada probabilística não existe em execução. Todo pedido livre exige confirmação manual.
Como eliminar, passo a passo:
1. Implementar `ResolvedorLLM` em `internal/triagem` usando `brain.Pick` (padrão de `cli.obterLLMFabricarSpec`, `internal/cli/fabricar_spec.go:33`).
2. Passar o resolvedor a `Decidir` quando houver harness disponível; sem harness, manter a ambiguidade estruturada.
3. Teste com resolvedor fake. `go test ./internal/triagem`.

### G06 • MÉDIO • A SKILL ensina a ordem de flags errada; `--json` é ignorado
O gap encontrado: o exemplo `legoloop triagem "<entrada>" --workspace "<DIR>" --json` põe as flags depois do argumento posicional.
Onde está: `skills/legoloop-triagem/SKILL.md` (bloco bash); `cmd/legoloop/triagem.go:23-29` (`flag.FlagSet`).
Evidência real: o pacote `flag` pára no primeiro argumento posicional. O comando do SKILL devolveu `Processo: / Etapa inicial: / Camada: ambiguidade` em texto, e não JSON. Com as flags antes (`triagem --json --workspace . "..."`) a saída é JSON.
Como interfere no resultado final: o agente que segue o SKILL tenta ler JSON e recebe texto; o `--workspace` também não vale, então o match por artefato ativo não ocorre.
Como eliminar, passo a passo:
1. Corrigir o SKILL para `legoloop triagem --json --workspace "<DIR>" "<entrada>"`.
2. Ou aceitar flags intercaladas em `runTriagem` (já existe `parseInterspersed` em `internal/cli/fabricar_entrevista.go`).
3. Teste: `runTriagem` com a ordem do SKILL devolve JSON.

### G07 • MÉDIO • `triagem.json` do próprio processo aponta comandos que não existem
O gap encontrado: `legoloop legoloop-triagem`, `/legoloop-legoloop-triagem` (prefixo duplicado) e os cinco `slash_command` por etapa.
Onde está: `processos/legoloop-triagem/triagem.json:6-9,39-63`.
Evidência real: `ls skills/legoloop-triagem/comandos` → só `legoloop-legoloop-triagem.md`; `/legoloop-triagem-motor-triagem`, `-fabricar-13-artefatos`, `-pontos-entrada`, `-saneamento-processos`, `-portoes-fechamento` não têm arquivo. A flag `--etapa t1-motor-triagem` não existe em `legoloop exec`. O comando real é `legoloop triagem`, que a própria triagem não cita.
Como interfere no resultado final: o roteador manda para comandos inexistentes e não acha o comando real.
Como eliminar, passo a passo: 1. Trocar `comandos_cli` por `legoloop triagem` e `legoloop exec legoloop-triagem`. 2. Remover ou criar os slash commands. 3. Teste: cada `slash_command` tem arquivo em `comandos/`.

### G08 • MÉDIO • Anticorpos vazios e memória fora do formato
O gap encontrado: 0 anticorpos; `memoria_execucao.json` sem `schema_version` nem `sessoes`.
Onde está: `processos/legoloop-triagem/anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`.
Evidência real: `total_anticorpos: 0`; o arquivo de memória tem `processo`, `etapa_atual`, `proximo_passo` e `atualizado_em: 2026-11-14T12:19:57Z`, enquanto os irmãos usam `memoria_execucao.v1` com `sessoes` (por exemplo `processos/legoloop-ciclo/memoria_execucao.json`). Os defeitos G01..G05 não estão registrados como anticorpo.
Como interfere no resultado final: o motor não injeta nenhuma lição nos prompts e o leitor de memória pode rejeitar o formato antigo.
Como eliminar, passo a passo: 1. Migrar a memória para `memoria_execucao.v1`. 2. Registrar anticorpos para G01 (substring genérica), G02 e G04. 3. `legoloop anticorpos sync legoloop-triagem`.

### G09 • BAIXO • DAG sem `version`, `id` e `$schema`
O gap encontrado: o cabeçalho do DAG tem só `schema_version`, `name`, `execution_strategy`, `nodes`, `date`, `upstream_signatures: {}`.
Onde está: `pipeline.dag.json:1-6,196-197`.
Evidência real: `legoloop validate` imprime `legoloop-triagem v — 5 nós` (versão vazia). Os irmãos (`legoloop-ciclo`) têm `id`, `version: 1.0.0` e `$schema`.
Como interfere no resultado final: rastreio sem versão; `upstream_signatures` vazio não ancora nada.
Como eliminar, passo a passo: 1. Acrescentar `id`, `version`, `$schema`. 2. `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • Teste de catálogo que falha em colisão
Qual é a melhoria/sugestão: um teste que lê os 75 `triagem.json` e exige que o slug de cada processo seja roteado para ele.
Onde deve ser implementada: `cmd/legoloop/triagem_test.go`.
Como vai interferir no resultado final: impede que um `triagem.json` novo quebre o roteamento dos outros.
Plano passo a passo: 1. Carregar o catálogo real. 2. Laço por processo. 3. Falhar com a lista de colisões.

### M02 • `legoloop triagem --explicar`
Qual é a melhoria/sugestão: listar os processos que casaram e o termo que casou.
Onde deve ser implementada: `cmd/legoloop/triagem.go` e `internal/triagem/motor.go`.
Como vai interferir no resultado final: o operador vê de onde vem a ambiguidade sem ler 75 arquivos.
Plano passo a passo: 1. `Decidir` devolve candidatos. 2. Flag imprime candidatos e termo. 3. Teste.

### M03 • Gerador de triagem sem palavras genéricas
Qual é a melhoria/sugestão: `GerarTriagemPadrao` não cria `palavras_chave` com o nome cru de uma etapa curta; exige o prefixo do processo.
Onde deve ser implementada: `internal/triagem/triagem.go:61-90`.
Como vai interferir no resultado final: evita nascer novas colisões.
Plano passo a passo: 1. Prefixar a frase com o slug. 2. Teste de colisão (M01). 3. Regenerar os 75 arquivos com `legoloop migrar-processos --dry-run` antes do `--apply`.

### M04 • Entrada de triagem como nó do DAG
Qual é a melhoria/sugestão: o roteador vira um nó `script` que grava `out/<data>_TRIAGEM_<tema>.json`.
Onde deve ser implementada: `processos/legoloop-triagem/pipeline.dag.json` (ver G03).
Como vai interferir no resultado final: a decisão de rota vira artefato auditável.
Plano passo a passo: 1. Definir schema da decisão. 2. Nó com `output.schema`. 3. Teste.

## 4. Hipóteses a verificar

H1 • No Windows, `go build -o bin/legoloop.exe` falha com acesso negado quando o próprio `bin/legoloop.exe` executa o `exec`. Provar: rodar o t5 isolado com o binário em uso, em clone descartável.
H2 • A contagem de 51 ambiguidades depende do catálogo de hoje (75 arquivos). Provar: repetir o laço após qualquer mudança em `triagem.json`.
H3 • `migrar-processos --apply` pode ser idempotente (nenhum arquivo muda). Provar: rodar `--dry-run` e comparar a lista com `git status`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | 51 de 75 slugs ambiguos; match por substring | `motor.go:46`, `cadeia-fabricacao/triagem.json:29` |
| G02 | CRÍTICO | t4 aplica migração no `processos/` vivo | `pipeline.dag.json:149` |
| G03 | CRÍTICO | DAG é roteiro de construção, não triagem | `pipeline.dag.json`, `SKILL.md` |
| G04 | ALTO | t5 só faz build; `verification.command` morto | `pipeline.dag.json:170,187` |
| G05 | ALTO | CLI sem resolvedor LLM | `cmd/legoloop/triagem.go:52` |
| G06 | MÉDIO | SKILL com ordem de flags errada | `SKILL.md` |
| G07 | MÉDIO | Comandos da triagem inexistentes | `triagem.json:6,39` |
| G08 | MÉDIO | Anticorpos vazios, memória fora do formato | `memoria_execucao.json` |
| G09 | BAIXO | DAG sem `version`/`id`/`$schema` | `pipeline.dag.json:1` |

Contagem: CRÍTICO 3 • ALTO 2 • MÉDIO 3 • BAIXO 1 • Melhorias 4 (M01-M04).
