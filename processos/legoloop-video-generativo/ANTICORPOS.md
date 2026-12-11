# Anticorpos — `legoloop-video-generativo`

- **AC-VGE-001 (Cota só com aprovação):** Nunca gastar cota de Flow, Vids ou Muse sem `cota_verificada: true` no intake e sem a aprovação humana do rascunho. O nó `e05_aprovar_rascunho` fica antes do áudio e das cenas.
- **AC-VGE-002 (Um falante por cena):** Cada cena tem no máximo 1 falante e dura de 6 a 10 s (`AC-VID-006`). O nó `e02_roteiro` recusa o roteiro que viola isso.
- **AC-VGE-003 (Proporção nativa):** Todo keyframe tem a resolução exata do backend (`AC-VID-001`). O nó `e04_keyframes` lê o cabeçalho do PNG e recusa a diferença.
- **AC-VGE-004 (Roteiro sem quebra):** O roteiro não pede câmera 360°, texto dentro da cena, objeto trocando de mão nem fragmentos pequenos em movimento. O nó `e02_roteiro` procura esses termos.
- **AC-VGE-005 (QC antes da cadeia):** Nenhuma cena entra na montagem sem `qc-NN.ir.json` com `status: APPROVED` (`AC-VID-003` e `AC-VID-008`). O nó `e09_montar` recusa cena reprovada.
- **AC-VGE-006 (Três tentativas):** Cada cena tem no máximo 3 tentativas. Na quarta, pare e entregue o diagnóstico. O nó `e07_cenas` recusa `tentativas` maior que 3.
- **AC-VGE-007 (Local não gera difusão):** O backend `local` só renderiza cena determinística. O nó `e01_intake` recusa `local` com `precisa_difusao`.
- **AC-VGE-008 (Prompt âncora no Muse):** No backend `muse`, o prompt começa com `Anime EXATAMENTE a imagem anexa` (`AC-VID-010`). O nó `e07_cenas` confere o prefixo.
