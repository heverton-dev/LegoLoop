# legoloop-layers-to-landing (Skill Portavel • DAG v5)

Skill 100% agnostica a harness e a agente de IA para transformar layers exportadas de PSD em uma landing page responsiva em binario unico Go com Super Admin Studio (`/studio-admin`), servidor MCP nativo (`POST /mcp`), metricas com mapa de calor, LGPD, captacao obrigatoria de leads e manifesto Docker Swarm (`docker-stack.yml`).

## Conteudo do Pacote

- `SKILL.md` — Instrucoes principais da skill (frontmatter padrao Agent Skills + 6 nos DAG v5 + Andon Cord)
- `assets/pipeline.dag.json` — Grafo declarativo LegoLoop DAG v5 (`N1` a `N6`) com contratos `consumes`/`produces` e gates
- `scripts/gauntlet_validate.py` — Script Python 3 sem dependencias externas para validacao deterministica (WCAG AAA, zero travessoes, `docker-stack.yml` e Go)

## Como Instalar em Qualquer Agente / Harness

- **Claude Code:** copie a pasta `legoloop-layers-to-landing/` para `.claude/skills/` (projeto) ou `~/.claude/skills/` (global).
- **Cursor / Windsurf:** copie para `.cursor/skills/legoloop-layers-to-landing/`.
- **Codex / OpenCode / Antigravity:** copie para `skills/legoloop-layers-to-landing/`.
- **LegoLoop:** copie `assets/pipeline.dag.json` para `processos/legoloop-layers-to-landing/pipeline.dag.json` e a skill para a pasta de pecas do workspace.
- **Gemini:** importe o `.zip` ou `SKILL.md` pelo Gerenciador de Skills.

## Exemplo de Uso

```text
Use a skill legoloop-layers-to-landing com a pasta de layers ./camadas-psd, dominio campanha.vpsconexao.org e WhatsApp +55 11 9XXXX-XXXX.
```
