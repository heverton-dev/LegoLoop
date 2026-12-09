# Análise • processo `legoloop-fabricar`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-fabricar/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`), `processos/legoloop-fabricar.processo.json`, `skills/legoloop-fabricar/SKILL.md`, `skills/legoloop-fabricar/comandos/` (1 arquivo).
Lido do motor: `internal/orchestrix/orchestrix.go` (Execute), `backends.go` (runScript, expandArgs), `internal/dag/provenance.go`, `internal/runner/runner.go` (prompter, gate), `retry.go`, `internal/gate/artefato_datado.go`.
Comandos executados (leitura): `bin/legoloop.exe validate processos/legoloop-fabricar/pipeline.dag.json` (✓ 7 nós válidos, sem ciclos), `bin/legoloop.exe upgrade --diagnose`, `bin/legoloop.exe matriz ver --help`, `bin/legoloop.exe fabricar --help`, `ls`, `grep`, `git status`, `git log`.
Limite: o processo NÃO foi executado de ponta a ponta (exigiria LLM, gate humano e gravação no cofre). Onde a prova vem do código do motor, o texto diz "por código".

## 1. Como o processo funciona hoje (resumo)

O DAG tem 7 nós sequenciais. n01 `skill` (legoloop-concepcao) grava o INTENT. n02 `script` `legoloop matriz ver --json`. n03 `script` `legoloop upgrade --diagnose`. n04 `skill` (legoloop-matt-pocock) grava a SPEC. n05 `skill` (legoloop-compor) grava o DAG. n06 `stop_gate` de aprovação humana. n07 `script` `legoloop validate processos/legoloop-fabricar/dag.json`.
A SKILL descreve outro fluxo: ela chama o comando `legoloop fabricar` (entrevista, `--dry-run`, stop-gate, execução). O DAG não chama esse comando em nenhum nó.
O motor despacha nós `script` por `runScript`: roda o binário sem shell e, se o artefato não existir, grava o stdout como artefato (`internal/orchestrix/backends.go:261-262`). O nó `stop_gate` não executa nada; o runner avalia o `prompt(...)` do gate depois (`orchestrix.go:116-118`).

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • n07 valida e "produz" um arquivo que nunca existe (`processos/legoloop-fabricar/dag.json`)

O gap encontrado: o n07 executa `legoloop validate processos/legoloop-fabricar/dag.json`, mas o arquivo real do processo se chama `pipeline.dag.json`. O mesmo caminho é o `output.artifact` e o gate do nó. Nenhum nó anterior grava esse arquivo (o n05 grava `docs/dags/${DATA}_DAG_${TEMA}.json`; o n06 grava `docs/dags/DAG.approved.json`).
Onde está: `processos/legoloop-fabricar/pipeline.dag.json`, nó `n07_projecao_cofre` (campos `command`, `output.artifact`, `verification.gate`).
Evidência real: `ls processos/legoloop-fabricar/dag.json` → `No such file or directory`. `bin/legoloop.exe validate processos/legoloop-fabricar/dag.json` → `erro: open processos/legoloop-fabricar/dag.json: The system cannot find the file specified.` Por código, `runScript` (`backends.go:261-262`) grava o stdout do comando no artefato quando o arquivo não existe: o "artefato" passa a ser o texto de erro/validação, e `file_exists` passa.
Como interfere no resultado final: a última etapa, que deveria gravar o processo no cofre, ou falha sempre, ou "passa" com um arquivo de texto no lugar do DAG. O DAG aprovado em n06 nunca é copiado para o cofre. A etapa de projeção é inexistente.
Como eliminar:
1. Em `pipeline.dag.json` n07, trocar `command` por um comando que de fato projete, por exemplo `legoloop validate docs/dags/DAG.approved.json` seguido de uma cópia atômica (`legoloop fabricar ... --from-dag docs/dags/DAG.approved.json`, a criar) para `processos/<nome>/pipeline.dag.json`.
2. Trocar `output.artifact` e o gate para `processos/${TEMA}/pipeline.dag.json` (nome do processo gerado, não o `legoloop-fabricar` fixo).
3. Acrescentar o gate `has_pattern('processos/${TEMA}/pipeline.dag.json','"schema_version"')`.
4. Verificação: `bin/legoloop.exe validate processos/<tema>/pipeline.dag.json` retorna ✓ e `go test ./internal/artefato` cobre o novo contrato.

### G02 • CRÍTICO • n07 sobrescreveria o próprio processo `legoloop-fabricar`, em vez de gravar o processo novo

