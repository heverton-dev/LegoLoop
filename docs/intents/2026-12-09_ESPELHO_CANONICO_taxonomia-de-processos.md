# Espelho Canônico: taxonomia de processos

Sessão: `intv_1796832371897247700` (3 turnos, confiança 99%, meta 95%).
Data: 2026-12-09.
Status: reconhecido pelo usuário. Reconciliado contra 4 divergências do Espelho bruto do motor.

## Reconciliação

1. O motor escreveu `HIPO`; o nome correto é `HIPER`.
2. O motor calculou o nível por contagem de nós filhos; a decisão é calcular pela composição. A contagem de etapas só gera aviso.
3. O motor inventou a restrição "concorrência controlada" com `write_boundary: strict`; o usuário não pediu. Removida.
4. O critério "95% consistentes" ficou vago; virou "100% dos 75 legados recebem nível calculado, sem erro causado pelo nível".

## Espelho (6 campos)

- resultado_esperado: campo `nivel` (NANO, MICRO, MACRO, HIPER, MEGA) no DAG. O validador calcula o nível pela composição (nano faz uma coisa; micro junta nanos; macro junta micros; hiper junta macros; mega junta hipers). A entrevista socrática do fabricar propõe o nível pelas respostas do usuário. O usuário confirma no stop-gate. O cálculo do validador vence em caso de divergência.
- quem_se_beneficia: desenvolvedores, equipe de governança e usuários do Studio.
- por_que_agora: "macro" é usado de modo informal e inconsistente (`docs/analises/analise_legoloop-studio-apps.md:25`). Os 75 legados não têm nível. O dicionário proíbe "macro" como sinônimo de Skill (`internal/taxonomy/dictionary.json:32`) e a colisão precisa de solução.
- criterio_de_sucesso: os 75 DAGs legados recebem nível calculado. Nenhum legado falha por causa do nível. A divergência entre cálculo e declaração vira só aviso.
- restricoes_inegociaveis: o nível depende só do grafo (nós e arestas). Nenhum DAG legado é editado. O dicionário é corrigido antes do uso dos termos. O campo novo se chama `nivel`, para não colidir com `natureza`.
- fora_de_escopo: forçar nível sem validação; criar níveis além dos cinco; usar métricas externas de complexidade.
