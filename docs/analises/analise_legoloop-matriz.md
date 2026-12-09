# Análise • processo `legoloop-matriz`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-matriz/` (`pipeline.dag.json` 5 nós, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json` nem `README.md`.
- `skills/legoloop-matriz/SKILL.md` e `comandos/legoloop-legoloop-matriz.md`.
- Código: `internal/orchestrix/backends.go` (`runScript`), `internal/runner/isolated.go`, `runner.go`, `retry.go`, `internal/cli` (comando `matriz`), `internal/dag/types.go`.

Comandos executados (só leitura):
- `legoloop validate processos/legoloop-matriz/pipeline.dag.json` → `✓ legoloop-matriz v1.0.0 — 5 nós válidos, sem ciclos` (`status`, `gerar`, `vocab`, `perfil`, `ver`).
- `legoloop matriz status` → `A matriz de peças está desatualizada: 658 novas, 30 alteradas, 6238 removidas, 10 esperando o cérebro. Rode legoloop matriz gerar.`
- `legoloop matriz vocab listar` → texto `Vocabulário, versão 2` com listas de `etapa`, `natureza`, `caso_de_uso`.
- `legoloop matriz perfil confirmar` → `Uso: legoloop matriz gerar | status | vocab (...) | perfil (confirmar <peça> | definir <peça>) | ver.`, exit 2.
- `legoloop matriz ver` → tabela `=== MATRIZ DE PEÇAS (854 ENCONTRADAS) ===`.
- `git ls-files out` → só `fechamento_result.json` e `upgrade_result.json`.
- `legoloop triagem --json legoloop-matriz` → `ambiguidade`.

Limite: não rodei `matriz gerar` (grava no cofre `~/.aidd/canonical/`). Efeitos dele ficam na seção 4.

## 1. Como o processo funciona hoje (resumo)

Cinco nós `script` em fila, `ref: legoloop-matriz`, gate `exit_code == 0` mais `file_exists` do artefato:
1. `status` • `legoloop matriz status` → `out/matriz_status.json`.
2. `gerar` • `legoloop matriz gerar --sem-cerebro` → `out/matriz_gerada.json`.
3. `vocab` • `legoloop matriz vocab listar` → `out/matriz_vocab.json`.
4. `perfil` • `legoloop matriz perfil confirmar` → `out/matriz_perfil.json`.
5. `ver` • `legoloop matriz ver` → artefato de visão.

O `runScript` grava o stdout do comando no artefato quando o arquivo não existe (`backends.go:261-263`). Por isso cada `out/*.json` guarda a saída de texto do comando.

```mermaid
flowchart LR
  status --> gerar --> vocab --> perfil --> ver
```

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O nó `perfil` falha sempre: `perfil confirmar` exige o nome da peça
O gap encontrado: o DAG chama `legoloop matriz perfil confirmar` sem `<peça>`.
Onde está: `processos/legoloop-matriz/pipeline.dag.json` (nó `perfil`, `command`); `skills/legoloop-matriz/SKILL.md` passo 5.
Evidência real: `legoloop matriz perfil confirmar` → `Uso: ...`, exit 2 (rodado agora). A SKILL escreve `perfil confirmar <peça>`.
Como interfere no resultado final: o nó 4 falha nas duas tentativas e o nó `ver` nunca roda. O processo nunca termina `passed`.
Como eliminar, passo a passo:
1. Declarar `PECA` como variável obrigatória e usar `command: [legoloop, matriz, perfil, confirmar, "${PECA}"]`.
2. Documentar `--var PECA=<slug>` em `comandos/`.
3. Fazer `expandArgs` recusar variável vazia (`backends.go:284`).
4. Teste: DAG sem `PECA` é recusado na partida.