O gap encontrado: o destino é fixo em `processos/legoloop-fabricar/...`. A finalidade do processo é fabricar processos NOVOS (`legoloop-<nome>`), mas nada usa `${TEMA}` no caminho do cofre.
Onde está: nó `n07_projecao_cofre`, `context_out` e `output.artifact`; `processos/legoloop-fabricar.processo.json` (mesmo caminho em `produz.caminho`).
Evidência real: `grep` no DAG: as únicas ocorrências de `processos/` são `processos/legoloop-fabricar/dag.json`. O comando real `bin/legoloop.exe fabricar --help` diz "Cria o processo legoloop-<nome>".
Como interfere: rodar o processo para qualquer tema aponta o resultado para o diretório do próprio fabricar; no melhor caso destrói/confunde o processo-fábrica, no pior caso mascara a falha (ver G01).
Como eliminar:
1. Em n07, usar `processos/legoloop-${TEMA}/pipeline.dag.json` em `command`, `context_out`, `output.artifact` e gate.
2. Declarar `TEMA` e `DATA` como variáveis obrigatórias do DAG (ver G05).
3. Verificação: dry-run com `--var TEMA=teste` e `ls processos/legoloop-teste`.

### G03 • ALTO • n03 chama `legoloop upgrade --diagnose` sem o arquivo da peça: o comando sai com erro

O gap encontrado: `upgrade --diagnose` exige o caminho de uma peça. O nó não passa nenhum.
Onde está: nó `n03_curadoria_fronteira` (`command`).
Evidência real: `bin/legoloop.exe upgrade --diagnose` → `erro: informe o caminho do arquivo da peça (ex: legoloop upgrade path/to/SKILL.md)` e `exit=2`.
Como interfere: n03 falha em toda execução. Por código, `runScript` devolve `ExitCode` 2, o runner tenta de novo (`retry.go` `MaxNodeRetries = 2`) e aborta. A "curadoria de fronteira" (relatório de lacunas) nunca é produzida. O stdout (mensagem de erro) pode ainda virar artefato `curadoria_fronteira.md`, se o motor gravar antes de avaliar o exit code (hipótese H2).
Como eliminar:
1. Criar um subcomando que diagnostique lacunas da Matriz (por exemplo `legoloop matriz lacunas --json`), ou passar a peça-alvo em `command`.
2. Em `pipeline.dag.json` n03, apontar `command` para o novo comando e `output.artifact` para `docs/reports/curadoria_fronteira.md`.
3. Gate: `file_exists(...) && word_count('docs/reports/curadoria_fronteira.md') >= 30`.
4. Verificação: executar o comando isolado e conferir `exit=0`.

### G04 • ALTO • n02 e n03 rodam comandos que ignoram o INTENT e a matriz de entrada

O gap encontrado: `context_in` e `inputs` do n02 (`INTENT`) e do n03 (`matriz_pecas.json`) não chegam ao comando. `legoloop matriz ver --json` não recebe `--caso`, `--etapa` ou `--natureza` derivados do INTENT; `upgrade --diagnose` não lê a matriz.
Onde está: nós n02 e n03 (`command` e `inputs`).
Evidência real: `bin/legoloop.exe matriz ver --help` lista as flags `-caso`, `-etapa`, `-guilda`, `-min`, `-natureza`; o `command` do n02 só traz `--json`. `expandArgs` só expande `$VAR` (`backends.go` função `expandArgs`); o motor não lê `inputs` para montar argumentos.
Como interfere: o inventário sai genérico, sem relação com o tema pedido. n04 funde "aptidão" sobre dados que não dependem do pedido do usuário.
Como eliminar:
1. Fazer o n01 gravar o INTENT com front matter (`caso`, `etapa`, `natureza`).
2. No n02, usar `legoloop matriz ver --json --caso $CASO --natureza $NATUREZA` e declarar `CASO` e `NATUREZA` como variáveis.
3. Verificação: executar o comando com valores de exemplo e comparar a saída com `matriz_pecas.json`.

### G05 • ALTO • `${DATA}` e `${TEMA}` não são declaradas nem validadas na partida

