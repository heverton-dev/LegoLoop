# Análise • processo `legoloop-conexao-artes`

Data: 2026-12-08 • Modo: somente leitura (única escrita: este relatório).

## 0. Escopo, método e limites

Lido:
- `processos/legoloop-conexao-artes/`: `pipeline.dag.json` (9 nós), `triagem.json`, `ANTICORPOS.md` (21 KB), `anticorpos.json`, `memoria_execucao.json` (171 KB), `2026-12-08_ANALISE_gaps-anatomia-gemeo.md`, `CADERNO_REFATORACAO.md`. Não há `.processo.json`.
- `skills/legoloop-conexao-artes/`: `SKILL.md`, `AGENTS.md`, `comandos/`, `modelos/`, `referencias/`, `assets/vendor/package.json`, 28 scripts Python (10.461 linhas nos `2026-12-0*.py`). Li por inteiro os trechos de `2026-12-05_comum.py` (memória, paradas), `2026-12-05_produzir-campanha.py` (auditoria, linhas 770-860), `2026-12-06_anatomia-arte.py` (carga de módulos, ângulo), `2026-12-07_extrator_nano.py`, `2026-12-07_gemeo_estrutural.py` (tabelas fixas), `2026-12-04_auditar-psd.py` (cabeçalho e gates). Não li linha a linha as 10 mil linhas: o relatório declara o que verificou.
- Motor: `internal/runner/runner.go`, `isolated.go`, `retry.go`, `internal/orchestrix/backends.go`, `internal/dag/provenance.go`.

Comandos executados (leitura):
- `bin/legoloop.exe validate processos/legoloop-conexao-artes/pipeline.dag.json` → `✓ legoloop-conexao-artes v2.0.0 — 9 nós válidos, sem ciclos`.
- `bin/legoloop.exe run processos/legoloop-conexao-artes/pipeline.dag.json --non-interactive` (sem `--var`) → `erro: runner: nó "n00_entrevista": a variável ${DATA} não tem valor (use --var DATA=...)`. O motor recusou antes de rodar nó. Esse comando também regravou `.gemini/flight_record.json` (efeito colateral declarado; ver `analise_legoloop-studio-apps.md`).
- `python -c ast.parse` em 28 scripts → `sintaxe ok 28`.
- `git status`/`git show HEAD:...`: contagem de linhas HEAD vs cópia de trabalho (ver G02).
- `ls pyproject.toml requirements*.txt uv.lock` → ausentes. `python -c find_spec` (Python global 3.14) → `cv2, rembg, rapidocr_onnxruntime, numpy, PIL, openpyxl, playwright` todos presentes.
- `uv run --offline --no-project --with pillow --with numpy python -c "import cv2"` → falhou por rede desligada (cache vazio): inconclusivo; fica como hipótese H1.
- NÃO rodei `pytest`: os testes gravam na memória real do processo (G09).

