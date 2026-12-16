---
name: legoloop-video
description: Orquestrador e roteador unificado de vídeo do LegoLoop. Aciona brain recommend e consulta todo o catálogo de processos de vídeo sem teto fixo de rotas, repassando parâmetros opcionais ao processo escolhido. Use quando o usuário invocar /video, /legoloop-video ou não souber qual processo de vídeo utilizar.
load: lazy
execution_modes: [cli, agente, estudio]
---

# legoloop-video — Orquestrador e Roteador Unificado de Vídeo

> **Via CLI / Slash:** `legoloop video`, `/video` ou `/legoloop-video`.
> **Princípio:** Orquestrador e roteador formam um único ponto de entrada para eliminar duplicidade.

---

## 1. Descoberta e Roteamento Dinâmico (catálogo completo)

Quando o usuário não souber qual processo escolher (ou enviar tema, link, nicho ou estilo), executar sempre na ordem:
1. Consultar o recomendador híbrido via `legoloop video --q "$ARGUMENTS" --json` (e `python tools/brain_rag.py recommend --q "$ARGUMENTS"` quando no repositório `proj--video-animado-002`).
2. Ranquear dinamicamente **todos** os processos `video-*` indexados no catálogo (`legoloop-video-estudio`, `legoloop-video-master`, `legoloop-video-animado`, `legoloop-video-explicativo`, `legoloop-video-rea`, `legoloop-video-tutorial`, `legoloop-video-feature`, `legoloop-video-motion`, `legoloop-video-generativo`, `legoloop-video-edition`, `legoloop-cartoon-shorts`, `legoloop-canal-redc`), sem limitar a apenas 3 rotas fixas.
3. Apresentar a recomendação líder e alternativas ranqueadas ao usuário com `template_id`, `style_id` e `visual_engine`.
4. Após confirmação (ou envio direto de rota), invocar o processo alvo repassando os parâmetros informados (`--tema`, `--canal`, `--estilo`, `--template`, `--formato`, `--duracao`, `--elenco`, `--legendas`, `--voz`, `--motor`, `--creditos`).

---

## 2. Regras Negativas Invioláveis

- **NUNCA** dividir orquestrador e roteador em comandos concorrentes.
- **NUNCA** limitar o roteamento a lista estática fixa quando o catálogo cresce por dados indexados.
- **NUNCA** descartar parâmetros passados em `$ARGUMENTS` ao encaminhar para o processo selecionado; parâmetros omitidos mantêm a pergunta interativa como padrão.