O gap encontrado: 8 caminhos do DAG dependem de `${DATA}` e `${TEMA}`, mas o DAG não declara essas variáveis e o motor aceita variável ausente em `expandArgs`.
Onde está: n01, n02, n04, n05, n06 (`context_in`, `context_out`, `gate`, `output`).
Evidência real: `internal/orchestrix/backends.go` `expandArgs`: se `o.Vars[k]` não existe, usa `os.Getenv(k)` e devolve vazio sem erro. `grep -rn '"DATA"\|"TEMA"' internal --include=*.go` só acha `internal/gate/artefato_datado.go:10` (`varTema = "TEMA"`); não há ponto que injete `DATA`.
Como interfere: sem `--var DATA=... --var TEMA=...`, o nome do artefato fica `docs/intents/_INTENT_.md` ou o gate falha tarde. O padrão de datação ISO da Lei do `AGENTS.md` fica à mercê do operador.
Como eliminar:
1. Declarar `requisitos`/variáveis do DAG e fazer `legoloop exec` recusar a partida sem elas (`internal/cli/exec.go`).
2. Injetar `DATA` automaticamente (`time.Now().Format("2006-01-02")`) quando ausente.
3. Teste em `internal/runner`: partida sem `TEMA` retorna erro antes do n01.

### G06 • ALTO • Contrato do `.processo.json` diverge do DAG (nomes de artefato)

O gap encontrado: o manifesto declara `docs/intents/INTENT.md`, `docs/specs/SPEC.md`, `docs/dags/DAG.json`. O DAG usa `docs/intents/${DATA}_INTENT_${TEMA}.md`, `docs/specs/${DATA}_SPEC_${TEMA}.md`, `docs/dags/${DATA}_DAG_${TEMA}.json`. O alias sem data viola a Lei de datação ISO (memória do projeto: "nunca alias sem data").
Onde está: `processos/legoloop-fabricar.processo.json` (`produz.caminho` de n01, n04, n05) vs. `pipeline.dag.json`.
Evidência real: leitura dos dois arquivos; `internal/gate/artefato_datado.go` comentário: "Alias sem data (SPEC.md, PLAN.md) nunca vale".
Como interfere: quem lê o manifesto (Studio, catálogo) enxerga artefatos que o DAG não grava; as ferramentas de rastro divergem.
Como eliminar:
1. Regerar o manifesto a partir do DAG (o `.studio.json`/`.processo.json` deve ser derivado, não editado à mão).
2. Teste: para cada etapa, `produz.caminho` do manifesto == `output.artifact` do DAG.
3. Verificação: `go test ./internal/artefato`.

### G07 • ALTO • Assinatura de rota zerada e arquivo de ROUTE inexistente

O gap encontrado: `upstream_signatures.route` aponta para `docs/routes/2026-11-20_ROUTE_FABRICAR_CANONICO.json` com `sha256` igual a 64 zeros.
Onde está: `pipeline.dag.json` linhas 8-13 (`upstream_signatures`).
Evidência real: `ls docs/routes/2026-11-20_ROUTE_FABRICAR_CANONICO.json` → `No such file or directory`.
Como interfere: a assinatura prometida para rastro é placeholder. Qualquer verificação de integridade passa por cima ou falha sem sentido (Lei Zero Stubs).
Como eliminar:
1. Gerar a ROUTE real com `legoloop fabricar` (ou remover `upstream_signatures`).
2. Calcular o sha256 real do arquivo e gravar no DAG.
3. Verificação: `sha256sum docs/routes/<arquivo>` igual ao DAG.

### G08 • MÉDIO • A SKILL descreve um fluxo diferente do DAG; o DAG nunca chama `legoloop fabricar`

O gap encontrado: a SKILL manda usar `legoloop fabricar entrevista iniciar`, `--dry-run` e `--entrevista`. O DAG monta o fluxo com 3 skills e 3 scripts que não chamam o comando `fabricar`.
Onde está: `skills/legoloop-fabricar/SKILL.md` seção 1 ("Procedimento") vs. `pipeline.dag.json`.
Evidência real: `grep -n 'fabricar' processos/legoloop-fabricar/pipeline.dag.json` só acha `legoloop-fabricar` em nome/caminho; nenhum `command` chama `legoloop fabricar`. A SKILL também diz "Toda a lógica mora no comando" e "nenhum arquivo é escrito por esta skill".
Como interfere: duas implementações do mesmo processo (CLI × DAG) podem divergir; o DAG não aplica a regra "`--yes` só com `--entrevista`" nem o limite de 12 turnos.
Como eliminar:
1. Decidir a fonte da verdade: ou o DAG apenas orquestra `legoloop fabricar` (nós script), ou a SKILL passa a descrever o DAG.
2. Atualizar `SKILL.md` e `triagem.json` na mesma mudança.
3. Teste: SKILL e DAG listam as mesmas etapas.

