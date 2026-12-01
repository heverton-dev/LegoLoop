---
name: legoloop-filmaker-camera
description: "Calcula e aplica movimentos de câmera (zoom em elementos da tela/apps, Ken Burns em imagens e YuNet em podcasts) casados com as animações prontas. Use em /legoloop-filmaker-camera após motion-render."
---

# legoloop-filmaker-camera

Aplica movimentos de câmera e zoom dinâmico **depois** das animações prontas, casando aceleração, foco em tela e retorno ao plano geral com a fala e as entradas de motion.

- **Lê:** seções `cortes` e `motions` (intenções de câmera e tempos das animações) em `_AGENTS/projeto.json`, `docs/edicoes-video/_ferramentas/perfis/<perfil>/estilo-camera.md`.
- **Escreve:** seção `camera` (`cam01`, `cam02`... com tipo, escala, alvo XY, curva e frames) em `_AGENTS/projeto.json` e preview por trecho em `_AGENTS/renders/camera/`.
- **Próximo passo:** `/legoloop-filmaker-sfx`.

Se `motion_render` não estiver `concluido` (para o trecho escolhido), pare e sugira concluí-la.

## Ofício
- **Canal dark e tutoriais de tela:** foco principal em **zoom guiado em elementos da interface** (botões, painéis, linhas de código citadas na narração) com escala `1.15x`–`1.60x`, curva suave (`power2.inOut`, 15–24 frames) e retorno ao plano geral (`1.0x`) na troca de assunto.
- **Imagens estáticas e slides:** aplicar Ken Burns contínuo e sutil (`1.00x` → `1.06x` ou pan lateral leve) para eliminar quadros congelados.
- **Casamento com animações:** a câmera acelera levemente antes de uma animação entrar e acompanha a direção de saída; sob animação em tela cheia, não desperdiçar movimento invisível.
- **Podcasts e apresentador (quando houver rosto):** alternância sutil em jump cuts (`1.0x` ↔ `1.10x`) e rastreio de rosto local com YuNet (OpenCV) apenas nos trechos com câmera humana.
- **Contas no script:** o agente define a intenção (`cam01`: dar zoom no botão Exportar em `01:14`–`01:21`); o script calcula coordenadas normalizadas, interpolação suave por frame e filtro FFmpeg/Remotion sem trepidação.

## Perfil
Leia `docs/edicoes-video/_ferramentas/perfis/<perfil>/estilo-camera.md` antes de calcular escalas e durações.

## Scripts
| Script | O que faz | Armadilhas a evitar |
|---|---|---|
| `docs/edicoes-video/_ferramentas/scripts/aplicar_camera.py` | Gera curvas de zoom/pan suaves (e detecção YuNet opcional) em frames inteiros e renderiza preview do trecho | Evitar jitter (tremor) em `zoompan` do FFmpeg usando supersampling ou cálculo em ponto flutuante; nunca sair da borda do quadro |

## Passo a passo
1. Checar status (`ver.py <pasta> status`), ler `estilo-camera.md` e escolher o trecho (ou vídeo inteiro).
2. Mapear cada movimento (`cam01`, `cam02`...) alinhado às intenções do `motion-mapa` e às falas do tutorial.
3. Rodar `aplicar_camera.py` gerando preview rascunho em `_AGENTS/renders/camera/` (versão `_vNN`) para conferência no VLC ou Remotion Studio.
4. Receber ajustes por ID (`"cam04 menos zoom"`, `"cam07 segura mais 2s"`), gerar nova versão e anotar aprendizados em `_AGENTS/aprendizados.md`.
5. Aprovado todo o vídeo, marcar `camera=concluido` e sugerir `/clear` e `/legoloop-filmaker`.

## Regras comuns
Leia `skills/legoloop-filmaker/regras-comuns.md` uma vez por sessão.
