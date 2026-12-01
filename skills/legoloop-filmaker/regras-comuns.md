# Regras comuns das skills `legoloop-filmaker-*`

Lidas uma vez por sessão por todas as skills do Processo `legoloop-filmaker`. Mudou uma regra geral? Mude aqui, nunca em cada skill isolada.

- **Repositório universal de vídeos:** `docs/edicoes-video/<AAAA-MM-DD_Nome>/`
- **Pasta de trabalho do agente no vídeo:** `_AGENTS/` (nunca `_CLAUDE/`)
- **Ferramentas compartilhadas:** `docs/edicoes-video/_ferramentas/` (`scripts/`, `perfis/`, `sons/`)
- **Biblioteca Remotion existente:** `docs/motion-style/library/` (34 cenas TSX + `catalog.json` + `theme.tsx`) e marcas em `docs/motion-style/brands/`
- **Ambiente verificado:** Python dedicado `docs/edicoes-video/_ferramentas/.venv/Scripts/python.exe` (Python 3.12.14, `torch==2.8.0+cu126` com `CUDA: True` na RTX 3050, `whisperx==3.8.6`, `edge-tts==7.4.2`), FFmpeg 7.1, Node 26 (`npx remotion studio`), VLC (`C:\Program Files\VideoLAN\VLC\vlc.exe`)

## 1. Conversa e segurança
- Falar em português (PT-BR), de forma curta, direta e sem jargão sem explicar.
- Nunca mover, renomear ou apagar arquivos originais do vídeo ou projeto. Tudo o que o agente gera fica em `_AGENTS/` ou `Renders/`.
- Nunca sobrescrever arquivo já entregue (render, corte, áudio): sempre gerar versão nova (`_v01`, `_v02`, `_v03`).
- Apagar algo só movendo para `_AGENTS/espera/` para o usuário remover depois.

## 2. Estado do vídeo sem ler inteiro
O `_AGENTS/projeto.json` cresce muito ao longo das 10 etapas. Ler e alterar sempre pelo script de estado (`docs/edicoes-video/_ferramentas/scripts/ver.py`, criado na primeira execução):
- `python docs/edicoes-video/_ferramentas/scripts/ver.py <pasta> status` mostra etapas, trechos, pendências e alertas;
- `python docs/edicoes-video/_ferramentas/scripts/ver.py <pasta> <seção>` mostra o resumo do seção (`midia`, `roteiro`, `cortes`, `motions`, `camera`, `sfx`, `render`);
- `--item <id>` lê um item estável (`s001`, `mo04`, `cam07`, `sfx12`);
- `--set <caminho> <valor>` altera campo avulso;
- `--etapa <etapa>=<status>` atualiza o status (`pendente`, `em_andamento`, `aguardando_aprovacao`, `concluido`, `nao_precisa`);
- `--pendencia <etapa> "<texto>"` registra pendência e `--resolver <id>` encerra.

## 3. Caderno de aprendizados (`_AGENTS/aprendizados.md`)
Anotar na hora, durante a revisão de qualquer etapa, toda correção, elogio ou preferência que vale para outros vídeos:
- "zoom mais sutil", "esse SFX ficou ótimo": **anota**;
- "tira essa frase": **não anota** (é específico deste vídeo);
- na dúvida, anota com `(talvez só deste vídeo)`.

Formato: `- [ ] <etapa> · <o que foi pedido, com contexto> · <dd/mm>`.
Depois de aplicado: `- [x] … → <onde entrou>`; só daquele vídeo: `- [-] …`. Nunca apagar linhas.
Anotar não é mudar: as skills e o perfil só mudam quando o usuário pedir (`/legoloop-filmaker aprendizados`).

## 4. Trechos, ponto salvo e fechamento de etapa
- Roteiro, cortes e `motion-mapa` olham o vídeo inteiro para manter narrativa e ritmo coesos.
- `motion-render`, `camera`, `sfx` e `render` podem rodar por trecho ("gancho", "até 03:00", "resto") em vídeos longos; cada trecho lê os anteriores para não repetir fórmula.
- **Ponto salvo:** etapa ou trecho concluído, revisões aplicadas e entrega gerada (preview no Remotion Studio ou MP4 para VLC). Só então sugerir `/clear` e `/legoloop-filmaker`.
- **Pendência:** pedido ainda não aplicado fica anotado no estado e aparece no status até ser resolvido. Nunca sugerir `/clear` com revisão pendente não registrada.
- **Fechar etapa:** marcar `concluido`, informar quantos aprendizados ficaram anotados e sugerir `/clear` e `/legoloop-filmaker`.

## 5. Aplicar aprendizados (`/legoloop-filmaker aprendizados`)
1. Ler linhas `- [ ]` em `_AGENTS/aprendizados.md`.
2. Propor onde cada item entra: gosto vai ao perfil (`docs/edicoes-video/_ferramentas/perfis/<perfil>/`), ofício de uma etapa vai à skill da etapa (`skills/legoloop-filmaker-<etapa>/SKILL.md`), regra geral vem para este arquivo.
3. O usuário filtra; gravar só o aprovado e marcar cada linha no caderno.

## 6. Padrões técnicos e visuais fixos
- Taxa de quadros: sempre usar a taxa real da mídia (30, 60 ou 29,97 fps), convertendo segundos para frames inteiros em uma função única.
- Fades de áudio: 1 frame nas pontas de cada clipe de voz e SFX e crossfade de 2 frames entre cortes para eliminar estalos.
- Revisão: Caminho C — preview interativo gratuito no Remotion Studio (`npx remotion studio`) + render MP4 em rascunho rápido para revisar no VLC; render final em resolução cheia (720p/1080p, 16:9 e cortes 9:16).
- **WCAG AAA obrigatório (Light e Dark):** todo texto, badge e elemento legível de motion graphics precisa atingir contraste >= 7:1 (validado por `auditar_wcag.py`) tanto no modo Light quanto no modo Dark.
- **Bordas de cartões (regra global):** bordas espessas unilaterais (`borderLeft`, `borderTop`, `borderRight`, `borderBottom` únicas) são totalmente abolidas em qualquer projeto. Use borda uniforme nos quatro lados ou nenhuma borda.
- **Tipografia Studio Apps:** `Studio` sempre em peso `900` (Black) e o nome do aplicativo (ex.: `Terminal`) em peso `300` (Light).
- **Logo original da aplicação:** usar sempre o vetor/ícone original da aplicação com borda fina (`1px`), sem caixas pesadas ou lavagem de cor.
- **Regra dos 3 segundos (ritmo visual):** proibido deixar tela estática por mais de 3s (`90 frames` a `30 fps`); escalonar entradas, callouts e pan/scroll contínuo ao longo de toda a duração da cena.
