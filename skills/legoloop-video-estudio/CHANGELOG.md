# Changelog — legoloop-video-estudio

**Autor:** Heverton Eduardo Peres  
**Licença:** MIT ([LICENSE](LICENSE))

Todas as alterações notáveis desta skill e do processo oficial `legoloop-video-estudio` são documentadas neste arquivo seguindo **Semantic Versioning (SemVer)**:
- **MAJOR (`X.0.0`):** quebra de contrato de entrada/saída, schema de manifesto ou artefato obrigatório.
- **MINOR (`1.X.0`):** adição compatível de modos de execução, parâmetros opcionais, motores ou anticorpos validados.
- **PATCH (`1.5.X`):** correções de documentação, scripts auxiliares ou ajustes internos sem quebra de contrato.

## [1.5.0] - 2026-12-16
### Adicionado
- Metadados canônicos no frontmatter de `SKILL.md`: `author: Heverton Eduardo Peres`, `version: 1.5.0`, `status: canonical`, `license: MIT` e `replaces: [viral-short-v2, legoloop-pagina-viva-v1]`.
- Suporte no parser Go (`internal/assets/skills.go`) para extração dos novos campos de governança e teste unitário dedicado (`TestSkillFrontmatterMetadadosVideoEstudio`).
- Arquivo `LICENSE` (MIT — Copyright 2026 Heverton Eduardo Peres) na skill e no processo DAG.
- Sincronização completa dos **55 anticorpos** validados em `references/anticorpos.md` (`AC-ROTAS-01` a `AC-ROTAS-51` + `AC-LEG-01`, `AC-MOD-01`, `AC-CAM-01`, `AC-FADE-01`).
- Campos opcionais `skill_version`, `author` e `license` no schema `schemas/video_entrega.v1.json` e no contrato JSON da CLI (`internal/cli/video_estudio.go`).
- Alinhamento da versão `1.5.0` em `processos/legoloop-video-estudio/pipeline.dag.json`.

## [1.4.0] - 2026-12-16
### Consolidado
- Unificação de `viral-short-v2` e `legoloop-pagina-viva-v1` com 11 parâmetros opcionais, roteador `/video`, modelo sugerido `t-visao-128k`, 4 modos de execução e os 22 anticorpos iniciais (`AC-ROTAS-01` a `AC-ROTAS-22`).
