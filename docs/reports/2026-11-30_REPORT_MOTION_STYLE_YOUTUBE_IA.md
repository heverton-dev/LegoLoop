# Relatório — legoloop-motion-style em y7UBiYQfdDI

Data do ciclo: 2026-11-30.
Processo: legoloop-motion-style (skill v1.0.0).
Fonte: https://www.youtube.com/watch?v=y7UBiYQfdDI

## 1. Entrada decodificada

Título da referência: "Eu sempre desistia do YouTube. A IA mudou isso."
Autor: Lucas Leite. Duração: 800,13 s. Amostra local em 854x480 em scratch/raw.
Doze quadros distribuídos a cada 66 s foram examinados um a um.

Estrutura da base: talking-head fixo 16:9, câmera estática com leve push-in.
Luz quente de tungstênio com práticas verde-esmeralda e fundo com profundidade rasa.
O corte acontece por overlay, nunca por troca de câmera.

Três arquetipos de HUD foram isolados.

Arquetipo A: faixa horizontal de cinco cards miniatura com sombra.
Cada card traz rótulo em caixa alta e o item ativo leva acento de cor.
Entrada com slide-up de 16 px e fade, stagger de 70 ms da esquerda para a direita.

Arquetipo B: nuvem de cards de comentário flutuantes ao redor do apresentador.
Cada card tem avatar circular, texto de duas a três linhas e pill de resposta.
Entrada com pop de escala de 0,92 para 1,0 e stagger de 90 ms por profundidade.

Arquetipo C: painel de vidro escuro com borda luminosa.
Traz eyebrow em caixa alta, título com prefixo de mais e fila de chips com selos.
Entrada com slide de 24 px pela direita e glow que cresce em 240 ms.

Hierarquia de movimento: apresentador parado, painel principal, chips filhos, selos.
Curvas: entrada ease-out em 320 ms, saída ease-in em 220 ms, selo com overshoot de 8 %.
Ritmo: novo overlay a cada 2,4 s, casado com o início de cada frase falada.

## 2. Marca aplicada

BRAND.md do LegoLoop em scratch/BRAND.md.
Canal LegoLoop, formato 1920x1080, 30 quadros por segundo.
Fundo #0F172A, texto #F8FAFC, acento #F59E0B com gradiente para #F97316.
Tipografia Montserrat 800, energia energetic, desfoque máximo de 16 px.
Regras de nunca-fazer da marca foram respeitadas na íntegra.

Nenhum texto, logo, marca, nome próprio ou áudio do vídeo de referência foi usado.
Os stems de áudio são cem por cento procedurais.

## 3. Artefatos produzidos

Diretório: docs/motion-style/y7UBiYQfdDI/scratch/

2026-11-30_STYLE_YOUTUBE_IA.json — decodificação estruturada do estilo.
2026-11-30_NOTAS_ESTILO_YOUTUBE_IA.md — notas de estilo alimentadas ao motor.
2026-11-30_ROTEIRO_YOUTUBE_IA.txt — roteiro original em oito linhas.
2026-11-30_SCENE_PLAN_YOUTUBE_IA.json — plano de cenas com tempos verificados.
2026-11-30_AUDIO_MUSIC_YOUTUBE_IA.wav — stem de música em WAV PCM 16 bits 48 kHz.
2026-11-30_AUDIO_SFX_YOUTUBE_IA.wav — stem de efeitos no mesmo formato.
2026-11-30_VIDEO_YOUTUBE_IA.mp4 — vídeo final renderizado.
2026-11-30_MOTION_RECEIPT_YOUTUBE_IA.json — recibo do ciclo.

O plano tem oito cenas e 35,7 s no total.
Toda cena respeita 0,8 s no mínimo e 0,3 s por palavra.

## 4. Prova do vídeo final

ffprobe em scratch/out/output.mp4.

Codec de vídeo H.264 em 1920x1080 a 30 quadros por segundo.
Codec de áudio AAC a 48 mil hertz.
Duração 35,7 s e 773.473 bytes.
O quadro de prova em scratch/out/preview_frame.jpg mostra texto centralizado em Montserrat.

## 5. Auditoria visual

Nota 10,0 na primeira rodada, dentro do teto de duas rodadas.
A nota mínima exigida é 8,0.

## 6. Achados corrigidos no motor

Quatro defeitos reais foram encontrados ao exercitar o processo.
Todos foram corrigidos com ciclo Red-Green e anticorpo registrado.

Achado 1: writeRenderManifestArtifact gravava 23 bytes falsos em output.mp4.
O artefato se chamava vídeo e não era vídeo.
Correção: interface VideoRenderer injetável e implementação remotionRenderer real.
O renderizador instala as dependências, roda npx remotion render e muxa o stem em AAC.
Sem renderizador o motor falha com ErrRenderFailed e nunca grava placeholder.

