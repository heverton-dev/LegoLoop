---
name: legoloop-sugerir-composicao
description: "Descobre e sugere novas composições sinérgicas a partir das peças e processos do acervo do LegoLoop (modo geral ou direcionado por tema), pontuando de 0 a 10 e executando fabricação e canonização da escolha."
consumes: Artifact:Matrix
produces: Artifact:Processo
artifact: out/sugestoes_composicao.json
gate: file_exists('out/sugestoes_composicao.json') && has_pattern('out/sugerir_composicao.json', '^\s*[\{\[]')
suggested_model: flash
---

# legoloop-sugerir-composicao — Descoberta e Composição Automática

> **Autor:** LegoLoop  
> **Versão:** 1.0.0  
> **Portas:** CLI (`legoloop sugerir-composicao`), Agente IA (`/legoloop-sugerir-composicao`) e Studio (`GET /api/suggest/composicoes`)  

---

## 1. Quando Usar

Use quando o usuário pedir ideias de novos Processos a partir do que já existe instalado no LegoLoop, seja varrendo todo o acervo ou informando um tema específico (ex: vídeos animados).

---

## 2. Protocolo de Execução para o Agente

1. **Coletar sugestões:** execute `legoloop sugerir-composicao --yes` (modo geral) ou `legoloop sugerir-composicao --tema "<tema>" --yes` (modo direcionado), que gera e imprime o Markdown temporário estruturado (ou use `--json` para leitura programática).
2. **Apresentar ao usuário:** exiba o Markdown estruturado numerado (`1..N`) contendo nome sugerido, peças e processos que formam o novo processo, o que faz e entrega, e a nota de `0` a `10` (com o caminho do arquivo `.md` temporário).
3. **Aguardar escolha:** peça ao usuário qual número deseja fabricar e canonizar (ou personalize o tema).
4. **Executar escolha:** ao receber o número `N`, execute `legoloop sugerir-composicao --tema "<tema>" --escolher N --yes` para fabricar, canonizar e verificar a espinha.
