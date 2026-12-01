# Estilo de Câmera — legoloop-dark

Origem: entrevista de canal dark em 2026-11-30. Tendência, não regra.

## Zoom em capturas de tela e aplicativos
- Zoom focado no botão, menu ou código citado na narração: escala entre `1.15x` e `1.60x`, mantendo nitidez em 1080p (entrevista 2026-11-30).
- Transição de zoom suave (curva `power2.inOut`, ~15 a 24 frames em 30fps) para não enjoar quem assiste.
- Retorno ao plano geral (`1.0x`) ao trocar de seção ou mostrar resultado completo.

## Imagens estáticas e slides narrados
- Ken Burns lento e contínuo (`1.00x` → `1.06x` ou pan lateral sutil) para manter vida visual (entrevista 2026-11-30).

## Casamento com animações
- A etapa de câmera sempre roda **depois** das animações prontas: o zoom prepara a entrada ou acompanha a saída dos elementos.

## Podcasts e apresentador (quando houver)
- Alternância de escala leve em jump cuts (`1.0x` ↔ `1.10x`) e detector de rosto YuNet (OpenCV) apenas quando existir rosto em quadro (entrevista 2026-11-30).
