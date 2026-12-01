# Motion Mapa v01 — Studio Ponto (`legoloop-light`)

Perfil: `legoloop-light` (Light Minimalista, `#F8F9FA`, WCAG AAA, zero emojis)
Marca: `studio-ponto` (`docs/motion-style/brands/studio-ponto.json`). Acento `#FACC15` só em fundo sólido ou borda; texto sempre escuro.
FPS: `30` · Total: `86,83 s` (`2605` frames) = vinheta 1,8 s + corte 85,03 s
Gancho: `0:00–0:13,37` (vinheta + `s001–s003`). Fechamento: a partir de `1:17,87` (`s018–s019`).
Tempos na linha do tempo da sequência (com a vinheta), gerados por `fala_sequencia.py` sobre `cortes_v01.json`.
Cada limite de cena cai no início do clipe seguinte, no tempo exato do corte.

## Mapa de cenas

| ID | Frames | Seg. | Cena Remotion | Via | Formato | Conceito e câmera |
|---|---|---|---|---|---|---|
| `mo00` | 0–54 | — | `StudioAppsBlockIntro` | reutilizar | tela cheia | Vinheta modular de 1,8 s. Câmera 1,00x a 1,03x. |
| `mo01` | 54–229 | s001 | `ChaosCardsHook` | releitura | tela cheia | Cartão de ponto de papel, calculadora e planilha flutuam. Chips: Horas extras (1,98 s), Intervalo (3,2 s), Adicional noturno (4,6 s). Câmera 1,00x a 1,06x. |
| `mo02` | 229–342 | s002 | `TimelineScene` | releitura | tela cheia | Linha do dia com 4 batidas. Uma falta (7,9 s) e o Banco de horas sai errado (11,0 s). Câmera: zoom 1,25x na batida faltando. |
| `mo03` | 342–401 | s003 | `EditorialObjectReveal` | releitura | tela cheia | Revelação do logo Studio Ponto (`icon.svg`, squircle dourado, borda 1 px). **Studio** `900` e **Ponto** `300`. Câmera: push-in 1,08x. |
| `mo04` | 401–505 | s004 | `AppScreenShowcase` | reutilizar | captura real | Aba Bater Ponto, relógio ao vivo, clique único em Registrar Entrada (16,4 s). Câmera: zoom 1,35x no botão. |
| `mo05` | 505–717 | s005 | `AppScreenShowcase` | reutilizar | captura real | 4 cliques: Entrada 16,98 s, Início 17,74 s, Fim 19,16 s, Saída 20,08 s. O botão muda de rótulo e os 4 cartões se preenchem. Câmera: zoom 1,30x no botão, volta a 1,0x nos cartões. |
| `mo06` | 717–814 | s006–s007 | `AppScreenShowcase` | reutilizar | sobreposição transparente | Callout mono sobre a captura: Sem intervalo → Saída direta (26,4 s). Câmera: zoom 1,40x no botão. |
| `mo07` | 814–960 | s008 | `TerminalKPIScene` | releitura | tela cheia | 3 KPIs fictícios: Banco de horas (27,6 s), Noturno (29,5 s), Valor estimado (31,0 s). Câmera 1,00x a 1,05x. |
| `mo08` | 960–1076 | s009 | `Cards3DScene` | releitura | tela cheia | 6 cartões em escalonado: 5x2, 6x1, 12x36, 24x72, Doméstica LC 150, Autônomo (a lista fica só na tela). Gatilho "6 escalas" 34,9 s. |
| `mo09` | 1076–1280 | s010 | `TimelineScene` | releitura | tela cheia | Faixa 22h–05h. O relógio mostra 60 min virando 52 min 30 s (fator 60/52,5) e o adicional de 20%. Gatilhos: "22 a 5" 37,5 s, "52 minutos" 40,7 s. Câmera: zoom 1,30x na faixa. |
| `mo10` | 1280–1412 | s011 | `TimelineScene` | releitura | tela cheia | Régua de tolerância: 10 min do artigo 58 absorvem a variação e o selo mostra "dentro da tolerância". Câmera: zoom 1,25x no selo. |
| `mo11` | 1412–1540 | s012 | `SplitCompareCardsScene` | releitura | tela cheia | Dois cartões +50% e +100% ligados ao campo Valor hora (valor fictício). Câmera 1,00x a 1,05x. |
| `mo12` | 1540–1631 | s013 | `AppScreenShowcase` | reutilizar | captura real | Aba Espelho Mensal: tabela do mês e edição de batida esquecida. Câmera: zoom 1,25x na linha editada. |
| `mo13` | 1631–1810 | s014 | `Cards3DScene` | releitura | tela cheia | 3 arquivos saem do espelho: PDF (prévia em modal), folha em branco, CSV decimal. Ícones SVG, sem emoji. Gatilhos: PDF 55,3 s, CSV 58,3 s. |
| `mo14` | 1810–1964 | s015 | `FeatureMobileShowcase` | releitura | captura real | Celular abre `/p/{token}` sem login. Selo Comprovante Público Verificado e SHA-256. Botão WhatsApp envia. Token fictício. Câmera: zoom 1,35x no selo e depois no botão. |
| `mo15` | 1964–2126 | s016 | `FeatureMobileShowcase` | releitura | tela cheia | Trio computador, tablet e celular PWA, alternando tema claro e escuro. A troca de tema é o evento (68,6 s, "PWA"). |
| `mo16` | 2126–2336 | s017 | `DagFlowScene` | releitura | tela cheia | Binário único Go → interface embarcada → login único Studio Apps. Gatilhos: 72,9 s, 74,7 s, 75,8 s. Câmera: travelling lateral até 1,10x. |
| `mo17` | 2336–2605 | s018–s019 | `OutroLogoScene` | reutilizar | tela cheia | Frase "Menos conta de cabeça, mais jornada comprovada" (77,95 s). Depois logo Studio Ponto (borda 1 px), Studio Apps, badge STUDIO APPS • TRABALHO • v5.0.0 e `ponto.vpsconexao.org` (83,5 s). Câmera: push-in 1,05x e trava no domínio. |

## Regras aplicadas
- Nenhuma cena passa de 3 s parada: cada uma tem pelo menos um micro-evento (zoom, clique, chip, troca de tema).
- Todas as cenas funcionam em Light e Dark com contraste >= 7:1 (`auditar_wcag.py` roda no `motion-render`).
- Sem borda espessa unilateral em cartões. Sem emojis.
- Nenhuma tela mostra a senha padrão do admin nem token real.

## Ativos para a etapa `assets`
1. Logo `web/icon.svg` do zip e `logoPath` em `studio-ponto.json`.
2. Capturas reais, com dados fictícios: Bater Ponto (4 estados do botão), Escala & PDF, modal de prévia do PDF, Espelho Mensal, link público `/p/{token}` no celular, PWA em 3 dispositivos nos temas claro e escuro.
3. Ícones SVG para PDF, folha em branco, CSV e WhatsApp.

## Avisos
- Seg. `s007` e `s016`: o texto do ASR diverge do roteiro (marcadores `m01`, `m02`). O mapa segue o roteiro aprovado.
