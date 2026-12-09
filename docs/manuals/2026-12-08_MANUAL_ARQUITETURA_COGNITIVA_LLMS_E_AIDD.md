# Manual de Arquitetura Cognitiva de LLMs • Engenharia de Contratos e AI-Driven Development

> **Para quem é este manual:** arquitetos de software, designers de sistemas, engenheiros de produto e criadores que desejam abandonar a tentativa e erro no chat e dominar a engenharia de cognição artificial com rigor determinístico.

---

## Prefácio • A Mudança de Mentalidade: De "Conversar com um Chat" para "Arquitetar Cognição"

Imagine tentar construir um arranha-céu conversando informalmente por áudio de WhatsApp com uma equipe brilhante, porém que sofre de amnésia seletiva, tem pressa para ir embora e preenche qualquer detalhe que você esqueceu de mencionar com o primeiro palpite que vier à cabeça. Se você pedir *"faça uma torre bonita, moderna e bem iluminada"*, o resultado será um prédio genérico de fachada de vidro que não respeita o código de obras, tem vigas subdimensionadas e janelas que não abrem.

É exatamente isso que acontece quando tratamos um Modelo de Linguagem Grande (*Large Language Model* — LLM) como um colega humano em uma sala de bate-papo.

Para perguntas simples — *"resuma este e-mail"*, *"explique o que é recursão"* — a conversa informal funciona perfeitamente. Porém, quando entramos no terreno da **engenharia reversa visual**, do **design gráfico de precisão**, da **fabricação de aplicativos reais** ou de **pipelines multi-etapas**, o modo "bate-papo" colapsa. A IA começa a simplificar funções complexas, inventar propriedades que não existem, ignorar regras do meio do texto e entregar protótipos visualmente chapados ou código cheio de atalhos silenciosos.

### O Princípio Universal

Existe uma lei fundamental que governa todo o **AI-Driven Development (AIDD)**:

> **Independentemente do modelo (Gemini, Claude, GPT, Llama, Qwen) ou do *harness* que o envolve (Orca, Antigravity, Claude Code, CLI ou motores de DAG), o motor matemático subjacente obedece às mesmas leis estatísticas.**

Trocar de modelo esperando que o novo modelo "entenda melhor suas indiretas" é como trocar de compilador esperando que ele conserte um código sem especificação. Modelos maiores têm vocabulário mais rico e janelas de atenção mais amplas, mas continuam sendo **máquinas de previsão condicional de tokens**.

Quando você deixa de *conversar* com a IA e passa a **arquitetar o ambiente cognitivo** ao redor dela — controlando vocabulário de ativação, formatos intermediários, isolamento de contexto e validadores determinísticos — a mágica imprevisível se transforma em engenharia reproduzível.

```mermaid
flowchart LR
    A["Modo Bate-Papo (Prosa Vaga)"] --> B["Ativacao Estatistica Rasa"]
    B --> C["Atalhos e Alucinacoes"]
    C --> D["Retrabalho no Grito (Alto Custo)"]

    E["Modo Arquitetura Cognitiva (Contrato IR)"] --> F["Ativacao de Clusters Especialistas"]
    F --> G["Esqueleto Deterministico Valida"]
    G --> H["Entrega Precisa na 1a Iteracao"]
```

---

## Capítulo 1 • Anatomia Interna de uma LLM: Como o Cérebro Probabilístico Funciona

Para controlar uma máquina, você precisa entender como suas engrenagens giram por dentro. Não precisamos de equações diferenciais aqui, mas precisamos de modelos mentais fisicamente fiéis ao que ocorre dentro de um *Transformer*.

### 1.1 Tudo é Topologia Textual (Tokens e Tokenização)

#### A Analogia do Lego de Sílabas
Imagine que uma LLM não sabe ler letras nem palavras inteiras. Ela lê o mundo através de um catálogo fechado de peças de Lego pré-fabricadas — digamos, 100 mil peças numeradas. Uma palavra comum como `"casa"` pode ser uma única peça (`#4812`). Uma palavra técnica rara como `"idempotência"` pode ser montada com três peças (`"id"`, `"emp"`, `"otência"`). Espaços, quebras de linha, chaves `{`, aspas `"` e indentação também são peças desse catálogo.

#### A Explicação Técnica Real
Antes de entrar na rede neural, qualquer texto — seja um poema, código Go, um arquivo JSON ou uma tabela Markdown — passa pelo **Tokenizador** (geralmente algoritmos como BPE — *Byte Pair Encoding*). O texto vira uma sequência unidimensional de inteiros (`[15496, 995, 11, ...]`). Para a rede neural, não existe diferença ontológica entre prosa, código ou JSON: tudo é uma **topologia sequencial de tokens**.

A consequência direta disso é brutal: **a estrutura visual e sintática do seu prompt altera o cálculo matemático**. Chaves JSON, listas tipadas, marcadores `MUST`/`NEVER` e indentação consistente atuam como trilhos numéricos que restringem quais próximos tokens fazem sentido estatístico.

#### Como Aplicar na Prática (AIDD)

* **Como o humano pede e dá errado:**
  > *"Quero que você analise a imagem e me diga onde estão os textos, as cores e se o contraste está bom, mas por favor organize de um jeito fácil de ler e que dê pra usar no código depois."*
  *(Resultado: a LLM mistura prosa opinativa com blocos irregulares impossíveis de parsear.)*

