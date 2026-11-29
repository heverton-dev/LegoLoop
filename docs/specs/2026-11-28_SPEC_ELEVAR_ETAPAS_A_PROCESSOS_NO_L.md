---
id: SPEC-intv_1795871015465663000
status: APPROVED
date: 2026-11-28
schema_version: 2
upstream: [INTENT-intv_1795871015465663000]
covers: [R1, R2, R3, R4, R5, R6, R7]
---

# SPEC: Elevar Etapas a Processos no legoloop-video-animado

> **Status:** Proposta para Revisão (aguarda o Stop-Gate 02)
> **Data:** 2026-11-28
> **Versão:** 1.2.0 (inclui o Épico 07, molde universal de pré-voo, por decisão do usuário)
> **Referência da Intenção:** [docs/intents/2026-11-28_INTENT_ELEVAR_ETAPAS_A_PROCESSOS_NO_L.md](../intents/2026-11-28_INTENT_ELEVAR_ETAPAS_A_PROCESSOS_NO_L.md) (APPROVED, alias `docs/intents/INTENT.md`)
> **Aprovação da INTENT:** [docs/intents/2026-11-28_INTENT_APROVADA_ELEVAR_ETAPAS_A_PROCESSOS.md](../intents/2026-11-28_INTENT_APROVADA_ELEVAR_ETAPAS_A_PROCESSOS.md)
> **Lacunas fechadas:** `docs/intents/LACUNAS_INTENT.md` (15)
> **Tabela dos 14 Processos:** `docs/intents/TABELA_ETAPA_PROCESSO.md`
> **Alvo Primário:** `internal/video/*`, `internal/cli/video_*`, `internal/browser`, `processos/legoloop-video-*`, `skills/legoloop-video-*`, `docs/`
> **Consome:** INTENT aprovada. **Produz:** PLAN e ROUTE.
> **Template:** TEMPLATE_SPEC.md v2.2.0

---

## 1. Premissas Técnicas Assumidas

1. Go conforme o `go.mod` atual. Nenhuma dependência externa nova.
2. Armazenamento local: arquivos e `pipeline.dag.json`. Sem banco de dados.
3. O Flow usa Chrome na porta 9222 em modo anexar, na aba do usuário. O código nunca abre aba nova nem lança Chrome.
4. O motor de render (`motor-local/`) não muda.
5. O molde universal de pré-voo não existia em 2026-11-28 (`ls internal` sem `prevoo` nem `preflight`). Por decisão do usuário, ele faz parte desta SPEC (Épico 07). O PLAN cria o ticket T00 do molde e o põe antes dos Épicos 01 a 05.
6. Premissa 2 da INTENT: o código de vídeo atual compila nos três sistemas (provado em 2026-11-28 com `GOOS=linux go build` e `GOOS=darwin go build`).

---

## 2. Fronteiras de Ação

