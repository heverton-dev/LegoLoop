---
name: legoloop-pagina-viva-v1
description: Pipeline canônico de produção de vídeos curtos animados (45-90s, 9:16 ou 16:9) que inicia igual ao viral-short (kickoff, escolha/busca de canal, estudo, pitch de 3 histórias) e separa em 3 eixos independentes (template_id, style_id em kebab-case até 3 palavras, cast_mode) com biblioteca dinâmica de estilos (14 blocos + ancora.png), scaffold padronizado em episodios/ep-NNN-slug-kebab/, Kokoro TTS (pm_santa), whisper-cli (SRT limpo), HyperFrames/GSAP/Remotion e 20 anticorpos visuais validados. Use quando o usuário invocar legoloop-pagina-viva-v1 ou pedir um short animado modelando um canal ou estilo.
consumes: Artifact:ChannelOrBrief
produces: Artifact:CleanFeedMaster
artifact: out/08_entrega.json
gate: file_exists('out/08_entrega.json') && has_pattern('out/08_entrega.json', '"exit_code":\\s*0')
suggested_model: sonnet
load: lazy
execution_modes: [cli, agente, estudio]
os_support: [windows, linux, macos]
harness_support: [any]
---

# legoloop-pagina-viva-v1 — Pipeline Canônico de Vídeo Animado

> **Autor:** LegoLoop  
> **Versão:** 1.3.1  
> **Origem:** `viral-short-v2` + Laboratório `proj--video-animado-002` (`ep-001` a `ep-009`, anticorpos `AC-ROTAS-01` a `AC-ROTAS-22`).

---

## 0. Phase 0 — Auditoria Automática de Ambiente (sem perguntar)

Antes do Passo 1, executar `python scripts/preflight_env.py --install` (manifesto em `requirements.txt`) para validar OS, **Kokoro TTS (`pm_santa` obrigatório — condição *sine qua non*)**, `yt-dlp`, `ffmpeg`, `whisper-cli`, `node`, `uv`, `npx hyperframes --version`, Chrome na porta `:9222` e servidor `flow-mcp`, imprimindo tabela `READY / MISSING`. Instalar automaticamente o que faltar sem perguntar; apenas o login no Google Flow é manual pelo usuário.

---

## 1. Fluxo de Início Idêntico ao `viral-short` + Três Eixos

### Passo 1 — Kickoff (uma única chamada `ask_question`, antes de estudar)
Perguntar ao usuário em uma única chamada:
1. **Canal referência / Estilo:**
   - **Deixar a skill buscar canais virais** do nicho automaticamente (Recomendado se não tiver canal em mente), OU
   - **Inserir o canal / link de vídeo** que o usuário quer analisar, OU
   - **Usar estilo já catalogado** em `biblioteca/estilos/` (`ilustracao-semi-realista`, `desenho-animado-classico`, `quadrinhos-ligne-claire`, `cartum-minimalista-2d`).
2. **Duração & Arco:** `Flexível (50–90s com começo, meio, ápice e desfecho completo)` (Recomendado) ou duração do blueprint.
3. **História:** `"me dê 3 sugestões"` (Recomendado) ou tema próprio do usuário.
4. **Legendas, Template & Elenco:** `Clean Feed + .srt externo` (Recomendado) ou queimadas; `template_id` (`pagina-viva-v3`, `cortes-diretos-blueprint`, `maquina-do-tempo`, `motion-editorial-25d`); `cast_mode` (`original_historical`, `mascot_actors`, `stylized_real_person`) e restrições.

### Passo 2 — Seleção do Canal e do Blueprint (`e01_blueprint`)
- **Se deixou a skill buscar canais:** pesquisar `3–5` canais do nicho com métricas; usuário escolhe.
- **Se inseriu canal (`@handle` ou URL):** listar `3–5` maiores Shorts recentes (`views`, `data`, `duração`, `título`) e usuário escolhe o blueprint (URL direta já é o blueprint).
- **Se escolheu estilo catalogado direto:** pular Passos 2 e 3 e ir para o Passo 4 (ou Passo 5 se já deu o tema).

