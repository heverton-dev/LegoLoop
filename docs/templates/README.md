# 📐 Diretório de Templates Canônicos do LegoLoop (SSOT) — v2.2.0

Este diretório centraliza os modelos oficiais (**Single Source of Truth**) para os artefatos de governança, Processo e Peças atômicas do ecossistema LegoLoop.

**O que mudou na v2.2.0.** A v2.2.0 consolida a governança Merkle, linhagem tripartite (`initiative_id` $\rightarrow$ `epic_id` $\rightarrow$ `id`), concorrência estruturada (`worker_allocation: per_epic`), resiliência por nó (`retry_policy` com backoff e fallback), orçamentos de token bidirecionais (`max_input_tokens`, `max_output_tokens`), blindagem de escrita (`isolation.write_boundary: strict`), telemetria factual post-mortem (`telemetry`), e elevação integral de todas as Peças satélites (MCP, Hook, Skill, Script, Gate e Processo) aos padrões de fronteira da indústria agêntica (Anthropic MCP 2024-2025, Claude Code Hooks e `agentskills.io`).

---

## 1. A Cascata de Governança em 4 Etapas (v2.2.0)

```text
┌─────────────────────────────────────────────────────────────────────────────┐
│                       A CASCATA CANÔNICA EM 4 ETAPAS                       │
├──────────────┬──────────────┬──────────────┬────────────────────────────────┤
│ 1. INTENT    │ 2. SPEC      │ 3. PLAN      │ 4. ROUTE                       │
│ "O Porquê"   │ "O Quê"      │ "O Como"     │ "A Máquina"                    │
│ TEMPLATE_    │ TEMPLATE_    │ TEMPLATE_    │ TEMPLATE_                      │
│ INTENT.md    │ SPEC.md      │ PLAN.md      │ ROUTE.json                     │
└──────────────┴──────────────┴──────────────┴────────────────────────────────┘
```

1. **[`TEMPLATE_INTENT.md`](TEMPLATE_INTENT.md):** Alinhamento de intenção com a Entrevista Socrática (Addy Osmani, adaptada em PT-BR) em funil até confiança ≥ 95%. Responde "por quê"; ancorado na Iniciativa (`I01`, `I02`...).
2. **[`TEMPLATE_SPEC.md`](TEMPLATE_SPEC.md):** Premissas e Boundaries (Addy Osmani) + Costuras de Teste (Matt Pocock) + Critérios Binários BDD `AC-XX` (AIDD-Spec). Todo épico tem ao menos um critério de caminho de falha, e há critérios não funcionais `AC-NF`.
3. **[`TEMPLATE_PLAN.md`](TEMPLATE_PLAN.md):** Fatiamento vertical com 4 níveis de supervisão humana (`nano`, `micro`, `epic`, `autonomous`), linhagem de iniciativa e épico, limites estritos de token e write boundary. É o espelho legível do ROUTE.
4. **[`TEMPLATE_ROUTE.json`](TEMPLATE_ROUTE.json):** Matriz isomórfica de nós para execução por agentes com Merkle root, concorrência tipada, retentativas automáticas, orçamentos bidirecionais de token e contrato de telemetria. É o espelho executável do PLAN.

### O sexteto: INTERVIEW, INTENT, SPEC, PLAN, ROUTE, DAG

A cascata passa a ser o sexteto INTERVIEW, INTENT, SPEC, PLAN, ROUTE, DAG. A entrevista vem antes da intenção e o DAG fecha a sequência.

* **[`TEMPLATE_INTERVIEW.md`](TEMPLATE_INTERVIEW.md):** respostas, confiança por rodada, fatos medidos e pendências para a SPEC.
* **[`TEMPLATE_REPORT.md`](TEMPLATE_REPORT.md):** relatório com parte factual (telemetria, entregas, inventário) e parte interpretativa (matriz de qualidade, conclusão e recomendações).
* **[`TEMPLATE_HANDOFF.md`](TEMPLATE_HANDOFF.md):** passagem de bastão a partir do REPORT, com `upstream` apontando para ele.

