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
