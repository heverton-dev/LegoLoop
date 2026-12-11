# Manual Operacional — `legoloop-layers-to-landing` (v1.0.0)

## 1. Visão Geral
O processo `legoloop-layers-to-landing` transforma layers exportadas de um PSD (PNG mais `manifest.json`) em uma landing page responsiva. A entrega é um binário Go único, com painel `/studio-admin`, servidor MCP nativo em `POST /mcp`, métricas, LGPD, captação obrigatória de leads e pacote Docker Swarm pronto para o Launcher.

Ele é a terceira peça do macro processo de campanhas: `legoloop-conexao-artes` cria as artes, `legoloop-layers-extract` extrai as camadas, este processo constrói a aplicação e `legoloop-studio-deploy` publica.

## 2. Pré-requisitos
- Pasta com as layers em PNG e o `manifest.json` com `errors` igual a zero.
- Domínio de destino, número de WhatsApp e credenciais do Super Admin.
- Go 1.22 ou superior e Python 3 para o gate final.

## 3. Nós do Grafo (DAG em `processos/legoloop-layers-to-landing/`)
| Nó | Tipo | Descrição | Gate |
| :--- | :--- | :--- | :--- |
| `n01_e01_ingest` | `skill` | Coleta as layers e fixa o contrato da campanha | `out/01_campaign_brief.json` existe |
| `n02_e02_media` | `skill` | Gera WebP, palco unificado 960x835, favicon e capa social | `out/02_media.json` existe |
| `n03_e03_landing` | `skill` | Monta `site-config.json` e `index.html` com contraste AAA | `out/03_landing.json` existe |
| `n04_e04_backend` | `skill` | Escreve `main.go`, `mcp.go` e `admin.html` | `out/04_backend.json` existe |
| `n05_e05_swarm` | `skill` | Gera `Dockerfile` e `docker-stack.yml` | `out/05_swarm.json` existe |
| `n06_e06_gauntlet` | `script` | Roda `gauntlet_validate.py` e empacota preview e zip | `exit_code` igual a 0 |

## 4. Execução
```bash
legoloop validate "$DAG_DO_PROCESSO"
legoloop run "$DAG_DO_PROCESSO" --workdir <pasta_build>
python3 skills/legoloop-layers-to-landing/scripts/gauntlet_validate.py <pasta_build> --saida out/06_gauntlet.json
```

A variável `$DAG_DO_PROCESSO` aponta para o DAG canônico em `processos/legoloop-layers-to-landing/`.

## 5. Guardrails
- Nunca invente texto das artes.
- Nunca crie `docker-compose.yml`. O manifesto é `docker-stack.yml`.
- Nunca exponha senha em texto puro.
- Nunca entregue sem o gauntlet em exit code 0.

## 6. Limites conhecidos
- O gauntlet cobre contraste, travessões, manifesto Swarm e erros clássicos de Go. A inspeção visual continua manual.
- Mudança em `site-config.json` não sobrescreve o `/data` já persistido sem a migração do `loadInitialState`.
