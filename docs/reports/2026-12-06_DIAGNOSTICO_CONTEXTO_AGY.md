# Diagnóstico Profundo: Regressão de Contexto Inicial no `agy` (26,6k–34,9k tokens)

**Data:** 2026-12-06
**Medição base atual:** `agy -p "bom dia" --output-format json` retornou `input_tokens: 26663` (no modo interativo com ferramentas completas atinge ~34.9k).

---

## 1. Mapa de Causas Raiz (Medições Reais)

| Categoria | Origem no disco / config | Quantidade | Custo estimado |
| :--- | :--- | :--- | :--- |
| Plugins ativos no `agy` | `~/.gemini/config/plugins/` (`agy plugin list --json`) | 12 plugins (72 skills, 2 `AGENTS.md`, 4 MCPs) | ~9.350 tokens + schemas MCP |
| Skills em `~/.gemini/skills` | `screenpipe-*` (22) + aninhadas `caveman`/`rtk`/`lean-ctx` (25) | 48 `SKILL.md` | ~4.214 tokens |
| Skills em `~/.gemini/config/skills` | Links + pacotes `caveman`/`rtk`/`lean-ctx` | 34 `SKILL.md` | ~4.392 tokens |
| Skills em `~/.gemini/antigravity-cli/skills` | Cópias duplicadas fora da cobertura do `skills-migrar` | 25 `SKILL.md` | ~2.958 tokens |
| Skills nativas do `agy` | `~/.gemini/antigravity-cli/builtin/skills/` | 17 `SKILL.md` | ~2.014 tokens |
| Regras do repositório | `C:\Users\trcnologia\Desktop\LegoLoop\AGENTS.md` | 21.463 bytes | ~5.366 tokens |
| Regras globais | `~/.gemini/GEMINI.md` | 2.542 bytes | ~636 tokens |
| MCPs fora do `mcp-router` | `screenpipe`, `cloudflare-docs`, `gmp-code-assist` (`mcp_config.json`, `settings.json`, `antigravity/mcp_config.json`) | 4 servidores | schemas + instruções |
| Tools eager do `legoloop mcp-router` | `tools/list` sem `--gateway` / `--slim` | 16 tools raiz | schemas no prompt |

---

## 2. Os 5 Gaps Técnicos Encontrados

### Gap 1 — Plugins do `agy` ignorados pelo controle lazy do LegoLoop
- `agy plugin list --json` mostrou 12 plugins habilitados em `~/.gemini/config/config.json`, incluindo `chemistry` (14 skills), `genomics` (18 skills), `scientific-literature` (19 skills + 2 MCPs), `structural-biology` (16 skills + 1 rule + 1 MCP), `science-overview` (1 skill), `android-cli-plugin` (3 skills) e `science.disabled` (ainda `"enabled": true`, injetando `AGENTS.md` e tentando subir `biomolecular_structure_viewer_mcp`).
- O `~/.gemini/antigravity-cli/cli.log` registra erro repetido em todo turno tentando subir `agy-node` para os MCPs dos plugins `structural-biology` e `science.disabled`.
- Nem `legoloop skills-custo` nem `legoloop skills-migrar` nem `legoloop sync-harnesses` leem `~/.gemini/config/config.json` ou `~/.gemini/config/plugins/`.

### Gap 2 — `skills-migrar` deixa passar `~/.gemini/antigravity-cli/skills`, `SKILL.md` aninhados e reinjeções
- `internal/cli/skills_custo.go:20` lista 3 pastas para `agy-cli` (`antigravity-cli/skills`, `config/skills`, `skills`), mas `internal/processo/vinculo.go:21-29` só mapeia `gemini` (`~/.gemini/skills`) e `antigravity` (`~/.gemini/config/skills`). Logo `~/.gemini/antigravity-cli/skills` (25 `SKILL.md`) nunca é migrada.
- Em `internal/skills/migrar.go:122-141`, `pareceFerramenta` pula pacotes com `.git`, `package.json`, `go.mod` ou `Cargo.toml` sem `SKILL.md` na raiz (`caveman`, `rtk`, `lean-ctx`), porém o `agy` faz varredura recursiva e injeta os `SKILL.md` internos (`rtk/.claude/skills/*` = 12, `caveman/**/skills/*` = 11, `lean-ctx/*` = 2).
- O instalador/cliente do Screenpipe reinjetou 22 skills `screenpipe-*` em `~/.gemini/skills/` após a migração de 21/11 (`legoloop skills-migrar --dry-run` acusa `gemini mover=22`).