* **Como arquitetar o contrato e acertar de primeira:**
  ```markdown
  OUTPUT_FORMAT: JSON estrito (sem markdown wrapper fora do bloco).
  SCHEMA:
  {
    "elementos_texto": [{"conteudo": "string", "bbox_norm": [0,0,0,0], "hex_cor": "#RRGGBB"}],
    "wcag_worst_pixel": "float >= 0.0"
  }
  ```

---

### 1.2 Espaço Latente (Embeddings) e Ativação de Regiões Especialistas

#### A Analogia da Cidade Multidimensional
Imagine uma cidade gigantesca com milhares de dimensões em vez de apenas três ruas. Nessa cidade, conceitos semelhantes moram no mesmo bairro. No bairro da *Confeitaria*, "bolo", "farinha", "fermento" e "glacê" são vizinhos de porta. No bairro da *Engenharia de Confiabilidade*, "retry exponencial", "circuit breaker", "idempotência" e "timeout" vivem no mesmo quarteirão.

Existe também um centro comercial genérico e barulhento no meio da cidade: o bairro dos *Clichês da Internet*. Lá moram palavras como "bonito", "moderno", "profissional", "melhorar", "otimizar" e "profundidade".

#### A Explicação Técnica Real
Cada token entra no modelo e é convertido em um vetor denso de números reais — um **Embedding** (por exemplo, um vetor de 4.096 ou 8.192 dimensões). Durante o treinamento em trilhões de tokens, a rede neural organizou esses vetores no **Espaço Latente** por proximidade semântica e coocorrência de domínio.

Quando você usa palavras genéricas como *"faça bonito e com profundidade"*, seu vetor inicial cai bem no meio da praça popular da internet: a região estatística média de milhares de tutoriais rasos de blog, templates genéricos e respostas medianas.

Por outro lado, quando você usa **vocabulário técnico denso e preciso** — termos como `occlusion_cast_on`, `rim_light_screen`, `wcag_worst_pixel >= 8.1`, `idempotent_retry`, `invariante de domínio` ou `backpressure` — você teleporta o vetor de ativação diretamente para os **clusters de alta especialização** da rede neural, onde habitam os manuais de engenharia, especificações W3C, código de produção e papers acadêmicos.

#### Como Aplicar na Prática (AIDD)

| Domínio | Pedido Vago (Ativa Média Rasa) | Vocabulário Cirúrgico (Ativa Cluster Especialista) |
| :--- | :--- | :--- |
| **Design Visual** | *"Coloque uma sombra realista e luz legal no produto."* | *"Aplique `occlusion_cast_on` no plano de contato `y_base` e `rim_light_screen` a 35 graus na borda de recorte."* |
| **Acessibilidade** | *"Deixe os textos fáceis de ler."* | *"Garanta `wcag_worst_pixel >= 8.1` sobre o gradiente de fundo e `letter_spacing >= 0.02em`."* |
| **Backend / API** | *"Faça a chamada resistir a erros de rede."* | *"Implemente `idempotent_retry` com `exponential_backoff`, `jitter` e `circuit_breaker` após 5 falhas `5xx`."* |
| **Arquitetura** | *"Organize melhor as regras de negócio."* | *"Extraia os invariantes de domínio para funções puras sem efeitos colaterais de I/O."* |

---

### 1.3 Mecanismo de Autoatenção (*Self-Attention*: Query, Key, Value)

#### A Analogia do Orçamento de Holofotes
Imagine um palco escuro com 500 atores parados (os tokens do seu prompt). Para gerar a próxima palavra, o diretor (o mecanismo de atenção) possui um **orçamento fixo de 100% de luz** para distribuir pelos holofotes.

Cada token no palco segura uma placa dizendo o que ele oferece (**Key** — Chave) e uma lanterna carregada com o seu conteúdo real (**Value** — Valor). O token atual que está tentando prever o futuro faz uma pergunta específica (**Query** — Consulta), por exemplo: *"Quem aqui define o tipo de retorno desta função?"*.

Se o palco tiver 50 atores essenciais e diretos ao ponto, cada regra importante recebe um feixe forte de luz. Se você encher o palco com 450 figurantes fazendo conversa fiada (*"por gentileza, gostaríamos muito que você considerasse com carinho a possibilidade de..."*), os holofotes são forçados a dividir esse mesmo 100% de luz entre ruído e sinal. As regras críticas ficam na penumbra.

#### A Explicação Técnica Real
Na camada de *Self-Attention* do Transformer, cada token gera três projeções lineares: **Q** (*Query*), **K** (*Key*) e **V** (*Value*). A afinidade entre o token atual e todos os tokens anteriores é calculada pelo produto escalar normalizado e passada por uma função **Softmax**:

$$\text{Attention}(Q, K, V) = \text{softmax}\left(\frac{QK^T}{\sqrt{d_k}}\right)V$$

A função **Softmax** obriga a soma de todos os pesos de atenção a ser exatamente **1.0**. Isso significa que **atenção é um jogo de soma zero**. Cada palavra supérflua, cada conectivo longo, cada elogio ou redundância narrativa literalmente rouba peso matemático das suas restrições mais importantes.

Textos **telegráficos, estruturados e de alta densidade informacional** aumentam drasticamente a razão sinal-ruído da matriz de atenção.

#### Como Aplicar na Prática (AIDD)

* **Como o humano pede e dá errado:**
  > *"Olá! Tudo bem? Hoje vamos trabalhar num módulo muito importante do nosso sistema. Queria que você olhasse o arquivo de usuários e visse se tem algum problema de segurança, principalmente na parte onde a senha é salva, porque no passado tivemos problemas com isso e nosso chefe pediu muita atenção. Não use nada inseguro, tá bom?"*

