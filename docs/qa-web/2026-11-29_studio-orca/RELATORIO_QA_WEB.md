# Relatório Consolidado Web-QA — studio-orca

- **Data:** 2026-11-29
- **URL Alvo:** https://orca.vpsconexao.org
- **Status Final:** FAILED
- **Rotas Auditadas:** /, /manifest.webmanifest, /$%7BwaIssuer%7D, /api/backup/export

## Achados Consolidados

1. **[lychee]** (critical) `https://orca.vpsconexao.org/$%7BwaIssuer%7D`: Error: Cannot read input content from URL: status code 404 Not Found. To check links in error pages, download and check locally instead.
2. **[lychee]** (critical) `https://orca.vpsconexao.org/api/backup/export`: Error: Cannot read input content from URL: status code 401 Unauthorized. To check links in error pages, download and check locally instead.
3. **[axe-core]** (serious) `/manifest.webmanifest (desktop)`: document-title: Documents must have <title> element to aid in navigation (1 elemento(s))
4. **[axe-core]** (serious) `/manifest.webmanifest (desktop)`: html-has-lang: <html> element must have a lang attribute (1 elemento(s))
5. **[playwright]** (critical) `/$%7BwaIssuer%7D (desktop)`: HTTP 404
6. **[playwright]** (critical) `/$%7BwaIssuer%7D (desktop)`: Failed to load resource: the server responded with a status of 404 ()
7. **[axe-core]** (serious) `/$%7BwaIssuer%7D (desktop)`: document-title: Documents must have <title> element to aid in navigation (1 elemento(s))
8. **[axe-core]** (serious) `/$%7BwaIssuer%7D (desktop)`: html-has-lang: <html> element must have a lang attribute (1 elemento(s))
9. **[playwright]** (critical) `/api/backup/export (desktop)`: HTTP 401
10. **[playwright]** (critical) `/api/backup/export (desktop)`: Failed to load resource: the server responded with a status of 401 ()
11. **[axe-core]** (serious) `/api/backup/export (desktop)`: document-title: Documents must have <title> element to aid in navigation (1 elemento(s))
12. **[axe-core]** (serious) `/api/backup/export (desktop)`: html-has-lang: <html> element must have a lang attribute (1 elemento(s))
13. **[axe-core]** (serious) `/manifest.webmanifest (mobile)`: document-title: Documents must have <title> element to aid in navigation (1 elemento(s))
14. **[axe-core]** (serious) `/manifest.webmanifest (mobile)`: html-has-lang: <html> element must have a lang attribute (1 elemento(s))
15. **[playwright]** (critical) `/$%7BwaIssuer%7D (mobile)`: HTTP 404
16. **[playwright]** (critical) `/$%7BwaIssuer%7D (mobile)`: Failed to load resource: the server responded with a status of 404 ()
17. **[axe-core]** (serious) `/$%7BwaIssuer%7D (mobile)`: document-title: Documents must have <title> element to aid in navigation (1 elemento(s))
18. **[axe-core]** (serious) `/$%7BwaIssuer%7D (mobile)`: html-has-lang: <html> element must have a lang attribute (1 elemento(s))
19. **[playwright]** (critical) `/api/backup/export (mobile)`: HTTP 401
20. **[playwright]** (critical) `/api/backup/export (mobile)`: Failed to load resource: the server responded with a status of 401 ()
21. **[axe-core]** (serious) `/api/backup/export (mobile)`: document-title: Documents must have <title> element to aid in navigation (1 elemento(s))
22. **[axe-core]** (serious) `/api/backup/export (mobile)`: html-has-lang: <html> element must have a lang attribute (1 elemento(s))
23. **[renderlint]** (critical) `https://orca.vpsconexao.org/manifest.webmanifest`: Checking 1 page(s) at 375/768/1280px…
  /manifest.webmanifest @768px light: 1 finding(s) in 14984ms
  /manifest.webmanifest @375px light: 1 finding(s) in 15020ms
  /manifest.webmanifest @1280px light: 1 finding(s) in 15033ms
  /manifest.webmanifest @375px dark: 1 finding(s) in 1504ms (+ stress findings of light: same layout)
  /manifest.webmanifest @1280px dark: 1 finding(s) in 1300ms (+ stress findings of light: same layout)
  /manifest.webmanifest @768px dark: 1 finding(s) in 1377ms (+ stress findings of light: same layout)
24. **[renderlint]** (critical) `https://orca.vpsconexao.org/$%7BwaIssuer%7D`: Checking 1 page(s) at 375/768/1280px…
  /$%7BwaIssuer%7D @768px light: 2 finding(s) in 2204ms
  /$%7BwaIssuer%7D @375px light: 2 finding(s) in 2206ms
  /$%7BwaIssuer%7D @1280px light: 2 finding(s) in 2257ms
  /$%7BwaIssuer%7D @375px dark: 2 finding(s) in 2044ms (+ stress findings of light: same layout)
  /$%7BwaIssuer%7D @768px dark: 2 finding(s) in 1784ms (+ stress findings of light: same layout)
  /$%7BwaIssuer%7D @1280px dark: 2 finding(s) in 1818ms (+ stress findings of light: same layout)
25. **[renderlint]** (critical) `https://orca.vpsconexao.org/api/backup/export`: Checking 1 page(s) at 375/768/1280px…
  /api/backup/export @375px light: 2 finding(s) in 2086ms
  /api/backup/export @768px light: 2 finding(s) in 2086ms
  /api/backup/export @1280px light: 2 finding(s) in 2137ms
  /api/backup/export @375px dark: 2 finding(s) in 1786ms (+ stress findings of light: same layout)
  /api/backup/export @768px dark: 2 finding(s) in 1742ms (+ stress findings of light: same layout)
  /api/backup/export @1280px dark: 2 finding(s) in 1773ms (+ stress findings of light: same layout)

## Próximo Passo Obrigatório (Governança até BUILD)

Este relatório é o insumo oficial para a **entrevista socrática de afunilamento** das correções.
Após a entrevista, gere e encadeie em ordem estrita os artefatos de correção:
1. `INTERVIEW` (decisões de correção por achado)
2. `INTENT` -> `SPEC` -> `PLAN` -> `ROUTE` -> `DAG` -> `SWARM`
3. Ciclo `BUILD` baseado neste relatório com reexecução do `legoloop-web-qa` como gate final.
