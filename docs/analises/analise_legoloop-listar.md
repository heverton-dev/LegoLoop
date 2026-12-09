# Análise • processo `legoloop-listar`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-listar/` (`pipeline.dag.json` com 6 nós `e01` a `e06`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json` nem `README.md`.
- `skills/legoloop-listar/SKILL.md` e `comandos/legoloop-legoloop-listar.md`.
- Scripts citados: `skills/legoloop-diagram-design/scripts/` (`gerar_diagrama.py`, `gerar_animacao.py`, `verify_geometry.py`, `gerar_relatorio.py` existem).
- Código: `internal/orchestrix/orchestrix.go`, `prompt.go`, `backends.go`, `internal/runner/isolated.go`, `internal/cli` (`listar`, `exec`).

Comandos executados (só leitura):
- `legoloop validate processos/legoloop-listar/pipeline.dag.json` → `✓ legoloop-listar v1.0.0 — 6 nós válidos, sem ciclos`.
- `legoloop listar --json` → JSON com `vault: C:\Users\trcnologia\.aidd\canonical` e a lista de processos.
- `legoloop listar --vault '~/.aidd/canonical' --json` → `erro: listar: cofre não encontrado: O cofre C:\Users\trcnologia\Desktop\LegoLoop\~\.aidd\canonical não existe.`
- `legoloop exec skills/legoloop-diagram-design/scripts/verify_geometry.py` → `erro: jail: escape da raiz sanitizada: nome de processo inválido "skills/legoloop-diagram-design/scripts/verify_geometry.py"`.
- `git ls-files docs/diagrams/listar docs/reports/2026-11-19_REPORT_LISTAR.md | wc -l` → 12.
- `legoloop triagem --json legoloop-listar` → `ambiguidade`.
- `grep -rln legoloop-listar internal --include=*_test.go` → `internal/processo/politica_test.go`.

Limite: não executei o DAG (e01 e e02 chamam modelo).

## 1. Como o processo funciona hoje (resumo)

A SKILL descreve um comando único, `legoloop listar [--json]`, somente leitura. O DAG tem 6 nós que constroem um diagrama do próprio processo:
1. `e01` validar-cofre • `type: skill` • `command: go run ./cmd/legoloop listar --vault ~/.aidd/canonical --json` • saídas `manifest.json` e `anticorpos/anticorpos.json`.
2. `e02` ler-processos • `type: skill` • mesmo `command` • `quadrantes.json`.
3. `e03` gerar-diagrama • `script` • `legoloop exec skills/legoloop-diagram-design/scripts/gerar_diagrama.py listar`.
4. `e04` micro-animação • `script` • `legoloop exec .../gerar_animacao.py <html>`.
5. `e05` gate-e-exportação • `script` • `legoloop exec .../verify_geometry.py <html>`.
6. `e06` fechamento-e-anticorpos • `script` • `legoloop exec .../gerar_relatorio.py listar`.

```mermaid
flowchart LR
  e01 --> e02 --> e03 --> e04 --> e05 --> e06
```

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • `legoloop exec <script.py>` não executa script; os nós e03 a e06 falham
O gap encontrado: o comando `exec` roda Processos pelo nome. Os 4 nós `script` o chamam com caminho de arquivo `.py`.
Onde está: `pipeline.dag.json` (`command` de e03, e04, e05, e06); `internal/cli` (`exec`).
Evidência real: `legoloop exec skills/legoloop-diagram-design/scripts/verify_geometry.py` → `erro: jail: escape da raiz sanitizada: nome de processo inválido ...`. Os `.py` existem (`ls skills/legoloop-diagram-design/scripts`).
Como interfere no resultado final: e03 a e06 saem com erro (2 tentativas cada). O diagrama, a animação, a geometria e o relatório não são gerados.
Como eliminar, passo a passo:
1. Trocar por interpretador explícito: `command: [python, skills/legoloop-diagram-design/scripts/gerar_diagrama.py, listar]`. Confirmar o interpretador do operador com `python --version`.
2. Ou criar o comando `legoloop diagrama gerar <slug>` (Go) e usar no nó.
3. Teste: cada `command` de nó `script` resolve em `resolveExecutable` (`backends.go:247`) ou comando real da CLI.
4. Verificação: executar um nó isolado.

