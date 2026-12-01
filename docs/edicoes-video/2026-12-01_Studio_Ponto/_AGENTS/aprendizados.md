# Aprendizados — 2026-12-01_Studio_Ponto


## Etapa motion-render (revisao do usuario sobre o preview v02)
- [x] Card em branco no gancho (planilha): todo card de cena traz conteudo real e legivel (celulas com valores, nunca so linhas vazias). Corrigido: planilha com cabecalho e valores.
- [x] Movimento de camera que corta ou cobre informacao e proibido. No motion-render a camera e so deriva 1.00x a 1.02x; zoom pontual pertence a etapa camera e nunca pode cortar texto. Foco em elemento usa FocusRing, nao zoom.
- [x] Selo (badge/chip) nunca quebra linha: white-space nowrap e largura medida. Texto nunca transborda a moldura. Verificado por Guard automatico (QUEBRA, TRANSBORDA, FORA_DA_AREA) nos quadros finais de cada cena.
- [x] Toda captura de dispositivo entra dentro de mockup. Criado docs/motion-style/library/DeviceMockups.tsx (desktop/notebook, tablet horizontal e vertical, celular horizontal e vertical), catalogado em catalog.json. Reutilizar em todo motion futuro com captura.
- [x] Dominio do Studio Ponto e studio-ponto.hevertonperes.org (STATUS_PUBLICACAO_MULTI_LAUNCHER.md:41), nao ponto.vpsconexao.org. O COMO_INSTALAR.md do pacote traz o endereco antigo: conferir o dominio na publicacao, nunca copiar do pacote.
- [x] Fechamento segue o padrao Studio Apps do Studio Terminal: logo do app + icone Studio Apps, wordmark Studio + nome do app, linha de plataformas, pilula do dominio, linha SUITE STUDIO APPS - hevertonperes.org - LICENCA MIT.
