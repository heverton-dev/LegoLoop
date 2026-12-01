---
name: legoloop-filmaker-sfx
description: "Seleciona ou gera efeitos sonoros e trilhas (biblioteca local + Google Flow Music via Chrome CDP) e alinha em camadas com a voz, animações e câmera. Use em /legoloop-filmaker-sfx após camera."
---

# legoloop-filmaker-sfx

Adiciona efeitos sonoros em camadas e trilha opcional, sincronizados ao frame dos eventos visíveis (animações, cliques de tela e movimentos rápidos de câmera), respeitando o volume da voz.

- **Lê:** eventos de `motions`, `camera` e `cortes` em `_AGENTS/projeto.json`, `docs/edicoes-video/_ferramentas/perfis/<perfil>/estilo-som.md`, índice de `docs/edicoes-video/_ferramentas/sons/`.
- **Escreve:** seção `sfx` (`sfx01`, `sfx02`... com evento, camada, arquivo, alinhamento e ganho em dB) em `_AGENTS/projeto.json`, novos sons catalogados em `docs/edicoes-video/_ferramentas/sons/` e mix de áudio `_AGENTS/renders/audio/mix_vNN.wav`.
- **Próximo passo:** `/legoloop-filmaker-render`.

Se `camera` não estiver `concluido` (para o trecho escolhido), pare e sugira concluí-la.

## Ofício
- **O som segue o que se vê:** evento visível pede som; corte ou câmera encoberta por tela cheia não leva som; aproximação lenta e jump cut invisível não levam som.
- **Um protagonista por momento:** no máximo 3 camadas por evento (`principal`, `apoio`, `grave` ou `doce`), nunca dois sons do mesmo tipo no mesmo frame.
- **Alinhamento ao frame:** impacto cai no transiente; **whoosh** alinha o **pico** (não o início) na troca ou frenagem; pop/clique/ding começam no evento; riser termina seco no impacto.
- **Variação e escalada:** nunca repetir o mesmo arquivo em menos de ~20s; maior impacto reservado ao ápice do gancho; corpo do tutorial limpo e funcional.
- **Nível subordinado à voz:** medir loudness da voz em LUFS e manter SFX entre `-18 dB` e `-12 dB` abaixo da voz, com fade de 1 frame nas pontas para zerar estalos. Trilha musical opcional em `-24 dB` a `-20 dB` com ducking suave.
- **Integração Google Flow Music (PWA Chrome):** quando faltar um SFX específico ou trilha na biblioteca `docs/edicoes-video/_ferramentas/sons/`, conectar ao Chrome com depuração remota (porta 9222, mesmo padrão do LegoLoop, usando mapeamento `aidd-rea` se a interface mudar), gerar o áudio no Google Flow Music, salvar na categoria certa em `_ferramentas/sons/` e atualizar o índice para reuso.

## Perfil
Leia `docs/edicoes-video/_ferramentas/perfis/<perfil>/estilo-som.md` para densidade por trecho, categorias e níveis de referência.

## Scripts
| Script | O que faz | Armadilhas a evitar |
|---|---|---|
| `docs/edicoes-video/_ferramentas/scripts/indexar_sons.py` | Analisa `docs/edicoes-video/_ferramentas/sons/` medindo duração útil (sem silêncio inicial), tempo até o pico e brilho | Pular silêncio inicial para o pico bater no frame exato |
| `docs/edicoes-video/_ferramentas/scripts/mixar_sfx.py` | Mede LUFS da voz, posiciona camadas sem colisão, aplica fades de 1 frame e exporta WAV 48 kHz + preview | Nunca clipar acima de `-1 dBTP`; avisar se som repetir em < 20s |

## Passo a passo
1. Checar status (`ver.py <pasta> status`), ler `estilo-som.md` e atualizar o índice de `docs/edicoes-video/_ferramentas/sons/`.
2. Listar os eventos visíveis do trecho (animações, cliques, zooms rápidos) e escolher os sons por camada; se faltar categoria/trilha, gerar via Google Flow Music (CDP 9222) com confirmação do usuário.
3. Rodar `mixar_sfx.py`, gerar preview com áudio mixado para revisão no VLC e mostrar resumo curto com os IDs `sfxNN`.
4. Ajustar por número (`"sfx12 mais baixo"` = -3 dB, `"sfx05 tira"`, `"troca sfx07"`), gerar versão `_vNN` e anotar aprendizados em `_AGENTS/aprendizados.md`.
5. Aprovado, marcar `sfx=concluido` e sugerir `/clear` e `/legoloop-filmaker`.

## Regras comuns
Leia `skills/legoloop-filmaker/regras-comuns.md` uma vez por sessão.