### G02 • CRÍTICO • e01 e e02 são `skill` com `command`; o modelo escreve os arquivos e o gate lê o que está versionado
O gap encontrado: nós `skill` não executam `command`. O modelo recebe a SKILL e deve "responder SOMENTE com o conteúdo do artefato". Os arquivos do gate já estão versionados.
Onde está: `pipeline.dag.json` (e01, e02: `type: skill`, `ref: skills/legoloop-listar`); `internal/orchestrix/prompt.go:31`; `backends.go:243-251`.
Evidência real: `n.Command` só é lido em `runScript`. O gate do e01 é `file_exists(manifest.json) && file_exists(anticorpos/anticorpos.json)`, o do e02 é `file_exists(quadrantes.json) && word_count >= 30`. `git ls-files docs/diagrams/listar docs/reports/2026-11-19_REPORT_LISTAR.md | wc -l` → 12, entre eles `docs/diagrams/listar/anticorpos/anticorpos.json`; o ambiente isolado é `git worktree` de `HEAD` (`isolated.go:73-81`). Além disso, e01 declara 2 arquivos em `context_out` e só o primeiro é `output.artifact`; só o artefato é promovido (`promoteArtifact`).
Como interfere no resultado final: o inventário real do cofre (`legoloop listar --json`) nunca é consultado pelo DAG. Os artefatos são texto de modelo, ou arquivos de execuções antigas, e o gate passa.
Como eliminar, passo a passo:
1. e01 e e02 viram `script`: `legoloop listar --json` (sem `--vault` quando for o padrão) gravando `out/listar/inventario.json`.
2. Gate: `has_pattern('out/listar/inventario.json','"processos"')` e `schema_valid(...)`.
3. `quadrantes.json` passa a ser derivado por `gerar_quadrantes.py` (existe em `scripts/`) a partir do inventário, não por modelo.
4. Teste: nó `skill` com `command` é recusado no `validate` (nova regra).

### G03 • CRÍTICO • `~` no `--vault` não é expandido; `go run` no nó
O gap encontrado: o argumento `~/.aidd/canonical` chega literal ao comando, sem shell.
Onde está: `pipeline.dag.json` (e01 e e02 `command`).
Evidência real: `legoloop listar --vault '~/.aidd/canonical' --json` → `O cofre C:\Users\trcnologia\Desktop\LegoLoop\~\.aidd\canonical não existe`. `legoloop listar --json` (sem `--vault`) usa o padrão e funciona. O comando usa `go run ./cmd/legoloop`, que compila a cada vez e prende o canal de ferramenta.
Como interfere no resultado final: se os nós fossem scripts, falhariam. O `go run` exige o toolchain Go e o código-fonte no `workdir`.
Como eliminar, passo a passo: 1. Remover `--vault` (padrão) ou usar `$HOME/.aidd/canonical` (`expandArgs` troca `$HOME` via `os.Getenv`, `backends.go:284-298`; confirmar que `sterileEnv` repassa `HOME`, H2). 2. Trocar `go run ./cmd/legoloop` por `legoloop`. 3. Teste de contrato.

### G04 • ALTO • O processo não respeita a SKILL: somente leitura virou produção de diagrama e relatório
O gap encontrado: a SKILL diz "nenhum arquivo é alterado pelo listar" e "apenas apresenta dados". O DAG grava manifesto, diagrama, animação, exportação e relatório em `docs/`.
Onde está: `SKILL.md` (Target Files, regras 2 e 3); `pipeline.dag.json` (`context_out` de todos os nós).
Evidência real: os `output.artifact` são `docs/diagrams/listar/manifest.json`, `.../src/listar.html`, `.../animation/listar-anim.html`, `.../export/listar-final.html` e `docs/reports/2026-11-19_REPORT_LISTAR.md`. O `artifact` da SKILL é `stdout`.
Como interfere no resultado final: o operador executa `legoloop exec legoloop-listar` esperando uma consulta e recebe arquivos gravados no repositório. O relatório tem data fixa de 2026-11-19 (nome sem `${DATA}`).
Como eliminar, passo a passo: 1. Decidir: processo de consulta (1 nó `script` `legoloop listar --json`, artefato `out/${DATA}_LISTAR.json`) ou processo de documentação do verbo (renomear para `legoloop-listar-diagrama`). 2. Alinhar SKILL e DAG. 3. Artefatos datados por `${DATA}`.

### G05 • ALTO • Gates de `word_count` e `file_exists` não provam conteúdo; a geometria não decide
O gap encontrado: e03 passa com `word_count > 200`; e04 com `file_exists`; e05 com `file_exists && exit_code == 0` mas o artefato `listar-final.html` não é gerado por `verify_geometry.py`; o anticorpo manda `verify_geometry(html) == True`.
Onde está: `pipeline.dag.json` (gates de e02 a e06); `ANTICORPOS.md` regras 3 a 6.
Evidência real: as 4 verificações de anticorpo (`class="node"` ≥ 6, `@keyframes flow-dash`, `verify_geometry`, `os.path.exists(REPORT)`) não aparecem como gate. O arquivo `listar-final.html` é `context_out` do e05, cujo `command` só recebe `listar.html`; o comando não recebe o destino.
Como interfere no resultado final: HTML sem nós ou sem animação passa; o relatório de 2026-11-19 já versionado satisfaz o e06.
Como eliminar, passo a passo: 1. Gate e03: `has_pattern('...listar.html','class="node"')`. 2. Gate e04: `has_pattern('...listar-anim.html','@keyframes flow-dash')`. 3. e05: passar o destino ao script e gate sobre o código de saída. 4. e06: arquivo datado por `${DATA}`. 5. Teste com HTML sem nós.