Não verificado: execução ponta a ponta (exige PhotoCraft CLI, biblioteca em `F:\`, aprovação humana).

## 1. Como o processo funciona hoje (resumo)

Nove nós: `n00_entrevista` (`stop_gate`), `n01_briefing`, `n02_selecao_ativos`, `n03a_anatomia_arte`, `n03_conceito`, `n04_arte_final`, `n05_refinamento`, `n06_exportacao_entrega`, `n07_retrospectiva_processo`. Do `n01` ao `n07` são `script`: `uv run --with pillow --with openpyxl python skills/.../<script>.py ${PROJETO}`. Todos `execution.mode: isolated`. Gates: `exit_code == 0` (script) e `prompt(...)` (n00).

Na prática o fluxo é conduzido pelo agente: a SKILL manda ler a memória, rodar cada script e parar nas paradas P1-P7. A memória por projeto fica em `<projeto>/AAAA-MM-DD_memoria-execucao.json` e é espelhada em `processos/legoloop-conexao-artes/memoria_execucao.json` (`comum.py:471-486`). A memória global tem 401 sessões gravadas pelos scripts (`comum.py:471-486`); não há registro de execução pelo motor nela.

Os dois documentos prévios (gaps do Gêmeo e caderno de refatoração) tratam de qualidade da arte. Este relatório não os repete: verifiquei no código G01, G02 (tipografia), G08 e G14 do primeiro (itens confirmados na seção 2, G07) e acrescento defeitos de contrato, motor, testes e governança que eles não cobrem.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O DAG não executa pelo motor: `${DATA}` sem valor, `n00` sem arquivo e paradas humanas inexistentes

O gap encontrado:
- O DAG exige `--var DATA=...` (usado em `context_out` de `n00`, `n06`, `n07`) e `--var PROJETO=...`. Nem a SKILL nem o DAG documentam isso.
- O `n00` é `stop_gate` isolado e declara `output.artifact: 00-briefing/inputs-entrevista.json`. Ninguém grava esse arquivo no worktree do nó. Depois da aprovação humana, `promoteArtifact` falha com "artefato declarado ... não foi gerado no ambiente isolado".
- Os nós `n01`, `n02`, `n03a`, `n03`, `n05`, `n06` trazem `"stop_gate": true` num nó `type: script`. O motor não lê esse campo (zero ocorrências de `stop_gate` como campo de `dag.Node`; só o tipo `stop_gate` pausa). As paradas P2-P7 existem só no texto.

Onde está: `pipeline.dag.json` nós `n00`, `n01`, `n02`, `n03a`, `n03`, `n05`, `n06`; `internal/runner/runner.go:116` (expansão estrita `${...}` em `artefatos_vars.go`), `runner.go` (`postExecAndPromote` → `isolated.go:298`); `/00-briefing` ausente na raiz (`ls 00-briefing` → "No such file").

Evidência real: saída do `run` na seção 0 (`${DATA} não tem valor`). `grep -rn 'stop_gate"' internal --include=*.go` não acha campo em `internal/dag`. `ls 00-briefing` → erro.

Como interfere no resultado final: o processo não parte; se partisse, `n00` falharia após a aprovação e os pontos de parada P2-P7 seriam ignorados (os scripts rodariam em sequência sem humano). A regra "nunca pule um gate humano" (`AGENTS.md`) fica sem enforcement.

Como eliminar, passo a passo:
1. Transformar cada parada P2-P7 em nó `type: stop_gate` próprio depois do script correspondente (ex.: `n01a_p2_briefing`), com `prompt('Aprova P2 · Briefing?')`.
2. No `n00`, gravar o `inputs-entrevista.json` por um script (`novo-projeto.sh` + entrevista) e fazer o `stop_gate` só confirmar; remover `output.artifact` do stop_gate ou apontar para arquivo que exista.
3. Documentar `--var DATA` e `--var PROJETO` na SKILL e declarar no DAG (bloco `requisitos`).
4. Verificar: `bin/legoloop.exe run processos/legoloop-conexao-artes/pipeline.dag.json --var DATA=2026-12-08 --var PROJETO=<tmp> --non-interactive` deve parar na primeira parada, não por erro de motor. Teste de DAG com `ValidateProvenance` e `expandirArtefatos`.

### G02 • CRÍTICO • Nós `isolated` rodam a versão commitada (HEAD), sem o Gêmeo, e sem 4 módulos que os scripts carregam

O gap encontrado: o motor cria `git worktree add --detach <tmp> HEAD` para cada nó isolado. Só o que está commitado entra. Hoje há 5 scripts modificados e 4 módulos novos não rastreados.

Onde está: `internal/runner/isolated.go:46,81`; `skills/legoloop-conexao-artes/scripts/2026-12-06_anatomia-arte.py:32-45` (`NANO = _carregar_extrator_nano()` carrega `2026-12-07_extrator_nano.py` sem `try`), `2026-12-05_gerar-previa-conceito.py:805,1295` (carrega `2026-12-07_gemeo_estrutural.py`), `2026-12-07_gemeo_estrutural.py:33-37`.

Evidência real: `git status --short` → ` M` em `2026-12-05_comum.py`, `2026-12-05_gerar-folha-ativos.py`, `2026-12-05_gerar-previa-conceito.py`, `2026-12-06_anatomia-arte.py`, `2026-12-05_absorver-conceito-psd.py`, `test_conexao_artes_v3.py`, e `??` em `2026-12-07_ativo_3d_flow.py`, `2026-12-07_extrator_nano.py`, `2026-12-07_gemeo_estrutural.py`, `2026-12-07_motor_3d_pbr.py`. `git show HEAD:.../2026-12-06_anatomia-arte.py | wc -l` → 1060 (cópia de trabalho: 1256); `gerar-previa-conceito.py` → HEAD 1019, trabalho 1367; `git show HEAD:... | grep -c 'extrator_nano\|gemeo_estrutural'` → 0 nos três.

Como interfere no resultado final: o `n03a`/`n03` do DAG rodam o código antigo (sem DNA nano nem Gêmeo). A arte entregue por `legoloop exec` difere da arte validada à mão. Se o worktree misturar versões, falha de `FileNotFoundError` na carga.

Como eliminar, passo a passo:
1. Commitar os scripts e módulos (só com autorização do operador) ou mudar os nós para `execution.mode: inline`.
2. Teste de contrato: todo arquivo carregado por `importlib` em `scripts/` está rastreado (`git ls-files`).
3. Verificar: `git status --short skills/legoloop-conexao-artes` sem ` M`/`??` antes de rodar o DAG.

### G03 • ALTO • Artefatos declarados são caminhos relativos, mas os scripts gravam em `${PROJETO}`; o motor grava o stdout no lugar

O gap encontrado: `output.artifact` (ex.: `00-briefing/briefing.json`, `04-entrega/apresentacao-diretoria.pdf`) é relativo ao cwd do nó. Os scripts gravam em `${PROJETO}/...`. Quando o arquivo não existe no cwd, `runScript` grava o stdout do script com esse nome e o runner o promove à raiz do repositório.

Onde está: `pipeline.dag.json` (artefatos de `n01` a `n07`); `internal/orchestrix/backends.go:261`; `skills/.../2026-12-05_produzir-campanha.py:810,856` (grava em `proj / "03-producao" / ...` e imprime JSON).

Evidência real: leitura do código; `produzir-campanha.py` termina com `print(json.dumps({"ok": True, ...}))`. Para o `n06` o stdout seria gravado como `04-entrega/apresentacao-diretoria.pdf` (texto, não PDF).

Como interfere no resultado final: aparece `04-entrega/apresentacao-diretoria.pdf` falso e `00-briefing/briefing.json` com log na raiz do repositório; o gate `exit_code == 0` passa; o PDF real fica só em `${PROJETO}/04-entrega/`.

Como eliminar, passo a passo:
1. Passar `${PROJETO}` como cwd lógico: declarar os artefatos como `${PROJETO}/00-briefing/briefing.json` (a expansão estrita já existe) ou fazer o nó rodar com `inline` e `--dest`.
2. Em `backends.go:261`, recusar stdout como artefato quando a extensão não é `.json`/`.md`/`.txt`.
3. Teste: n06 com executor falso exige que o PDF exista e comece por `%PDF`.

### G04 • ALTO • O nó `n04` diz "G01-G22", mas o script não roda os gates; aprova mesmo reprovado

O gap encontrado: `n04_arte_final` (e a SKILL) prometem auditoria G01-G22. `2026-12-05_produzir-campanha.py` calcula `aprovado = rc == 0 and len(prevs) == 3 and len(intrusos) == 0` por peça e sai com 0 no fim, mesmo com `aprovado: false` no consolidado. Os gates reais (`G01`-`G15` e `G22`) estão em `2026-12-04_auditar-psd.py` e só são chamados pelos lotes antigos (`2026-12-04_lote-combos.sh`, `lote-formatos.sh`). Não achei `G16`-`G21` em scripts nem em `referencias/*.json`.

Onde está: `pipeline.dag.json` nó `n04` (`name`); `2026-12-05_produzir-campanha.py:793-856`; `2026-12-04_auditar-psd.py` (`chk('G01'`…`chk('G15'`, `chk('G22'`).

Evidência real: `grep -rn 'auditar-psd' skills processos -l` → só `2026-12-04_auditar-psd.py`, `2026-12-04_lote-combos.sh`, `2026-12-04_lote-formatos.sh`; `grep -o "chk('G[0-9]*'" 2026-12-04_auditar-psd.py` → 16 ids (G01-G15, G22); `produzir-campanha.py:856` `return 0`.

Como interfere no resultado final: a campanha segue para refinamento e entrega sem contraste mínimo 8:1, camadas obrigatórias, viúvas, margens. O PDF executivo pode registrar "aprovado" sem prova.

Como eliminar, passo a passo:
1. Em `produzir-campanha.py`, chamar `auditar-psd.py` para cada PSD e gravar o relatório por peça; `aprovado` só se exit 0.
2. Sair com 1 quando `consolidado["aprovado"]` for falso.
3. Gate do DAG: `exit_code == 0 && has_pattern('03-producao/auditoria-campanha.json','"aprovado":\s*true')`.
4. Implementar ou retirar G16-G21 do texto. Teste: peça com contraste 3:1 reprova o `n04`.

### G05 • ALTO • Dependências Python não declaradas; o comando do DAG não instala OpenCV, rembg, OCR nem Playwright

O gap encontrado: não existe `pyproject.toml`, `requirements*.txt` nem `uv.lock`. O `n03a` roda `uv run --with pillow --with numpy`. Mas `2026-12-07_extrator_nano.py:18` e `2026-12-07_ativo_3d_flow.py:20` fazem `import cv2` no topo, e o `anatomia-arte.py` os carrega na linha 33/42 sem `try`. `rembg`, `rapidocr_onnxruntime` e `playwright` (`motor_3d_pbr.py:431`) também faltam. No Python global da máquina todos existem, por isso o fluxo manual funciona.

Onde está: `pipeline.dag.json` (`command` dos nós `n03a`, `n03`); `2026-12-07_extrator_nano.py:18`; `2026-12-06_anatomia-arte.py:33,42,85`.

Evidência real: `find_spec` no Python global → todos `True`; `ls pyproject.toml requirements*.txt uv.lock` → ausentes; o teste de `uv` offline não achou cache (inconclusivo, H1).

Como interfere no resultado final: sob `uv run` isolado, `n03a` provavelmente cai com `ModuleNotFoundError: cv2`. O Gêmeo só roda na máquina do autor. Não há versão travada (reprodutibilidade).

Como eliminar, passo a passo:
1. Criar `skills/legoloop-conexao-artes/requirements.txt` (ou `pyproject.toml`) com versões fixas de pillow, numpy, openpyxl, opencv-python-headless, rembg, rapidocr-onnxruntime, playwright.
2. Trocar os `--with` do DAG por `uv run --project skills/legoloop-conexao-artes` ou `--with-requirements`.
3. Pré-voo `n00` que confere `find_spec` de cada módulo e o `photocraft-cli`.
4. Verificar: `uv run --project skills/legoloop-conexao-artes python -c "import cv2, rembg, rapidocr_onnxruntime"`.

### G06 • ALTO • Tudo depende de caminhos `F:\` fixos e do PhotoCraft instalado

O gap encontrado: 10 ocorrências de `F:\` em scripts, entre elas `RAIZ_BIB_DEFAULT`, `CATALOGO_PROD_DEFAULT` e as fontes (`comum.py:23,24,296`), e a logo oficial (`produzir-campanha.py:645`, `gerar-previa-conceito.py:819,820`, `gemeo_estrutural.py:596`). `CONEXAO_FONTES` e `CONEXAO_BIBLIOTECA_DESIGN` permitem trocar só parte; a logo é fixa.

Onde está: os arquivos citados.

Evidência real: `grep -n 'F:' scripts/2026-12-0*.py` (10 linhas); `SKILL.md` tabela "Ambiente e Inventário".

Como interfere no resultado final: sem o disco `F:` o processo cai no meio (logo ausente), ou usa fallback silencioso; o Studio/Chat em outra máquina não roda.

Como eliminar, passo a passo:
1. Criar `CONEXAO_LOGO_DIR` e ler a logo por variável, com erro claro se faltar.
2. Centralizar todos os caminhos em `comum.py` (uma função `caminhos()`), sem literais nos outros scripts.
3. Verificar: `grep -rn 'F:\\' skills/legoloop-conexao-artes/scripts` só em `comum.py` (padrão).

### G07 • ALTO • Itens do documento do Gêmeo confirmados no código (verificação independente)

O gap encontrado: confirmei estes pontos do `2026-12-08_ANALISE_gaps-anatomia-gemeo.md`, sem copiá-los:
- Tabelas fixas: `2026-12-07_gemeo_estrutural.py:60-` (`_elementos_capa` com `rect_ref_pct` e ângulos digitados) e `ROTA_PARA_REF_PADRAO` (`:137`, arquivos `capa-ref-01-13552993.jpg`, `promo-ref-04-14071000.jpg`, `promo-ref-03-14071643.jpg`).
- Tipografia medida sem consumidor: `tipografia_nano` nasce em `extrator_nano.py:329,360` e nenhum outro script a lê.
- Ângulo truncado: `anatomia-arte.py:284` (`round(ang * 0.35, 1)` limitado a ±18°) e `:287` (`return -6.0 if idx % 2 == 0 else 7.0`).
- Precedência: `extrator_nano.py:239` `elif 0.72 <= aspecto <= 1.38 and cx_pct < 0.25 or cx_pct > 0.75:` (todo `cx_pct > 0.75` vira `adorno_3d`).

Novo (não está no documento): o código de produção testa o ambiente de teste. `gerar-previa-conceito.py:810` faz `em_pytest = "pytest" in sys.modules` e passa `indexar_fts5=not em_pytest`. O caminho de indexação FTS5 nunca roda nos testes.

Onde está: os arquivos e linhas citados.

Evidência real: `sed -n` dos trechos acima; `grep -rn 'tipografia_nano\|font_weight_est\|leading_ratio\|tracking_est' scripts` → só `extrator_nano.py`.

Como interfere no resultado final: referência nova vira layout de uma das três referências fixas; correções de OCR/rembg não mudam a arte; a indexação FTS5 pode quebrar sem teste.

Como eliminar, passo a passo:
1. Seguir a ordem G01+G02 do documento prévio (cena única `cena-gemeo/v1` a partir da medição).
2. Corrigir a precedência com parênteses e criar teste de caso `cx_pct=0.8`, `aspecto=2`.
3. Trocar `"pytest" in sys.modules` por parâmetro `indexar_fts5` vindo do chamador; testar os dois caminhos.
4. Verificar: `uv run --project ... pytest skills/legoloop-conexao-artes/scripts -k fts5` (com memória isolada, G09).

### G08 • ALTO • `max_attempts: 1` ignorado: o motor repete nós caros e com efeito em disco

O gap encontrado: todos os nós declaram `max_attempts: 1`. O motor repete até 2 vezes. O `n04` (900 s) e o `n03` (600 s, 3 rotas no PhotoCraft) rodam duas vezes em caso de falha.

Onde está: `internal/runner/retry.go:11,19,27`; `pipeline.dag.json` (`limits`).

Evidência real: `grep -rn "MaxAttempts|max_attempts" internal --include=*.go` (sem testes) → zero linhas.

Como interfere no resultado final: dobra o tempo de falha e sobrescreve PSDs de uma tentativa parcial.

Como eliminar, passo a passo:
1. `retry.go` ler `n.Limits.MaxAttempts`.
2. Teste com executor falso.
3. Scripts já são idempotentes por peça? Conferir antes de permitir retry (H4).

### G09 • MÉDIO • Memória global de 171 KB poluída por testes; escrita não atômica; espelho perdido em worktree

O gap encontrado:
- `memoria_execucao.json` tem 401 sessões, 394 com `pytest-of` no caminho (`grep -c pytest-of` → 394). `atualizar_memoria` escreve o espelho global sem guarda de teste e `test_conexao_artes_v3.py` não isola `repo_root()`.
- A escrita é `proc_mem.write_text(...)` direta (`comum.py:486`): falha no meio deixa JSON truncado de 171 KB.
- `repo_root()` é `Path(__file__).resolve().parents[3]` (`comum.py:273-274`). Em nó isolado o script vive no worktree, então o espelho é gravado no worktree e some.
- A primeira sessão ainda usa o nome antigo (`status: aguardando_h1`), contra a taxonomia P1-P7.

Onde está: `skills/.../2026-12-05_comum.py:471-486,273`; `processos/legoloop-conexao-artes/memoria_execucao.json`; `test_conexao_artes_v3.py`.

Evidência real: `grep -c pytest-of memoria_execucao.json` → 394; `python -c` contou `dict 401`; `git diff --stat -- memoria_execucao.json` → 886 inserções, 228 remoções.

Como interfere no resultado final: a retomada pelo espelho global lista projetos fantasmas; o arquivo versionado muda a cada teste.

Como eliminar, passo a passo:
1. Respeitar `LEGOLOOP_MEMORIA_DIR` (ou `monkeypatch` de `repo_root`) nos testes; recusar espelho quando `proj` está em pasta temporária.
2. Gravar por `.tmp` + `os.replace`.
3. Limpar as 394 entradas (com autorização) e guardar só projetos reais.
4. Teste: rodar a suíte e conferir `git diff --stat -- processos/legoloop-conexao-artes/memoria_execucao.json` vazio.

### G10 • MÉDIO • Banco de anticorpos inconsistente: contagens divergem e há regras vazias

O gap encontrado: `ANTICORPOS.md` declara `total_anticorpos: 41`, `globais: 2`, `dominio: 39`. `anticorpos.json` tem `globais` 2 e `dominio` 40. 9 entradas de domínio têm `pacote` ou `antidoto` vazio; o frontmatter do `.md` lista 11 regras com `pacote: ""` e `antidoto: ""`. Existe um terceiro banco (`referencias/2026-12-04_anticorpos.jsonl`, 76 linhas, esquema `AC-001...`) que a SKILL manda consultar, sem ligação com os dois.

Onde está: `processos/legoloop-conexao-artes/ANTICORPOS.md:4-6` e frontmatter; `anticorpos.json`; `skills/.../referencias/2026-12-04_anticorpos.jsonl`.

Evidência real: `grep -c 'pacote: ""' ANTICORPOS.md` → 11; `python -c` sobre o JSON → `2 40` e `9`; `wc -l *.jsonl` → 76.

Como interfere no resultado final: o motor injeta regras vazias e conta errado; o agente lê três fontes com conteúdos diferentes.

Como eliminar, passo a passo:
1. Remover/corrigir as 9 entradas vazias (`legoloop anticorpos registrar`).
2. Regenerar o `.md` a partir do JSON (contagens automáticas).
3. Migrar o `.jsonl` para `anticorpos.json` ou apontar a SKILL para uma só fonte.
4. Teste: `total_anticorpos` == `len(globais)+len(dominio)` e nenhum campo vazio.

### G11 • MÉDIO • Sem teste Go do DAG; suíte Python fora do CI; `tdd_enforced: false`

O gap encontrado: nenhum teste Go carrega este DAG (`grep -rl legoloop-conexao-artes --include=*_test.go internal` → zero). `test_conexao_artes_v3.py` (32 testes) só roda manualmente. O DAG declara `tdd_enforced: false`. Os `.pyc` de `scripts/__pycache__` estão versionados e aparecem como modificados.

Onde está: `pipeline.dag.json` (`execution_strategy.tdd_enforced`); `skills/.../scripts/test_conexao_artes_v3.py`; `git status` (`__pycache__/*.pyc`).

Evidência real: os dois `grep`/`git status` acima; `grep -c 'def test_' test_conexao_artes_v3.py` → 32.

Como interfere no resultado final: G01 passou sem alarme; regressões do Gêmeo dependem de memória humana.

Como eliminar, passo a passo:
1. Teste Go de DAG: `ValidateProvenance`, variáveis, `stop_gate` por parada.
2. Teste Go que chama `uv run pytest` da skill (com `-m` leve).
3. Adicionar `__pycache__/` ao `.gitignore` e remover os `.pyc` do índice (autorização do operador).

### G12 • BAIXO • Triagem com 1 slash command para 9 etapas; comando com prefixo duplicado; nomes de data

O gap encontrado: `triagem.json` tem `slash_command` só em 1 ponto (`/legoloop-conexao-artes`, linha 37); `comandos/` só tem `legoloop-legoloop-conexao-artes.md`. O comando manda `legoloop exec legoloop-conexao-artes` sem variáveis (G01). Esta SKILL e `AGENTS.md` pedem leitura de `memoria_execucao.json`, mas o texto do comando não.

Onde está: `triagem.json:37`; `skills/.../comandos/`.

Evidência real: `grep -c slash_command triagem.json` → 1; `cat comandos/*.md`.

Como interfere no resultado final: o roteamento por etapa cai sempre no comando geral, que falha.

Como eliminar, passo a passo:
1. Reescrever o comando para chamar o fluxo conduzido (`novo-projeto.sh` + paradas).
2. Acrescentar slashes por parada (P1-P7) ou remover os campos mortos.
3. Renomear o arquivo.

## 3. Melhorias e sugestões

### M01 • Fidelidade do Gêmeo como gate (G23)
Qual é a melhoria: medir IoU, erro de centro, ΔE e SSIM entre referência e render, como no documento prévio, mas ligado ao DAG.
Onde: novo nó `n03b_fidelidade` entre `n03a` e `n03` + script `2026-12-08_fidelidade-gemeo.py`.
Como vai interferir: a P4 passa a ter nota objetiva.
Plano: 1. Definir métricas e limiares. 2. Gate `has_pattern`. 3. Teste com fixtures de `referencias/fixtures_black_friday`.

### M02 • Recibo único da campanha
Qual é a melhoria: `RECIBO_CAMPANHA.json` com SHA-256 de PSDs, PNG/JPG, PDF e versões geradas.
Onde: `2026-12-05_empacotar-entrega.py`.
Como vai interferir: prova do que foi entregue; base para o `studio-apps`.
Plano: 1. Hash no empacotador. 2. Gate no `n06`. 3. Teste.

### M03 • Pré-voo de ambiente no `n00`
Qual é a melhoria: conferir módulos Python, `photocraft-cli`, fontes, biblioteca e disco `F:` antes da entrevista.
Onde: script `2026-12-08_prevoo.py` chamado pelo `n00`.
Como vai interferir: falha cedo, com mensagem de como instalar.
Plano: 1. Lista de requisitos. 2. Saída JSON. 3. Gate.

### M04 • Conversão para `legoloop-studio-apps` (R-02 do caderno)
Qual é a melhoria: exportar contratos de entrada/saída em `schemas/` (briefing, seleção, rota, auditoria).
Onde: `schemas/conexao-artes/*.json` + `output.schema` nos nós.
Como vai interferir: fecha os contratos que o caderno pede.
Plano: 1. Schemas a partir dos JSON reais. 2. `output.schema`. 3. Teste de round-trip.

## 4. Hipóteses a verificar

- H1: o `n03a` cai por `ModuleNotFoundError: cv2` sob `uv run --with pillow --with numpy`. Provar: com rede, `uv run --no-project --with pillow --with numpy python -c "import cv2"`.
- H2: o worktree do `n03a` carrega a versão HEAD. Provar: `git worktree add --detach %TEMP%\x HEAD` e `grep -c extrator_nano` nos scripts (remover o worktree depois).
- H3: o PDF do `n06` vira texto no motor. Provar: teste com executor falso (G03).
- H4: reexecutar `n04` sobrescreve PSDs parciais. Provar: rodar o script duas vezes numa cópia de projeto em `%TEMP%`.
- H5: G16-G21 existem só em documentos. Provar: `grep -rn 'G16\|G17\|G18\|G19\|G20\|G21' skills processos docs`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | DAG não executa; stop_gate morto | pipeline.dag.json n00..n06, runner.go:116 |
| G02 | CRÍTICO | Nós isolados rodam HEAD sem Gêmeo | isolated.go:46,81; anatomia-arte.py:33 |
| G03 | ALTO | Artefato relativo vs `${PROJETO}`; stdout vira arquivo | backends.go:261 |
| G04 | ALTO | n04 não roda G01-G22; sai 0 reprovado | produzir-campanha.py:856 |
| G05 | ALTO | Dependências Python não declaradas | extrator_nano.py:18 |
| G06 | ALTO | Caminhos `F:\` fixos | comum.py:23,24,296 |
| G07 | ALTO | Gêmeo: itens confirmados; teste-aware | gemeo_estrutural.py:60,137; previa:810 |
| G08 | ALTO | `max_attempts` ignorado | retry.go:11 |
| G09 | MÉDIO | Memória poluída; escrita não atômica | comum.py:471-486 |
| G10 | MÉDIO | Anticorpos inconsistentes | ANTICORPOS.md, anticorpos.json |
| G11 | MÉDIO | Sem teste Go; Python fora do CI | test_conexao_artes_v3.py |
| G12 | BAIXO | Triagem/comando | triagem.json:37 |

Contagem: CRÍTICO 2 • ALTO 6 • MÉDIO 3 • BAIXO 1 • Melhorias 4.
