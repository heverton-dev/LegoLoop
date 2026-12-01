# Anticorpos — `legoloop-studio-deploy`

- **AC-SD-001 (Zero Segredos no Chat):** Nunca solicitar, receber ou imprimir tokens, senhas ou chaves SSH no chat. Se o usuário quiser alterar credenciais, exibir o guia `--guia <provedor>` e aguardar o usuário editar manualmente o `.env`.
- **AC-SD-002 (Contrato Real do Launcher):** O `studio-launcher-go` exige login via cookie (`POST /api/auth/login`) e upload multipart no campo `"package"` com `url` explícita (nunca `BasicAuth` ou campo `"file"`).
- **AC-SD-003 (Domínio Variável):** Nunca fixar `.vpsconexao.org` em código ou regex de destino; ler sempre o perfil escolhido no `.env`.