Todo documento do sexteto tem front matter com `id`, `status`, `date`, `schema_version: 2`, `upstream` e `covers`, e usa os IDs Q, R e AC.

### Peças agnósticas

Toda Peça declara `os_support`, `execution_modes` e `harness_support`, e usa load lazy com `requires.class` para indicar a classe exigida.

* **Skill:** sem `suggested_model`; declara classe, não modelo.
* **MCP:** sem `autoApprove` fixo.
* **Script:** em par `.ps1` e `.sh`, com o mesmo contrato de argumentos.
* **Processo:** o parser do DAG recusa campo desconhecido no topo do documento. Por isso a declaração agnóstica (`execution_modes`, `os_support`, `harness_support`, `load` e `requires.class`) fica dentro de `execution_strategy`, o mapa livre do contrato. Nenhum código lê essas chaves: elas documentam a compatibilidade da peça.
* **Roteamento:** o `routing` de um nó declara a preferência da máquina de origem, não uma exigência. O harness e o modelo ficam editáveis, e `legoloop rota` os resolve de novo por máquina. Nós `nano` e `micro` degradam para o próximo candidato homologado da classe quando o declarado não existe; as demais classes falham com mensagem clara.

---

## 2. A Sextilha Canônica de Peças (v2.2.0)

Cada Peça usa o formato que o repositório (ou o harness) realmente lê, agora elevado aos padrões de fronteira da indústria:

| Tipo de Peça | Arquivo de Template | Formato real | Quem lê (no código) |
|:---|:---|:---|:---|
| **1. Skill** | [`TEMPLATE_PIECE_SKILL.md`](TEMPLATE_PIECE_SKILL.md) | `SKILL.md` com frontmatter `name`, `description`, `compatibility`, `allowed-tools`, `consumes`, `produces`, `artifact`, `gate`, `suggested_model` | `internal/assets/skills.go`, grafo `internal/graph` |
| **2. Script** | [`TEMPLATE_PIECE_SCRIPT.ps1`](TEMPLATE_PIECE_SCRIPT.ps1) | PowerShell 5.1+, UTF-8 **com BOM**, suporte a `-Json` e telemetria | `internal/assets/scripts.go` (raízes `scripts/`, `tools/`, `.aidd/scripts`, `.claude/scripts`) |
| **3. Hook** | [`TEMPLATE_PIECE_HOOK.json`](TEMPLATE_PIECE_HOOK.json) | Trecho de `settings.json`: `hooks.PreToolUse` e `hooks.PostToolUse` com saída de bloqueio exit 2 e formatador | `internal/assets/hooks.go` |
| **4. MCP** | [`TEMPLATE_PIECE_MCP.json`](TEMPLATE_PIECE_MCP.json) | Trecho de `.mcp.json`: `mcpServers.<nome>{command, args, env, autoApprove}` com `uvx` / `npx` e proibição de stdout | `internal/assets/mcps.go` |
| **5. Gate** | [`TEMPLATE_PIECE_GATE.json`](TEMPLATE_PIECE_GATE.json) | Receitas de gate binário v2.2.0 com thresholds e retry policy tipada | `gate.Compile` (DSL determinístico de `internal/gate`) |
| **6. Processo** | [Template de Processo](TEMPLATE_PIECE_PROCESSO.json) | DAG v2 / documento do Studio (`nodes` com `depends_on`, `routing`, `execution`, `output.{artifact,gate}`) | `dag.Parse`, `legoloop validate` e `legoloop run` |

### Nó unit_no

O `unit_no` é um tipo de nó, não uma sétima natureza de peça. O seu template é [`TEMPLATE_PIECE_UNIT.json`](TEMPLATE_PIECE_UNIT.json), um DAG v2 de um nó que passa em `legoloop validate`, acompanhado de [`TEMPLATE_PIECE_UNIT.md`](TEMPLATE_PIECE_UNIT.md) com a mecânica, os campos que o executor lê e a regra de roteamento universal.

