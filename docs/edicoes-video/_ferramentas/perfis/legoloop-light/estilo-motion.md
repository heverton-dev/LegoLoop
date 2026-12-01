# Estilo de Motion — legoloop-light (Studio Apps)

Origem: `BRAND_GUIDE_STUDIO_APPS.md` e direcionamento do usuário em 2026-11-30. Tendência, não regra.

## §0 Vinheta de abertura padrão (1,5s a 2,0s)
- Todo vídeo do canal Studio Apps abre com a vinheta modular `StudioAppsBlockIntro` (~54 frames em 30fps = 1,8s) sobre fundo `#F8F9FA`:
  1. Squircle `#09090B` aparece limpo (frames 0–10).
  2. Os 4 módulos entram em sequência rápida (`#96A0F8`, `#5EEAD4`, `#FCD34D`) encaixando na grade interna.
  3. O 4º módulo (`#FDA4AF`) encaixa por último rotacionado a 45° e trava no lugar com micro-overshoot preciso.
  4. O símbolo desliza suave para a esquerda revelando **Studio** (`900`) **Apps** (`300`), segura limpo e entrega para o gancho.

## §1 Velocidade e duração
- Entradas precisas e limpas: 10 a 16 frames em 30fps (sensação de encaixe modular suíço).
- Saídas curtas: 8 a 10 frames em 30fps.

## §2 Curvas e overshoot
- Curvas `expo.out` / `power3.out` em entradas; spring firme e controlado (sem balanço excessivo) no encaixe de blocos.
- Nunca usar brilho neon, partículas pesadas ou sombras 3D difusas.

## §3 Movimento secundário e cena
- Grade arquitetônica sutil (`#E4E4E7`) sobre `#F8F9FA` como textura editorial leve.
- Telas de aplicativos claros molduradas em janelas `#FFFFFF` com borda `1px solid #E4E4E7` e sombra mínima de elevação.

## §4 Densidade por trecho
- Vinheta (0–1,8s): encaixe modular rápido do logo Studio Apps.
- Gancho (primeiros 15–25s): ritmo ágil, tipografia `Inter` forte em `#09090B` e destaques nos 4 acentos modulares.
- Corpo (tutoriais/apps): limpo, foco total na interface clara do aplicativo com sobreposições precisas.
- Fechamento: tela final clara com logo horizontal Studio Apps + URL `hevertonperes.org` / domínio do app.

## Regras permanentes (aprendizados do Studio Ponto, 2026-12-01)
- Capturas de tela de app entram sempre em mockup de dispositivo (`docs/motion-style/library/DeviceMockups.tsx`: desktop/notebook, tablet horizontal e vertical, celular horizontal e vertical). Tela com a proporcao da captura, sem recorte.
- Camera no motion-render: so deriva 1.00x a 1.02x. Zoom pontual fica na etapa camera e nunca corta nem cobre informacao. Destaque de elemento usa `FocusRing`.
- Selo/badge em uma linha (`white-space: nowrap`); texto nunca transborda a moldura; nada fora da area segura (margem 40 px).
- Nenhum card em branco: todo card exibe conteudo real e legivel.
- Fechamento padrao Studio Apps: logo do app + icone Studio Apps, wordmark, linha de plataformas, pilula do dominio e linha `SUITE STUDIO APPS - hevertonperes.org - LICENCA MIT`.
- Dominio do app: conferir em `STATUS_PUBLICACAO_MULTI_LAUNCHER.md`, nunca no pacote.
- Antes de renderizar, rodar o Guard (`audit=true`) nos quadros finais de cada cena: zero QUEBRA, TRANSBORDA e FORA_DA_AREA.
