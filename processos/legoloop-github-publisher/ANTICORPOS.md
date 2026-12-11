# Anticorpos — `legoloop-github-publisher`

- **AC-GHP-001 (Zero mutação local):** Nunca apagar arquivo do disco. O isolamento usa só `git rm --cached` e `.gitignore`. O nó `e02_isolar` segue essa regra.
- **AC-GHP-002 (Hash antes do envio):** Nunca enviar ao remoto sem o `manifest_sha256` aprovado pelo humano e conferido contra o disco. O nó `e06_publicar` recusa se o hash mudou.
- **AC-GHP-003 (Três ciclos):** A remediação da auditoria tem no máximo 3 ciclos. No quarto, pare e peça decisão humana.
- **AC-GHP-004 (Histórico com vazamento):** Nunca publicar histórico que contenha segredo. Peça a rotação das credenciais ou use o `snapshot`, que cria histórico novo só com arquivos limpos.
- **AC-GHP-005 (Sem força):** Nunca usar `--force`, `--no-verify` ou reescrita de histórico no remoto sem pedido explícito.
- **AC-GHP-006 (Segredo não aparece):** Nunca imprimir o valor de um segredo achado. O relatório traz só arquivo, linha e regra.