### G02 • CRÍTICO • Os artefatos `out/*.json` são texto, não JSON, e não têm relação com o cofre
O gap encontrado: o motor grava o stdout (frase ou tabela) em arquivos com extensão `.json`. A matriz real fica no cofre.
Onde está: `pipeline.dag.json` (`output.artifact` dos 5 nós); `internal/orchestrix/backends.go:261-263`; SKILL (`artifact: ~/.aidd/canonical/registry_matrix.json`).
Evidência real: `legoloop matriz status` imprime uma frase em português e `vocab listar` imprime `Vocabulário, versão 2` com linhas `etapa: ...`. `matriz ver` imprime uma tabela. Nenhum emite JSON (não há `--json` nesses comandos, cf. `Uso`). O gate de cada nó é `file_exists` e `exit_code == 0`.
Como interfere no resultado final: `out/matriz_gerada.json` não contém a matriz gerada, só a mensagem do comando. Quem lê o artefato como JSON falha. A SKILL declara o artefato real em `~/.aidd/canonical/registry_matrix.json`, que o DAG não confere.
Como eliminar, passo a passo:
1. Acrescentar `--json` aos subcomandos `status`, `vocab listar` e `ver` (`internal/cli`), com schema.
2. Gate do nó `gerar`: `file_exists` do `registry_matrix.json` no cofre (via variável de cofre) e `schema_valid('schemas/matrix.v1.json', ...)`; a SKILL cita `matrix.v1.json`.
3. Gate do nó `status`: `has_pattern('out/matriz_status.json','"desatualizada"')`.
4. Teste: saída de cada subcomando faz parse como JSON. `go test ./internal/cli -run Matriz`.

### G03 • CRÍTICO • O nó `gerar` altera o cofre em massa sem Stop-Gate e sem simulação gravada
O gap encontrado: a matriz está muito defasada e o nó aplica a geração direto.
Onde está: `pipeline.dag.json` (nó `gerar`, `command` com `--sem-cerebro`); `skills/legoloop-matriz/SKILL.md` passo 3.
Evidência real: `legoloop matriz status` → `658 novas, 30 alteradas, 6238 removidas, 10 esperando o cérebro`. A SKILL manda: "apresente prévia com `legoloop matriz status`, peça confirmação explícita ao usuário e execute `legoloop matriz gerar`". O DAG não tem `stop_gate`; o nó `status` não condiciona o `gerar`. A SKILL também veta `--forcar` sem consentimento; o DAG não usa `--forcar`, mas nada impede a variável de acréscimo.
Como interfere no resultado final: 6238 remoções no registro do cofre sem revisão humana. `--sem-cerebro` deixa 10 peças sem classificação e o nó passa mesmo assim (`exit_code == 0`).
Como eliminar, passo a passo:
1. Inserir `stop_gate_gerar` depois do `status` (prompt com a contagem), com `depends_on: [status]`, e o `gerar` depende dele. Corrigir antes o `stop_gate` isolado (`analise_legoloop-ciclo.md` G12).
2. Gate do `gerar`: `has_pattern('out/matriz_gerada.json','"pendentes_cerebro": 0')` ou aceitar pendências de modo explícito.
3. Backup do `registry_matrix.json` antes do `gerar` (nó `script` de cópia datada).
4. Teste: `Prompter` fake `false` não executa o `gerar`.

### G04 • ALTO • O nó `perfil` automatiza uma decisão humana
O gap encontrado: `perfil confirmar` é o ato de um humano confirmar o perfil de uso de uma peça. O DAG o roda em fila, sem pergunta.
Onde está: `pipeline.dag.json` (nó `perfil`); SKILL passo 5 (`perfil definir` e `perfil confirmar`).
Evidência real: o `Uso` mostra `perfil (confirmar <peça> | definir <peça>)`; a SKILL diz que "esta skill conduz a interação no chat e o gate humano". Nenhum nó do DAG é `stop_gate`.
Como interfere no resultado final: ao corrigir G01, o perfil seria confirmado por inércia, sem humano.
Como eliminar, passo a passo: 1. `stop_gate_perfil` antes do `perfil`. 2. Nó `definir` opcional antes do `confirmar`. 3. Teste de ordem.