* **Sempre Fazer:**
  * TDD estrito: teste falha antes do código de produção.
  * Funções com menos de 35 linhas e uma responsabilidade.
  * Validar todo JSON lido e todo caminho (sem `..`, sem caminho absoluto fora da raiz).
  * Usar `filepath.Join` e `filepath.ToSlash`.
  * Recompilar `bin/legoloop.exe` ao final de todo ticket que altera Go (AGENTS.md, regra 5).
  * Usar um termo por significado (Lei #15): Macroprocesso, Processo, Etapa, Stop-Gate, pré-voo, requisito.
* **Perguntar Antes:**
  * Adicionar dependência no `go.mod`.
  * Alterar schema persistido de forma incompatível.
  * Alterar contrato público de CLI, API do Studio, DAG ou `ROUTE.json`.
  * Alterar o `AGENTS.md`.
* **Nunca Fazer:**
  * Stub, `TODO` ou mock em código de produção (Lei #1). Dublês ficam em `_test.go`, só nas bordas (E/S, rede, relógio, SO, instalador).
  * Instalar qualquer coisa sem resposta humana ao Stop-Gate.
  * Executar sozinho o Processo anterior.
  * Fazer rede dentro do pré-voo.
  * Ler chave ou senha no pré-voo.
  * Alterar `motor-local/`, estilo palito (BL-02), estilo bebê (BL-01) ou o Macroprocesso de canal.

---

## 3. Arquitetura e Costuras de Teste

O Macroprocesso `legoloop-video-animado` compõe 4 compostos (roteiro, ativos, render, distribuição). Cada composto usa `subprocesso` para chamar seus Processos filhos. Os 14 Processos têm DAG próprio em `processos/<nome>/pipeline.dag.json`.

```mermaid
flowchart TD
    A[CLI / Agente / Studio] --> B[Pré-voo agregador do composto]
    B --> C[Pré-voo do Processo: requisitos + artefatos de entrada, até 300 ms]
    C -->|tudo certo: silencioso| D[DAG do Processo]
    C -->|falta algo| E[Stop-Gate 1 instalo / 2 autorizo / 0 cancelo]
    E -->|1 ou 2| C
    E -->|0| F[Parada com erro claro]
    D --> G[Stop-Gate do Processo]
    G --> H[Artefato de saída]
```

* **Costura primária:** a função que roda o pré-voo de um Processo recebe `Requisitos`, `SO`, `Detector`, `Instalador`, `Relogio` e `Perguntador`. O teste injeta cada um.
* **Costuras secundárias:** o carregador de DAG (`legoloop validate`) e o driver do Flow (`scripts/flow_driver.py`, com conexão CDP injetável).
* **Dublês permitidos:** sistema de arquivos temporário, relógio, SO, detector, instalador e perguntador, só em `_test.go`.

---

## 4. Contratos de Dados

Campo `requisitos` no `pipeline.dag.json` de cada Processo:

```json
{
  "requisitos": [
    {
      "nome": "ffmpeg",
      "obrigatorio": true,
      "deteccao": { "tipo": "binario_no_path", "alvo": "ffmpeg" },
      "instalacao": {
        "windows": "winget install Gyan.FFmpeg",
        "linux": "sudo apt install ffmpeg",
        "macos": "brew install ffmpeg"
      }
    }
  ],
  "entradas": [
    { "artefato": "script.json", "produzido_por": "legoloop-video-roteiro-redacao", "comando": "legoloop video-roteiro executar" }
  ]
}
```

* Tipos de detecção: `binario_no_path`, `arquivo_existe`, `porta_local_aberta`, `variavel_definida` (só confere existência, nunca lê o valor).
* O pré-voo valida cada entrada por existência e por schema.
* Campo ausente ou vazio em `nome`, `deteccao` ou `instalacao` devolve `ErrRequisitoInvalido`.
* Relatório do pré-voo agregador: lista única, sem requisito repetido, ordenada por nome.

---

## 5. Critérios Binários de Aceite

### Épico 07: Molde universal de pré-voo (Objetivo 7, ticket T00, bloqueia os Épicos 01 a 05)

* [x] `AC-E07.1`: Dado o repositório, quando rodar `ls internal/prevoo`, então o pacote existe com código e testes.
* [x] `AC-E07.2`: Dado o pacote `internal/prevoo`, quando rodar `grep -rn "internal/video" internal/prevoo`, então não há resultado (o molde é genérico).
* [x] `AC-E07.3`: Dado o molde, quando o teste o chama com `Requisitos`, `SO`, `Detector`, `Instalador`, `Relogio` e `Perguntador` injetados, então ele cumpre `AC-E03.1` a `AC-E03.6` sem importar nenhum pacote de vídeo.
* [x] `AC-E07.4`: Dado o validador de DAG, quando lê um `pipeline.dag.json` com `requisitos` válido, então retorna exit code 0. Dado `requisitos` com `nome`, `deteccao` ou `instalacao` vazio, então devolve `ErrRequisitoInvalido` e exit code 1.
* [x] `AC-E07.5`: Dado `internal/video/roteiro/prevoo.go` e `internal/video/ativos/prevoo.go`, quando o teste existente roda, então os dois delegam ao molde e os testes anteriores seguem verdes.
* [x] `AC-E07.6`: Dado o agregador do molde, quando recebe a lista de requisitos de vários Processos, então devolve relatório único sem repetição (base de `AC-E03.9`).

### Épico 01: 14 Processos e DAGs (Objetivo 1, INTENT critério 2)

* [x] `AC-E01.1`: Dado `TABELA_ETAPA_PROCESSO.md`, quando rodar `legoloop validate processos/<processo>/pipeline.dag.json` para cada um dos 14 nomes da tabela, então os 14 retornam exit code 0.
* [x] `AC-E01.2`: Dado um DAG com `id` ou `nome` vazio, quando rodar `legoloop validate`, então o comando devolve exit code 1 e escreve `ErrInvalidProcess` na saída de erro.
* [x] `AC-E01.3`: Dado o DAG de cada Processo, quando o validador lê os nós, então existe um nó de Stop-Gate com entrada e saída iguais às da tabela.
* [x] `AC-E01.4`: Dado `legoloop-video-render-voz`, quando o Processo termina, então o Stop-Gate de aprovação do áudio bloqueia o avanço até resposta humana.
* [x] `AC-E01.5`: Dado `legoloop-video-render-mix`, quando o Processo termina, então o Stop-Gate de aprovação do vídeo renderizado bloqueia o avanço até resposta humana.
* [x] `AC-E01.6`: Dado `legoloop-video-render-cortes`, quando roda sobre `timeline.json`, então a saída fica em `renders/shorts/` com cortes 9:16 de 15 a 59 s, usando `internal/video/motor/cortes.go`.
* [x] `AC-E01.7`: Dado qualquer Processo rodado duas vezes sobre a mesma entrada, quando a segunda execução termina, então os artefatos de saída têm o mesmo conteúdo e nenhum arquivo extra aparece (idempotência).

### Épico 02: Composição (Objetivo 2, INTENT critério 6)

* [x] `AC-E02.1`: Dado o composto `legoloop-video-roteiro`, quando o DAG é lido, então ele chama `legoloop-video-roteiro-entrevista`, `-descoberta` e `-redacao` por `subprocesso`. O mesmo vale para ativos (3 filhos), render (4 filhos) e distribuição (4 filhos).
* [x] `AC-E02.2`: Dado o Macroprocesso `legoloop-video-animado`, quando o DAG é lido, então ele compõe os 4 compostos e `legoloop validate` retorna exit code 0 para os 4 compostos e para o macro.
* [x] `AC-E02.3`: Dado os comandos atuais, quando rodar `legoloop video-roteiro executar`, `video-ativos executar`, `video-render executar` e `video-distribuicao publicar` com `--help`, então os 4 comandos existem e retornam exit code 0.
* [x] `AC-E02.4`: Dado o teste de regressão da suíte atual de `internal/cli`, quando rodar `go test -count=1 ./internal/cli/...`, então todos os testes dos 4 comandos passam sem alteração de contrato.

### Épico 03: Pré-voo e Stop-Gate de instalação (Objetivo 3, INTENT critérios 3 e 4)

* [x] `AC-E03.1`: Dado todos os requisitos e artefatos presentes, quando o pré-voo roda, então ele termina em até 300 ms, não escreve nada na saída e o Processo segue.
* [x] `AC-E03.2`: Dado um requisito obrigatório ausente, quando o pré-voo roda, então ele escreve o que o Processo exige e abre o Stop-Gate `[1] eu instalo, [2] autorizo o pré-voo a instalar, [0] cancelar`.
* [x] `AC-E03.3`: Dado resposta `[2]`, quando o instalador injetado é chamado, então ele recebe o comando do SO atual (Windows, Linux ou macOS) e o pré-voo roda de novo. Dado resposta `[1]`, nenhum instalador é chamado. Dado resposta `[0]`, o Processo para com erro claro.
* [x] `AC-E03.4`: Dado nenhuma resposta humana (terminal sem interação), quando o pré-voo precisa instalar, então o instalador não é chamado e o comando para com erro claro e exit code diferente de 0.
* [x] `AC-E03.5`: Dado um requisito opcional ausente, quando o pré-voo roda, então ele registra um aviso e o Processo segue sem Stop-Gate.
* [x] `AC-E03.6`: Dado o SO injetado como `windows`, `linux` e `macos`, quando o teste roda `AC-E03.1` a `AC-E03.3`, então os 3 SO passam.
* [x] `AC-E03.7`: Dado uma entrada ausente ou com schema errado, quando o pré-voo roda, então ele informa o Processo que produz o artefato e o comando que o roda, e não executa esse Processo.
* [x] `AC-E03.8`: Dado o pacote do pré-voo, quando o teste de análise estática procura chamadas de rede (`net/http`, `net.Dial`), então não há nenhuma dentro do pré-voo.
* [x] `AC-E03.9`: Dado o pré-voo agregador do macro e de cada composto, quando roda sobre os filhos, então o relatório não repete requisito, sai em até 300 ms e usa o mesmo Stop-Gate.
* [x] `AC-E03.10`: Dado o teste de privacidade, quando o pré-voo roda com variáveis de chave definidas, então a saída e os logs não contêm o valor delas.
* [x] `AC-E03.11`: Dado a via do Studio e a via de agentes, quando o pré-voo precisa de resposta, então o Studio mostra um cartão com 3 botões e o agente pergunta no chat, ambos com as mesmas 3 opções (INTENT critério 8).

### Épico 04: Sonda de fontes (Objetivo 4)

* [x] `AC-E04.1`: Dado `legoloop-video-roteiro-descoberta`, quando o DAG é lido, então o primeiro nó é o Gate de entrada com a sonda HTTP de fontes.
* [x] `AC-E04.2`: Dado `internal/video/roteiro/prevoo.go`, quando procurar `http.` no arquivo, então não há sonda de rede (o código sai de `prevoo.go:138`).
* [x] `AC-E04.3`: Dado falha da sonda, quando o Gate de entrada roda, então o Stop-Gate oferece `tentar de novo` ou `seguir com o acervo local`, e nenhum avanço ocorre sem resposta.

### Épico 05: Flow na porta 9222 (Objetivo 5, INTENT critério 7)

* [x] `AC-E05.1`: Dado o código Go, quando rodar `grep -rnw 9333 internal`, então não há resultado.
* [x] `AC-E05.2`: Dado `scripts/flow_driver.py` e `scripts`, quando rodar `grep -rnw 9333 scripts` e `grep -rn "new_page" scripts`, então não há resultado.
* [x] `AC-E05.3`: Dado o comando `abrir-flow`, quando o código é lido, então ele não lança o Chrome e só confere a porta 9222.
* [x] `AC-E05.4`: Dado o requisito de Flow no DAG, quando o pré-voo roda sem Chrome na 9222, então o Stop-Gate `[1][2][0]` abre. Se o Chrome responde, o requisito passa em silêncio.
* [x] `AC-E05.5`: Dado o driver do Flow, quando o teste injeta uma conexão CDP, então ele anexa a uma aba existente do usuário e nunca chama `new_page`.

### Épico 06: Backlog (Objetivo 6)

* [x] `AC-E06.1`: Dado `docs/backlog/BACKLOG_VIDEO_ANIMADO.md`, quando ler o item BL-03, então ele diz que os cortes 9:16 já existem em `internal/video/motor/cortes.go`.

### Requisitos não funcionais

* [x] `AC-NF.1`: Dado o repositório, quando rodar `go test -count=1 ./...`, então o exit code é 0.
* [x] `AC-NF.2`: Dado os pacotes de vídeo, quando rodar `go test -cover ./internal/video/...`, então cada pacote tem cobertura de 95% ou mais.
* [x] `AC-NF.3`: Dado o código, quando rodar `GOOS=linux go vet ./...` e `GOOS=darwin go vet ./...`, então ambos retornam exit code 0.
* [x] `AC-NF.4`: Dado o código de produção, quando procurar `TODO`, `panic("not implemented")` e funções vazias, então não há resultado.
* [x] `AC-NF.5`: Dado o `go.mod`, quando rodar `git diff --exit-code go.mod go.sum`, então não há diferença.
* [x] `AC-NF.6`: Dado `motor-local/`, quando rodar `git diff --exit-code motor-local`, então não há diferença.

### Rastreabilidade

| R | Requisito | AC |
| :--- | :--- | :--- |
| `R1` | 14 Processos com entrada, saída e Stop-Gate; Stop-Gates novos de voz e vídeo; Etapa 8b | `AC-E01.1` a `AC-E01.7` |
| `R2` | Composição dos 4 compostos e do macro; comandos atuais intactos | `AC-E02.1` a `AC-E02.4` |
| `R3` | Pré-voo em dados, 300 ms, Stop-Gate de instalação, 3 SO, 3 vias, agregador | `AC-E03.1` a `AC-E03.11`, `AC-NF.3` |
| `R4` | Sonda de fontes como Gate de entrada | `AC-E04.1` a `AC-E04.3` |
| `R5` | Flow na 9222, sem 9333, sem aba nova | `AC-E05.1` a `AC-E05.5` |
| `R6` | Correção do BL-03 | `AC-E06.1` |
| `R7` | Molde universal de pré-voo (T00, bloqueia os Épicos 01 a 05) | `AC-E07.1` a `AC-E07.6` |

---

## 6. Riscos e Estimativa de Custo

* **Custo de canonizar 14 Processos** (risco aberto da INTENT): cada Processo exige DAG, `requisitos`, teste de pré-voo, cobertura, `fechar` e `upgrade`. A estimativa é de 14 tickets de Processo, 4 de composto, 1 de macro, 1 de pré-voo agregador, 1 de Flow, 1 de sonda e 1 de backlog. O PLAN confirma a conta e a ordem.
* **Molde universal de pré-voo:** parte desta SPEC (Épico 07). Ele soma 1 ticket (T00) à estimativa e bloqueia os Épicos 01 a 05. O PLAN põe T00 em primeiro lugar.
* **Prova em Linux e macOS:** só compilação cruzada e SO injetado. Execução real nesses SO exige a matriz de CI (recomendação, fora desta SPEC).

---

## 7. Comandos de Verificação e Critério de Conclusão

* **Build:** `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Test:** `go test -count=1 ./...`
* **Estática:** `go vet ./...` e `gofmt -l .` (saída vazia)
* **Validação:** `legoloop validate processos/<processo>/pipeline.dag.json` para os 14 Processos, os 4 compostos e o macro
* **Dependências intactas:** `git diff --exit-code go.mod go.sum`

A SPEC fecha quando todo `AC-*` estiver `[x]`, o Test passar com exit code 0, `go vet` e `gofmt` não reportarem nada, o Build recompilar o binário e não restar arquivo temporário.

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**
*As premissas, as fronteiras, os contratos e os critérios binários acima atendem à sua expectativa?*
*Somente após a aprovação explícita do usuário, deve-se gerar o PLAN (`TEMPLATE_PLAN.md`) e a ROUTE (`TEMPLATE_ROUTE.json`).*