### Regra Taxonômica de Nomenclatura (Namespace Canônico)
* **Funções Nativas da Plataforma:** Exclusivamente as 10 ferramentas do LegoLoop utilizam o prefixo `legoloop-*` (`legoloop-fabricar`, `legoloop-matriz`, `legoloop-listar`, `legoloop-refinar`, `legoloop-remover`, `legoloop-compor`, `legoloop-legopress`, `legoloop-piece-upgrader` e as duas ferramentas de mapa e de orquestração em massa).
* **Peças de Terceiros e de Domínio:** Peças elevadas ou criadas para Tickets de projeto mantêm seu nome semântico próprio (ex: `react-form-validator`, `python-cleaner`) com incremento de versão (`v2.0.0`) e badge Ouro, preservando a identidade e autoria original sem poluir o namespace da plataforma.

### Checklist de qualidade por tipo
* **Skill:** `name` igual ao nome do diretório; `description` ≤ 300 caracteres começando pelo gatilho de uso e dizendo quando NÃO usar; Target Files fechado; regras negativas; comandos de verificação com exit code; critério de parada. O campo `commands:` da V1 não era lido por nenhuma Peça e foi removido.
* **Script:** códigos de saída `0` sucesso, `1` falha de execução, `2` uso ou entrada inválida (convenção da CLI `legoloop`); alvo confinado à raiz; escrita atômica via temporário; `-DryRun` sem escrita; idempotente; transformação real (nada de placeholder que retorna sucesso sem fazer nada). Salvar com BOM.
* **Hook** (conforme a documentação de hooks do Claude Code; confirme na versão em uso): o script lê o evento em JSON no stdin; exit `0` permite, exit `2` bloqueia e devolve o stderr ao modelo; outros códigos não bloqueiam. `matcher` é regex de **nome de ferramenta**, não de arquivo; mantenha-o estreito. `timeout` em segundos. Nunca grave segredo literal no `command` (o inventário o redige e `assets.ContainsSecret` o acusa). Ajuste a sintaxe de `$CLAUDE_PROJECT_DIR` ao shell do seu harness.
* **MCP:** segredos só por referência `${VAR}`, nunca literais; o inventário nunca copia `env` nem `args`. No Windows, servidores via `npx` exigem `"command": "cmd"` com `"args": ["/c", "npx", ...]`. O protocolo é negociado em runtime: não fixe versão no config. O contrato de cada ferramenta vive no código do servidor e deve ser estrito, por exemplo:

```json
{
  "name": "analyze_target",
  "description": "Analisa um alvo e devolve o resultado estruturado, sem efeitos colaterais.",
  "inputSchema": {
    "type": "object",
    "properties": {
      "target": { "type": "string", "description": "Caminho relativo do recurso alvo" },
      "mode": { "type": "string", "enum": ["analysis", "transformation", "validation"] }
    },
    "required": ["target", "mode"],
    "additionalProperties": false
  }
}
```
* **Gate:** só as funções que existem (`file_exists`, `word_count`, `line_count`, `has_pattern`, `has_binary_criteria`, `has_acceptance_criteria`, `schema_valid`, `interactive`, `prompt`) e o identificador `exit_code`. Comandos de terminal **não** entram na expressão: ficam em `verify` (argv, sem shell) e a expressão avalia o `exit_code`. Gate humano usa `prompt('pergunta')`. Caminhos literais, relativos ao projeto.
* **Processo:** passa em `legoloop validate` (o teste `TestTemplatesEmFormaDeDAGPassamNoParser` roda `dag.Parse` em todo template em forma de DAG); `trigger` único; cada nó com `output.artifact` único e `output.gate` compilável; skills por `ref`, subprocessos por id do Processo, nunca por caminho; nenhum `command` fixa um shell de um só sistema operacional (`powershell`, `cmd`, `bash`).

