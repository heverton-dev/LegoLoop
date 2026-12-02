```txt
Crie o próximo app descrito no handoff seguindo rigorosamente a especificação em
"C:\Users\trcnologia\Desktop\APPS\10 APPS Estudantes\spec_suite_studio_apps.md"

Dados do app:
- Slug: [SLUG]. Subdomínio: https://[SUBDOMINIO].vpsconexao.org/
- Cor (--kf-app-brand): [HEX]. Confira PALETA_CORES_SUITE.md, escolha uma cor livre e marque lá. Contraste AAA >= 7:1; se a cor for escura, crie --kf-brand-ink e --kf-app-brand-text.
- Categoria: [CATEGORIA_UMA_PALAVRA] (ex.: Estudante, Produtividade, etc.).
- Propósito: [DESCRIÇÃO CURTA].
- Integra com: [LISTA DE APPS, OU "nenhum"] (seção 12).

Obrigatório (resumo; o texto completo manda):
- Leis 1 a 9 e AC-UI-001/002/003: zero alert/confirm/prompt, zero emoji, SVG fino, sem borda lateral espessa, tela em 100dvh sem rolagem da página, cards e registros de altura fixa com capacidade fixa por página, botão 28-32 px, fonte 12-13 px, olho em toda senha, rodapé fixo na base, validar em 1280 e 390 px.
- Cabeçalho 56 px, 3 .icon-btn, widget.js com data-app, gaveta de 440 px com abas Manual, Configurações, Conta & Backup e Admin.
- Go 1.22+ stdlib pura, //go:embed web, JSON atômico em DATA_DIR, cookie studio_[SLUG]_session, ADMIN_USER/ADMIN_PASS, isolamento por ownerId.
- Login único (seção 10.3): rotas POST /api/auth/login e /api/auth/register (AC-AUTH-001: aceitar email, username ou identifier, e aceitar password ou senha), GET /api/auth/me (via kfsso.go), .env.example com APP_HOST=, KF_LAUNCHER_URL= e KF_SSO_SECRET=.
- Categoria e telefone: categoria em palavra única no studio-app.json (AC-CAT-001); se tiver celular, máscara (00) 00000-0000 e link wa.me sem duplicar dígito 9 (AC-PHONE-001).
- Contrato de API (seção 13.6): incluir studio-app.json válido (schema studio-app/1) e GET /api/v1/ping protegido por HMAC-SHA256 (svckit).
- Entrega em .zip para o Launcher (sem segredos, sem pasta wrapper): Dockerfile e docker-stack.yml na raiz seguindo o template Swarm da seção 14.1 (AC-STACK-001: labels dentro de deploy.labels, traefik.docker.network=network_conexao, tls=true, 1 único Host(...) literal, serviço e imagem <slug>:latest, PORT=8080 == loadbalancer.server.port=8080), build.bat, build.sh, COMO_INSTALAR.md.
- Processo: todo comando do shell com timeout e < /dev/null; nunca subir servidor pelo shell; teste de servidor só com Go; sem heredoc de interpretador; um comando pequeno por tarefa.
- Comunicação: ASD-STE100 em PT-BR, curta, com Recomendação na última linha. Traga TODAS as sugestões de melhoria no fim.
- Ao terminar: atualize o bastão de handoff e marque a cor em PALETA_CORES_SUITE.md.

Livre arbítrio criativo: IMPLEMENTE abas, features e inovações dentro da proposta do app que agreguem valor e que não estejam no pedido.
```

&nbsp;

&nbsp;

```txt
Crie o app [NOME_DO_APP] seguindo rigorosamente a especificação em
@"C:\Users\trcnologia\Desktop\APPS\10 APPS Estudantes\spec_suite_studio_apps.md"

Dados do app:
- Slug: [SLUG]. Subdomínio: https://[SUBDOMINIO].vpsconexao.org/
- Cor (--kf-app-brand): [HEX]. Confira PALETA_CORES_SUITE.md, escolha uma cor livre e marque lá. Contraste AAA >= 7:1; se a cor for escura, crie --kf-brand-ink e --kf-app-brand-text.
- Categoria: [CATEGORIA_UMA_PALAVRA] (ex.: Estudante, Produtividade, etc.).
- Propósito: [DESCRIÇÃO CURTA].
- Integra com: [LISTA DE APPS, OU "nenhum"] (seção 12).

Obrigatório (resumo; o texto completo manda):
- Leis 1 a 9 e AC-UI-001/002/003: zero alert/confirm/prompt, zero emoji, SVG fino, sem borda lateral espessa, tela em 100dvh sem rolagem da página, cards e registros de altura fixa com capacidade fixa por página, botão 28-32 px, fonte 12-13 px, olho em toda senha, rodapé fixo na base, validar em 1280 e 390 px.
- Cabeçalho 56 px, 3 .icon-btn, widget.js com data-app, gaveta de 440 px com abas Manual, Configurações, Conta & Backup e Admin.
- Go 1.22+ stdlib pura, //go:embed web, JSON atômico em DATA_DIR, cookie studio_[SLUG]_session, ADMIN_USER/ADMIN_PASS, isolamento por ownerId.
- Login único (seção 10.3): rotas POST /api/auth/login e /api/auth/register (AC-AUTH-001: aceitar email, username ou identifier, e aceitar password ou senha), GET /api/auth/me (via kfsso.go), .env.example com APP_HOST=, KF_LAUNCHER_URL= e KF_SSO_SECRET=.
- Categoria e telefone: categoria em palavra única no studio-app.json (AC-CAT-001); se tiver celular, máscara (00) 00000-0000 e link wa.me sem duplicar dígito 9 (AC-PHONE-001).
- Contrato de API (seção 13.6): incluir studio-app.json válido (schema studio-app/1) e GET /api/v1/ping protegido por HMAC-SHA256 (svckit).
- Entrega em .zip para o Launcher (sem segredos, sem pasta wrapper): Dockerfile e docker-stack.yml na raiz seguindo o template Swarm da seção 14.1 (AC-STACK-001: labels dentro de deploy.labels, traefik.docker.network=network_conexao, tls=true, 1 único Host(...) literal, serviço e imagem <slug>:latest, PORT=8080 == loadbalancer.server.port=8080), build.bat, build.sh, COMO_INSTALAR.md.
- Processo: todo comando do shell com timeout e < /dev/null; nunca subir servidor pelo shell; teste de servidor só com Go; sem heredoc de interpretador; um comando pequeno por tarefa.
- Comunicação: ASD-STE100 em PT-BR, curta, com Recomendação na última linha. Traga TODAS as sugestões de melhoria no fim.
- Ao terminar: atualize o bastão de handoff e marque a cor em PALETA_CORES_SUITE.md.

Livre arbítrio criativo: IMPLEMENTE abas, features e inovações dentro da proposta do app que agreguem valor e que não estejam no pedido.
```