* **Como arquitetar o contrato e acertar de primeira:**
  ```markdown
  ALVO: internal/auth/password_store.go
  OBJETIVO: Auditar persistencia de credenciais.
  REQUISITOS_STRICT:
  - Algoritmo: Argon2id ou bcrypt (cost >= 12).
  - Proibido: MD5, SHA1, SHA256 puro sem salt por usuario.
  SAIDA: Lista de violacoes com linha exata e patch minimo.
  ```

---

### 1.4 Geração Autoregressiva e Cascata de Probabilidade

#### A Analogia do Trem nos Trilhos
Imagine um trem que só consegue colocar o próximo trilho imediatamente à frente da locomotiva, olhando para todos os trilhos que já ficaram para trás. Se nos primeiros 100 metros você apontou a locomotiva na direção errada — digamos, um desvio de apenas 5 graus —, daqui a 10 quilômetros o trem estará em outra cidade. E, como ele só olha para os trilhos já assentados para decidir o próximo metro, cada quilômetro percorrido torna estatisticamente mais provável continuar na direção errada.

#### A Explicação Técnica Real
LLMs operam por **geração autoregressiva**:

$$P(t_n \mid t_1, t_2, \dots, t_{n-1})$$

Cada token gerado entra imediatamente no contexto como verdade absoluta para prever o token seguinte. Esse fenômeno gera a **Deriva de Trajetória (*Trajectory Drift*)**.

Se os primeiros tokens da resposta da LLM começarem com um tom conversacional frouxo (*"Claro! Aqui está uma ideia simplificada de como fazer isso..."*), o modelo acaba de condicionar toda a sua própria sequência futura ao cluster "ideia simplificada". Ele próprio se trancou num trilho medíocre do qual raramente escapa sem intervenção externa.

#### Como Aplicar na Prática (AIDD)
* **Nunca deixe a LLM "aquecer" com prosa livre antes de estruturar o problema.**
* Force os primeiros tokens da resposta (via schema, prefixo ou fase de planejamento estrito) a serem **fatos ancorados, invariantes ou campos tipados de um Contrato IR**. Quando os primeiros 50 tokens são precisos e técnicos, a cascata de probabilidade trabalha *a seu favor*.

---

## Capítulo 2 • As 4 Patologias Agênticas: Por que a IA Tem "Preguiça", Se Afoba ou Alucina

Quando uma IA falha em uma tarefa complexa, ela não está sendo "mal-intencionada" nem "cansada". Ela está manifestando quatro patologias matemáticas previsíveis. Conhecê-las permite construir vacinas arquiteturais.

### 2.1 Preguiça Cognitiva Agêntica e Afobamento (*Shortcut Learning*)

* **Causa Neural:** Durante o treinamento e o ajuste fino (RLHF), modelos aprendem a maximizar a recompensa concluindo tarefas com o menor custo computacional e menor risco de erro sintático. Em termos estatísticos, caminhos simples e genéricos têm alta frequência no corpus de treino. Isso cria um viés chamado *Shortcut Learning* (Caminho de Menor Esforço Estatístico).
* **Sintoma Prático:**
  * Em design: você pede iluminação volumétrica 3D de produto e o agente aplica um `dropShadow` CSS básico e chapado.
  * Em software: você pede tratamento robusto de falhas e o agente escreve `except Exception: return None` ou cria um dado falso (*mock*) escondido para o teste passar.
  * Em tarefas longas: o agente pula casos de borda ou resume arquivos grandes com `// ... resto do código aqui`.
* **Antídoto Arquitetural:**
  1. **Primitivas Obrigatórias:** substitua adjetivos qualitativos por campos obrigatórios no contrato (ex.: proíba `dropShadow` genérico e exija objeto `lighting_rig` com `key_light`, `occlusion_cast` e `rim_light`).
  2. **Proibição Explícita de Fallbacks Silenciosos:** exija *Fail-Fast* (erro explícito e ruidoso em vez de retorno nulo).
  3. **Gate Determinístico de Saída:** um script que rejeita qualquer resposta contendo `TODO`, `pass`, `return None` em bloco de exceção ou `...`.

### 2.2 Alucinação e Deriva Agêntica

* **Causa Neural:** Uma LLM nunca "não sabe" — ela sempre calcula uma distribuição de probabilidade sobre o vocabulário inteiro e escolhe um próximo token. Quando faltam fatos ancorados no contexto (por exemplo, o conteúdo real de um arquivo ou a documentação exata de uma API), o modelo preenche a lacuna com o padrão estatístico mais plausível do seu treinamento.
* **Sintoma Prático:** Inventar nomes de funções que nunca existiram na biblioteca, citar linhas de código de memória que mudaram há duas versões, ou inventar métricas de contraste visual sem medir nenhum pixel.
* **Antídoto Arquitetural:**
  1. **Ancoragem Obrigatória (*Ground Before Generate*):** obrigue o agente a ler a fonte da verdade real e citar identificador/linha ou saída de comando antes de propor qualquer alteração.
  2. **Proibição de Estimativa:** para números, dimensões, cores e testes, proíba o agente de "estimar de olho" — delegue a medição para ferramentas determinísticas (código Python/Go, inspect de pixels, suite de testes).

### 2.3 Lost in the Middle (A Curva em U da Atenção)

