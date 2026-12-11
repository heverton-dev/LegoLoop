# 2. Os seis nós e o gauntlet

O nó de coleta fixa o domínio, o WhatsApp, as credenciais e os textos tirados das artes oficiais.

O nó de mídia gera as imagens WebP no palco unificado de 960x835, o favicon e a capa social de 1200x630.

O nó de landing monta `site-config.json` como fonte única da verdade e o `index.html` que lê essa configuração. Todo par de cor precisa de contraste mínimo de 7 para 1.

O nó de backend escreve `main.go`, `mcp.go` e `admin.html`. O painel `/studio-admin` edita a landing ao vivo. O endpoint `POST /mcp` expõe as mesmas mutações para agentes de IA.

O nó de Swarm gera o `Dockerfile` e o `docker-stack.yml` com Traefik e volume persistente em `/data`.

O nó gauntlet roda `gauntlet_validate.py`. Ele confere o manifesto Swarm, o contraste, a ausência de travessões e os erros clássicos de Go. Só com exit code 0 o pacote sai como preview HTML e zip da VPS.

Se qualquer gate falhar, o processo para e corrige a causa raiz antes de avançar.