### G09 • MÉDIO • Triagem e comandos de skill apontam para slash commands inexistentes

O gap encontrado: a triagem lista 7 slash commands (`/legoloop-fabricar-entrevista` ... `/legoloop-fabricar-projecao`). A pasta `comandos/` só tem `legoloop-legoloop-fabricar.md` (nome com prefixo duplicado).
Onde está: `processos/legoloop-fabricar/triagem.json` campo `slash_command`; `skills/legoloop-fabricar/comandos/`.
Evidência real: `ls skills/legoloop-fabricar/comandos` → `legoloop-legoloop-fabricar.md`.
Como interfere: o roteador sugere comandos que o harness não encontra.
Como eliminar:
1. Gerar os 7 comandos ou remover `slash_command` da triagem.
2. Renomear `legoloop-legoloop-fabricar.md`.
3. Teste: cada `slash_command` tem arquivo em `comandos/`.

### G10 • MÉDIO • `memoria_execucao.json` guarda uma sessão presa e dados pessoais de execução

O gap encontrado: a sessão `sess_2` está em `etapa_atual: "executando"`, `pid: 27912`, `proximo_passo: "verificar_operador"`, desde 2026-11-23.
Onde está: `processos/legoloop-fabricar/memoria_execucao.json`.
Evidência real: leitura do arquivo (`atualizado_em: 2026-11-23T21:20:37Z`).
Como interfere: o motor pode tratar a execução como ativa e bloquear nova partida ou retomar de estado velho (hipótese H4).
Como eliminar:
1. Encerrar a sessão (`legoloop memoria limpar`, se existir) ou reescrever com `etapa_atual: ""`.
2. Fazer o motor expirar sessão com PID morto.
3. Verificação: `tasklist //FI "PID eq 27912"` e releitura do JSON.

### G11 • MÉDIO • Banco de anticorpos: 2 de 4 regras sem antídoto, 1 fora de domínio

O gap encontrado: duas regras têm `antidoto: ""`; a regra `internal/video/inventario` (faixa etária de vídeo) não tem relação com fabricar processos.
Onde está: `processos/legoloop-fabricar/anticorpos.json` (3ª e 4ª entradas) e `ANTICORPOS.md`.
Evidência real: leitura; `ANTICORPOS.md` mostra `antidoto: ""` nas linhas dos pacotes `internal/plangen` (2ª ocorrência) e `internal/video/inventario`.
Como interfere: o motor injeta anticorpos no prompt dos nós `skill` (`orchestrix.go` `InjectPreventiveContext`); regras vazias ou de outro domínio consomem contexto sem proteger.
Como eliminar:
1. Preencher os antídotos (ex.: "validation_cmd sem aspas aninhadas") ou remover as regras.
2. Mover a regra de vídeo para `legoloop-video-animado`.
3. Teste: `anticorpos.json` sem `antidoto` vazio.

### G12 • MÉDIO • Gate do n06 `prompt(...)` é aprovado automaticamente em modo `AutoApprove` e falha sem TTY

O gap encontrado: `runner.prompter()` devolve `autoPrompter` (sempre `true`) quando `AutoApprove` está ligado. O stop-gate de aprovação humana vira inerte.
Onde está: `internal/runner/runner.go:598-606`; nó `n06_sg_aprovacao` (`verification.gate`).
Evidência real: `runner.go:588-590` `func (autoPrompter) Prompt(string) (bool, error) { return true, nil }`.
Como interfere: com `--auto-approve`, a gravação no cofre acontece sem humano. Além disso, o n06 não grava `DAG.approved.json`: o `Execute` do stop_gate não faz nada (`orchestrix.go:116-118`), e o artefato `docs/dags/DAG.approved.json` só existe se alguém o criar.
Como eliminar:
1. Em n06, fazer o stop_gate gravar o `DAG.approved.json` (cópia do DAG aprovado + quem/quando).
2. Proibir `AutoApprove` para nós marcados como `human_required`.
3. Verificação: teste em `internal/runner` com `AutoApprove` e nó `human_required` esperando erro.

### G13 • BAIXO • Timeout de 86400 s sem política; `max_output_tokens` e `limits` sem efeito

