---
name: legoloop-filmaker-motion-mapa
description: "Planeja todas as animações Remotion (reaproveitando docs/motion-style/library/) e a intenção da câmera em volta delas, sem renderizar ainda. Use em /legoloop-filmaker-motion-mapa após cortes."
---

# legoloop-filmaker-motion-mapa

Planeja onde cada animação entra, qual cena Remotion usa (da biblioteca existente ou nova), as palavras-gatilho e a intenção de câmera em volta. **Não renderiza nada ainda**: mudar aqui é barato.

- **Lê:** seção `cortes` e `notas_edicao` em `_AGENTS/projeto.json`, `docs/edicoes-video/_ferramentas/perfis/<perfil>/` (`identidade.md`, `estilo-motion.md`, `estilo-camera.md`, `catalogo.md`), `docs/motion-style/library/catalog.json`.
- **Escreve:** seção `motions` (itens `mo01`, `mo02`... com conceito, cena, palavra-gatilho, formato e intenção de câmera) em `_AGENTS/projeto.json` e resumo em `_AGENTS/motion/mapa_vNN.md`.
- **Próximo passo:** `/legoloop-filmaker-assets`.

Se `cortes` não estiver `concluido`, pare e sugira concluí-la.

## Ofício
- **Regra neurocognitiva dos 3 segundos (canal dark):** nenhuma tela pode ficar estática por mais de ~3s (90 frames em 30fps). Planejar micro-eventos contínuos (zoom, pulso, rótulo, clique real no app ou transição) e um **scroll lock** imediato entre 0s e 3s.
- **Consulta obrigatória à biblioteca (`docs/motion-style/library/catalog.json`):** antes de propor qualquer cena, consulte o catálogo e escolha um dos 3 caminhos: (1) **reutilizar** uma Peça existente com o brand do projeto; (2) fazer uma **releitura** adaptada de uma Peça existente; ou (3) **criar uma Peça nova** (inclusive com `legoloop-motion-style` ou referências) quando o conteúdo pedir, registrando-a na biblioteca ao aprovar.
- **Suporte duplo Light/Dark e WCAG AAA (>= 7:1):** toda Peça planejada deve funcionar em modo Light e Dark com contraste extremo (>= 7:1) e sem bordas espessas unilaterais em cartões.
- **O conteúdo decide a animação:** escolher a forma visual que melhor explica aquela ideia; usar `docs/motion-style/library/` como repertório vivo.
- **Gancho primeiro:** definir o fim do gancho (primeiros 20–30s) e o início do fechamento; planejar o gancho frase a frase com storyboard completo (conceito, camadas, câmera, batidas, vida e saída).
- **Onde entra e onde não entra:** entra em processos, passos, comparações, números, listas, conceitos abstratos e chamadas de tela; não entra onde a gravação de tela do aplicativo já explica sozinha (exceto destaques pontuais em sobreposição transparente).
- **Duração e bordas:** típico 3–8s (acima de 12s, dividir em cenas); com texto, deixar 1–1,5s de leitura; quando coincidir com um corte, ancorar no **tempo exato do corte** (não da palavra) para não vazar frames no segmento vizinho.
- **Câmera pensada junto:** registrar em palavras a intenção da câmera (zoom no botão, retorno ao plano geral, Ken Burns) para a etapa `camera` executar depois do render.

## Perfil
Leia `identidade.md`, `estilo-motion.md`, `estilo-camera.md` e `catalogo.md` do perfil ativo antes de propor o mapa.

## Scripts
| Script | O que faz | Armadilhas a evitar |
|---|---|---|
| `docs/edicoes-video/_ferramentas/scripts/fala_sequencia.py` | Converte a transcrição para o tempo da sequência de cortes com timecode, marca de tela e tempo exato de cada corte | Usar a mesma conversão de frames inteiros da entrega |

## Passo a passo
1. Checar status (`ver.py <pasta> status`), ler o perfil e gerar a fala no tempo da sequência (`fala_sequencia.py`).
2. Confirmar com o usuário o fim do gancho e o início do fechamento.
3. Propor o mapa completo de itens (`mo01`, `mo02`...) indicando cena de `docs/motion-style/library/` (ou cena nova), formato (tela cheia ou sobreposição transparente), tempo/palavra-gatilho e ativos necessários.
4. Ajustar no chat por número (`"mo03 troca para TimelineScene"`, `"tira mo07"`), anotando aprendizados gerais em `_AGENTS/aprendizados.md`.
5. Ao aprovar no chat, salvar no estado, marcar `motion_mapa=concluido` e sugerir `/clear` e `/legoloop-filmaker`.

## Regras comuns
Leia `skills/legoloop-filmaker/regras-comuns.md` uma vez por sessão.