### Gap 3 — `sync-harnesses` ignora MCPs remotos (`serverUrl`) e `screenpipe` voltou ao `mcp_config.json`
- Em `~/.gemini/config/mcp_config.json` e `~/.gemini/settings.json`, `screenpipe` voltou como servidor `stdio` fora do `legoloop mcp-router`; em `~/.gemini/antigravity/mcp_config.json`, `flow-mcp` também está fora.
- `internal/cli/sync_lazy.go:17-37` (`lazyExtract`) ignora propositalmente entradas com `serverUrl` (`cloudflare-docs`, `gmp-code-assist`), porque `internal/mcp/proxy.go:55` só implementa `startStdio(spec)` e não usa `ServerSpec.URL` (`internal/mcp/registry.go:15`).

### Gap 4 — Inchaço contínuo do `AGENTS.md` do projeto
- `AGENTS.md` chegou a **21.463 bytes (~5.366 tokens)** porque passou a acumular o histórico completo de entregas concluídas (linhas 62–118), duplicando conteúdo que já pertence a `docs/DEMANDAS_ANTERIORES.md` e `MEMORY.md`.

### Gap 5 — `legoloop mcp-router` expõe 16 tools raiz no `agy`
- Em `~/.gemini/config/mcp_config.json`, `legoloop` roda sem flag de compactação, expondo 16 tools no nível superior (`mcp_search`, `call_mcp_tool`, `skill_search`, `call_skill`, `sessao_*`, `instalar`, `graduacao`, `swarm_*`).

---

## 3. Plano de Soluções para Eliminar os Gaps

### Fase A — Limpeza imediata e bloqueio de regressão no ambiente
1. **Desabilitar plugins ociosos no `agy`:** rodar `agy plugin disable` para `chemistry`, `genomics`, `scientific-literature`, `structural-biology`, `science-overview`, `science.disabled` e `android-cli-plugin` (recupera ~9,4k tokens + 4 MCPs).
2. **Migrar skills pendentes e limpar duplicadas:** rodar `legoloop skills-migrar --apply`, mover os `SKILL.md` aninhados de `caveman`/`rtk`/`lean-ctx` ao Cofre (ou remover cópias duplicadas em `~/.gemini/antigravity-cli/skills/`).
3. **Resincronizar MCPs:** rodar `legoloop sync-harnesses --apply` para recolocar `screenpipe` e `flow-mcp` sob `legoloop mcp-router` e remover entradas eager remanescentes.
4. **Enxugar `AGENTS.md`:** mover o log histórico de entregas (linhas 62–118) para `docs/DEMANDAS_ANTERIORES.md`, mantendo apenas leis ativas e ponteiros.

### Fase B — Correções estruturais no código do LegoLoop (TDD Red-Green)
1. **`skills-migrar` e `skills-custo` completos:**
   - Incluir `~/.gemini/antigravity-cli/skills` no escopo de migração e detecção.
   - Fazer `skills-custo` e `skills-migrar` varrerem recursivamente `SKILL.md` mesmo dentro de repositórios `pareceFerramenta` (extrair skills internas ao Cofre sem apagar o binário/repositório, ou ocultar com `.agyignore` / rename controlado) e contabilizar plugins ativos do `agy`.
2. **Suporte a MCP remoto (`URL`) no `mcp-router` + `sync-harnesses`:**
   - Implementar cliente Streamable HTTP/SSE em `internal/mcp` usando `ServerSpec.URL` já existente em `internal/mcp/registry.go:15`, permitindo que `lazyExtract` mova `cloudflare-docs` e `gmp-code-assist` para o `mcp-router`.
3. **Verificador contínuo na Espinha (`legoloop espinha verificar`):**
   - Falhar ou alertar se qualquer harness voltar a ter mais de 1 skill eager, plugin de ciência ativo sem demanda ou MCP direto fora do `mcp-router`.
