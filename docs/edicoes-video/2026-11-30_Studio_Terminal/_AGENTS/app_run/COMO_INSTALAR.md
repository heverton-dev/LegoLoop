# Como Instalar — Studio Terminal (`studio-terminal`)

## 1. Deploy via Studio Launcher (VPS Docker Swarm + Traefik v3)
1. Acesse o Studio Launcher (`https://laucher.vpsconexao.org`) e abra **Apps & Deploy**.
2. Envie o pacote `studio-terminal.zip`.
3. O Launcher validará `studio-app.json` (`AC-MANIFEST-001`), `docker-stack.yml` (`AC-STACK-001`), fundirá `.env.example` com `/data/master.env`, criará o CNAME `terminal.vpsconexao.org` na Cloudflare e subirá o serviço no Docker Swarm.

## 2. Execução Local (Desktop / Go 1.22+)
1. Copie `.env.example` para `.env` e preencha `ADMIN_USER` e `ADMIN_PASS`.
2. Execute `go vet ./...` e `KF_E2E=1 go test ./... -race`.
3. Para compilar: `./build.sh` (Linux/macOS) ou `build.bat` (Windows).
4. Acesse `http://localhost:8080`.