---

## 3. Régua Matricial de Maturação (Badges & Cores)

O motor `internal/reputation` dá a cada Peça real uma nota de $0.00$ a $1.00$, com pesos fixos: Rigor $0.35$, Contratos $0.30$, Proveniência $0.20$, Histórico $0.15$.

* 🥇 **`ouro`** (`#F59E0B`): Score $\ge 0.85$.
* 🥈 **`prata`** (`#94A3B8`): Score $0.60 - 0.84$ (funcional, falta rigor de testes ou contratos formais).
* 🥉 **`bronze`** (`#F97316`): Score $0.35 - 0.59$ (Peça anêmica, texto corrido sem verificação).
* ☣️ **`toxica`** (`#EF4444`): Score $< 0.35$ (prolixa, sem comandos, risco de alucinação).

**Como ler estes números (medido na V2).**
* **Teto sem histórico:** uma Peça de autoria anônima, mesmo com Rigor e Contratos máximos, marca $0.82$ (prata). Chega a ouro ($0.90$) ao registrar execuções bem-sucedidas, ou com autoria reconhecida. Um template sozinho, portanto, não é "ouro": ele é o **caminho** até o ouro.
* **O scorer é textual.** Ele procura palavras-chave por regex no conteúdo. Hook e MCP, por serem fragmentos nativos sem texto, e os JSON em geral, ficam em bronze ou tóxica independentemente da qualidade real. O score de um template JSON não mede o template. Evoluir o scorer para avaliar estrutura é a recomendação da seção 8.

---

## 4. Sub-Processo de Elevação de Peças (Upgrade)

Qualquer Peça em nível Bronze ou Prata pode ser elevada acionando o Processo canônico:
`Diagnóstico de Gaps` ➔ `Entrevista Socrática` ➔ `SPEC` ➔ `PLAN` ➔ `ROUTE` ➔ `BUILD TDD` ➔ `Peça elevada`.

O diagnóstico é `legoloop upgrade <arquivo> --diagnose`; a validação pós-reescrita é `--apply`.

---

## 5. Convenção de Placeholders

* Todo valor a preencher usa `{{NOME_EM_MAIUSCULAS}}` (ou `{{nome-em-kebab}}` quando vira identificador). Não há outra sintaxe de placeholder.
* Orientação ao autor fica em comentário HTML `<!-- ... -->` nos Markdown e é apagada ao concluir. Os JSON não têm comentários: a orientação está nesta seção e na seção 2.
* **Gate de fechamento de qualquer documento preenchido:** `!has_pattern('<arquivo>', '\{\{')`.
* Os JSON de hook e de Processo não têm placeholders: são exemplos válidos como estão e devem ser editados. O template de Processo usa ids concretos (`exemplo-processo-spec-plano`) porque a validação de id do documento não aceita `{{`.

---

## 6. Dicionário de Campos e Vocabulário

### Tipos de nó nos três vocabulários
| INTENT (Peça) | ROUTE (`type`) | DAG / Processo (`type`) |
|:---|:---|:---|
| `skill` | nó de Ticket com skill no roteamento | `skill` (`ref: skills/...`) |
| `script` | nó de Ticket com `verify` | `script` (`command` argv) |
| Processo filho | nó de Processo filho (`ref` = id do Processo) | nó de Processo filho (`ref` = id do Processo) |
| Ticket de código ou de interface | nó de Ticket | `skill` ou `script` |
| `stop_gate` | `stop_gate` | nó cujo `output.gate` usa `prompt(...)` |

Os valores literais do campo `type` do ROUTE estão em `schemas/route.v2.json`.

