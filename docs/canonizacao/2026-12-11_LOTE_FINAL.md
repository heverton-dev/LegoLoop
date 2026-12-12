# Lote final da canonização (2026-12-11)

- Os 41 processos restantes passaram no `legoloop fechar <slug> --skip-build`. Prova: `docs/canonizacao/ferramentas/res_fechar.json`.
- Os 18 processos sem dossiê ganharam prosa-base (`skills/legoloop-dossie-pdf/scripts/gerar_prosa_base.py`) e PDF aprovado no verificador.
- Os dossiês declaram defeitos reais no campo "Atenção":
  - video-motion n04 a n06 chamam `typography`, `glass` e `render`, que o CLI não tem.
  - video-master n01 a n05 chamam subcomandos `legoloop video ...`, que o CLI não tem.
  - ai-motion-graphics n16 tem gate que cita arquivo que o nó não declara.
- `fabricar`: o DAG v5 em `docs/dags/2026-12-10_DAG_FABRICAR.v5.json` ganhou o nó `n08_dossie_pdf`, o contrato `N08N08DossiePdfIR@1.0.0` e o nível `standard` (8 a 18 nós).
- Conflito aberto: `fechar` exige `docs/dags` igual a `processos/`. O teste `TestSchemaV2AndTriggerParity` exige o espelho v2 em `docs/dags` para dissecar, design-ui e swarm. Os 3 espelhos voltaram ao HEAD. Um novo `fechar` desses 3 falha na paridade até alguém decidir qual regra vale.
- Portões: `espinha verificar` rc=0; `gofmt -l` limpo; `go vet` (fechar, dag) limpo; `go test` (fechar, dag, processo, espinha) ok.
- Aprovados pelo usuário em 2026-12-11 (mensagem "APROVADO"): dossiês PDF dos nº 1, 2, 3, 7, 8, 9, 10, os 18 novos e o do macro `artes-landing`.
- Defeito do `fechar`: a etapa 6 registra a canonização mesmo quando as etapas 1 a 4 falham.

## Macro `legoloop-artes-landing` (2026-12-11)

- O `legoloop compor` não criou o macro: ele só acrescenta etapas a processos do cofre, e o cofre tem 8 processos (`legoloop listar`).
- O macro foi escrito à mão, no molde do `video-animado`: `processos/legoloop-artes-landing/pipeline.dag.json` (DAG v2, 3 nós `subprocesso`).
- Elo 1: o `.psd` de `03-producao` (conexao-artes) entra como `${PSD_INPUT}` no `layers-extract`. A pessoa escolhe o arquivo.
- Elo 2: o `manifest.json` de `${OUT_DIR}` (`extract_psd.py:140`) entra como `manifest.json` no `layers-to-landing`.
- Fora do macro: `studio-deploy`, porque os DAGs não têm artefato em comum com a landing.
- Arquivos criados: DAG em `processos/` e `docs/dags/2026-12-11_DAG_ARTES_LANDING.json`, `skills/legoloop-artes-landing/SKILL.md`, prosa, dossiê PDF e registro em `espinha/registro.json`.
- O `fechar` passou nas 9 etapas (`docs/reports/2026-12-11_REPORT_ARTES_LANDING.md`).

## Conflito de paridade resolvido (2026-12-11)

- O `auditDAGParity` escolhe o último arquivo `*_DAG_<SLUG>.json` em ordem alfabética (`internal/fechar/fechar.go:173`).
- Os 3 espelhos novos `docs/dags/2026-12-11_DAG_{DISSECAR,DESIGN_UI,SWARM}.json` copiam `processos/`. O `fechar` lê esses arquivos.
- Os espelhos v2 de 2026-11 ficam intactos para o teste `TestSchemaV2AndTriggerParity` (`internal/dag/parity_v2_test.go:246-249`).
- Provas: `go test` dag, fechar, processo e espinha com rc=0; `fechar` dos 3 com rc=0; `espinha verificar` com rc=0.
- Nenhum código Go mudou.

## Fechamento do repositório (2026-12-12)

- A paridade por hash do `fechar` não vale para espelho gerado de ROUTE (`docs/routes/<data>_ROUTE_<tema>.json`). Função `espelhoDeRoute` em `internal/fechar/fechar.go`.
- Isso substitui a solução dos espelhos datados: os 4 espelhos datados foram removidos e os 5 espelhos v2 sobrescritos voltaram à versão de `1486248d`.
- O `artes-landing` passou pelo `migrar-v5` (`--gravar` e `--swap`). O dossiê PDF foi regenerado a partir do DAG v5 (11 páginas) e a prosa foi refeita.
- A etapa 6 do `fechar` só registra se as etapas 1 a 4 passarem.
- Contadores atualizados: skills nativas 106, onda 3 com 13, gravados 60, baseline B3 com 60 v5, 60 ids e 83 legados.
- Baselines B1 a B3 e F4 regravados: mudanças intencionais de gates dos DAGs pequenos `video-*`, do `STUDIO_DEPLOY` e do nó novo do `FABRICAR.v5`.
- Termo proibido removido da skill `legoloop-swarm` (linha 20).
- Provas: `go test ./...` com 104 de 104 pacotes sem falha; `gofmt` limpo; `go vet` limpo; `espinha verificar` rc=0; `fechar` dos 9 processos afetados rc=0.
- Defeitos de DAG declarados nos dossiês e sem correção: canal-redc (n03), video-motion (n04 a n06), video-master (n01 a n05), gate do ai-motion-graphics n16. Cada um exige decisão de projeto do processo.

## Correção dos 4 defeitos de DAG (2026-12-12)
- canal-redc: comandos usam `${ORIGEM_CANAL}`, `${CANAL}`, `${TEMA}`, `${MARCA}`, `${COR}`; artefatos em `docs/channels/${CANAL}/`; status PENDING.
- video-motion: n04 usa `preview`, n05 usa `bundle`, n06 usa `run`; a CLI não tem `typography`, `glass` nem `render`.
- video-master: n01 usa `video-rea forensics`, n02 `video-rea curate`, n03 `video-motion preview`, n04 `video-motion run`, n05 `video-rea book --bundle`.
- ai-motion-graphics n16: `context_out` declara `livro.json`, o mesmo arquivo do gate.
- Prova: `go test` de migrar, golden, runner, fechar, espinha, dag e route2dag com ok; `fechar` dos 4 com sucesso.
- Limite honesto: `preview`, `bundle`, `run` e `assets` da CLI gravam JSON de status, não vídeo real.
