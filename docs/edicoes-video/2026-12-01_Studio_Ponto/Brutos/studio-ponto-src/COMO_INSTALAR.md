# Como Instalar — Studio Ponto (`studio-ponto` v5.0.0)

**Subdomínio Oficial:** `https://ponto.vpsconexao.org/`  
**Cor Oficial Kraften V5:** `--kf-app-gold` (`#FACC15` • Contraste WCAG AAA `11,58:1`)

---

## 1. Deploy em 1 Clique via Studio Launcher (Recomendado)

1. Acesse o **Studio Launcher** (`https://laucher.vpsconexao.org/`) com sua conta Superadmin.
2. Clique em **+ Instalar Nova App .zip** (ou **Atualizar .zip** caso já exista).
3. Selecione o pacote `studio-ponto-v5.zip` e informe o subdomínio `ponto.vpsconexao.org`.
4. O Launcher executará automaticamente:
   - Extração segura anti-ZipSlip e fusão do `.env` mestre (`ADMIN_USER`, `ADMIN_PASS`);
   - Sincronização DNS síncrona na Cloudflare (`CNAME → server.vpsconexao.org`);
   - Injeção automática do `widget.js` universal no `web/index.html`;
   - Build Docker (`CGO_ENABLED=0`, ~12 MB) e publicação no Docker Swarm + Traefik SSL.

---

## 2. Deploy Manual via Termius / SSH (Fallback)

```bash
mkdir -p /opt/apps/studio-ponto && cd /opt/apps/studio-ponto
unzip -o studio-ponto-v5.zip
cp -n .env.example .env
nano .env # defina ADMIN_USER e ADMIN_PASS seguros
docker build --no-cache -t studio-ponto:latest .
set -a && source .env && set +a
docker stack deploy -c docker-stack.yml studio-ponto
```

Verifique o healthcheck:
```bash
curl -fsS https://ponto.vpsconexao.org/health
```

---

## 3. Build Desktop Local (Windows / macOS / Linux)

* **Windows:** execute `build.bat` para gerar `dist\StudioPonto.exe` (sem janela de console, pronto para uso local ou empacotamento via `KraftenSetup`).
* **Linux / macOS:** execute `chmod +x build.sh && ./build.sh` para gerar `dist/studio-ponto`.
* Ao iniciar localmente, acesse `http://localhost:8080`.

---

## 4. Instalação como PWA (Android e iOS)

* **Android (Chrome):** abra `https://ponto.vpsconexao.org/`, toque no menu `⋮` e escolha **Adicionar à tela inicial / Instalar aplicativo**.
* **iOS (Safari):** abra `https://ponto.vpsconexao.org/`, toque em **Compartilhar** e selecione **Adicionar à Tela de Início**.

---

`© 2026 Desenvolvido por Heverton Eduardo Peres • Licença MIT`