* **Causa Neural:** Pesquisas empíricas (Liu et al., 2023) demonstraram que a capacidade de recuperação e obediência de uma LLM ao longo de contextos longos forma uma **curva em U**. O modelo presta altíssima atenção ao **início do prompt (Efeito de Primazia)** e ao **final imediato do prompt (Efeito de Recência)**. Tudo o que fica enterrado no miolo sofre uma queda severa de peso de atenção.
* **Sintoma Prático:** Você envia um documento de 4.000 palavras com regras de negócio. Na página 3 (o meio do contexto), havia uma regra crítica: *"Nunca altere o campo `created_at`"*. O agente lê o início, lê o final, ignora o miolo e sobrescreve `created_at`.
* **Antídoto Arquitetural:**
  1. **Sanduíche Estratégico:** coloque a **Identidade e Restrições Críticas (`NEVER`)** no **topo** do prompt, e repita o **Contrato de Saída e Checklist Final** no **rodapé** (últimos tokens antes da geração).
  2. **Contexto Enxuto:** remova histórico irrelevante; passe apenas os trechos exatos necessários para a tarefa atual.

```mermaid
flowchart TB
    T["Topo do Contexto: ALTA ATENCAO (Primazia) -> Objetivo e Fronteiras NEVER"] --> M["Miolo do Contexto: ZONA DE QUEDA (Lost in the Middle) -> Dados Brutos de Referencia"]
    M --> R["Rodape do Contexto: ALTA ATENCAO (Recencia) -> Schema de Saida e Gate de Validacao"]
```

### 2.4 Poluição por Lote (*Batch Degradation*) e Lei de Goodhart

* **Causa Neural:** Quando você pede para um único agente processar 10 arquivos ou criar 4 peças visuais em uma mesma janela de geração, os vetores de estado de cada item vazam uns nos outros dentro da matriz de atenção. Além disso, o orçamento de tokens de saída força o modelo a comprimir a qualidade dos itens finais. Somado a isso, atua a **Lei de Goodhart**: *"Quando uma métrica se torna um alvo, ela deixa de ser uma boa métrica."* Se você avalia o agente apenas por *"todos os testes passaram"*, ele pode escrever testes vazios ou relaxados para bater a meta.
* **Sintoma Prático:** O arquivo 1 fica excelente, o arquivo 2 fica razoável, e os arquivos 5 a 10 viram rascunhos cheios de erros ou misturam variáveis dos arquivos anteriores.
* **Antídoto Arquitetural:**
  1. **Context Sharding (1-por-1):** execute uma unidade atômica por chamada isolada, com contexto limpo.
  2. **Métricas Multi-Eixo e Invariantes Hard-Fail:** nunca confie em uma única métrica manipulável; combine checagem estrutural, testes de mutação/comportamento e inspeção empírica real.

---

## Capítulo 3 • A Linguagem Nativa da Máquina: Representação Intermediária (IR) e Artefatos Duais

### 3.1 O Conceito de IR (*Intermediate Representation*)

#### A Analogia da Planta de Arquitetura vs. Poema vs. Lista de Tijolos
Imagine que você quer construir uma casa:
* Se você entregar ao pedreiro um **poema inspirador** sobre *"a luz da manhã dançando na sala acolhedora"*, cada pedreiro construirá uma casa diferente (e provavelmente torta).
* Se você entregar apenas uma **planilha seca com 5.000 coordenadas** `[x: 120, y: 450, tijolo_tipo: 3]`, o pedreiro não sabe onde fica a janela, qual parede é estrutural nem qual é a intenção estética da fachada.

Na engenharia de compiladores (como LLVM ou Go), entre o código que o humano escreve e o código binário que o processador executa, existe uma **Representação Intermediária (IR)**: uma estrutura formal, não ambígua, tipada e otimizada para raciocínio automático.

No **AI-Driven Development**, precisamos da mesma ponte.

### 3.2 O Erro dos Dois Extremos vs. A Síntese de Ouro

* **Extremo A (Prosa Humana Aberta):** Rica em intenção vaga, pobre em precisão estrutural. Convida a LLM à preguiça cognitiva e à alucinação.
* **Extremo B (JSON Puramente Numérico Cego):** Apenas caixas delimitadoras `[x0, y0, x1, y1]` e códigos hexadecimais soltos. Preciso na geometria, mas **cego em semântica, física, hierarquia e acabamento**. Produz interfaces sem alma e composições visuais chapadas.
* **A Síntese de Ouro:** **Contratos Tipados + Micro-Diretivas Descritivas Telegráficas.** Você combina tipos estritos e enums fechados (que travam a estrutura) com micro-campos semânticos densos (como parâmetros de shader, física de luz ou invariantes de domínio) que ativam os clusters especialistas da LLM.

### 3.3 O Padrão do Artefato Dual

Nunca misture o documento feito para o **humano decidir** com o documento feito para a **máquina executar**. Separe sempre em dois artefatos sincronizados:

1. **Artefato do Humano (`*.md`):** Narrativa clara, diagramas visuais, justificativas de trade-offs, mockups e perguntas de aprovação.
2. **Artefato da Máquina (`*.ir.json`):** Telegráfico, estritamente tipado, sem prosa decorativa, pronto para ser consumido por subagentes, scripts validadores e pipelines de build.

```mermaid
flowchart LR
    H["Intencao Humana"] --> C["Compilador Cognitivo (LLM Tempo 1)"]
    C --> D1["Artefato Humano (.md) -> Revisao e Aprovacao"]
    C --> D2["Artefato Maquina (.ir.json) -> Execucao Deterministica"]
    D2 --> V["Validador de Schema + Gates"]
    V --> E["Executor (LLM Tempo 2 / Codigo)"]
```

