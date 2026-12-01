---
name: legoloop-filmaker-roteiro
description: "Cria ou revisa o roteiro em texto do vídeo e gera a narração em áudio com Edge-TTS (Thalita, Antonio ou Francisca) para vídeos narrados ou tutoriais dark. Use em /legoloop-filmaker-roteiro após iniciar."
---

# legoloop-filmaker-roteiro

Escreve ou refina o roteiro em texto e sintetiza a narração com Edge-TTS quando o vídeo usa voz sintética. Se o vídeo já tiver voz humana gravada em `Brutos/`, marque esta etapa como `nao_precisa` com confirmação do usuário.

- **Lê:** `_AGENTS/briefing.md`, `Docs/` (rascunhos existentes), `docs/motion-style/pronuncia_ptbr.json`, `docs/edicoes-video/_ferramentas/perfis/<perfil>/estilo-cortes.md`.
- **Escreve:** `Docs/roteiro_vNN.md`, `_AGENTS/narracao/voz_vNN.wav` (48 kHz) e seção `roteiro` em `_AGENTS/projeto.json`.
- **Próximo passo:** `/legoloop-filmaker-preparar`.

Se `iniciar` não estiver `concluido`, pare e sugira concluí-la.

## Ofício
- **Estrutura de canal dark (5 estilos):** adaptar o roteiro ao estilo escolhido — `explicativo` (o que é: dor → solução → dispositivos → CTA), `tutorial` (como usar: passo a passo), `anatomia` (como funciona: motor/API), `caso-de-uso` (na prática: dor do nicho resolvida) ou `comparativo` (antes vs depois). Sempre abrir com **scroll lock** nos primeiros 1–3s atacando a dor exata da persona do nicho.
- **Texto falável:** frases curtas, pontuação que guie a respiração da voz sintética e glossário fonético aplicado de `docs/motion-style/pronuncia_ptbr.json` para termos técnicos em inglês/siglas.
- **Notas de edição no roteiro:** usar `[NOTA: ...]` no texto para instruir cortes, zoom ou motion; o script remove todas as tags `[NOTA: ...]` antes de enviar ao Edge-TTS e salva cada nota no estado do vídeo.
- **Vozes Edge-TTS permitidas:** `pt-BR-ThalitaMultilingualNeural` (Thalita), `pt-BR-AntonioNeural` (Antonio) ou `pt-BR-FranciscaNeural` (Francisca). Perguntar qual voz usar ou adotar a do briefing.
- **Aprovação antes da síntese:** aprovar o texto do roteiro no chat antes de gerar o áudio WAV final.

## Scripts
| Script | O que faz | Armadilhas a evitar |
|---|---|---|
| `docs/edicoes-video/_ferramentas/scripts/narrar_edgetts.py` | Limpa `[NOTA: ...]`, aplica `pronuncia_ptbr.json`, sintetiza seções via `edge_tts` e exporta WAV 48 kHz normalizado | Não enviar tags `[NOTA: ...]` para a fala; preservar versão `_v01`, `_v02` sem sobrescrever; verificar cortes de sílaba no final de seção |

## Passo a passo
1. Conferir status (`ver.py <pasta> status`) e confirmar se o vídeo usa narração Edge-TTS ou voz gravada.
2. Escrever ou revisar o roteiro em `Docs/roteiro_v01.md` a partir do briefing e submeter o texto para aprovação no chat.
3. Após texto aprovado, sintetizar a narração com Edge-TTS na voz escolhida, gerando `_AGENTS/narracao/voz_v01.wav` e salvando as notas `[NOTA: ...]` em `_AGENTS/projeto.json`.
4. Pedir ao usuário que ouça a narração no VLC e aponte ajustes de pronúncia, velocidade ou pausa.
5. Ao aprovar, marcar `roteiro=concluido`, registrar aprendizados em `_AGENTS/aprendizados.md` e sugerir `/clear` e `/legoloop-filmaker`.

## Regras comuns
Leia `skills/legoloop-filmaker/regras-comuns.md` uma vez por sessão.
