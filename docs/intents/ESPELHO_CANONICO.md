# Espelho Canônico: Elevar Etapas a Processos no legoloop-video-animado

Sessão: intv_1795871015465663000. Data: 2026-11-28. Reconhecido pelo usuário no chat.

1. resultado_esperado: 14 Processos isolados e idempotentes, agrupados em 4 Processos compostos em `pipeline.dag.json`. Cada Processo tem pré-voo e Stop-Gate próprios. O macro `legoloop-video-animado` compõe os 4. O motor de render fica como está.
2. quem_se_beneficia: o operador do canal e os desenvolvedores do pipeline, com teste isolado por Processo.
3. por_que_agora: o Processo de roteiro concentra Etapas demais e perde assertividade. Isolar melhora o teste.
4. criterio_de_sucesso: os 14 Processos passam no `legoloop validate`, têm pré-voo próprio e funcionam isolados nas 3 vias (CLI, agentes por linguagem natural ou slash commands, Studio). O macro compõe os 4 sem regressão dos testes atuais.
5. restricoes_inegociaveis: zero stubs; Lei #15 (um termo por significado); pré-voo em milissegundos, silencioso se tudo estiver certo; idempotência; Stop-Gate humano antes de qualquer instalação (o usuário instala ou autoriza o pré-voo a instalar); validação híbrida (scripts mais humano); DAG em JSON.
6. fora_de_escopo: o motor de render (`motor-local/`); estilo palito (BL-02); bebê (BL-01); o ajuste do molde universal de pré-voo do LegoLoop (iniciativa própria, anterior a esta, e dependência desta).

## Decisões do usuário nesta entrevista
- Taxonomia: Macroprocesso, Processo, Etapa. Etapa com entrada, saída e Stop-Gate próprios vira Processo.
- Lista dos 14 Processos: roteiro (entrevista, descoberta, roteiro); ativos (elenco, cenários, storyboard); render (voz, timeline, mix-render, cortes verticais 9:16 / Etapa 8b); distribuição (revisão, vitrine, agenda-Postiz, comentários-aprendizado).
- Etapa 8b existe em `internal/video/motor/cortes.go` e na CLI `video-render cortes`. O BL-03 do backlog está desatualizado e precisa de correção.
- Pré-voo: verifica as dependências do Processo no sistema operacional. Nasce com todo Processo e roda em qualquer das 3 vias. Se faltar algo, avisa o que o Processo exige e abre Stop-Gate: o usuário instala ou autoriza o pré-voo a instalar.
- O macro ganha um pré-voo agregador, que chama o de cada filho.