### Enumerações do ROUTE
* `nature`: `nano` | `micro` | `skill` | `epic`
* `status`: `PENDING` | `RUNNING` | `PASSED` | `FAILED` | `SKIPPED` | `BLOCKED`
* `execution_mode`: `tdd_red_green` | `sequential` | `parallel`
* `isolation.workspace`: `local` | `git_worktree` | `tempdir`; `isolation.executor`: `orchestrix_hermetic` | `local_process`
* `isolation.subagents_allowed`: `false` (padrão) ou `"ephemeral"` (AGENTS.md, regra 4: subagente efêmero só com as seis condições; a lista de ferramentas fica em `tooling.mcps_allowed`). Agente de harness continua proibido.
* `extreme` (por nó): `false` (padrão) ou `true`. `true` libera Opus e exige aprovação humana.
* `rollback_strategy` (por nó) e `rollback_on_failure` (global): `abort_processo` | `stash_changes` | `skip_optional`
* `routing.mode`: `suggested` | `manual` | `auto`; `routing.effort`: `low` | `medium` | `high` | `null`
* `defects[]`: `{ "id", "severity": "blocker|major|minor", "summary", "resolved" }`, preenchido durante a execução
* `output.verify[]`: lista de argv (cada comando é um array, **sem shell**); `output.gate`: DSL de gate avaliado com o `exit_code` da verificação
* `spec_ref`: id do `AC-*` que o nó fecha; `inputs.spec_anchor`: `arquivo#AC-*`
* `Escopo` (opcional): campo só do PLAN, com o detalhe do que o teste do Ticket prova; não existe no ROUTE

### Convenção de exit code (scripts e CLI)
`0` sucesso · `1` falha de execução · `2` uso ou entrada inválida.

---

## 7. Verificação Mecânica dos Templates

```powershell
# O Processo é um DAG válido (esperado: exit 0)
legoloop validate docs/templates/TEMPLATE_PIECE_PROCESSO.json

# Script sem erro de sintaxe (esperado: 0 erros)
$e=$null; [System.Management.Automation.Language.Parser]::ParseFile("$PWD\docs\templates\TEMPLATE_PIECE_SCRIPT.ps1",[ref]$null,[ref]$e) | Out-Null; $e.Count

# Todos os JSON são JSON válido
Get-ChildItem docs/templates/*.json | ForEach-Object { $null = Get-Content $_ -Raw | ConvertFrom-Json }
```

Verificações permanentes, executadas por `go test ./docs/templates/` (usam os pacotes reais do repositório):
* os 17 gates de ROUTE, PLAN, receitas e Processo compilam em `gate.Compile`;
* o template de Processo passa em `dag.Parse` (que rejeita campos desconhecidos) e é carregado pelo repositório de documentos do Studio;
* o scanner de `assets` descobre a skill, o hook (`PreToolUse:Write|Edit|MultiEdit`), o MCP (transporte `stdio`), o script e o Processo;
* todo nó do ROUTE tem o Ticket correspondente no PLAN, com mesma natureza, timeout, teto de tokens, modelo e `spec_ref`;
* o script responde `0`, `0`, `0`, `2`, `2`, `2`, `1` nos sete cenários (dry-run, execução, idempotência, alvo inexistente, fora da raiz, raiz-irmã, arquivo somente leitura) e não deixa `.legoloop-tmp`;
* nenhum template contém termo proibido pelo dicionário canônico.

---

## 8. Limitações Conhecidas e Decisões Pendentes

1. **O ROUTE v2 ainda não tem schema publicado**, então os motores e os testes validam o conjunto de chaves contra o próprio `TEMPLATE_ROUTE.json` (`templates.RouteKeys()`), não contra um JSON Schema.
2. **Não existe o schema publicado** `https://legoloop.dev/schemas/route.v2.json` (nem `gate-recipe.v1.json`); as URLs são identificadores, como já é `dag.v2.json`. Publicar os schemas permitiria impor os templates com o gate `schema_valid(...)`.
3. **Três dialetos de ROUTE convivem** em `docs/routes/`: o legado (`id`, `name`, `target_files`, `gate`, 6 arquivos), o gerado pelo `plangen` e o da matriz. Migrar os legados não faz parte desta entrega.
4. **Scorer textual** (seção 3): recomenda-se avaliar JSON e `.ps1` estruturalmente, e permitir que o histórico de execuções suba o score de Peças que não são Markdown.
5. **Formato de hook e MCP é o do Claude Code.** Outros harnesses (Gemini, Cursor, OpenCode) têm formatos próprios; o `internal/assets/mcps.go` já mapeia vários para MCP, mas há template de hook para um só.
6. **Versão e histórico.** Estes templates (`template_version` 2.0.0) substituíram a V1 em `docs/templates/`. A V1 permanece recuperável pelo histórico do git (`git log -- docs/templates`).