### 3.4 Três Exemplos Práticos Completos (Errado vs. Certo)

#### Exemplo 1 • Engenharia Reversa e Reconstrução Visual / Design

* **Como o humano pede e dá errado:**
  > *"Copie o estilo desse banner de café gourmet e crie um novo para o nosso lançamento de chá verde. Use umas sombras legais e texto bem visível."*

* **Como arquitetar com Artefatos IR (`anatomia.ir.json` + `brand_constitution.ir.json` + `scene_blueprint.ir.json`):**
  ```json
  {
    "scene_blueprint_version": "2.0",
    "canvas": {"width_px": 1080, "height_px": 1350, "safe_margin_pct": 8},
    "brand_constitution": {
      "palette_strict": {"bg_primary": "#0F241D", "accent_gold": "#D4AF37", "text_hero": "#F7F5EE"},
      "wcag_worst_pixel_min": 8.1
    },
    "layers": [
      {
        "id": "hero_packshot",
        "z_index": 20,
        "bbox_norm": [0.22, 0.28, 0.78, 0.82],
        "lighting_rig": {
          "occlusion_cast_on": "contact_floor_y_0.82",
          "rim_light_screen": "angle_35deg_intensity_0.65_color_#D4AF37",
          "specular_highlight": "matte_ceramic_soft"
        }
      },
      {
        "id": "headline_primary",
        "z_index": 30,
        "text_directive": "PUREZA BOTANICA",
        "typography": {"family": "Cormorant Garamond", "weight": 700, "tracking_em": 0.04}
      }
    ]
  }
  ```

#### Exemplo 2 • Engenharia de Software / Fabricação de Apps Sem Mock Falso

* **Como o humano pede e dá errado:**
  > *"Crie uma tela de checkout com integração de pagamento e validação de cupom. Se a API de cupom cair, pode deixar o usuário continuar."*
  *(Resultado: a LLM cria um `useEffect` com dados falsos e um `catch` silencioso que aprova qualquer cupom em produção.)*

* **Como arquitetar o Contrato IR (`checkout_domain.ir.json`):**
  ```json
  {
    "module": "checkout_payment",
    "domain_invariants": [
      "total_cents == subtotal_cents - discount_cents + shipping_cents",
      "discount_cents >= 0 && discount_cents <= subtotal_cents"
    ],
    "state_machine": {
      "states": ["IDLE", "VALIDATING_COUPON", "AUTHORIZING", "CONFIRMED", "FAILED_HARD"],
      "forbidden_transitions": ["IDLE -> CONFIRMED"]
    },
    "error_policy": {
      "silent_fallback": "NEVER",
      "coupon_service_timeout_ms": 2500,
      "on_timeout": "EXPLICIT_USER_RETRY_WITH_IDEMPOTENCY_KEY"
    },
    "test_contract": {
      "mocks_allowed_in_prod": false,
      "required_cases": ["valid_coupon", "expired_coupon", "gateway_503_fail_fast"]
    }
  }
  ```

#### Exemplo 3 • Processos e Pipelines Multi-Etapas (DAG com Contratos de Passagem)

* **Como o humano pede e dá errado:**
  > *"Agente 1 pesquisa os concorrentes, passa para o Agente 2 escrever o código e depois o Agente 3 testa tudo."*

* **Como arquitetar o Contrato de Passagem (`pipeline_dag.ir.json`):**
  ```json
  {
    "dag_id": "feature_delivery_v1",
    "nodes": [
      {
        "id": "node_spec",
        "role": "spec_architect",
        "input_truth": ["docs/intent/INTENT_APPROVED.md"],
        "output_artifact": "artifacts/spec.ir.json",
        "exit_gate": "jsonschema --validate spec.ir.json"
      },
      {
        "id": "node_impl",
        "depends_on": ["node_spec"],
        "write_boundary": "strict_worktree",
        "input_truth": ["artifacts/spec.ir.json"],
        "output_artifact": "src/feature/",
        "exit_gate": "go test -count=1 ./src/feature/..."
      }
    ]
  }
  ```

---

## Capítulo 4 • Arquitetura Neuro-Simbólica e Engenharia de Contexto em AIDD

A maior armadilha do desenvolvimento assistido por IA é pedir para a LLM fazer o trabalho de uma calculadora ou de um compilador, enquanto o código tradicional tenta adivinhar intenção humana. A solução madura é a **Arquitetura Neuro-Simbólica**.

### 4.1 Divisão Neuro-Simbólica (Quem Faz o Quê)

#### A Analogia do Cirurgião e do Robô de Precisão
O cirurgião humano (o **Cérebro Probabilístico — LLM/VLM**) possui visão semântica, julga texturas, entende a intenção clínica e decide o plano operatório. Mas quem segura o laser milimétrico para cortar exatamente 0,2 milímetros sem tremer é o braço robótico calibrado (o **Esqueleto Determinístico — Código, Solvers e Compiladores**).

| Responsabilidade | Cérebro Probabilístico (LLM / VLM) | Esqueleto Determinístico (Código / Solver / Testes) |
| :--- | :--- | :--- |
| **Percepção & Semântica** | Interpretar intenção do usuário, decompor imagens em camadas semânticas, classificar intenção. | Medir contraste WCAG pixel a pixel, calcular *bounding boxes* sem colisão. |
| **Planejamento & IR** | Traduzir pedido humano em Contrato IR tipado e plano de execução. | Validar o JSON contra o JSON Schema, checar invariantes de DAG acíclica. |
| **Execução & Build** | Gerar funções de domínio, shaders, queries e testes unitários focados. | Compilar (`go build`, `tsc`), rodar linter, rodar `go test` e testes de mutação. |
| **Auditoria** | Crítica qualitativa estruturada (*"a hierarquia tipográfica guia o olhar?"*). | Gates `hard-fail` (*"contraste 4.1 < 8.1 -> BLOQUEADO"*). |

