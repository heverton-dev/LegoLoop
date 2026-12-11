---
name: legoloop-github-publisher
description: Publica um projeto no GitHub sem vazar segredo, histórico sensível nem arquivo de agente. Classifica, isola sem apagar, audita, valida em sala limpa, pede aprovação humana presa a um hash e só então envia. Use quando o usuário pedir para publicar, subir ou abrir o código no GitHub.
consumes: Artifact:LocalProjectDir
produces: Artifact:VerifiedGithubPush
artifact: out/06_publicacao.json
gate: file_exists('out/06_publicacao.json') && has_pattern('out/06_publicacao.json', '"exit_code":\s*0')
suggested_model: sonnet
load: lazy
execution_modes: [cli, agente, estudio]
os_support: [windows, linux, macos]
harness_support: [any]
---

# legoloop-github-publisher — Publicação Limpa e Verificada no GitHub

> **Autor:** LegoLoop  
> **Versão:** 1.0.0  
> **Origem:** skill `clean-github-publisher`, adaptada ao contrato de Processo do LegoLoop.  

---

## 1. Contexto & Contratos de I/O

**Quando usar:** quando o usuário quiser publicar um projeto local num repositório GitHub, novo ou existente, com garantia de que nenhum segredo, caminho local ou arquivo de agente sobe junto.  
**Quando NÃO usar:** para escrever código do projeto, resolver conflito de merge ou publicar sem auditoria.

* **Consumes (Entradas Obrigatórias):**
  - `--repo-dir`: pasta do projeto a publicar (padrão: a pasta atual)
  - `--remote` e `--branch`: destino do envio (padrão `origin` e `main`)
* **Produces (Saídas Mecânicas):**
  - `out/01_classificacao.json`: arquivos essenciais, a sanitizar e locais
  - `out/02_isolamento.json`: o que o isolamento tirou do índice do Git
  - `out/03_auditoria.json`: veredito da auditoria e `manifest_sha256`
  - `out/04_sala_limpa.json`: veredito da validação na cópia limpa
  - `out/06_publicacao.json`: commit, envio e hash conferido
* **Target Files (escopo de escrita permitido):**
  - `.gitignore`, `.env.example`, o índice do Git e a pasta `out/`
  - Nenhum arquivo do projeto é apagado do disco.

### Posição no Macro Processo

Esta peça fecha qualquer Processo que entregue código. Ela consome a pasta do projeto pronta e entrega o código no GitHub.

### Procedimento (passos determinísticos)

1. **Classificação:** o script separa os arquivos em essenciais, a sanitizar (`.env`) e locais (pastas de agente, logs, chaves). Nada muda.
2. **Isolamento não destrutivo:** o script acrescenta o grupo de regras estrito ao `.gitignore`, roda `git rm --cached` nos itens locais e gera o `.env.example`.
3. **Auditoria (até 3 ciclos):** o script procura artefatos proibidos, segredos, caminhos locais, referências fantasma e vazamento no histórico. Ele calcula o `manifest_sha256`.
   - Se o histórico vazou segredo, pare. Peça a rotação das credenciais e proponha o `snapshot` (histórico novo, só com arquivos limpos).
4. **Sala limpa:** o script copia só os arquivos publicáveis para uma pasta temporária e roda `go vet`, `py_compile`, validação de JSON e, se pedido, `npm run build`.
5. **Aprovação humana presa ao hash:** o agente mostra o `manifest_sha256` e a lista de arquivos. O humano aprova ou recusa.
6. **Publicação verificada:** o script confere o hash aprovado contra o disco, faz o commit e, com `--push`, envia ao remoto.

---

## 2. Invariantes & Regras Negativas (Negative Guardrails)

> [!CAUTION]
> **REGRAS NEGATIVAS INVIOLÁVEIS (Zero Stubs):**
> 1. **NEVER** apague arquivo do disco. O isolamento usa só `git rm --cached` e `.gitignore`.
> 2. **NEVER** envie ao remoto sem o hash aprovado pelo humano e conferido por `verify-hash`.
> 3. **NEVER** rode mais de 3 ciclos de remediação. No quarto, pare e peça decisão humana.
> 4. **NEVER** publique histórico que contenha segredo. Use rotação de credenciais ou o `snapshot`.
> 5. **NEVER** use `--force`, `--no-verify` ou reescrita de histórico no remoto sem pedido explícito.
> 6. **NEVER** imprima o valor de um segredo achado. O relatório traz só arquivo, linha e regra.

---

## 3. Comandos de Verificação & Testes de Terminal

- `uv run python -I skills/legoloop-github-publisher/scripts/clean_publish_gate.py --help` (esperado `exit code 0`)
- `... clean_publish_gate.py --saida out/01_classificacao.json classificar --repo-dir <pasta>` (esperado `exit code 0`)
- `... clean_publish_gate.py --saida out/02_isolamento.json isolar --repo-dir <pasta> --aplicar` (esperado `exit code 0`)
- `... clean_publish_gate.py --saida out/03_auditoria.json audit --repo-dir <pasta>` (esperado `exit code 0` com status `PASS`)
- `... clean_publish_gate.py --saida out/04_sala_limpa.json clean-room --repo-dir <pasta>` (esperado `exit code 0`)
- `... clean_publish_gate.py --saida out/06_publicacao.json publicar --repo-dir <pasta> --expected-hash <sha256> --push` (esperado `exit code 0`)
- `legoloop validate "$DAG_DO_PROCESSO"` (esperado `exit code 0`)

As referências ficam em `references/exclusion-patterns.md`, `references/gitignore-templates.md` e `references/harness-setup.md`.

---

## 4. Stop-Gates

- **Aprovação humana do hash** antes de qualquer commit ou envio (nó `e05_aprovar_hash`).
- **Histórico com vazamento:** pare e peça rotação das credenciais antes de seguir.
- **Critério de parada:** qualquer gate com `exit_code` diferente de 0 interrompe o Processo. Corrija a causa e rode o nó de novo.

---

## 5. Contrato de I/O do Processo

```json
{
  "consumes": "Artifact:LocalProjectDir",
  "produces": "Artifact:VerifiedGithubPush",
  "variaveis": ["REPO_DIR", "REMOTE", "BRANCH", "EXPECTED_HASH"],
  "artefatos": ["out/01_classificacao.json", "out/02_isolamento.json", "out/03_auditoria.json", "out/04_sala_limpa.json", "out/06_publicacao.json"],
  "gate_final": "out/06_publicacao.json com exit_code 0"
}
```

---

## 6. Mapa de Nós do DAG Canônico

- `n01_e01_classificar` (script): roda `classificar`. Produz `out/01_classificacao.json`.
- `n02_e02_isolar` (script): roda `isolar --aplicar`. Produz `out/02_isolamento.json`.
- `n03_e03_auditar` (script): roda `audit`. Produz `out/03_auditoria.json` e o `manifest_sha256`.
- `n04_e04_sala_limpa` (script): roda `clean-room`. Produz `out/04_sala_limpa.json`.
- `n05_e05_aprovar_hash` (stop_gate): o humano aprova o `manifest_sha256`.
- `n06_e06_publicar` (script): roda `publicar --push`. Produz `out/06_publicacao.json`.