O gap encontrado: o n06 tem `timeout_sec: 86400`; os nós declaram `limits.max_output_tokens` e nenhum `max_attempts`; o retry real é fixo.
Onde está: nós n06 e todos os `limits`.
Evidência real: `internal/runner/retry.go:11` `const MaxNodeRetries = 2`.
Como interfere: nós script repetem 2 vezes mesmo que falhem de modo permanente (n03, G03).
Como eliminar: ler `limits.max_attempts` em `ExecuteWithAndon` (default 2) e declarar `max_attempts: 1` nos nós script; teste com executor fake.

## 3. Melhorias e sugestões

### M01 • Verificador de caminhos no `legoloop validate`
Qual é a melhoria/sugestão: fazer `validate` avisar quando o `command` de um script cita arquivo que não existe nem é produzido por ancestral.
Onde deve ser implementada: `internal/dag/provenance.go` (nova checagem sobre `command`).
Como vai interfere: pega G01 e G03 antes da execução; hoje `validate` devolve ✓ (saída real acima).
Plano: 1. varrer `n.Command[1:]` que pareçam caminhos; 2. aplicar `isProducedByAncestors`; 3. teste em `provenance_test.go`.

### M02 • Teste do contrato manifesto × DAG × triagem × SKILL
Qual é a melhoria/sugestão: um teste único que cruze os 4 documentos do processo.
Onde deve ser implementada: `internal/artefato/` (novo `fabricar_contrato_test.go`).
Como vai interferir: evita G06, G08 e G09.
Plano: 1. carregar DAG, `.processo.json`, triagem; 2. comparar IDs, artefatos e slash commands; 3. rodar `go test ./internal/artefato`.

### M03 • Executar o comando `legoloop fabricar` dentro de um nó
Qual é a melhoria/sugestão: usar o comando que já tem entrevista, prévia e gravação atômica como nó `script` de n07.
Onde deve ser implementada: `pipeline.dag.json` n07.
Como vai interferir: elimina a divergência SKILL × DAG e o risco de gravar à mão.
Plano: 1. n07 `legoloop fabricar $TEMA --yes --entrevista $SESSAO ...`; 2. gate com `validate`; 3. teste de dry-run.

### M04 • Gate de conteúdo em vez de existência
Qual é a melhoria/sugestão: `has_pattern` para INTENT, SPEC e DAG (seções obrigatórias, JSON válido).
Onde deve ser implementada: `verification.gate` dos nós n01, n04, n05.
Como vai interferir: os 6 gates atuais são `file_exists` e aprovam arquivo vazio.
Plano: 1. definir seções do template; 2. `has_pattern` + `word_count`; 3. teste com arquivo vazio.

## 4. Hipóteses a verificar

H1: n04 e n05 (skills) usam roteamento `suggested` via `oficial`. Provar com execução real e conferir qual modelo respondeu (`Result.Model`).
H2: com exit code ≠ 0 em n03, o motor grava o stdout como artefato antes de falhar. Provar executando o nó com executor fake e inspecionando a pasta.
H3: o `n06` realmente pausa no terminal sem `--auto-approve`. Provar com `legoloop exec` em pasta temporária e PTY (fora do escopo desta análise).
H4: a sessão `sess_2` (pid 27912) bloqueia nova partida. Provar com `legoloop exec` após `tasklist` confirmar que o PID não existe.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | n07 valida/produz `dag.json` inexistente | pipeline.dag.json (n07) |
| G02 | CRÍTICO | n07 grava sempre em `legoloop-fabricar` | pipeline.dag.json (n07) |
| G03 | ALTO | n03 `upgrade --diagnose` sem peça (exit 2) | pipeline.dag.json (n03) |
| G04 | ALTO | n02/n03 ignoram entradas | pipeline.dag.json (n02, n03) |
| G05 | ALTO | `${DATA}`/`${TEMA}` não declaradas | pipeline.dag.json |
| G06 | ALTO | manifesto × DAG com nomes diferentes | legoloop-fabricar.processo.json |
| G07 | ALTO | assinatura de rota zerada, arquivo ausente | pipeline.dag.json:8-13 |
| G08 | MÉDIO | SKILL × DAG divergem | SKILL.md |
| G09 | MÉDIO | slash commands inexistentes | triagem.json |
| G10 | MÉDIO | sessão presa em memória | memoria_execucao.json |
| G11 | MÉDIO | anticorpos vazios/fora de domínio | anticorpos.json |
| G12 | MÉDIO | stop-gate auto-aprovado, sem artefato | runner.go:598-606 |
| G13 | BAIXO | limites sem efeito | retry.go:11 |

Contagem: CRÍTICO 2 • ALTO 5 • MÉDIO 5 • BAIXO 1 • Melhorias 4.