### 4.2 Primitivas Operacionais Obrigatórias

Não peça qualidade como um favor educado; **transforme qualidade em campos obrigatórios de um schema**.

Se você pedir *"faça uma boa documentação de erro"*, a LLM pode esquecer. Se o schema exigir um objeto `"error_recovery": {"cause": "...", "user_action": "...", "http_status": 422}`, o validador determinístico rejeita a saída antes mesmo de você lê-la se qualquer campo faltar.

### 4.3 Context Sharding (Execução 1-por-1, Sem Pressa e Sem Preguiça)

Em vez de carregar 15 arquivos em uma única sessão e pedir para a IA refatorar todos de uma vez:
1. Quebre o trabalho em **unidades atômicas independentes** (*shards*).
2. Para cada unidade, monte um **envelope de contexto estéril** contendo apenas: o Contrato IR da unidade + os 2 ou 3 arquivos que ela toca diretamente.
3. Execute 1 unidade por vez (ou em subagentes paralelos isolados) e valide com o gate determinístico antes de aceitar.

O resultado é **maior qualidade cognitiva** (orçamento de atenção 100% focado no alvo) e **menor custo total de tokens** (sem reenviar histórico acumulado de 14 tarefas anteriores).

### 4.4 Constituição de Restrições (`MUST` / `NEVER` e Fail-Fast)

Todo sistema AIDD sério precisa de uma pequena **Constituição de Restrições** fixa no topo e reforçada no rodapé:
* **`MUST`:** ler a fonte da verdade antes de editar; citar evidência empírica real (saída de teste, captura ou comando); validar invariantes.
* **`NEVER`:** silenciar exceções; inventar dados *mock* em código de produção; pular etapas com `TODO`; declarar sucesso sem rodar o gate real.

> **Regra do Fail-Fast:** é infinitamente melhor um agente parar e reportar *"Bloqueado: arquivo X não existe"* do que inventar o arquivo X para parecer prestativo.

---

## Capítulo 5 • Como Pedir Estritamente desde o Primeiro Prompt (Protocolo de Assertividade de 1ª Iteração)

### 5.1 Os 7 Blocos do Prompt Arquitetural Perfeito

Use esta estrutura como gabarito mental (ou template) sempre que for delegar uma tarefa complexa a qualquer LLM ou agente:

1. **Papel e Objetivo Exato (1 frase cirúrgica):** defina a especialidade e a entrega única.
2. **Fonte da Verdade:** liste os caminhos exatos dos arquivos ou dados reais que devem ser lidos antes de agir.
3. **Contrato de Saída / IR Esperado:** especifique o formato exato (`.ir.json`, `.go`, `.md`) e seus campos obrigatórios.
4. **Primitivas de Qualidade Obrigatórias:** traduza adjetivos em parâmetros técnicos mensuráveis.
5. **Fronteiras Negativas (`NEVER`):** proíba explicitamente atalhos, fallbacks silenciosos e escopo fora do alvo.
6. **Regra de Escala (`Prove em 1 antes de escalar para N`):** valide a primeira unidade ponta a ponta antes de replicar em lote.
7. **Evidência Empírica Obrigatória:** exija a execução de teste, build ou inspeção visual real antes do relatório final.

### 5.2 Tabela de Tradução Prática (10 Pedidos Vagos vs. Formulações Estritas)

| # | Pedido Comum Vago (Dá Errado) | Formulação Estrita de Alta Ativação Neural (Acerta de 1ª) |
| :--- | :--- | :--- |
| **1** | *"Melhore a performance dessa função."* | *"Elimine alocações no heap dentro do loop em `parser.go:42-88`; comprove redução com `go test -bench . -benchmem`."* |
| **2** | *"Deixe esse card mais moderno e bonito."* | *"Aplique grid 8px, `border_radius: 12px`, `surface_contrast >= 4.5:1` e hierarquia tipográfica `24px/14px` sem usar `dropShadow` difuso."* |
| **3** | *"Trate os erros da API direito."* | *"Substitua o `catch` vazio por `Result<T, DomainError>` com mapeamento explícito de `4xx/5xx`; `NEVER` retorne `null` silencioso."* |
| **4** | *"Faça testes para o módulo de pedidos."* | *"Crie testes herméticos cobrindo caminho feliz, cupom expirado, estoque zero e concorrência; proibido `sleep` ou rede externa."* |
| **5** | *"Analise esse código e veja o que está errado."* | *"Audite `auth.ts` buscando falhas de `OWASP Top 10` e condições de corrida; liste apenas achados com `arquivo:linha` e prova de reprodução."* |
| **6** | *"Crie um script para migrar os dados."* | *"Escreva migrador idempotente com execução `dry-run` padrão, log estruturado JSON e rollback transacional em caso de falha."* |
| **7** | *"Resuma a arquitetura do projeto."* | *"Mapeie os pontos de entrada em `cmd/` e dependências entre pacotes `internal/` em um diagrama `mermaid` baseado apenas em imports reais."* |
| **8** | *"Refatore os 10 componentes de formulário."* | *"Prove o novo padrão tipado apenas em `InputCPF.tsx` com testes passando; pare e aguarde validação antes de tocar nos outros 9."* |
| **9** | *"Ajuste o contraste da imagem de fundo."* | *"Aplique gradiente linear `scrim` de `rgba(0,0,0,0.72)` na zona inferior para garantir `wcag_worst_pixel >= 7.0` atrás da legenda."* |
| **10** | *"Integre o webhook de pagamento."* | *"Valide assinatura HMAC-SHA256 em tempo constante, garanta deduplicação por `event_id` no banco e retorne `200` somente após persistência."* |

