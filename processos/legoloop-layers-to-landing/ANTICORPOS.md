# Anticorpos — `legoloop-layers-to-landing`

- **AC-L2L-001 (Manifesto Swarm):** O pacote sempre traz `docker-stack.yml`. Nunca criar `docker-compose.yml`. O Launcher recusa o pacote sem o manifesto de stack.
- **AC-L2L-002 (Rede Traefik):** Usar a rede externa `network_conexao`. A rede `network_public` quebra o roteamento externo.
- **AC-L2L-003 (Segredos):** Nunca escrever senha em texto puro na resposta, no `.env.example` ou no YAML. A credencial do Super Admin fica em `<APP>_ADMIN_PASSWORD`, isolada das variáveis mestras.
- **AC-L2L-004 (Texto fundamentado):** Todo texto, preço e especificação vem das artes oficiais. Nunca inventar conteúdo.
- **AC-L2L-005 (Gate final):** Nunca entregar sem `gauntlet_validate.py` em exit code 0.
- **AC-L2L-006 (Volume persistente):** Mudança em `site-config.json` não sobrescreve `/data/site-config.json` sem migração explícita no `loadInitialState`.
