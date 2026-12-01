---
name: legoloop-filmaker-iniciar
description: "Abre um novo projeto de vídeo em docs/edicoes-video/, cria _AGENTS/projeto.json, escolhe marca/formato e organiza o briefing sem inventar nada. Use em /legoloop-filmaker-iniciar como primeira etapa."
---

# legoloop-filmaker-iniciar

Abre a pasta do vídeo em `docs/edicoes-video/<AAAA-MM-DD_Nome>/`, registra marca e formato e organiza o briefing. Não analisa mídia nem gera roteiro ainda.

- **Lê:** entrada do usuário, marcas disponíveis em `docs/motion-style/brands/`, perfis em `docs/edicoes-video/_ferramentas/perfis/`, séries em `docs/edicoes-video/_ferramentas/series.md`.
- **Escreve:** `_AGENTS/projeto.json`, `_AGENTS/briefing.md`, `_AGENTS/aprendizados.md` e subpastas vazias (`Brutos/`, `Assets/`, `Docs/`, `Renders/`).
- **Próximo passo:** `/legoloop-filmaker-roteiro` (vídeo narrado/roteirizado) ou `/legoloop-filmaker-preparar` (vídeo já gravado).

## Ofício
- **Conferir pasta:** verificar se o vídeo fica em `docs/edicoes-video/<AAAA-MM-DD_Nome>/`. Se o projeto já tiver `_AGENTS/projeto.json`, nunca sobrescrever: mostrar status e perguntar se é apenas atualização do briefing.
- **Perfil e marca:** perfil padrão `legoloop-dark`; perguntar qual marca de `docs/motion-style/brands/` usar (`legoloop-amber`, `legoloop-esmeralda`, `studio-bi`, `studio-racha` ou nova).
- **Série e aplicativo (`series.md`):** ler `docs/edicoes-video/_ferramentas/series.md`, perguntar a qual série/aplicativo existente o vídeo pertence (ou criar uma nova entrada) e gravar o campo `serie` em `_AGENTS/projeto.json` para que o `render` gere `publicacao.md` e atualize a playlist certa após qualquer `/clear`.
- **Formato e estilo:** escolher um dos 5 estilos de canal dark (`explicativo` 60–90s, `tutorial` 3–10 min, `anatomia` 2–5 min, `caso-de-uso` 2–4 min ou `comparativo` 60–120s), definir nicho/persona para o scroll lock inicial, formato (`16:9` e/ou `9:16`) e resolução alvo (720p ou 1080p).
- **Briefing sem formulário:** pedir em uma frase curta ("Me conta sobre o que é esse vídeo e qualquer direcionamento que você já tenha"). Preservar as palavras e intenção do usuário sem inventar tom, público ou ideia. Organizar em seções (sobre o vídeo, direcionamentos gerais, observações por etapa), omitindo seções vazias.

## Scripts
| Script | O que faz | Armadilhas a evitar |
|---|---|---|
| `docs/edicoes-video/_ferramentas/scripts/ver.py` | Lê e altera `_AGENTS/projeto.json` por seção/id sem abrir o JSON inteiro | Escrita atômica (arquivo temporário + replace) para não corromper o estado |

Na primeira execução real, crie `ver.py` em `docs/edicoes-video/_ferramentas/scripts/`, teste e reaproveite nos próximos vídeos.

## Passo a passo
1. Definir nome da pasta (`AAAA-MM-DD_Nome`), tipo de vídeo, formato e marca (`brands/`).
2. Confirmar criação das subpastas (`Brutos/`, `Assets/`, `Docs/`, `Renders/`, `_AGENTS/`) caso não existam.
3. Coletar briefing livre, salvar em `_AGENTS/briefing.md` e mostrar o resumo para conferência.
4. Gravar `_AGENTS/projeto.json` com `iniciar: "concluido"` e criar `_AGENTS/aprendizados.md` vazio.
5. Informar o que falta colocar em `Brutos/` ou `Docs/` para a próxima etapa e sugerir `/clear` e `/legoloop-filmaker`.

## Regras comuns
Leia `skills/legoloop-filmaker/regras-comuns.md` uma vez por sessão.