### Passo 3 — Estudo do Canal, Clonagem de Estilo (14 Blocos) e Roteamento (`e02_estudo_estilo`)
1. Medir o blueprint (`study.py` / `ffmpeg`), transcrever o áudio, inspecionar frames em tamanho real e extrair a fórmula do roteiro.
2. Apresentar em uma mensagem: tabela numérica (`motion`, `still_pct`, `dark_lines`, `brightness`, `saturation`, `flat_fill`, `lufs`), resumo visual, fórmula do roteiro e **Diagnóstico dos Três Eixos**:
   - **`template_id`:** `cortes-diretos-blueprint` se o canal usar cortes secos em tela cheia (nunca forçar `pagina-viva-v3` sobre canal de cortes diretos!), `pagina-viva-v3` se usar folha/painéis, `maquina-do-tempo` se usar trio de mascotes viajantes, `motion-editorial-25d` (`0` créd Flow) se usar *stills*/mapas com paralaxe 2.5D, ou `Remotion` com `threejs-skills` (`ACES tone mapping`, *ink outlines*, *bloom*, *cutaways*) se for explicativo/gráficos/3D.
   - **`style_id`:** nome kebab-case com **no máximo 3 palavras** (ex.: `cartum-minimalista-2d`). Ao clonar canal novo, preencher **todos os 14 Blocos Obrigatórios** + salvar `ancora.png` em `biblioteca/estilos/<style_id>/` e sincronizar em `references/estilos.md`.
   - **`cast_mode`:** `original_historical`, `mascot_actors` ou `stylized_real_person`.
3. **Gate:** usuário confirma `template_id`, `style_id` e `cast_mode`.

### Passo 4 — Pitch de 3 Histórias (`e03_historia`)
- Se o usuário pediu sugestões, apresentar **3 histórias reais em direções diferentes** (logline de 1 linha, frase de gancho nos `3s` iniciais, encaixe com os 3 eixos e fontes), verificando que o canal referência ainda não as contou.
- **Gate:** usuário escolhe a história (ou informa o tema).

---

## 2. Scaffold Padrão, Produção, Stop-Gate Flow e Entrega (`e04` a `e08`)

### Scaffold Obrigatório do Episódio
Criar sempre em `episodios/ep-NNN-slug-kebab/` com exatamente estas subpastas (nunca deixar `.py`/`.mjs` soltos na raiz):
- `01-estudo/` (`blueprint/`, `estudo/`, `study.json`)
- `02-roteiro-voz/` (`script.txt`, `roteiro_voz.json`, `prompts_flow.json`)
- `03-ativos/` (`voice.wav`, `voice_segments.json`, `words.json`, `sfx_veo.wav`, `bgm_historico.wav`, `scene-01..05.mp4`, `ref_protagonista.png`, `thumbnail_*`)
- `04-montagem/` (`index.html`, `.hyperframes/`, `package.json`, `intermediarios/`, `qc/`)
- `05-entrega/` (`ep-NNN-slug-kebab.mp4`, `ep-NNN-slug-kebab.srt`, `thumbnail-16x9.*`, `thumbnail-9x16.*`, `08_entrega.json`)
- `scripts/` (todos os `.py` e `.mjs` auxiliares)

### Passo 5 — Roteiro com Arco Completo, Voz Modulada (`pm_santa`) e SRT Limpo (`e04_roteiro_voz`)
1. Validar fatos em `2+` fontes e escrever `02-roteiro-voz/script.txt` e `02-roteiro-voz/roteiro_voz.json` em PT-BR com arco completo (sem teto rígido de 60s): **Gancho (`0–3s`) -> Escalada -> Ápice -> Desfecho satisfatório -> Pergunta/Curiosidade/Convite falado** (proibido final seco), marcando cada segmento com `emotion` de `biblioteca/voz/presets.json` (`gancho`, `narrativo`, `suspense`, `urgencia`, `introspectivo`, `alegria`, `climax`, `desfecho`).
2. Definir **Character Anchor** imutável por personagem recorrente, **sem nomes próprios de figuras históricas reais** (`AC-ROTAS-09`). Quando `cast_mode = mascot_actors`, usar o elenco fixo de **9 mascotes neutros** (`biblioteca/elenco/mascotes-neutros.md`) e citar os nomes do trio na abertura se o template for `maquina-do-tempo`.
3. Gravar locução obrigatoriamente com **`Kokoro pm_santa` modulado** (`tools/voice_kokoro_modulado.py` + `biblioteca/voz/presets.json`, referência `biblioteca/voz/pm-santa-modulado/amostra_oficial.wav`) (`AC-ROTAS-22`). Motores opcionais (`Edge TTS`, `Qwen3-TTS-0.6B-Base`, `F5-TTS-pt-br`) só são usados sob pedido explícito do usuário — **nunca usar `F5-TTS-pt-br` (`cc-by-nc-4.0`) em vídeos comerciais**.
4. Transcrever `voice.wav` com `whisper-cli -ojf`, **agrupar sub-tokens BPE** (juntando tokens sem espaço inicial ao anterior), alinhar ao texto original preservando `emotion` e `segment_id` em `03-ativos/words.json`, gerar `03-ativos/voice_segments.json` e exportar `.srt` limpo em `05-entrega/` (`AC-ROTAS-14`).

