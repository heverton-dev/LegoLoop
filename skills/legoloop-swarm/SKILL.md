---
name: legoloop-swarm
description: Executa o Processo legoloop-swarm pelo comando legoloop exec.
---

# legoloop-swarm

Execute o Processo legoloop-swarm com o comando:

    legoloop exec legoloop-swarm

## Regras

- Respeitar a topologia do enxame declarada no DAG.
- Proibido polling contínuo sem reactive wakeup.
- Cada agente opera em contexto estéril e com fronteira de escrita estrita.

## Nós do processo

- n01_tick_01_1 (Validar o DAG e calcular os niveis topologicos — peça legoloop-loop-map), unit_no. Gate: `file_exists('out/01_niveis.md') && has_pattern('out/01_niveis.md', 'nivel 0') && !has_pattern('out/01_niveis.md', '\{\{')`.
- n02_tick_01_2 (Registrar os workers do nivel com papel da Matriz e worktree isolado — peça legoloop-matriz), unit_no. Gate: `file_exists('out/02_workers.md') && has_pattern('out/02_workers.md', 'worktree') && !has_pattern('out/02_workers.md', '\{\{')`.
- n03_tick_01_3 (Subir o processo real de cada worker — peça legoloop-swarm-cli), unit_no. Gate: `file_exists('out/03_spawn.md') && has_pattern('out/03_spawn.md', 'pid') && !has_pattern('out/03_spawn.md', '\{\{')`.
- n04_tick_01_4 (Coordenar o nivel pelo quadro em disco — peça legoloop-swarm-cli), unit_no. Gate: `file_exists('out/04_coordenacao.md') && has_pattern('out/04_coordenacao.md', 'concluid') && !has_pattern('out/04_coordenacao.md', '\{\{')`.
- n05_tick_01_5 (Encerrar os workers e conferir a limpeza — peça legoloop-swarm-cli), unit_no. Gate: `file_exists('out/05_encerramento.md') && has_pattern('out/05_encerramento.md', 'killed') && !has_pattern('out/05_encerramento.md', '\{\{')`.
- n06_sg_final (Homologação Final), parada humana. Gate: `exit_code == 0 && file_exists('bin/legoloop.exe')`.
