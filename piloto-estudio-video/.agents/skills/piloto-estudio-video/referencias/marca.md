# Ronda da marca

Uma só mensagem, numerada, com a tua recomendação em cada linha (➡️). Antes de perguntar, olha para o que já existe em `marca/` e `material/` (logo, capturas, vídeos antigos) e tira de lá as cores e o tom. A pessoa responde "ok" ou só os números que muda.

Exemplo de mensagem (adapta as recomendações ao material dela):

```
Para a tua marca, responde "ok" ou só o que mudas:
1. Nome que aparece nos vídeos ➡️ <nome da pasta ou do logo>
2. Formato principal ➡️ 16:9 (1920×1080) para YouTube; 9:16 só nos shorts
3. Cores ➡️ fundo #0B1F3A, destaque #2F80ED, texto #FFFFFF (tiradas do teu logo)
4. Letra ➡️ títulos Montserrat 800, texto Inter 500
5. Legendas ➡️ palavra a palavra, 3–4 palavras de cada vez, em baixo, palavra dita a destaque
6. Ritmo ➡️ um corte ou movimento novo a cada 2–4 s
7. Música ➡️ discreta debaixo da voz (a tua pasta musica/), entra no início e nas mudanças de tema
8. Logo ➡️ pequeno no canto no fim, não durante o vídeo todo
9. Proibido ➡️ imagens paradas mais de 4 s, emojis no lugar de ícones, zooms aos saltos
10. Final ➡️ 3 s com o logo e "subscreve"
```

Depois das respostas, escreve `marca/MARCA.md` com tudo em números:

```
# Marca: <nome>
Formato: 1920×1080, 30 fps (shorts 1080×1920)
Cores: fundo #…, destaque #…, texto #…, aviso #…
Letras: títulos <família> <peso> <px>; texto <família> <peso> <px>; legendas <família> <peso> <px>
Legendas: <n> palavras por grupo, posição <px do fundo>, palavra dita a <cor>, sombra <…>
Ritmo: plano médio <s> s; nada parado > 4 s
Som: voz −14 LUFS; música ≈0,14 de volume debaixo da voz; efeitos só em ações que se veem
Logo: <onde, quando, tamanho>
Final: <o quê, quanto tempo>
Proibido: <lista>
```

Letras que não vêm com o HyperFrames: descarrega o `.woff2` (Google Fonts) para `estudio/assets/fonts/` com `@font-face` (ver `hyperframes/references/format.md`).