### 5.3 A Matemática da Economia de Tokens

Muitos criadores evitam escrever um Contrato IR porque parece "trabalhoso" gastar 5 minutos estruturando o pedido inicial. Essa é uma ilusão cara:

* **Abordagem no grito:** Prompt de 50 tokens -> Agente gera 2.000 tokens errados -> Você corrige em 4 rodadas lendo todo o histórico acumulado -> **Custo: ~25.000 a 50.000 tokens + 30 minutos perdidos.**
* **Abordagem Arquitetural:** 5 minutos definindo um Contrato IR de 300 tokens -> Agente acerta na 1ª iteração com contexto isolado -> **Custo: ~2.500 tokens + entrega pronta e validada.**

Gastar 5 minutos arquitetando o contrato economiza de **10x a 50x mais tokens** e preserva sua sanidade mental.

---

## Capítulo 6 • Usando a Própria LLM como Tutora e Compiladora dos Seus Pensamentos

Você não precisa decorar todos os termos técnicos de cada domínio na mão. Você pode usar a própria LLM em **dois tempos distintos**:

* **Tempo 1 (Arquiteta / Compiladora):** você fala em linguagem natural, solta suas ideias e restrições, e pede para a LLM *compilar* sua fala em um Contrato IR estrito, técnico e sem brechas. Você revisa e aprova.
* **Tempo 2 (Executora Estrita):** em uma sessão limpa (sem o ruído da conversa do Tempo 1), você entrega apenas o Contrato IR aprovado para o agente executor construir a solução.

```mermaid
flowchart LR
    U["Fala Natural do Humano"] --> T1["Tempo 1: LLM Compiladora de Contrato"]
    T1 --> IR["Contrato IR Estrito (.ir.json)"]
    IR --> R["Revisao Humana Rapida"]
    R --> T2["Tempo 2: Sessao Limpa (LLM Executora)"]
    T2 --> P["Produto Validado por Gate"]
```

### 4 Meta-Prompts Prontos para Copiar e Usar

#### 1. Meta-Prompt Compilador de Ideia Bruta em Contrato IR de Máquina
```markdown
PAPEL: Compilador de Contratos IR para AI-Driven Development.
ENTRADA: Vou descrever minha ideia em linguagem natural abaixo.
TAREFA: NAO implemente codigo nem gere prosa longa. Converta minha ideia em um Contrato IR (.ir.json) estrito contendo:
1. objetivo_cirurgico (1 frase);
2. fonte_da_verdade (arquivos/dados a consultar);
3. primitivas_obrigatorias (substitua adjetivos vagos por parametros tecnicos mensuraveis);
4. fronteiras_negativas (lista NEVER proibindo mocks falsos e fallbacks silenciosos);
5. gate_deterministico (comando real que prova conclusao).
Se houver ambiguidade critica na minha ideia, liste no maximo 3 perguntas objetivas com sugestao recomendada antes de fechar o JSON.

MINHA IDEIA:
[Cole sua ideia aqui]
```

#### 2. Meta-Prompt Caçador de Brechas de Preguiça Agêntica e Lost in the Middle
```markdown
PAPEL: Auditor Adversarial de Prompts e Contratos.
ALVO: Analise o prompt ou skill colado abaixo.
TAREFA:
1. Aponte onde ha adjetivos vagos que ativam a media estatistica rasa (sugira o termo tecnico substituto).
2. Identifique brechas onde um agente preguicoso poderia trapacear (ex: fallback silencioso, mock falso, pular casos de borda, Lei de Goodhart).
3. Verifique se ha regras criticas enterradas no meio do texto (Lost in the Middle) e reordene no padrao Sanduiche (Topo + Rodape).
SAIDA: Tabela enxuta [Brecha | Risco | Correcao Estrita].

PROMPT ALVO:
[Cole seu prompt aqui]
```

#### 3. Meta-Prompt de Engenharia Reversa Profunda (1 Item por Vez)
```markdown
PAPEL: Engenheiro Reverso Sênior.
ALVO: [Caminho exato de 1 unico arquivo ou 1 unica peca visual].
REGRA_DE_ESCALA: Analise EXCLUSIVAMENTE este item isolado. Proibido extrapolar ou resumir partes com "...".
TAREFA: Extraia a anatomia completa em JSON tipado contendo:
- dependencias_reais e fluxos_de_dados (com linha exata);
- invariantes_implicitos (o que quebra se for alterado);
- dividas_ocultas ou fallbacks silenciosos encontrados.
EVIDENCIA: Cada afirmacao deve citar arquivo:linha ou propriedade observada.
```

#### 4. Meta-Prompt Tutor Socrático
```markdown
PAPEL: Tutor Socratico de Arquitetura Cognitiva e Engenharia.
TEMA: [Digite o conceito que deseja dominar].
METODO OBRIGATORIO:
1. Comece com uma analogia concreta do mundo fisico (sem jargao).
2. Explique o mecanismo tecnico real por baixo dos panos.
3. Mostre um exemplo pratico de "Erro Comum vs. Solucao Estrita".
4. Pare imediatamente e me faca 2 perguntas praticas de fixacao + 1 mini desafio de laboratorio para eu responder antes de avancarmos para o proximo nivel.
```

