# Briefing — Studio Ponto

## Sobre o vídeo
Vídeo explicativo do app Studio Ponto (pacote studio-ponto.zip). Estilo explicativo, 60 a 90 s, 16:9, 1080p, perfil legoloop-light.

## Direcionamentos gerais
O usuário não enviou briefing próprio. Esta seção não inventa tom nem público.
Perfil escolhido pelo usuário: legoloop-light.

## Fatos do app (fonte: Brutos/studio-ponto-src)
- Nome: Studio Ponto, slug studio-ponto, categoria Trabalho (studio-app.json).
- Subdomínio oficial: studio-ponto.hevertonperes.org (STATUS_PUBLICACAO_MULTI_LAUNCHER.md:41; o COMO_INSTALAR.md do pacote traz o endereço antigo ponto.vpsconexao.org, errado para o vídeo).
- Cor oficial: --kf-app-gold #FACC15, contraste AAA 11,58:1 contra texto escuro (tokens/tokens.json).
- Backend Go em binário único; build Docker sem CGO; PWA para Android e iOS; build desktop local (COMO_INSTALAR.md).
- Interface em web/index.html com motor web/vendor/ponto-engine.js.
- Autor: Heverton Eduardo Peres, licença MIT.

## Observações por etapa
- roteiro: ler main.go e web/index.html por inteiro antes de escrever (regra REA: sem recorte raso).
- motion: cor dourada só em fundo sólido e borda; texto em tom escuro (AAA).