---

## 9. Motores que Seguem Estes Templates

Os templates são embutidos no binário (docs/templates/templates.go, go:embed), então o arquivo desta pasta é a única fonte de verdade. Cada motor tem teste de conformidade que **falha** se ele divergir do template.

| Template | Motor | O que garante o teste |
|:---|:---|:---|
| TEMPLATE_INTENT.md | interview.MaterializeIntent | Mesmas seções na mesma ordem, sem placeholder, status UNDER_REVIEW (a aprovação é sempre humana; abaixo de 95% de confiança, DRAFT) |
| TEMPLATE_SPEC.md | specgen.Generate | O prompt embute o template; o cabeçalho é carimbado pelo motor (status, versão, link da intenção, alvo, template); placeholder sem preencher é rejeitado |
| TEMPLATE_PLAN.md | plangen.Generate | Mesmas seções; espelha o ROUTE nó a nó; épicos com o nome que a SPEC lhes dá |
| TEMPLATE_ROUTE.json | plangen.Generate | Mesmo conjunto de chaves em todos os níveis; todo output.gate compila em gate.Compile; subagentes sempre false; dependências existentes e sem ciclo; SG-FINAL ao fim |
| TEMPLATE_PIECE_* | legoloop upgrade | A recomendação aponta o template do tipo da Peça |

Regras de geração do plangen:
* IDs canônicos TICK-NN.M; os aliases que o modelo escreva (TICKET-E01.1, TICK-E01.1) são resolvidos para o mesmo Ticket.
* Nível de supervisão: nano gate após cada Ticket; micro após cada Ticket micro; epic entre épicos; autonomous nenhum. Entre épicos há gate nos três primeiros níveis, salvo se o último Ticket do épico já tem o seu. O último épico fecha no SG-FINAL.
* Quem dependia de um Ticket com gate passa a depender do gate, e cada épico espera a fronteira do anterior.
* O comando de validação vira argv (separado por &&). Se depender de shell (pipe, redirecionamento, aspas, glob) ou de executável relativo, o nó **não** inventa um comando: cai em gate humano prompt(...).
* Critério da SPEC sem Ticket e dependência que não existe viram warnings no resultado.

## 10. Dialeto v5

`TEMPLATE_DAG_V5.json` é o DAG v5.3 que `processo.GerarDAGV5` gera de um Processo de exemplo com 4 etapas (uma humana, com `hash_pinned`). `TEMPLATE_ROUTE_V3.json` é a ROUTE v3 da mesma cadeia. Os dois nascem do gerador, e `TestTemplateDAGV5` e `TestTemplateRouteV3` falham se o arquivo divergir.

Para regravar os dois: `GRAVAR_BASELINE=1 go test -count=1 -run 'TestTemplateDAGV5|TestTemplateRouteV3' ./docs/templates/` e rode de novo sem a variável.

Para fabricar no dialeto v5: `legoloop fabricar plano --dialeto v5 --spec SPEC --processo ARQ.processo.json`. O DAG legado continua no padrão.

Os templates DAG de LEGOPRESS e VIDEOREA seguem no dialeto legado, sem `schema_version`, até o Plano B. O `schema_version` 2 exige `date`, `execution_strategy`, `upstream_signatures` e 16 campos por nó (`internal/dag/schema_v2.go`).
