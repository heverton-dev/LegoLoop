---
name: legoloop-filmaker-cortes
description: "Seleciona os melhores takes, remove hesitações, erros, notas de edição e pausas longas, e renderiza o corte base em MP4 para revisão no VLC. Use em /legoloop-filmaker-cortes após preparar."
---

# legoloop-filmaker-cortes

Monta o primeiro corte limpo (takes escolhidos, sem pausas mortas, erros nem notas faladas) e gera um MP4 rascunho para revisão no VLC. Não aplica zoom, animação nem efeitos sonoros ainda.

- **Lê:** transcrição por frase (`_AGENTS/transcricao/`), `notas_edicao`, `Docs/` (roteiro), `docs/edicoes-video/_ferramentas/perfis/<perfil>/estilo-cortes.md`.
- **Escreve:** seção `cortes` e `marcadores` em `_AGENTS/projeto.json`; entrega `_AGENTS/renders/<projeto>_cortes_vNN.mp4` (rascunho rápido para VLC).
- **Próximo passo:** `/legoloop-filmaker-motion-mapa`.

Se `preparar` não estiver `concluido`, pare e sugira concluí-la.

## Ofício
- **Ler por frase, decidir por frase:** usar apenas a transcrição por frase; consultar tempo por palavra somente via script.
- **Ordem de escolha de take:** 1) nota de edição daquele trecho; 2) último take completo; 3) take anterior se o último tropeçou. Antes de descartar frase incompleta, checar se houve trecho engolido pelo WhisperX.
- **Cortar entre ideias, nunca no meio da frase.** Em vídeos narrados com Edge-TTS, alinhar os cortes de captura de tela/pausas aos seções da narração e acelerar tempos mortos de carregamento.
- **Hesitações e pausas:** cortar pausas longas conforme `estilo-cortes.md`; cortar hesitação ("ééé", "hum") só quando isolada por silêncio dos dois lados. Remover integralmente trechos de `"nota de edição" ... "fim da nota"`.
- **Na dúvida, não corta e marca** no seção `marcadores` (tipos: `duvida_take`, `hesitacao`, `nota`, `sugestao`, `alerta`), sempre ancorado no tempo do arquivo de origem.
- **Bordas por script:** o agente indica as palavras de borda; o script ajusta início/fim pela energia real do áudio, aplica folga do perfil, arredonda para frames inteiros e coloca fade de 1 frame (crossfade de 2 frames entre cortes) para evitar estalos.
- **Teste curto na primeira vez:** no primeiro vídeo, renderizar um teste de 3–4 clipes em MP4, abrir no VLC para validar sincronia e áudio sem estalo e registrar em `docs/edicoes-video/_ferramentas/validacao.md`.

## Perfil
Leia `docs/edicoes-video/_ferramentas/perfis/<perfil>/estilo-cortes.md` para ritmo de pausas, folga de borda e tratamento de hesitações.

## Scripts
| Script | O que faz | Armadilhas a evitar |
|---|---|---|
| `docs/edicoes-video/_ferramentas/scripts/ajustar_bordas.py` | Ajusta bordas pela energia do áudio e converte para frames inteiros na taxa real | Nunca comer sílaba inicial/final; manter tempos no relógio do arquivo original |
| `docs/edicoes-video/_ferramentas/scripts/render_corte.py` | Monta MP4 rascunho via FFmpeg com crossfade de 2 frames no áudio e burn-in opcional de timecode/ID (`s001`) para facilitar revisão no VLC | Nunca sobrescrever `_v01`; usar FPS real da mídia |

## Passo a passo
1. Checar status (`ver.py <pasta> status`) e ler `estilo-cortes.md`.
2. Analisar transcrição por frase e notas de edição, montando a lista de segmentos (`s001`, `s002`...) e marcadores.
3. Rodar `ajustar_bordas.py` e `render_corte.py` gerando `_AGENTS/renders/<projeto>_cortes_v01.mp4` (com timecode discreto no canto para revisão).
4. Mostrar resumo curto no chat: duração bruto → corte, quantidade de marcadores e caminho do MP4. Marcar `cortes=aguardando_aprovacao`.
5. **Revisão:** receber pedidos por tempo no VLC (`"em 01:12 tira essa frase"`) ou ID (`s014`), converter para o tempo original, ajustar só o pedido, gerar `_v02` e anotar aprendizados gerais em `_AGENTS/aprendizados.md`.
6. **Aprovação:** travar o corte (`cortes=concluido`), informar aprendizados anotados e sugerir `/clear` e `/legoloop-filmaker`.

## Regras comuns
Leia `skills/legoloop-filmaker/regras-comuns.md` uma vez por sessão.
