---
name: legoloop-dag-v5
description: Corrige um DAG v5 já migrado sem quebrar a paridade com o montador. Edita o legado em .legoloop-bak, regera o v5 com migrar-v5, troca o arquivo, regrava os baselines B1 a B3 e prova com validate, fechar e go test. Use quando o usuário pedir para corrigir, alterar ou consertar o pipeline.dag.json de um processo que já tem v5.
consumes: Artifact:ProcessSlug
produces: Artifact:VerifiedDagV5
artifact: out/07_testes.json
gate: file_exists('out/07_testes.json') && has_pattern('out/07_testes.json', '"exit_code":\s*0')
suggested_model: sonnet
load: lazy
execution_modes: [cli, agente]
os_support: [windows, linux, macos]
harness_support: [any]
---

# legoloop-dag-v5 — Correção Verificada de DAG v5 já Migrado

> **Autor:** LegoLoop  
> **Versão:** 1.0.0  
> **Origem:** processo `corrigir-dag-v5`, proposto pelo `learn` em 2026-12-12 (`docs/canonizacao/2026-12-12_PROPOSTA_LEARN.md`).  

---

## 1. Contexto & Contratos de I/O

**Quando usar:** quando um processo que já tem DAG v5 precisa de uma correção no `pipeline.dag.json`: comando de nó, gate, artefato ou dependência.  
**Quando NÃO usar:** para criar processo novo (use `legoloop fabricar`) ou para migrar o primeiro v5 de um legado (use `legoloop migrar-v5` direto).

* **Consumes (Entradas Obrigatórias):**
  - `--slug`: nome do processo, por exemplo `legoloop-canal-redc`
  - `--raiz`: raiz do repositório (padrão: a pasta atual)
* **Produces (Saídas Mecânicas):**
  - `out/01_legado.json`: o legado em `.legoloop-bak` existe e é JSON válido
  - `out/02_regerar.json`: o `migrar-v5` gerou `pipeline.dag.v5.json`
  - `out/03_trocar.json`: o v5 novo ocupa `pipeline.dag.json`
  - `out/04_baselines.json`: os baselines B1 a B3 foram regravados
  - `out/05_validar.json`: `legoloop validate` aprovou o DAG
  - `out/06_fechar.json`: `legoloop fechar <slug> --skip-build` aprovou
  - `out/07_testes.json`: `go test` dos 7 pacotes aprovou
* **Target Files (escopo de escrita permitido):**
  - `processos/<slug>/.legoloop-bak/pipeline.dag.json`, `processos/<slug>/pipeline.dag.json`
  - `internal/migrar/testdata/baseline_b1.txt`, `baseline_b2.txt` e `baseline_b3.txt`
  - a pasta `out/`

### Posição no Macro Processo

Esta peça roda depois de qualquer decisão de mudar um DAG. Ela entrega o DAG corrigido com a paridade provada.

### Procedimento (passos determinísticos)

1. **Editar o legado:** o agente altera `processos/<slug>/.legoloop-bak/pipeline.dag.json`. O script só confere que o arquivo existe e é JSON válido (`checar-legado`).
2. **Regerar o v5:** `regerar` roda `legoloop migrar-v5 <slug> --gravar --regravar` e deixa `pipeline.dag.v5.json` ao lado.
3. **Trocar o arquivo:** `trocar` move `pipeline.dag.v5.json` sobre `pipeline.dag.json`.
4. **Regravar os baselines:** `baselines` roda `GRAVAR_BASELINE=1 go test ./internal/migrar -run Baseline`.
5. **Validar:** `validar` roda `legoloop validate processos/<slug>/pipeline.dag.json`.
6. **Fechar:** `fechar` roda `legoloop fechar <slug> --skip-build --json`.
7. **Testar:** `testar` roda `go test` em migrar, golden, runner, fechar, espinha, dag e route2dag.

Mapa dos nós do DAG (`processos/legoloop-dag-v5/pipeline.dag.json`):

- `n01_e01_checar_legado` roda `checar-legado` e grava `out/01_legado.json`.
- `n02_e02_regerar_v5` roda `regerar` e grava `out/02_regerar.json`.
- `n03_e03_trocar_arquivo` roda `trocar` e grava `out/03_trocar.json`.
- `n04_e04_regravar_baselines` roda `baselines` e grava `out/04_baselines.json`.
- `n05_e05_validar_dag` roda `validar` e grava `out/05_validar.json`.
- `n06_e06_fechar_processo` roda `fechar` e grava `out/06_fechar.json`.
- `n07_e07_testar_pacotes` roda `testar` e grava `out/07_testes.json`.

Por que a ordem importa: `TestParidadeV5` exige `Ler(v5) == Parse(legado)` e `TestOndaUmV5` exige que o v5 gravado seja idêntico ao do montador. Editar só o `pipeline.dag.json` quebra os dois.

---

## 2. Invariantes & Regras Negativas (Negative Guardrails)

> [!CAUTION]
> **REGRAS NEGATIVAS INVIOLÁVEIS (Zero Stubs):**
> 1. **NEVER** edite só o `pipeline.dag.json` de um processo migrado. Edite o legado em `.legoloop-bak` e regere o v5.
> 2. **NEVER** regrave os baselines B1 a B3 sem uma mudança de DAG intencional e conhecida.
> 3. **NEVER** pule o `fechar`: ele roda a espínha, que reprova nós que gravam o mesmo artefato.
> 4. **NEVER** declare o DAG corrigido sem `exit_code` 0 em `out/07_testes.json`.
> 5. **NEVER** use `edit_file` com texto que tenha `&`: ele decodifica e não casa. Troque o campo vizinho ou use `write_file`.

---

## 3. Comandos de Verificação & Testes de Terminal

- `python -I skills/legoloop-dag-v5/scripts/dag_v5.py --help` (esperado `exit code 0`)
- `python -I skills/legoloop-dag-v5/scripts/dag_v5.py --saida out/01_legado.json checar-legado --slug <slug>` (esperado `exit code 0`)
- `... dag_v5.py --saida out/02_regerar.json regerar --slug <slug>` (esperado `exit code 0`)
- `... dag_v5.py --saida out/03_trocar.json trocar --slug <slug>` (esperado `exit code 0`)
- `... dag_v5.py --saida out/04_baselines.json baselines --slug <slug>` (esperado `exit code 0`)
- `... dag_v5.py --saida out/05_validar.json validar --slug <slug>` (esperado `exit code 0`)
- `... dag_v5.py --saida out/06_fechar.json fechar --slug <slug>` (esperado `exit code 0`)
- `... dag_v5.py --saida out/07_testes.json testar --slug <slug>` (esperado `exit code 0`)
- `legoloop validate "$DAG_DO_PROCESSO"` (esperado `exit code 0`)

---

## 4. Stop-Gates

- **Etapa 1 sem legado válido:** pare. Sem `.legoloop-bak/pipeline.dag.json`, o processo não foi migrado: use `migrar-v5` primeiro.
- **Critério de parada:** qualquer gate com `exit_code` diferente de 0 interrompe o Processo. Corrija a causa e rode o nó de novo.
