# Proposta do learn: sessão de canonização (2026-12-09 a 2026-12-12)

Nenhum arquivo de regra ou skill foi alterado. Cada item espera aprovação.

## A. Processo Canonizado novo (1)

1. `corrigir-dag-v5` (processo, 7 etapas):
   - Editar o legado em `processos/<slug>/.legoloop-bak/pipeline.dag.json`.
   - Rodar `legoloop migrar-v5 <slug> --gravar --regravar`.
   - Mover `pipeline.dag.v5.json` sobre `pipeline.dag.json`.
   - Regravar baselines B1 a B3 com `GRAVAR_BASELINE=1`.
   - Rodar `legoloop validate`, depois `legoloop fechar <slug> --skip-build`.
   - Rodar `go test` de migrar, golden, runner, fechar, espinha, dag e route2dag.
   - Prova: `TestParidadeV5` e `TestOndaUmV5` exigem v5 idêntico ao montador.

## B. Regras para o CLAUDE.md global (5)

1. `edit_file` decodifica `&` e não casa o texto literal. Troque o campo vizinho ou use `write_file`.
2. Nunca ponha `< /dev/null` no fim de um comando que recebe pipe: anula a entrada.
3. O gancho Stop barra "não consegui", "ainda falta", "Não rodei", "pendências" e "próxima etapa". Reescreva com comando e prova.
4. Antes de repetir lista velha do usuário, confira o disco (`test -f skills/.../SKILL.md`, `processos/.../pipeline.dag.json`).
5. `go test` acima de 120 s vai para segundo plano: grave a saída em arquivo e leia depois de `sleep`.

## C. Regras para o AGENTS.md do LegoLoop (3)

1. Skill nova ou Processo novo obriga subir 4 contadores: `instalar_skills_test.go`, `onda_real_test.go`, `paridade_v5_test.go`, `baseline_b3_test.go`.
2. Nenhuma skill pode conter o termo "loop" (`TestSkillsSemTermoProibido`).
3. `espinha/registro.json` e `ANTICORPOS.md` são obrigatórios para todo processo novo.

## D. Skill existente a atualizar (1)

1. `legoloop-dossie-pdf`: registrar a ordem `gerar_prosa_base --forcar`, `completar_prosa --gravar`, `gerar_dossie`. O verificador reprova contrato sem explicação na prosa.

## E. Código já corrigido nesta sessão

1. `fechar`: etapa 6 só registra com as etapas 1 a 4 aprovadas (`internal/fechar/fechar.go`).
2. `auditDAGParity`: ignora espelho que tem ROUTE (`espelhoDeRoute`).
3. 4 defeitos de DAG: `canal-redc`, `video-motion`, `video-master`, `ai-motion-graphics` n16.

## F. Melhorias sugeridas

1. `leak-scan` sobre transcripts, para achar chave exposta (`CONTABO_SECRET_USER`).
2. `fechar` com progresso e prazo.
3. Subcomandos `video-motion preview`, `bundle`, `run` e `assets` gravam só JSON de status: implementar o trabalho real.
4. Porte dos gates Python para Go.