### G06 • MÉDIO • Anticorpos em formato Python, sem erro, sem pacote e com títulos vazios
O gap encontrado: 6 regras com `pacote: ""`; antidotos em Python (`os.path.isdir`, `json.loads`, `re.findall`).
Onde está: `processos/legoloop-listar/anticorpos.json`, `ANTICORPOS.md` (seções `###` com título vazio).
Evidência real: `ANTICORPOS.md` mostra `### ``` vazio e `Erro Evitado` escrito como requisito. O LegoLoop é Go; as verificações não são executáveis por gate (`internal/gate/builtins.go:37-48`).
Como interfere no resultado final: o motor injeta texto sem causa nem pacote; nenhuma reincidência é detectada.
Como eliminar, passo a passo: 1. Reescrever cada regra como erro real. 2. `pacote: internal/cli` ou o do script. 3. Converter as verificações em `has_pattern`.

### G07 • MÉDIO • Triagem ambígua, comandos inexistentes e teste ausente
O gap encontrado: `legoloop triagem --json legoloop-listar` dá ambiguidade (colisão com `legoloop-browser-automation` e `legoloop-motion-audit`). Os slash commands por etapa não têm arquivo. Só `internal/processo/politica_test.go` cita o processo.
Onde está: `triagem.json`; `internal/triagem/motor.go:46-62`.
Evidência real: veja `analise_legoloop-triagem.md` G01. `ls skills/legoloop-listar/comandos` → só o arquivo de `exec`. Nenhum teste lê `pipeline.dag.json`.
Como interfere no resultado final: roteador não acha o processo; G01 e G02 passam no CI.
Como eliminar, passo a passo: 1. Corrigir a triagem. 2. Teste que executa os nós com executor fake. 3. Remover comandos inexistentes.

### G08 • BAIXO • Campos sem efeito e roteamento de modelo em `script`
O gap encontrado: `routing`, `limits`, `rollback_strategy: stash_changes`, `rollback_on_failure: abort_processo`.
Onde está: `pipeline.dag.json:15` e os nós.
Evidência real: `grep -rn 'stash_changes\|abort_processo' internal --include=*.go` (sem testes) só acha `plangen`. `runScript` não usa `routing`.
Como interfere no resultado final: ruído.
Como eliminar, passo a passo: 1. Remover. 2. `abort_and_pause`. 3. `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • `legoloop listar --json` como única fonte do diagrama
Qual é a melhoria/sugestão: o inventário JSON alimenta `gerar_quadrantes.py`.
Onde deve ser implementada: DAG e2e.
Como vai interferir no resultado final: o diagrama reflete o cofre real.
Plano passo a passo: 1. e01 `script`. 2. e02 `gerar_quadrantes.py`. 3. Gate de schema.

### M02 • Gate de lacunas
Qual é a melhoria/sugestão: nó que falha ou avisa quando o inventário tem `LACUNA`.
Onde deve ser implementada: DAG.
Como vai interferir no resultado final: cumpre a regra 1 da SKILL (não omitir lacunas).
Plano passo a passo: 1. `has_pattern` negativo. 2. Saída com a lista. 3. Teste.

### M03 • Modo `--json` com schema
Qual é a melhoria/sugestão: `schemas/listar.v1.json` para a saída de `listar --json`.
Onde deve ser implementada: `internal/cli` (`listar`).
Como vai interferir no resultado final: integrações estruturadas confiáveis.
Plano passo a passo: 1. Schema. 2. `schema_valid`. 3. Teste.

## 4. Hipóteses a verificar

H1 • `python` está no PATH do ambiente estéril do `runScript`. Provar: executar `gerar_diagrama.py` por um nó `script` de teste.
H2 • `sterileEnv` repassa `HOME` (cofre padrão). Provar: ler `sterileEnv` em `backends.go` e rodar `legoloop listar --json` por nó `script`.
H3 • O nó `skill` com `command` falha por modelo indisponível antes de qualquer coisa. Provar: `exec` com roteador desligado.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `exec <script.py>` não roda script | `pipeline.dag.json` e03-e06 |
| G02 | CRÍTICO | `skill` com `command`; gate lê arquivos versionados | `prompt.go:31`, e01/e02 |
| G03 | CRÍTICO | `~` não expandido; `go run` | `pipeline.dag.json` e01/e02 |
| G04 | ALTO | SKILL somente leitura vs DAG que grava `docs/` | `SKILL.md`, `pipeline.dag.json` |
| G05 | ALTO | Gates de conteúdo fracos | `pipeline.dag.json` |
| G06 | MÉDIO | Anticorpos malformados | `anticorpos.json` |
| G07 | MÉDIO | Triagem ambígua; sem teste do DAG | `motor.go:46` |
| G08 | BAIXO | Campos sem efeito | `pipeline.dag.json:15` |

Contagem: CRÍTICO 3 • ALTO 2 • MÉDIO 2 • BAIXO 1 • Melhorias 3 (M01-M03).