### G05 • ALTO • Sem produtor/consumidor entre nós: `context_in` aponta artefatos de texto que ninguém lê
O gap encontrado: cada nó declara `context_in` do artefato do nó anterior, mas os comandos `legoloop matriz ...` não leem arquivos de `out/`. O nó `status` tem `context_in: [skills/legoloop-matriz/SKILL.md]`, que o comando não lê.
Onde está: `pipeline.dag.json` (`context_in` dos 5 nós).
Evidência real: o `Uso` do comando não aceita entrada de arquivo; o estado vem do cofre. Em modo `isolated`, `injectContextIn` copia esses arquivos para o ambiente isolado só por exigir existência (`isolated.go:229-246`).
Como interfere no resultado final: ordem declarada sem dado trafegado; se `out/matriz_status.json` não existir, o nó `gerar` falha na injeção por `context_in` ausente, mesmo sem precisar do arquivo.
Como eliminar, passo a passo: 1. Remover `context_in` que o comando não lê; manter `depends_on` para a ordem. 2. Para o gate `status` → `gerar`, usar `has_pattern` sobre a saída real. 3. Teste de contrato "todo `context_in` é lido por algum comando".

### G06 • MÉDIO • Anticorpo global de roteamento Gemini sem relação e com referência a chaves
O gap encontrado: o único anticorpo (`roteamento/gemini-cota`) trata de cota 429 do Gemini e cita o nome de variáveis de chave e o arquivo `.env`.
Onde está: `processos/legoloop-matriz/anticorpos.json`, `ANTICORPOS.md:9-17`.
Evidência real: o antídoto cita `DEV_NN_APIS_GEMINI` e "mascarar também linhas de comentário do .env". O DAG não usa Gemini (todos os nós são `script` do `legoloop matriz`). O erro de cota ficou em `globais`, mas no JSON de domínio da matriz (`total_anticorpos: 1`, `dominio: 0`). Nenhum anticorpo cobre G01 a G05. O arquivo foi alterado em 2026-12-04 (`ls -l`) e a memória não tem sessão.
Como interfere no resultado final: ruído no prompt (se houver nó `skill`) e nenhuma defesa dos defeitos reais.
Como eliminar, passo a passo: 1. Mover a regra para o banco global. 2. Registrar anticorpos de G01 a G05. 3. `legoloop anticorpos sync legoloop-matriz`.

### G07 • MÉDIO • Roteamento de modelo e `limits` em nós `script`; campos copiados do gerador
O gap encontrado: `routing: sonnet`, `limits.max_output_tokens`, `rollback_strategy: stash_changes`, `rollback_on_failure: abort_processo`.
Onde está: `pipeline.dag.json:16` e cada nó.
Evidência real: `runScript` não usa `routing`. `grep -rn 'max_output_tokens\|stash_changes\|abort_processo' internal --include=*.go` (sem testes) só acha o gerador `plangen`. `Limits` é `map[string]any` (`types.go:170`). Os outros DAGs usam `abort_and_pause`.
Como interfere no resultado final: falsa sensação de limite de custo e de rollback. Se `gerar` falhar no meio, nada é desfeito (o cofre é fora do `git`).
Como eliminar, passo a passo: 1. Remover `routing`, `limits`, `rollback_strategy` dos `script`. 2. `abort_and_pause`. 3. `legoloop validate`.

### G08 • MÉDIO • `upstream_signatures` não é assinatura; execução isolada de pesos altos para comandos de leitura
O gap encontrado: `upstream_signatures.vault` é uma frase (`cofre de peças canônicas em ~/.aidd/canonical/`). Cada nó cria um `git worktree` do repositório inteiro para rodar um comando que lê só o cofre.
Onde está: `pipeline.dag.json:9-11` e `execution.mode: isolated` dos nós; `internal/runner/isolated.go:73-81`.
Evidência real: o valor não é hash nem caminho de documento. O ambiente isolado é `git worktree add --detach <tmp> HEAD`. A leitura do cofre não depende do repositório.
Como interfere no resultado final: custo de tempo por nó e assinatura sem função.
Como eliminar, passo a passo: 1. Usar `execution.mode: inline` nos nós de leitura (`status`, `vocab`, `ver`). 2. Remover ou substituir `upstream_signatures`. 3. Medir o tempo (H3).

