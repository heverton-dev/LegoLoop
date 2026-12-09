# Análise • processo `legoloop-diagram-design`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-diagram-design/`: `pipeline.dag.json` (6 nós, DAG v2), `triagem.json`, `ANTICORPOS.md` (21 regras), `anticorpos.json`, `memoria_execucao.json`, `legoloop-diagram-design.studio.json`.
- `skills/legoloop-diagram-design/SKILL.md` (cabeçalho e seções 0 a 7), `contrato.json`, `comandos/legoloop-legoloop-diagram-design.md`, lista de `scripts/` e `references/`.
- Scripts chamados pelo DAG: `scripts/init_diagrama.py` (83 linhas), `gerar_quadrantes.py` (168), `gerar_diagrama.py` (1058, leitura dos trechos de escrita e do `main`), `gerar_animacao.py` (120), `export_svg.py` (cabeçalho e `main`), `gerar_relatorio.py` (101).
- `docs/specs/2026-11-18_SPEC_DIAGRAM_DESIGN.md`, `docs/routes/2026-11-18_ROUTE_DIAGRAM_DESIGN.json`.
- Motor: `internal/cli/exec.go`, `internal/jail/jail.go` (`ValidarNomeProcesso`), `internal/orchestrix/backends.go` (`runScript`, `resolveExecutable`), `orchestrix.go` (`prepareSkillPrompt`).

Comandos reais executados (leitura):
- `./bin/legoloop.exe validate processos/legoloop-diagram-design/pipeline.dag.json` → `✓ legoloop-diagram-design v2.2.0 — 6 nós válidos, sem ciclos` (camadas e01→e06).
- `./bin/legoloop.exe exec skills/legoloop-diagram-design/scripts/init_diagrama.py legoloop-diagram-design` (o mesmo `command` do nó e01) → `erro: jail: escape da raiz sanitizada: nome de processo inválido "skills/legoloop-diagram-design/scripts/init_diagrama.py"`.
- `ls skills/legoloop-diagram-design/scripts` → `init_diagrama.py gerar_quadrantes.py gerar_diagrama.py gerar_animacao.py export_svg.py gerar_relatorio.py` (os 6 existem) e ainda `export_png.py`, `verify_geometry.py`, `self_check.py`, `mermaid_extract.py`, `plantuml_extract.py` etc.
- `ls docs/diagrams`, `ls docs/reports | grep -i diagram` → já existem diagramas e relatórios de outros alvos (`legoloop-dissecar`, `legoloop-fechar`, `legoloop-fabricar`), gerados chamando os scripts à mão.
- `grep -c "AC-E02.1\|AC-E04.1\|AC-E06.1" docs/specs/2026-11-18_SPEC_DIAGRAM_DESIGN.md` → 0.
- `grep -o '"assinatura"...' anticorpos.json | sort -u | wc -l` → 21 valores distintos, todos do padrão `sha256:a1b2c3d4e5f6a1b2…` (rotação de 6 pares de caracteres).
- `ls skills/legoloop-diagram-design/scripts | grep -i test` → nenhum arquivo.
- `cmp` Cofre × repositório da SKILL → IGUAL (verificação passou).

Limite honesto: não rodei os scripts Python (gravam em `docs/diagrams/` e `docs/reports/`). O defeito G01 foi provado executando só o comando de nó, que falha antes de qualquer escrita. O resto vem de leitura do código.

## 1. Como o processo funciona hoje (resumo)

Seis nós `script`, sequenciais, zero tokens, DAG v2.

- e01 → `docs/diagrams/legoloop-diagram-design/manifest.json` (+ `anticorpos/anticorpos.json`).
- e02 → `.../quadrantes.json`.
- e03 → `.../src/2026-11-18_LEGOLOOP_DIAGRAM_DESIGN.html` (gate exige `<svg`).
- e04 → `.../animation/composition.tsx`.
- e05 → `.../export/legoloop-diagram-design.svg`.
- e06 → `docs/reports/2026-11-18_REPORT_DIAGRAM_DESIGN.md`.