4. **Modo `--slim` no `mcp-router` (opcional):**
   - Reduzir de 16 tools raiz para o núcleo lazy (`mcp_search`, `call_mcp_tool`, `skill_search`, `call_skill`, `swarm_*` opcional) quando o harness já possui shell/arquivos nativos.

---

## 4. Resultados Aplicados e Medidos (06/12/2026)

- **Plugins ociosos desabilitados:** `agy plugin disable` aplicado em `android-cli-plugin`, `chemistry`, `genomics`, `science-overview`, `science.disabled`, `scientific-literature`, `structural-biology` (`agy-plugins = 0` no `skills-custo`).
- **Skills migradas e aninhadas extraídas:** `legoloop skills-migrar --apply` moveu 47 itens de `gemini`, 33 de `antigravity`, 25 de `antigravity-cli`, 25 de `antigravity-ide` e 33 de `hermes` com backup em `~/.aidd/backups/skills_20261206`; segunda rodada `--dry-run` retornou `0` em todos os 25 harnesses.
- **MCPs centralizados e HTTP/SSE suportado:** `internal/mcp/http_client.go`, `internal/mcp/proxy.go` e `internal/cli/sync_lazy.go` agora movem também servidores remotos (`serverUrl`/`url`) para `~/.legoloop/mcp-registry.json` (`cloudflare-docs`, `gmp-code-assist`, `screenpipe`). `agy mcp list` agora lista apenas `legoloop` (`legoloop mcp-router --slim`).
- **`AGENTS.md` enxugado:** histórico de entregas movido para `docs/DEMANDAS_ANTERIORES.md` e seção de leis compactada preservando todas as 19 leis (redução de 21.463 para 4.095 bytes).
- **Regras globais desduplicadas e condicionais:** removido o bloco STE-PT duplicado de `~/.gemini/GEMINI.md` (2.542 para 444 bytes), adicionado `trigger: always_on` em `~/.gemini/config/rules/stept-rules.md` (e em `internal/ste/sync.go` para `HarnessGemini`) e `trigger: model_decision` em `caveman-global.md` e `visual-diagram-rules.md` (zero erros `rules.go:634` no `cli.log`).
- **Medição real no `agy` (`agy -p "bom dia" --output-format json`):** `input_tokens` caiu de **26.663** para **14.082** (Rodada 1) e para **12.535** (Rodada 2, **-53,0%** com STE-PT ativo), atingindo **17.4k** no modo interativo (`System prompt 4.2k`, `System tools 8.7k`, `Rules 2.4k`, `Skills 1.1k`, `Subagents 598`, `MCP tools 139`).
- **Nota sobre piso nativo:** teste real com `agy -p "ok" --settings` contendo `permissions.deny` manteve `14.080` tokens, provando que `permissions.deny` não remove `System tools` no `agy`. O filtro `.agents/skills.json` (`exclude: [".*"]`) também não remove builtin skills (`11.232` vs `11.238`), e `--disable-slash-commands` não altera o piso (`12.532`).

---

## 5. Descoberta sobre Custom Agents (`--agent`) e Piso de Regras

- **`Rules: 2.4k` medido:** no diretório do LegoLoop, `AGENTS.md` (4.095 bytes) soma **1.302 tokens** (`12.535` vs `11.233` em pasta vazia e `11.297` com `AGENTS.md` mínimo).
- **Custom Agents em `~/.gemini/config/agents/<nome>.md`:** único mecanismo nativo que corta juntos `System prompt`, `System tools`, `Subagents` e as 6 `builtin skills` (`2.508 bytes` de frontmatter contra `159 bytes` da `legoloop-skills`).
- **Medição provada com `--agent`:** um perfil `slim` (`tools: [run_command, read_file, write_file, edit_file]`) derrubou `agy -p "bom dia"` no repo LegoLoop de **12.535** para **7.047** input tokens (**-43,8%** sobre o piso padrão e **-73,6%** sobre os `26.663` originais), mantendo `legoloop` MCP lazy, `legoloop-skills`, `AGENTS.md` e `STE-PT`.
- **Ativação explícita:** `settings.json` rejeita a chave `"agent"` (`Error: --settings: unknown setting "agent"`), exigindo `agy --agent <nome>` na entrada ou `/agents` na TUI, sem afetar sessões padrão.