### G09 • MÉDIO • Triagem ambígua, comandos inexistentes e nenhum teste do DAG
O gap encontrado: o slug `legoloop-matriz` colide com termos de `legoloop-fabricar` e `legoloop-studio-architect`; os slash commands por etapa não existem; os testes que citam `legoloop-matriz` são de outros pacotes.
Onde está: `triagem.json`; `internal/triagem/motor.go:46-62`.
Evidência real: veja `analise_legoloop-triagem.md` G01. `ls skills/legoloop-matriz/comandos` → só o arquivo de `exec`. `grep -rln legoloop-matriz internal --include=*_test.go` → `instalar_skills_test.go`, `fechar/quarteto_test.go`, `mcp/skills_rank_test.go`, nenhum roda o DAG.
Como interfere no resultado final: roteador não acha o processo; G01 a G03 não são pegos pelo CI.
Como eliminar, passo a passo: 1. Corrigir a triagem. 2. Teste com executor fake que roda os 5 nós. 3. Remover os slash commands inexistentes.

### G10 • BAIXO • A SKILL cita `matrix.v1.json` e `go test ./internal/matriz/...` sem vínculo com o DAG
O gap encontrado: o contrato `"$schema": ".../matrix.v1.json"` não é usado como `output.schema`.
Onde está: `SKILL.md` seções 3 e 4.
Evidência real: `grep -c output.schema processos/legoloop-matriz/pipeline.dag.json` não acha o campo `schema` em nenhum `output`.
Como interfere no resultado final: contrato sem enforcement.
Como eliminar, passo a passo: 1. Criar `schemas/matrix.v1.json`. 2. `output.schema` no `gerar`. 3. Teste.

## 3. Melhorias e sugestões

### M01 • Subcomandos com `--json`
Qual é a melhoria/sugestão: `status`, `vocab listar`, `ver`, `perfil confirmar` com saída JSON.
Onde deve ser implementada: `internal/cli` (comando `matriz`).
Como vai interferir no resultado final: gates verificáveis e artefatos úteis.
Plano passo a passo: 1. Flag. 2. Struct de saída. 3. Teste de parse.

### M02 • Recibo da geração com diff
Qual é a melhoria/sugestão: o nó `gerar` grava `out/${DATA}_MATRIZ_DIFF.json` com novas, alteradas, removidas.
Onde deve ser implementada: `internal/matriz` e DAG.
Como vai interferir no resultado final: revisão humana antes e prova depois.
Plano passo a passo: 1. Calcular diff no `status`. 2. Gravar. 3. Stop-Gate mostra o arquivo.

### M03 • Pré-voo do cofre
Qual é a melhoria/sugestão: nó que confere se `~/.aidd/canonical/` existe e é gravável.
Onde deve ser implementada: DAG (`requisitos`) ou nó `script`.
Como vai interferir no resultado final: falha cedo e clara.
Plano passo a passo: 1. Nó `preflight`. 2. Gate. 3. Teste com cofre ausente.

## 4. Hipóteses a verificar

H1 • `matriz gerar --sem-cerebro` remove as 6238 entradas do registro (contagem de `status`). Provar: executar em cópia do cofre (`--vault`, se existir) e comparar.
H2 • `runScript` dentro do ambiente isolado acha o cofre no `HOME` (`sterileEnv`, `backends.go`). Provar: executar o nó `status` pelo DAG e ler o artefato.
H3 • O `git worktree` de cada nó custa segundos neste repositório. Provar: medir a duração do `status` pelo DAG e direto.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `perfil confirmar` sem a peça: exit 2 | `pipeline.dag.json` nó `perfil` |
| G02 | CRÍTICO | Artefatos `.json` são texto | `backends.go:261`, `pipeline.dag.json` |
| G03 | CRÍTICO | `gerar` em massa sem Stop-Gate | `pipeline.dag.json` nó `gerar` |
| G04 | ALTO | `perfil` automatiza decisão humana | `pipeline.dag.json` |
| G05 | ALTO | `context_in` sem leitor | `pipeline.dag.json` |
| G06 | MÉDIO | Anticorpo Gemini sem relação | `anticorpos.json` |
| G07 | MÉDIO | Campos do gerador sem efeito | `pipeline.dag.json:16` |
| G08 | MÉDIO | Assinatura de texto; isolamento pesado | `pipeline.dag.json:9` |
| G09 | MÉDIO | Triagem ambígua; sem teste do DAG | `motor.go:46` |
| G10 | BAIXO | Schema da SKILL sem enforcement | `SKILL.md` |

Contagem: CRÍTICO 3 • ALTO 2 • MÉDIO 4 • BAIXO 1 • Melhorias 3 (M01-M03).