Os seis `command` têm a forma `["legoloop","exec","skills/legoloop-diagram-design/scripts/<x>.py", <args>]`.

Os scripts leem o DAG de um processo-alvo (`alvo`, padrão `legoloop-diagram-design`), mapeiam nós para quadrantes e desenham um diagrama da arquitetura desse processo. A SKILL, porém, descreve um sistema de 50 tipos de diagrama a partir de texto ou código, com pausa para o guia de estilo (seção 0).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • Os 6 nós chamam `legoloop exec <arquivo.py>`; o `exec` só aceita o slug de um processo e recusa

O gap encontrado: cada nó roda `legoloop exec skills/.../scripts/<script>.py ...`. O subcomando `exec` executa um processo pelo slug e rejeita nomes com `/`, `\`, `:` ou `..`.

Onde está: `pipeline.dag.json:41-46` (e01), `:96-101` (e02), `:155-161` (e03), `:214-219` (e04), `:273-279` (e05), `:333-338` (e06); `internal/cli/exec.go:31`; `internal/jail/jail.go:81-86`.

Evidência real:
- Comando real: `legoloop exec skills/legoloop-diagram-design/scripts/init_diagrama.py legoloop-diagram-design` → `erro: jail: escape da raiz sanitizada: nome de processo inválido "skills/legoloop-diagram-design/scripts/init_diagrama.py"`.
- `jail.go:83-85`: `strings.ContainsAny(nome, "/\\:")` → erro `ErrEscapeRaiz`.
- `exec.go:31`: `jail.ValidarNomeProcesso(slug)` roda antes de qualquer outra coisa.
- O nó resolve `legoloop` para o executável atual (`backends.go:275-280`), então o erro acima é o que o nó e01 recebe.

Como interfere no resultado final: o e01 sai com código diferente de zero nas duas tentativas e o runner interrompe o processo. Nenhum script Python roda dentro do DAG. A promessa "DAG 100% determinístico dos 6 nós nativos" (SKILL, cabeçalho) não se cumpre.

Como eliminar, passo a passo:
1. Trocar o `command` de cada nó por um interpretador real, sem shell: `["uv","run","python","skills/legoloop-diagram-design/scripts/init_diagrama.py","${ALVO}"]` (o `uv` existe no PATH; padrão citado na SKILL `legoloop-auditoria-processos`).
2. Ou criar o subcomando `legoloop diagrama <e01|...|e06> --alvo X` que encapsula os scripts e fixa o interpretador.
3. Teste Go: para todo nó `script` com primeiro argumento `legoloop exec`, o segundo argumento precisa ser um slug existente em `processos/` (falha para arquivo).
4. Verificar: `legoloop exec legoloop-diagram-design --allow-scripts --var ALVO=legoloop-fechar` e conferir `docs/diagrams/legoloop-fechar/manifest.json`.

### G02 • ALTO • O DAG só diagrama o próprio processo: slug, data e nomes de arquivo fixos; sem entrada do usuário

O gap encontrado: todos os caminhos do DAG têm o slug `legoloop-diagram-design` e o nome `2026-11-18_LEGOLOOP_DIAGRAM_DESIGN.html` embutidos. Os scripts aceitam um `alvo` por argumento, mas o DAG não o passa. O `contrato.json` e a SKILL prometem entrada de texto ou código (`entra`).

Onde está: `pipeline.dag.json:76-84, 133-147, 201-206, 214-219`; `skills/legoloop-diagram-design/contrato.json:5-12`; `SKILL.md:44-60` (seção 0: pausa para perguntar o guia de estilo).

Evidência real: `pipeline.dag.json:80` (`"origem": "processos/legoloop-diagram-design/anticorpos.json"`); nenhum `${...}` nem `var.` no arquivo; `gerar_quadrantes.py:114-117` (`alvo = sys.argv[1]` ou o padrão `legoloop-diagram-design`). Existem diagramas de outros alvos em `docs/diagrams/`, gerados à mão com os scripts.

Como interfere no resultado final: rodar o processo, mesmo corrigido o G01, gera sempre o diagrama do `legoloop-diagram-design` e sobrescreve o anterior. Não há como pedir um diagrama de outro processo, de um texto ou de um código pelo DAG.

Como eliminar, passo a passo:
1. Declarar `ALVO` (slug de processo) como variável e usar `docs/diagrams/${ALVO}/...` em `artifact`, `context_in`, `context_out` e gates (o runner expande `${VAR}`: `runner/artefatos_vars.go`).
2. Remover a data fixa do nome do HTML (usar `${ALVO}.html`, o que a SKILL já diz).
3. Se a entrada for texto/código, acrescentar um nó inicial que converte (`mermaid_extract.py`, `plantuml_extract.py` já existem) em `quadrantes.json`.
4. Verificar: duas execuções com `ALVO` diferentes geram duas pastas e não sobrescrevem.

### G03 • ALTO • Gates fracos; a validação geométrica existe nos scripts e o DAG não a chama

O gap encontrado: os gates exigem `file_exists` e `word_count` baixo (>= 10, 20, 30 ou 50). Só o e03 confere `<svg`. A SKILL fala em validação geométrica e máscaras sem transbordamento. Os scripts `verify_geometry.py` (696 linhas) e `self_check.py` (1177) existem e o DAG não os chama.

Onde está: `pipeline.dag.json:84, 143, 202, 261, 321, 383` (gates); `SKILL.md:22-33`; `scripts/verify_geometry.py`, `scripts/self_check.py`.

Evidência real: `grep -n "verify_geometry\|self_check" pipeline.dag.json gerar_relatorio.py` → nenhuma ocorrência. `gerar_relatorio.py:21-50` só verifica existência de arquivos e conta nós por expressão regular.

Como interfere no resultado final: um HTML com 50 palavras e um `<svg` qualquer passa. Texto cortado, nós sobrepostos e SVG inválido não são barrados, embora cada um dos 21 anticorpos descreva exatamente esse tipo de erro.

Como eliminar, passo a passo:
1. Acrescentar o nó `e05b` `script` que roda `verify_geometry.py` sobre o HTML (exit != 0 em erro).
2. e05: gate com XML válido (`python -c` ou `export_svg.py` com `--check`) e contagem mínima de nós esperada pelo `quadrantes.json`.
3. e06: reprovar se a geometria falhou, e não só gerar o relatório.
4. Verificar: injetar um HTML com texto estourando o nó e ver o gate falhar.

### G04 • MÉDIO • `gerar_diagrama.py` refaz o trabalho de e01, e02, e04 e e05

O gap encontrado: o e03 (`gerar_diagrama.py`) também escreve `manifest.json`, `quadrantes.json`, `composition.css`, `composition.tsx` e chama `export_svg.py`. Os nós e01, e02, e04 e e05 repetem essas escritas.

Onde está: `scripts/gerar_diagrama.py:313` (manifest), `:329` (quadrantes), `:999-1002` (HTML em três lugares: `<slug>.html`, `diagrama.html` e o caminho do argumento), `:1024-1041` (composition), `:1047-1048` (export); `pipeline.dag.json` e02, e04, e05.

Evidência real: as linhas acima, lidas em `gerar_diagrama.py`: `manifest_file.write_text(...)`, `quadrantes_file.write_text(...)`, `(anim_dir / "composition.tsx").write_text(...)`, `subprocess.run([sys.executable, str(svg_script), ...])`.

Como interfere no resultado final: cada nó posterior sobrescreve o anterior sem aviso; os gates de e04 e e05 passam por arquivos que o e03 já criou. O diagrama final pode ser o do e03, não o do e05. Há ainda três cópias do HTML.

Como eliminar, passo a passo:
1. Definir um dono por artefato: `gerar_diagrama.py` só gera o HTML; manifest, quadrantes, animation e SVG ficam nos nós próprios.
2. Remover as escritas duplicadas (linhas citadas) e o `subprocess.run` do `export_svg.py`.
3. Teste Python: executar e03 em pasta temporária e conferir que só gerou `src/<slug>.html`.
4. Verificar: `find docs/diagrams/<slug> -newer ...` lista só os arquivos do nó rodado.

### G05 • MÉDIO • Anticorpos com assinaturas fictícias e sem uso preventivo

O gap encontrado: as 21 regras têm `assinatura` no padrão `sha256:a1b2c3d4e5f6a1b2c3d4…` (rotação fixa), não um hash real. Todos os nós são `script`; o motor só injeta anticorpos no prompt de nó `skill` (`prepareSkillPrompt`). O `gerar_relatorio.py` só conta as regras.

Onde está: `processos/legoloop-diagram-design/anticorpos.json` (21 itens, `assinatura`); `internal/orchestrix/orchestrix.go` (`prepareSkillPrompt`); `scripts/gerar_relatorio.py:37-50`.

Evidência real: `grep -o '"assinatura": "[^"]*"' anticorpos.json | head -4` → `a1b2c3d4e5f6a1b2…`, `b2c3d4e5f6a1b2c3…`, `c3d4e5f6a1b2…`, `d4e5f6a1b2c3…` (cada uma é a anterior deslocada). Os antidotos (grid CSS, `dy` em `<text>`, etc.) não viram checagem nenhuma no código.

Como interfere no resultado final: o banco imunológico não impede reincidência: nem o texto chega a um modelo, nem uma regra mecânica o testa. A ordem de 21 antidotos fica como documentação.

Como eliminar, passo a passo:
1. Transformar os antidotos mais frequentes em testes em `verify_geometry.py` (G03) e ligar a regra ao teste.
2. Calcular as assinaturas com a função do banco (`internal/brain/antibodies.go`).
3. Verificar: um teste que falha quando o HTML repete o erro de uma regra.

### G06 • MÉDIO • Spec genérica; `spec_ref` aponta para ACs que não existem; `sha256` da ROUTE zerado

O gap encontrado: a Spec tem 5 ACs (`AC-E01.1`..`AC-E01.5`) com texto padrão ("Etapa 1", artefato `out/01_etapa.md`). O DAG usa `AC-E01.1`, `AC-E02.1`, `AC-E03.1`, `AC-E04.1`, `AC-E05.1`, `AC-E06.1`. O hash da ROUTE no DAG é `000...0`.

Onde está: `pipeline.dag.json:11, 48, 106, 165, 224, 283, 344` (campo `spec_ref` de cada nó); `docs/specs/2026-11-18_SPEC_DIAGRAM_DESIGN.md:35-51`.

Evidência real: `grep -c "AC-E02.1\|AC-E04.1\|AC-E06.1" SPEC_DIAGRAM_DESIGN.md` → 0. `SPEC_DIAGRAM_DESIGN.md:35-38`: `AC-E01.1 ... Etapa 1 ... out/01_etapa.md`. `pipeline.dag.json:11`: `"sha256": "0000...0"`. `grep -rn "sha256" internal/dag internal/runner internal/cli/exec.go` (sem testes) → 0 linhas (nada confere o hash).

Como interfere no resultado final: o rastro Spec→DAG não fecha e a Spec não descreve o processo real.

Como eliminar, passo a passo:
1. Reescrever a Spec com os 6 ACs reais (cada um com o gate verificável do nó).
2. Alinhar os `spec_ref` aos IDs.
3. Gravar o hash real da ROUTE ou remover o campo.
4. Verificar: `go test ./internal/artefato` e `legoloop validate`.

### G07 • MÉDIO • Três contratos de saída diferentes para o mesmo diagrama

O gap encontrado: `contrato.json` promete `out/diagrama.html`; a SKILL promete `docs/diagrams/<slug>/src/<slug>.html`; o DAG usa `docs/diagrams/legoloop-diagram-design/src/2026-11-18_LEGOLOOP_DIAGRAM_DESIGN.html`; o script grava também `src/diagrama.html`.

Onde está: `skills/legoloop-diagram-design/contrato.json:18-19`; `SKILL.md:8-9, 22-23`; `pipeline.dag.json:201-206`; `scripts/gerar_diagrama.py:999-1002`.

Evidência real: leitura dos quatro trechos citados.

Como interfere no resultado final: um consumidor que segue o `contrato.json` procura `out/diagrama.html`, que o processo não gera. O roteador semântico encadeia pelo contrato errado.

Como eliminar, passo a passo:
1. Escolher o caminho canônico (o da SKILL).
2. Atualizar `contrato.json` e o DAG e remover `diagrama.html` do script.
3. Teste: `contrato.json.sai[0].caminho_padrao` == `output.artifact` do e03 (com `${ALVO}` resolvido).

### G08 • MÉDIO • Sem teste para ~12 mil linhas de Python; `tdd_enforced: true`

O gap encontrado: os scripts têm 12.132 linhas somadas. Não há arquivo de teste na pasta `scripts/`. O DAG declara `tdd_enforced: true`.

Onde está: `skills/legoloop-diagram-design/scripts/`; `pipeline.dag.json:27`.

Evidência real: `wc -l scripts/*.py | tail -1` → `12132 total`; `ls scripts | grep -i test` → vazio. `self_check.py` existe, mas não é chamado (G03).

Como interfere no resultado final: uma alteração em `gerar_diagrama.py` (1058 linhas) pode quebrar o layout sem aviso.

Como eliminar, passo a passo:
1. Criar `scripts/test_gerar_diagrama.py` (unittest) com um DAG de exemplo de 3 nós e conferir `<svg`, número de nós e ausência de `—` em rótulo etc.
2. Chamar o teste num nó do DAG ou no `go test` (via `uv run python -m unittest`).
3. Verificar: `uv run python -m unittest discover skills/legoloop-diagram-design/scripts`.

### G09 • BAIXO • `layers_count` do `quadrantes.json` é o número de nós

O gap encontrado: o campo `layers_count` recebe `len(quadrantes_nodes)`, a mesma contagem de `nodes_count`.

Onde está: `skills/legoloop-diagram-design/scripts/gerar_quadrantes.py:160-161`.

Evidência real: `gerar_quadrantes.py:160`: `"nodes_count": len(quadrantes_nodes),` e `:161`: `"layers_count": len(quadrantes_nodes),`.

Como interfere no resultado final: quem lê o número de camadas recebe o número de nós (num DAG com camadas paralelas, o dado fica errado).

Como eliminar, passo a passo:
1. Calcular as camadas pela profundidade de `depends_on` (o `legoloop validate` já imprime as camadas).
2. Teste com DAG de 4 nós e 3 camadas.
3. Verificar: `layers_count == 3`.

### G10 • BAIXO • Triagem, comandos e Studio com marcas de geração automática

O gap encontrado: a triagem lista 6 `slash_command` (`/legoloop-diagram-design-e01`..`e06`); `comandos/` tem 1 arquivo (prefixo duplicado `legoloop-legoloop-`); `exec` não aceita `--etapa`. O `*.studio.json` tem `"id": ""`. Campos `limits`, `rollback_strategy` e `max_duration_sec` não são lidos pelo runner. `memoria_execucao.json` tem `sessoes: {}`.

Onde está: `triagem.json:26-80`; `legoloop-diagram-design.studio.json:2`; `pipeline.dag.json:65-69, 73`; `memoria_execucao.json:1-5`.

Evidência real: `grep -n '"id"' legoloop-diagram-design.studio.json | head -1` → `2:  "id": "",`; `legoloop exec --help` sem `--etapa`; `ls comandos` → 1 arquivo.

Como interfere no resultado final: ruído e falsa expectativa.

Como eliminar, passo a passo:
1. Preencher o `id` no Studio (regenerar com `legoloop validate --regenerar-studio`).
2. Criar ou remover os slash commands.
3. Remover os campos mortos.

## 3. Melhorias e sugestões

### M01 • Subcomando `legoloop diagrama` como porta única

Qual é a melhoria/sugestão: encapsular os 6 scripts em `legoloop diagrama <etapa> --alvo X`, fixando o interpretador, os caminhos e o jail.

Onde deve ser implementada: `internal/cli/diagrama.go`.

Como vai interferir no resultado final: o DAG, a SKILL e a CLI passam a ter um contrato único; elimina G01.

Plano passo a passo:
1. Resolver `uv`/`python` com `exec.LookPath`.
2. Validar `alvo` com `jail.ValidarNomeProcesso`.
3. Repassar o código de saída.

### M02 • Teste de contrato do DAG com os scripts

Qual é a melhoria/sugestão: teste Go que, para cada nó `script`, confere que o `command` resolve (executável e arquivo existem) e que `exec` recebe slug válido.

Onde deve ser implementada: `internal/artefato/diagram_design_test.go`.

Como vai interferir no resultado final: G01 vira falha de CI.

Plano passo a passo:
1. Carregar o DAG.
2. Para `command[0]=="legoloop" && command[1]=="exec"`, chamar `jail.ValidarNomeProcesso(command[2])`.
3. Conferir a existência dos arquivos de script.

### M03 • Gate visual com captura

Qual é a melhoria/sugestão: nó final que renderiza o HTML em 1280 px e 390 px (`export_png.py` já existe) e compara com a referência.

Onde deve ser implementada: novo nó e07 no DAG.

Como vai interferir no resultado final: pega corte de texto e transbordamento que o `word_count` não vê (regras AC-UI-001/002/003 do usuário).

Plano passo a passo:
1. Chamar `export_png.py` em dois tamanhos.
2. Guardar os PNG em `docs/diagrams/<slug>/export/`.
3. Gate: arquivos existem e têm tamanho mínimo; revisão humana por `stop_gate`.

## 4. Hipóteses a verificar

- H1 • Corrigido o G01, o `python3` do PATH do runner abre a Microsoft Store (alias do WindowsApps). Prova: `which python3` mostra `.../WindowsApps/python3`; rodar `python3 --version` com `timeout 10s`.
- H2 • `gerar_diagrama.py` sobrescreve o `composition.tsx` do e04 ou vice-versa. Prova: rodar e03 e e04 num alvo de teste e comparar os `sha256` entre uma e outra ordem.
- H3 • O gate do e03 (`<svg` + 50 palavras) passa com um diagrama quebrado. Prova: alvo com nó de rótulo longo e `verify_geometry.py` manual.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| :--- | :--- | :--- | :--- |
| G01 | CRÍTICO | `legoloop exec <arquivo.py>` nos 6 nós: recusado | `pipeline.dag.json`, `jail.go` |
| G02 | ALTO | Slug, data e nomes fixos; sem entrada do usuário | `pipeline.dag.json`, `contrato.json` |
| G03 | ALTO | Gates fracos; validação geométrica não chamada | `pipeline.dag.json`, `verify_geometry.py` |
| G04 | MÉDIO | `gerar_diagrama.py` refaz e01, e02, e04, e05 | `gerar_diagrama.py` |
| G05 | MÉDIO | Assinaturas fictícias; anticorpos sem uso preventivo | `anticorpos.json` |
| G06 | MÉDIO | Spec genérica; `spec_ref` sem AC; hash zerado | `SPEC_DIAGRAM_DESIGN.md`, `pipeline.dag.json` |
| G07 | MÉDIO | Três contratos de saída para o mesmo diagrama | `contrato.json`, `SKILL.md` |
| G08 | MÉDIO | Sem teste para ~12 mil linhas de Python | `scripts/` |
| G09 | BAIXO | `layers_count` = número de nós | `gerar_quadrantes.py` |
| G10 | BAIXO | Triagem, Studio `id` vazio, campos mortos | `triagem.json`, `*.studio.json` |

Contagem: CRÍTICO 1 • ALTO 2 • MÉDIO 5 • BAIXO 2 • Melhorias 3.
