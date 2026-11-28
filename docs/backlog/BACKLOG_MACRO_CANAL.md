# Backlog: Macroprocesso de criação de canal (identidade para qualquer rede)

Data: 2026-11-28. Origem: pergunta do usuário na entrevista de "Elevar Etapas a Processos". Status: FUTURO, para lapidar com `legoloop-ciclo` próprio. Nome provisório: `legoloop-canal` (Lei #15 decide).

## Ideia do usuário
Criar o canal antes dos vídeos: nome, logo, banner, descrições, para YouTube, Instagram, LinkedIn, TikTok e outras redes. Cada rede tem tamanho de logo, tamanho de banner, tipo de descrição, bio e formatos de vídeo (16:9 e 9:16 Shorts).

## O que existe no projeto original (proj--historias-palitos)
- `processo/KIT_DE_CANAL.md`: 8 etapas. Nomes (6 candidatos e 3 variantes de @), núcleo (promessa, tagline, tom, pilares, símbolo, paleta, fontes), adaptadores por rede, imagens-base no Flow sem texto, montagem por código, conferência de limites, aprovação A2UI, criação das contas sempre pelo usuário.
- `ferramentas/canal.py` (`textos` e `imagens`), `ferramentas/redes.json` (limites e tamanhos de YouTube, Instagram, TikTok e LinkedIn; quase tudo "não verificado" em página oficial), `canal/bilhoes-em-jogo/` (caso real).
- Regras: sem texto gerado por IA nas imagens, símbolo legível em 98 px, mesmo nome e @ em todas as redes. Página pública 404 não prova @ livre; só o formulário de cadastro prova.
- `ferramentas/onboarding.py`: confere, instala (winget, brew, apt) e testa dependências. Referência útil para o pré-voo.

## O que existe hoje no LegoLoop
- `internal/video/distribuicao/canal.go` e `canal_imagens.go`, com a CLI `legoloop video-distribuicao canal textos|imagens`. Cobrem `textos.json`, `colar.md`, limites por rede e imagens finais.
- Fora do código atual: nomes e disponibilidade do @, núcleo guiado, prompts de imagem-base no Flow, aprovação por cartões, redes além das quatro do catálogo.
- Atenção: o MAPA_MACRO (Etapa 10) atribui o kit de canal ao `legoloop-canal-redc`. Isso está errado. O `legoloop-canal-redc` faz engenharia reversa de canais virais existentes (SKILL.md).

## Decisão de desenho proposta
- Ciclo de vida diferente: o canal nasce uma vez; o vídeo nasce N vezes. Por isso é um Macroprocesso separado, e não parte do `legoloop-video-animado`.
- Contrato entre os dois: o canal entrega `marca.json`, `textos.json`, logo e imagens. O `legoloop-video-roteiro-entrevista` consome `marca.json`.
- O código de `internal/video/distribuicao/canal*.go` fica como semente e não muda nesta iniciativa.

## Para o ciclo do canal
- REA completa do original (todos os arquivos de `processo/`, `ferramentas/` e `canal/`) antes de qualquer código.
- Lista de redes e tamanhos verificados em página oficial; o catalogo de redes passa a ser dado versionado.
- Processos candidatos: nomes, núcleo, adaptadores, imagens-base, montagem, aprovação.
- Cada Processo com pré-voo, Stop-Gate, três vias e sistemas Windows, Linux e macOS.