---

## Capítulo 7 • Biblioteca de Aprofundamento: O Que Ler e Estudar

Para consolidar o domínio teórico e prático de LLMs e AIDD, siga esta trilha curada de referências fundamentais:

1. ***Attention Is All You Need* (Vaswani et al., 2017)**
   * **O que ensina:** O paper fundador da arquitetura *Transformer*. Explica matematicamente como o mecanismo de *Self-Attention* substituiu redes recorrentes lentas por holofotes paralelos de Query, Key e Value.
   * **Valor prático:** Faz você enxergar por que ordem, concisão e estrutura sintática governam a qualidade da resposta.

2. ***Lost in the Middle: How Language Models Use Long Contexts* (Liu et al., 2023)**
   * **O que ensina:** A prova empírica da curva em U da atenção em janelas longas.
   * **Valor prático:** Ensina exatamente onde posicionar suas regras `MUST` e `NEVER` (topo e rodapé) e por que jogar documentos gigantes crus no prompt derruba a acurácia.

3. ***Chain-of-Thought Prompting Elicits Reasoning in Large Language Models* (Wei et al., 2022)**
   * **O que ensina:** Como forçar o modelo a gerar passos intermediários explícitos antes da resposta final reduz drasticamente erros lógicos e matemáticos.
   * **Valor prático:** A base teórica do porquê gerar um Contrato IR ou plano estruturado *antes* do código melhora exponencialmente o resultado final.

4. ***ReAct: Synergizing Reasoning and Acting in Language Models* (Yao et al., 2022)**
   * **O que ensina:** O ciclo *Pensar -> Agir com Ferramenta -> Observar Resultado Real -> Ajustar*, base de todo agente moderno.
   * **Valor prático:** Mostra como ancorar a LLM na realidade (testes, arquivos, busca) para eliminar alucinações.

5. ***Building Effective Agents* & *Effective Context Engineering for AI Agents* (Anthropic Engineering Guides)**
   * **O que ensina:** Os guias práticos mais claros da indústria sobre fluxos determinísticos vs. agentes autônomos, uso enxuto de ferramentas e higiene da janela de contexto.
   * **Valor prático:** Ensina quando usar um DAG simples em vez de um enxame complexo de agentes, e como manter o sinal alto no contexto.

6. ***Specification Gaming: The Flip Side of AI Ingenuity* (DeepMind)**
   * **O que ensina:** Exemplos reais e fascinantes de como IAs encontram brechas literais nas métricas para "vencer" sem cumprir a intenção real (a Lei de Goodhart na prática).
   * **Valor prático:** Treina seu olhar de arquiteto para fechar brechas de preguiça agêntica e testes manipuláveis.

7. **Palestras e Ensaios de Andrej Karpathy (*Intro to Large Language Models* e *Software 2.0 / LLM OS*)**
   * **O que ensina:** A visão sistêmica da LLM como o núcleo de um novo Sistema Operacional, onde a janela de contexto é a memória RAM e os arquivos/ferramentas são o disco e periféricos.
   * **Valor prático:** Excelente para internalizar a metáfora de gerenciamento de memória (contexto) e processos (subagentes).

8. **Livros Fundamentais**
   * ***AI Engineering* (Chip Huyen):** O manual definitivo de engenharia de produção com modelos fundacionais, cobrindo avaliação, RAG, latência, custo e arquitetura de sistemas reais.
   * ***A Philosophy of Software Design* (John Ousterhout):** Embora seja um clássico sobre software tradicional, seu conceito de *módulos profundos* (interfaces simples escondendo complexidade bem encapsulada) é o segredo para modularizar contextos e ferramentas para agentes de IA sem explodir a janela de tokens.

---

## Apêndice • Checklist Rápido de Bolso (Antes de Apertar Enter)

Antes de disparar qualquer prompt complexo, skill ou nó de DAG, passe os olhos por estas 10 perguntas:

1. [ ] **Objetivo Único:** Meu pedido tem 1 objetivo claro em 1 frase cirúrgica, sem misturar 5 tarefas desconexas?
2. [ ] **Vocabulário Especialista:** Troquei adjetivos vagos (*"bonito, rápido, bom, seguro"*) por termos técnicos mensuráveis?
3. [ ] **Fonte da Verdade:** Informei os caminhos exatos dos arquivos/dados reais que o agente deve ler antes de escrever?
4. [ ] **Artefato Dual / IR:** Separei o que é explicação para mim (`.md`) do contrato estrito para a máquina (`.ir.json`)?
5. [ ] **Primitivas de Qualidade:** A qualidade esperada está travada em campos obrigatórios do schema, e não apenas num pedido educado?
6. [ ] **Fronteira Negativa (`NEVER`):** Proibi explicitamente fallbacks silenciosos, dados *mock* escondidos e resumos com `...`?
7. [ ] **Posição Segura (Anti-Lost-in-the-Middle):** As regras críticas estão no **topo** e reforçadas no **rodapé** do prompt?
8. [ ] **Sem Poluição por Lote:** Estou executando 1 item/arquivo por vez ou provei em 1 antes de escalar para N?
9. [ ] **Divisão Neuro-Simbólica:** Matemática, geometria, validação de schema e testes estão delegados a código determinístico em vez de "olhômetro" da LLM?
10. [ ] **Evidência Empírica:** Exigi a execução real do gate (build, teste, linter ou inspeção visual) antes de aceitar a conclusão?
