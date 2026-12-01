---
name: legoloop-filmaker
description: "Skill mestra do Processo de edição de vídeo para canal dark no LegoLoop: mostra o estado do vídeo (etapas, trechos, pendências, alertas e aprendizados) e abre a skill da etapa certa. Também aplica aprendizados acumulados (/legoloop-filmaker aprendizados). Use em /legoloop-filmaker ao iniciar ou retomar um vídeo ou após /clear."
---

# legoloop-filmaker

Processo completo de 10 etapas:
`iniciar` → `roteiro` → `preparar` → `cortes` → `motion-mapa` → `assets` → `motion-render` → `camera` → `sfx` → `render`

Antes de tudo, leia `skills/legoloop-filmaker/regras-comuns.md` uma vez por sessão.

## /legoloop-filmaker
1. **Sem projeto:** se não existir `_AGENTS/projeto.json` na pasta do vídeo (em `docs/edicoes-video/<AAAA-MM-DD_Nome>/`), informe que o vídeo ainda não foi iniciado e ofereça abrir `/legoloop-filmaker-iniciar`. Se o usuário não indicou qual pasta em `docs/edicoes-video/`, liste as pastas existentes e pergunte qual vídeo abrir.
2. **Status:** execute `python docs/edicoes-video/_ferramentas/scripts/ver.py <pasta> status` (se o script ainda não existir, leia o resumo de `_AGENTS/projeto.json`) e mostre de forma curta:
   - etapa atual e concluídas;
   - progresso por trecho (quando aplicável);
   - pendências abertas e alertas de desatualização (ex.: corte mudou depois do `motion-mapa`);
   - quantidade de aprendizados anotados em `_AGENTS/aprendizados.md`.
3. **Próximo passo:** indique a próxima etapa lógica e pergunte se o usuário quer seguir. Com o "sim", abra a skill da etapa (`skills/legoloop-filmaker-<etapa>/SKILL.md`) e siga as instruções dela:
   - etapa `aguardando_aprovacao`: o próximo passo é continuar a revisão dessa mesma etapa, nunca pular;
   - etapa opcional (`roteiro` em vídeo já gravado sem narração sintética): pode marcar `nao_precisa` com confirmação do usuário;
   - alerta de desatualização: apresente primeiro o que precisa ser refeito e aguarde decisão;
   - pedido explícito de trecho ("sim, só o gancho" ou "até 03:00"): abra a etapa passando o recorte.
4. **Uma etapa por vez:** nunca encadeie etapas automaticamente. Ao concluir cada etapa, retorne ao ponto salvo e sugira `/clear` e `/legoloop-filmaker`.

## /legoloop-filmaker aprendizados
Siga a seção 5 de `regras-comuns.md`: leia os itens `- [ ]` de `_AGENTS/aprendizados.md`, proponha o destino (perfil, skill da etapa ou regras comuns), aguarde o filtro do usuário, grave apenas o aprovado e marque as linhas.

## Regras
- Esta skill é apenas a recepcionista: não edita áudio, vídeo nem código Remotion diretamente.
- Nunca mover, renomear ou apagar arquivos originais do projeto.
- Manter respostas curtas, objetivas e em português (PT-BR).
