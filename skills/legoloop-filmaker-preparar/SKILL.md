---
name: legoloop-filmaker-preparar
description: "Inventaria mídia em Brutos/, detecta VFR/FPS real, sincroniza áudio e tela, roda WhisperX na RTX 3050 com tempo por palavra e extrai silêncios e notas de edição. Use em /legoloop-filmaker-preparar."
---

# legoloop-filmaker-preparar

Transforma os arquivos brutos e a narração em dados legíveis pelo agente: inventário técnico, sincronia, transcrição alinhada por palavra (WhisperX), mapa de silêncios e notas de edição. Não corta nem anima nada.

- **Lê:** `Brutos/`, `_AGENTS/narracao/` (se houver), `Docs/` (roteiro), `_AGENTS/briefing.md`.
- **Escreve:** seções `midia`, `transcricao` e `notas_edicao` em `_AGENTS/projeto.json`; arquivos em `_AGENTS/transcricao/` (por frase para o agente e por palavra para scripts).
- **Próximo passo:** `/legoloop-filmaker-cortes`.

Se `iniciar` não estiver `concluido`, pare e sugira concluí-la.

## Ofício
- **GPU e ambiente (primeira vez):** confirmar se `whisperx` está instalado e se `torch.cuda.is_available()` reconhece a RTX 3050 antes de transcrever; se cair em CPU sem aviso, alertar o usuário.
- **Inventário (`ffprobe`):** registrar duração, FPS real (30, 60 ou 29,97), resolução, codec, faixas de áudio e data. Alertar imediatamente se houver **VFR (taxa variável)** em gravações de tela, arquivo ilegível ou FPS divergente entre clipes.
- **Sincronia:** quando houver captura de tela + voz/câmera separadas, alinhar por correlação cruzada de áudio (offset + confiança). Se a confiança for baixa ou a tela não tiver áudio, avisar e pedir marca de referência em vez de chutar.
- **Transcrição WhisperX:** extrair áudio principal em WAV 16 kHz mono; rodar WhisperX com alinhamento forçado por palavra e VAD, passando termos técnicos do briefing/roteiro como contexto.
- **Caça a trechos engolidos:** procurar trechos com energia de áudio e sem palavra transcrita e retranscrevê-los **sem** prompt inicial; sinalizar para a etapa de cortes.
- **Roteiro nunca substitui fala:** usar o roteiro apenas para grafia de nomes próprios e termos técnicos.
- **Silêncios e notas:** mapear pausas > 0,3s (VAD + `silencedetect`). Extrair notas faladas (`"nota de edição" ... "fim da nota"`) com início/fim completos e unir às notas `[NOTA: ...]` vindas do roteiro.
- **Saída enxuta para o agente:** gerar transcrição resumida **por frase** com timecode e pausas; manter o JSON por palavra exclusivo para os scripts.

## Scripts
| Script | O que faz | Armadilhas a evitar |
|---|---|---|
| `docs/edicoes-video/_ferramentas/scripts/preparar_midia.py` | Roda `ffprobe`, detecta VFR/FPS, extrai WAV 16 kHz, faz sync por correlação e mapeia silêncios | Nunca misturar 29,97 com 30; alertar VFR em captura de tela |
| `docs/edicoes-video/_ferramentas/scripts/transcrever_whisperx.py` | Executa WhisperX na GPU RTX 3050, gera JSON por palavra e resumo por frase, e retranscreve lacunas com áudio | Confirmar CUDA ativo; evitar alucinação de contexto em takes repetidos |

## Passo a passo
1. Checar status (`ver.py <pasta> status`) e verificar se `whisperx` já está instalado (pedir confirmação antes de instalar se faltar).
2. Rodar inventário (`ffprobe`) e apresentar alertas técnicos (VFR, FPS diferente, falta de áudio).
3. Executar sincronia (quando houver múltiplas fontes), WhisperX e extração de silêncios e notas de edição.
4. Mostrar resumo curto: arquivos inventariados, duração total, notas encontradas e eventuais trechos com alerta.
5. Marcar `preparar=concluido` após conferência, anotar aprendizados e sugerir `/clear` e `/legoloop-filmaker`.

## Regras comuns
Leia `skills/legoloop-filmaker/regras-comuns.md` uma vez por sessão.