### Passo 6 — Prompts Blindados & Stop-Gate Flow (`e05_prompts_gate`)
1. Compilar `02-roteiro-voz/prompts_flow.json` ancorado no `style_id` (carregando os 14 blocos de `biblioteca/estilos/<style_id>/estilo.md` + `ancora.png`).
2. Cada clipe de `8s` deve ter **`SHOT A (0.0–4.0s)`** e **`SHOT B (4.0–8.0s)`** (`AC-ROTAS-11`) e aplicar `AC-ROTAS-01` a `AC-ROTAS-20` (`references/anticorpos.md`).
3. **Stop-Gate Humano + Isolamento e Nome Canônico no Flow (`AC-ROTAS-13`, `AC-ROTAS-21`):** criar ou abrir o `project/<id>` exclusivo do episódio, **renomeá-lo imediatamente no Flow** para `ep-NNN-slug-kebab` (ou nome canônico do grupo, ex.: `elenco-mascotes-neutros`), validar via `flow_status` e pedir autorização antes de gastar `50` créditos.

### Passo 7 — Clipes Veo + Gate de Movimento + Thumbnails (`e06_flow_assets`)
1. **Lock Exclusivo Global do Flow (`AC-ROTAS-20`):** adquirir lock atômico em `%TEMP%\legoloop-flow.lock` antes de qualquer `flow_generate`, registrar `flow_project_id -> slug` em `%TEMP%\legoloop-flow-projects.json`, validar `flow_status` antes de **cada** geração e liberar o lock ao concluir.
2. Gerar 5 clipes `Veo 3.1 - Lite` (`10` créd/clipe = `50` créd) em `9:16` ou `16:9` nativo, passando `ancora.png` como referência visual sempre que o estilo exigir trava estrita (ex.: `cartum-minimalista-2d`).
3. Validar `ffmpeg tblend=all_mode=difference` em `SHOT A` e `SHOT B`: reprovar qualquer segmento com `mean_diff < 0.8` (`AC-ROTAS-16`).
4. Gerar thumbnails `9:16` e `16:9` no `Nano Banana` (`0` créd) via `reference_images` no mesmo `style_id` (`AC-ROTAS-12`), incluindo versões com texto.

### Passo 8 — Montagem no Template Escolhido, Clean Feed & Entrega (`e07_render_qc`, `e08_entrega`)
1. Fatiar os clipes conforme o ritmo do `template_id`, aplicar `cinematic-skills` (`shot-director` + `still-to-film` para `push-ins`, `dutch tilts`, `whip zooms`, `macro DOF` e paralaxe 2.5D sobre *stills* `0` créd quando aplicável), ajustar cor e preservar **100% dos SFX nativos do Veo** + BGM contínua (`sidechaincompress`, `loudnorm=-14.0 LUFS`) (`AC-ROTAS-08`).
2. **Gate Headless pré-render (`webapp-testing`):** antes de exportar o MP4 completo, abrir a composição em Chrome headless, capturar screenshots de cada *beat* e validar `0` erros de console/WebGL, zero sobreposição de texto e respeito às `safe zones`.
3. Renderizar via **HyperFrames + GSAP** (ou **Remotion** + `threejs-skills` para explainers/3D) **sem legenda queimada (`clean feed`)** (`AC-ROTAS-14`), com CTA somente após a última palavra falada (`t_cta >= t_last_word + 0.15s`).
4. Inspecionar frames críticos e grid pós-render antes da entrega final (`05-entrega/08_entrega.json`).

---

## 3. Regras Negativas Invioláveis

- **NUNCA** pular o Passo 1 (Kickoff) ou assumir canal/tema sem perguntar ao usuário.
- **NUNCA** forçar `pagina-viva-v3` ao modelar um canal de cortes diretos (`cortes-diretos-blueprint`).
- **NUNCA** misturar estilos diferentes entre abertura, cenas, thumbnails e CTA (`AC-ROTAS-08`).
- **NUNCA** terminar roteiro com final seco sem desfecho e convite/pergunta de retenção.
- **NUNCA** queimar legendas dentro do MP4 final salvo pedido explícito do usuário (`AC-ROTAS-14`).
- **NUNCA** iniciar `flow_generate` sem projeto Flow novo isolado (`AC-ROTAS-13`), lock (`AC-ROTAS-20`) e aprovação humana.
- **NUNCA** aprovar clipe estático (`mean_diff < 0.8`), mão duplicada (`AC-ROTAS-17`), colisão física (`AC-ROTAS-18`) ou figurante fundido em maquinário (`AC-ROTAS-19`).
