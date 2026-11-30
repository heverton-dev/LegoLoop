# Espelho Canônico — Processo legoloop-video-feature

Sessão da concepção: `a5e7def5-cafe-4089-9bb9-ac7eb1edecea` (consolidado a partir do alinhamento prático com o usuário).
Status: consolidado; aguarda a conferência humana no Stop-Gate 01.

## resultado_esperado

Criação e canonização do processo `legoloop-video-feature` para geração automatizada de vídeos curtos em formato vertical (9:16 - 1080x1920) de 15 a 30 segundos.
O processo foca em UMA funcionalidade individual por execução (ex.: cadastro de Pix, divisão de contas, filtro de dados).
A estrutura narrativa segue rigorosamente três atos:
1. Gancho/Dor (3-5s): Pergunta provocativa com tipografia cinética impactante.
2. Demonstração em Tela Mobile (10-15s): Captura da interface responsiva real do app em viewport de smartphone (390x844), com cursor simulando toques reais e zoom na funcionalidade.
3. Desfecho e CTA (3-5s): Logotipo oficial imponente em squircle, indicação do link de acesso direto e chamada à ação.
O processo entrega o pacote completo 5 de 5: motor Go hermético (`internal/videofeature`), CLI `legoloop video-feature`, DAG em `processos/legoloop-video-feature/`, Skill em `skills/legoloop-video-feature/`, manual e livro.

## quem_se_beneficia

Criadores de conteúdo e operadores de marketing de produto que publicam no Instagram Reels, TikTok, YouTube Shorts e WhatsApp Stories.
Usuários finais que consomem vídeos rápidos no celular e querem aprender uma funcionalidade sem assistir a um tutorial longo de computador.

## por_que_agora

O teste prático comprovou que comprimir um vídeo explicativo de 1 minuto feito para desktop 16:9 em formatos verticais gera distorção e baixa qualidade visual.
A especialização do `legoloop-video-explicativo` em 16:9 (onde ficou perfeito) e a criação do `legoloop-video-feature` em 9:16 vertical nativo resolve a presença em todas as redes sociais sem comprometer o design.

## criterio_de_sucesso

1. O comando `legoloop video-feature studio-racha --feature pix` gera o vídeo `feature-studio-racha-pix.mp4` em 9:16 (1080x1920) com 30 fps e duração ≤ 30s.
2. A tela do aplicativo é capturada em viewport mobile (390x844) sem barras laterais pretas e sem deformações.
3. A taxa de acerto de pronúncia na narração neural Edge-TTS é de 100% (sem siglas soletradas erradas).
4. O áudio possui ducking suave entre narração, trilha de fundo e efeitos sonoros.
5. Cobertura de testes unitários do pacote `internal/videofeature` ≥ 90% com `funclen` ≤ 35 linhas.
6. O processo passa no teste de canonização 5 de 5 do LegoLoop.

## restricoes_inegociaveis

1. Foco exclusivo no formato 9:16 vertical nativo (1080x1920).
2. Não alterar o processo `legoloop-video-explicativo` nem seus contratos 16:9 existentes.
3. Zero stubs, zero funções vazias e zero mocks não-herméticos.
4. Cumprimento rigoroso do protocolo STE-PT e governança LegoLoop.
