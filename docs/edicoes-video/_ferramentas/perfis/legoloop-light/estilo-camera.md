# Estilo de Câmera — legoloop-light (Studio Apps)

Origem: entrevista e direção de arte Studio Apps em 2026-11-30. Tendência, não regra.

## Zoom em aplicativos claros
- Escala entre `1.15x` e `1.55x` focada no painel, gráfico ou botão citado na narração, preservando nitidez total em 1080p.
- Curva suave `power2.inOut` (~15 a 22 frames em 30fps) e retorno limpo a `1.0x` na troca de tópico.

## Telas estáticas e diagramas
- Movimento contínuo mínimo (`1.00x` → `1.05x`) para manter vida sem cansar a leitura editorial.

## Casamento com animações
- A etapa `camera` sempre roda depois de `motion-render`, casando o início/fim dos zooms com as transições das cenas.