Achado 2: renderRootTSX não chamava registerRoot.
O bundle gerado não era renderizável pelo Remotion.
Correção: registerRoot(RemotionRoot) passou a ser emitido.

Achado 3: renderRemotionPackageJSON não declarava dependências.
O npm install não instalava nada e o render dependia de estado manual.
Correção: remotion, @remotion/cli, react e react-dom declarados.

Achado 4: a composição não centralizava a cena e não carregava a fonte.
O Sequence do Remotion é camada absoluta e anulava o flex externo.
A fonte da marca caía no serifado padrão do navegador.
Correção: wrapper AbsoluteFill centralizado por cena e carga da fonte antes do primeiro quadro.

Testes Red gravados: TestEngineNaoGravaMP4Placeholder, TestEngineFalhaDeRenderNaoGravaPlaceholder,
TestRenderRootTSXRegistraRoot, TestRenderRemotionPackageJSONDeclaraDependencias,
TestCompositionCentralizaCadaCena e TestCompositionCarregaFonteDaMarca.

## 7. Portões

go test -count=1 ./internal/motion/ — ok.
go test -count=1 ./internal/cli/ -run MotionStyle — ok.
go vet ./internal/motion/ ./internal/cli/ — ok.
gofmt -l internal/motion internal/cli — saída vazia.
go run ./tools/funclen internal — ok.
legoloop validate processos/legoloop-motion-style/pipeline.dag.json — exit 0.

## 8. Estado vermelho do repositório e resolução

go test -count=1 ./... reprova por quatro causas alheias ao motor desta demanda.
Todas foram corrigidas nesta mesma execução, por ordem autorizada.

Causa 1: o contador de skills nativas esperava 71 e a lista real tinha 72.
A skill legoloop-video-feature entrou no cofre e o contador não foi atualizado.
Correção: contador subiu para 72 e a skill passou a constar da lista conferida.

Causa 2: internal/videofeature.ptbrPhoneticRules era global mutável sem justificativa.
A espinha já passava na reavaliação, por registro feito pelo trabalho em andamento.

Causa 3: três Processos ainda usavam o schema legado de manifestos.
legoloop-motion-audit, legoloop-video-explicativo e legoloop-video-feature traziam
versao mais anticorpos e execucoes em vez de schema_version, globais, dominio e sessoes.
Correção: os cinco manifestos migraram para anticorpos.v1 e memoria_execucao.v1,
com assinatura derivada de sha256 do erro e o conteúdo original preservado.

Causa 4: um arquivo gerado em scratch falhava no gofmt da raiz.
Correção: arquivo formatado.

Teste geral do repositório passa com exit 0 depois das quatro correções.

## 9. Composição dos arquetipos com a biblioteca global

O motor passou a montar o bundle com as peças reais de docs/motion-style/library.
A tabela imutável em internal/motion/library.go liga cada arquetipo decodificado à sua peça.

A_lower_third_cards reproduz com CanvasBoardGridScene.
A janela vai de 0,0 s a 8,4 s e traz um card por cena do bloco.

B_social_proof_cloud reproduz com DepthChatBackdropScene.
A janela vai de 8,4 s a 21,0 s com palavra-chave em glow e balões fantasma em profundidade.

C_feature_glass_panel reproduz com BrandScoreCardScene.
A janela vai de 21,0 s a 35,7 s com anel de 100% e critérios com selo de check.

O contrato entre estilo e peça são os nomes dos arquetipos no artefato de estilo.
O parser StyleDecode lê o JSON do artefato e extrai a ordem dos arquetipos.
As cenas do plano viram blocos contíguos, um por arquetipo, com props derivadas dos textos.

Três defeitos novos apareceram ao exercitar a composição e foram corrigidos com TDD.

Achado 5: a URL do import da fonte recebia o nome da família entre aspas.
A fonte da marca não baixava e o texto caía no serifado padrão.
Correção: constante FONT_FAMILY limpa, usada no import e na carga dos pesos.

Achado 6: a faixa de cards descartava a primeira cena do bloco.
O bloco A ficava com um card só, apesar de duas cenas.
Correção: um card por texto do bloco, na ordem das cenas.

Achado 7: a palavra-chave do bloco de chat virava o artigo inicial da frase.
O título grande mostrava "a" em vez de um termo real.
Correção: palavra mais longa da frase, sem pontuação.

Teste Red gravado: TestCompositionImportaFonteComNomeLimpo.

## 10. Limites declarados do resultado

A faixa de cards mostra um card por cena do bloco.
A referência tem cinco cards fixos na faixa.
Os nomes dos arquetipos são o contrato entre o artefato de estilo e a tabela de peças.
