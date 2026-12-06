# Catálogo de Variáveis de Ambiente do `agy`

Fonte: varredura direta no binário `C:\Users\trcnologia\AppData\Local\agy\bin\agy.exe` e nos wrappers locais `C:\Users\trcnologia\.local\bin\agy.cmd` e `C:\Users\trcnologia\.local\bin\agy-env.cmd` em 2026-12-06.

## Locais padrão para personalizar no Windows

| Escopo | Local | Observação |
| :--- | :--- | :--- |
| Permanente (usuário) | `HKCU\Environment` via `setx NOME VALOR` | Vale para novas sessões e qualquer forma de execução (`agy.cmd` ou `agy.exe`). |
| Sessão atual (PowerShell) | `$env:NOME = "VALOR"` | Vale apenas para o terminal atual. |
| Wrapper local (9Router / Gateway) | `C:\Users\trcnologia\.local\bin\agy-env.cmd` (`L5-L13`) | Limpa ou carrega variáveis `AGY_LLM_GATEWAY_*` conforme `~/.gw/harness_state/agy.json`. |
| Wrapper local (modelo offline) | `C:\Users\trcnologia\.local\bin\agy.cmd` (`L3-L11`) | Lê `AGY_OFF_MODEL` e injeta `--model` quando não há gateway. |

---

## 1. Wrapper local (`agy.cmd`)

### `AGY_OFF_MODEL`
- **Onde fica:** `C:\Users\trcnologia\.local\bin\agy.cmd:3-9` (definir via `setx AGY_OFF_MODEL <modelo>` ou no terminal).
- **O que comanda dentro do `agy`:** Seleção inicial do modelo fora do 9Router.
- **Estados da variável:** String com o nome/alias do modelo aceito pela flag `--model` (quando indefinida, usa o padrão do `agy`).
- **O que modifica:** Injeta `--model %AGY_OFF_MODEL%` na chamada a `agy.exe` se `AGY_LLM_GATEWAY_URL` não estiver definida e `--model` não tiver sido passado na linha de comando.

---

## 2. Interface, Terminal e Comportamento da CLI (`AGY_CLI_*`)

### `AGY_CLI_AUTO_COMPACT_OVERRIDE`
- **Onde fica:** `HKCU\Environment` (configurado atualmente como `140K`).
- **O que comanda dentro do `agy`:** Limite de tokens para disparar a autocompactação da conversa.
- **Estados da variável:** Inteiro (`700000`, `800000`), sufixo `K`/`M` (`140K`, `800K`, `0.5M`) ou porcentagem (`80%`) até a janela de contexto do modelo.
- **O que modifica:** Substitui o limiar padrão de autocompactação e exibe o override ativo em `/context` e `/model`.

### `AGY_CLI_THEME`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Tema visual da CLI.
- **Estados da variável:** Nome do tema (ex.: temas presentes no binário como `catppuccin-frappe`, `solarized-dark256`, `base16-snazzy`).
- **O que modifica:** Força o tema na sessão atual e impede que a troca de tema nas configurações tenha efeito enquanto estiver definida.

### `AGY_CLI_HIDE_LOGO`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Exibição da arte do logotipo na tela inicial da CLI.
- **Estados da variável:** Flag booleana/definida (formato exato de verdade não detalhado nas strings adjacentes do binário).
- **O que modifica:** Suprime a arte do logotipo mantendo as linhas de versão e conta.

### `AGY_CLI_LOGO_STYLE`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Estilo do logotipo exibido na CLI.
- **Estados da variável:** Não especificado nas strings adjacentes do binário.
- **O que modifica:** Altera o estilo visual do cabeçalho/logo da CLI.

### `AGY_CLI_HIDE_ACCOUNT_INFO`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Exibição de dados da conta no cabeçalho da CLI.
- **Estados da variável:** Flag booleana/definida (formato exato não detalhado nas strings adjacentes).
- **O que modifica:** Oculta e-mail e nível de plano (tier) no cabeçalho da interface.

### `AGY_CLI_CMD_OUTPUT_PERCENTAGE`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Altura máxima da caixa de saída de comandos no terminal.
- **Estados da variável:** Valor percentual numérico.
- **O que modifica:** Limita a porcentagem da altura da tela ocupada pela saída de comandos executados.

### `AGY_CLI_DISABLE_LATEX`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Renderização de fórmulas matemáticas LaTeX no terminal.
- **Estados da variável:** Flag definida/ativa para desabilitar.
- **O que modifica:** Desativa globalmente a renderização de fórmulas LaTeX na viewport do terminal.

### `AGY_CLI_DISABLE_MERMAID_ASCII`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Renderização ASCII de diagramas Mermaid no terminal.
- **Estados da variável:** Flag definida/ativa para desabilitar.
- **O que modifica:** Desativa a conversão de blocos Mermaid para arte ASCII na saída da CLI.

### `AGY_CLI_DISABLE_INLINE_MERMAID`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Renderização inline de diagramas Mermaid.
- **Estados da variável:** Flag definida/ativa para desabilitar.
- **O que modifica:** Desativa a renderização inline de diagramas Mermaid na interface da CLI.

### `AGY_CLI_DISABLE_ESCAPE_SEQUENCE_OPTIMIZATIONS`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Otimizações de desenho do renderizador de terminal.
- **Estados da variável:** Flag definida/ativa para desabilitar.
- **O que modifica:** Ignora otimizações de dirty-rectangle e diffing de sequências de escape no renderizador.

### `AGY_CLI_DISABLE_INPUT_MODE_REASSERT`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Reafirmação periódica/automática do modo de entrada do terminal.
- **Estados da variável:** Não especificado nas strings adjacentes do binário.
- **O que modifica:** Desativa a reafirmação do modo de entrada no terminal.

### `AGY_CLI_OSC7501`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Uso de sequências de terminal `OSC 7501`.
- **Estados da variável:** `on` ou `off` (documentado no binário).
- **O que modifica:** Força ativação (`on`) em terminais não detectados automaticamente ou desativa (`off`) o protocolo `OSC 7501`.

### `AGY_CLI_OSC7501_MESSAGES`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Envio/formato de mensagens via `OSC 7501`.
- **Estados da variável:** Não especificado nas strings adjacentes do binário.
- **O que modifica:** Controla o comportamento de mensagens `OSC 7501`.

### `AGY_CLI_FORCE_OSC8`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Hiperlinks `OSC 8` no terminal.
- **Estados da variável:** Não especificado nas strings adjacentes do binário.
- **O que modifica:** Força a emissão de links clicáveis `OSC 8` no terminal.

### `AGY_CLI_MAC_OPTION_AS_ALT`
- **Onde fica:** `HKCU\Environment` / shell (específico para macOS).
- **O que comanda dentro do `agy`:** Tratamento da tecla `Option` como `Alt` no macOS.
- **Estados da variável:** `0` (desativa e restaura comportamento antigo) ou padrão ativo.
- **O que modifica:** Altera o mapeamento da tecla `Option` em terminais macOS.

### `AGY_CLI_GRAPHICS`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Suporte gráfico na CLI.
- **Estados da variável:** Não especificado nas strings adjacentes do binário.
- **O que modifica:** Controla recursos gráficos no renderizador da CLI.

### `AGY_CLI_EXPERIMENTAL_RENDERING`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Modo experimental de renderização da CLI.
- **Estados da variável:** Não especificado nas strings adjacentes do binário.
- **O que modifica:** Habilita/controla o renderizador experimental da interface.

### `AGY_CLI_FAST_PROMPT_EDITOR`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Modo rápido do editor de prompt na CLI.
- **Estados da variável:** Não especificado nas strings adjacentes do binário.
- **O que modifica:** Altera o comportamento do editor de entrada de prompt.

### `AGY_CLI_MODEL_API_MAX_RETRIES`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Número máximo de retentativas em chamadas à API do modelo.
- **Estados da variável:** Inteiro positivo.
- **O que modifica:** Altera quantas vezes a CLI tenta novamente após falhas de API do modelo.

### `AGY_CLI_MODEL_MAX_OUTPUT_TOKENS`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Limite máximo de tokens de saída solicitados ao modelo.
- **Estados da variável:** Inteiro positivo.
- **O que modifica:** Sobrescreve o teto padrão de tokens de saída das respostas do modelo.

### `AGY_CLI_DISABLE_AUTO_UPDATE`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Verificação e atualização automática da CLI.
- **Estados da variável:** Flag definida/ativa para desabilitar.
- **O que modifica:** Impede que a CLI verifique ou aplique atualizações automáticas.

### `AGY_CLI_DISABLE_SAFETY_FILTERING`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Filtragem de segurança nas respostas/requisições.
- **Estados da variável:** Não especificado nas strings adjacentes do binário.
- **O que modifica:** Controla a desativação da filtragem de segurança quando suportada.

### `AGY_CLI_FORCE_FILE_TOKEN_STORAGE`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Armazenamento de tokens de autenticação.
- **Estados da variável:** Flag definida/ativa para forçar.
- **O que modifica:** Força o armazenamento de tokens em arquivo em vez do cofre/keyring do sistema operacional.

### `AGY_CLI_CDE_AUTH_ACTION`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Ação de autenticação em ambiente CDE (Cloud Development Environment).
- **Estados da variável:** `check` ou `login` (explícito no binário: `supported: check, login`).
- **O que modifica:** Executa verificação (`check`) ou login (`login`) para autenticação CDE.

### `AGY_CLI_BACKGROUND_TASK_IDLE_NUDGE_SECONDS`
- **Onde fica:** `HKCU\Environment` via `setx` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Intervalo de lembrete (nudge) para tarefas em segundo plano ociosas.
- **Estados da variável:** Inteiro em segundos.
- **O que modifica:** Ajusta o tempo de espera antes de notificar sobre tarefas em background ociosas.

### Outras flags `AGY_CLI_*` detectadas (sem documentação adjacente no binário)
- `AGY_CLI_EMBEDDED`: modo embutido da CLI.
- `AGY_CLI_INTERACTIVE_HEADLESS`: modo interativo headless.
- `AGY_CLI_NONINTERACTIVE_HEADLESS`: modo não-interativo headless.
- `AGY_CLI_MODEL_EXPERIMENT_PROFILES`: perfis experimentais de modelo.
- `AGY_CLI_REMOTE_CONTROL_WEB_VERSION`: versão web do controle remoto.
- `AGY_CLI_SWARM_BEE`: comportamento/indicador de swarm na CLI.
- `AGY_CLI_TOKEN_SEEDED`: indicação de token semeado (`=1`).
- `AGY_CLI_VARIANTS`: variantes de recursos da CLI.
- `AGY_CLI_VERSION_OVERRIDE`: sobrescrita da versão reportada pela CLI.
- `AGY_CLI_WORK_EFFICIENTLY`: modo de eficiência de trabalho na CLI.

---

## 3. Gateway de Modelos (`AGY_LLM_GATEWAY_*`)

### `AGY_LLM_GATEWAY_URL`
- **Onde fica:** `C:\Users\trcnologia\.local\bin\agy-env.cmd:5,10` (lida de `HKCU\Environment` quando a rota é `9router`).
- **O que comanda dentro do `agy`:** URL base do gateway LLM customizado.
- **Estados da variável:** URL HTTP/HTTPS válida (ex.: `http://127.0.0.1:...`).
- **O que modifica:** Redireciona as chamadas de modelo do `agy` para o gateway configurado.

### `AGY_LLM_GATEWAY_WIRE_PROTOCOL`
- **Onde fica:** `C:\Users\trcnologia\.local\bin\agy-env.cmd:6,10` e `HKCU\Environment`.
- **O que comanda dentro do `agy`:** Protocolo de comunicação usado com o gateway LLM.
- **Estados da variável:** Nome do protocolo aceito pelo gateway (ex.: OpenAI/Anthropic wire protocol).
- **O que modifica:** Define o formato de requisição e resposta enviado ao `AGY_LLM_GATEWAY_URL`.

### `AGY_LLM_GATEWAY_API_KEY`
- **Onde fica:** `C:\Users\trcnologia\.local\bin\agy-env.cmd:7,10` e `HKCU\Environment`.
- **O que comanda dentro do `agy`:** Chave de autenticação enviada ao gateway LLM.
- **Estados da variável:** String com a API key.
- **O que modifica:** Autentica as requisições feitas ao gateway LLM.

### `AGY_LLM_GATEWAY_MODELS`
- **Onde fica:** `C:\Users\trcnologia\.local\bin\agy-env.cmd:8,10` e `HKCU\Environment`.
- **O que comanda dentro do `agy`:** Lista de modelos expostos pelo gateway LLM.
- **Estados da variável:** Lista/especificação de modelos configurados para o gateway.
- **O que modifica:** Substitui os modelos disponíveis exibidos e selecionáveis no `agy`.

### `AGY_LLM_GATEWAY_EXTRA_MODELS`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Modelos adicionais registrados junto ao gateway LLM.
- **Estados da variável:** Entradas de modelo adicionais (entradas inválidas são ignoradas com log `[ModelConfig] Skipping invalid AGY_LLM_GATEWAY_EXTRA_MODELS entry`).
- **O que modifica:** Acrescenta modelos extras à lista do gateway sem substituir `AGY_LLM_GATEWAY_MODELS`.

### `AGY_LLM_GATEWAY_HEADERS`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Cabeçalhos HTTP extras enviados ao gateway LLM.
- **Estados da variável:** Não especificado nas strings adjacentes do binário.
- **O que modifica:** Adiciona cabeçalhos customizados às requisições ao gateway.

### `AGY_LLM_GATEWAY_PROXY_URL`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Endereço de proxy para conexões com o gateway LLM.
- **Estados da variável:** URL de proxy válida (erros exibem `proxy address %q is invalid`).
- **O que modifica:** Roteia o tráfego destinado ao gateway LLM através do proxy indicado.

### `AGY_LLM_GATEWAY_CA_CERT` / `AGY_LLM_GATEWAY_CLIENT_CERT` / `AGY_LLM_GATEWAY_CLIENT_KEY`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Certificados TLS/mTLS para conexão com o gateway LLM.
- **Estados da variável:** Caminho ou conteúdo de certificado/chave TLS.
- **O que modifica:** Configura validação de CA privada e autenticação mTLS com o gateway.

### `AGY_LLM_GATEWAY_TIER_PRO` / `AGY_LLM_GATEWAY_TIER_FLASH` / `AGY_LLM_GATEWAY_TIER_FLASH_LITE`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Mapeamento de modelos do gateway para os tiers `pro`, `flash` e `flash_lite` (usados por subagentes/roteamento).
- **Estados da variável:** Nome/ID do modelo no gateway.
- **O que modifica:** Define qual modelo do gateway responde por cada tier interno.

---

## 4. Autenticação, Rede, Certificados e Recursos (`AGY_*`)

### `AGY_ACCOUNT`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Conta ativa selecionada.
- **Estados da variável:** Identificador de conta/e-mail.
- **O que modifica:** Seleciona a conta utilizada pela sessão.

### `AGY_ADC_AUTH`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Autenticação via Application Default Credentials (ADC).
- **Estados da variável:** Não especificado nas strings adjacentes do binário.
- **O que modifica:** Habilita/controla o uso de ADC na autenticação.

### `AGY_CA_CERT`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Certificado de autoridade certificadora (CA) adicional para conexões TLS/gRPC.
- **Estados da variável:** Caminho para arquivo de certificado CA.
- **O que modifica:** Adiciona confiança ao certificado CA especificado em conexões HTTPS/gRPC.

### `AGY_PROXY_STRICT_SSL`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Verificação estrita de certificado SSL ao usar proxy.
- **Estados da variável:** Não especificado nas strings adjacentes do binário.
- **O que modifica:** Controla a rigidez da validação TLS em conexões via proxy.

### `AGY_ALLOWED_DOMAINS`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Domínios permitidos em políticas/callbacks.
- **Estados da variável:** Lista/padrão de domínios.
- **O que modifica:** Restringe ou libera domínios aceitos pelo cliente.

### `AGY_BUSINESS_PAYGO_TIER` / `AGY_CDE_ENTERPRISE_AUTH` / `AGY_CDE_SEAMLESS_AUTH` / `AGY_ACP_ENABLE_GATEWAY_AUTH`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Modos de autenticação corporativa/CDE/ACP e tier PAYGO.
- **Estados da variável:** Não especificado nas strings adjacentes do binário.
- **O que modifica:** Ajusta fluxos de autenticação corporativa e faturamento.

### `AGY_ENABLE_HUB` / `AGY_ENABLE_SHARED_SERVER` / `AGY_DEV_UI_URL` / `AGY_PLUGIN_AUTH_CALLBACK_PORT` / `AGY_REMOTE_CONTROL_VERSION_OVERRIDE` / `AGY_REQUIRE_AUTHENTICATED_UI_BOOTSTRAP` / `AGY_USE_BAIC_FETCH_CONFIG` / `AGY_USE_BAIC_FETCH_DEFAULT_CONFIG` / `AGY_GZIP_REQUEST_MIN_BYTES`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Hub, servidor compartilhado, URL de UI de dev, porta de callback de plugin, controle remoto, bootstrap autenticado, fetch de config BAIC e limiar de compressão gzip.
- **Estados da variável:** Porta numérica (`AGY_PLUGIN_AUTH_CALLBACK_PORT`), bytes (`AGY_GZIP_REQUEST_MIN_BYTES`), URL (`AGY_DEV_UI_URL`, validada com `Invalid AGY_DEV_UI_URL`) ou flags/versões.
- **O que modifica:** Ajusta infraestrutura interna de servidor, rede, UI e plugins do `agy`.

---

## 5. Telemetria OpenTelemetry e Runtime (`ANTIGRAVITY_*`)

### `ANTIGRAVITY_OTEL_ENABLED`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Exportação de telemetria OpenTelemetry.
- **Estados da variável:** Flag booleana (`true`/`false`).
- **O que modifica:** Ativa ou desativa o envio de traces e logs OpenTelemetry.

### `ANTIGRAVITY_OTEL_SERVICE_NAME` / `ANTIGRAVITY_OTEL_RESOURCE_ATTRIBUTES`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Identificação do serviço e atributos de recurso no OpenTelemetry.
- **Estados da variável:** String de nome de serviço e pares chave=valor de atributos OTel.
- **O que modifica:** Define os metadados enviados nos spans e logs OTel.

### `ANTIGRAVITY_OTEL_TRACES_EXPORTER` / `ANTIGRAVITY_OTEL_LOGS_EXPORTER`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Exportadores de traces e logs OTel.
- **Estados da variável:** Nome do exportador OTel.
- **O que modifica:** Seleciona o backend de exportação para traces e logs.

### `ANTIGRAVITY_OTEL_EXPORTER_OTLP_*`
Inclui: `ENDPOINT`, `PROTOCOL`, `INSECURE`, `HEADERS`, `TIMEOUT`, `COMPRESSION` (e variantes específicas `ANTIGRAVITY_OTEL_EXPORTER_OTLP_LOGS_*` e `ANTIGRAVITY_OTEL_EXPORTER_OTLP_TRACES_*`).
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Configuração do coletor OTLP.
- **Estados da variável:** URL `http`/`https` com host não vazio (`ENDPOINT`), `true` (`INSECURE`), cabeçalhos, timeout e compressão.
- **O que modifica:** Define destino, segurança, protocolo, cabeçalhos e timeout da telemetria OTLP.

### `ANTIGRAVITY_DISABLE_EMBEDDED_RIPGREP`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Uso do binário `ripgrep` embutido no `agy`.
- **Estados da variável:** Flag definida/ativa para desabilitar.
- **O que modifica:** Desativa o ripgrep embutido em favor do ambiente/sistema.

### `ANTIGRAVITY_APP_DATA_DIR` / `ANTIGRAVITY_SIDECAR_APP_DATA_DIR` / `ANTIGRAVITY_CONFIG_REL_DIR`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Diretórios de dados de aplicação e configuração.
- **Estados da variável:** Caminho absoluto único (`ANTIGRAVITY_SIDECAR_APP_DATA_DIR`) ou caminho relativo de configuração.
- **O que modifica:** Altera onde o `agy` e sidecars gravam estado, logs e configurações.

### `ANTIGRAVITY_MIC` / `ANTIGRAVITY_PYTHON` / `ANTIGRAVITY_NODE_PATH` / `ANTIGRAVITY_AGENTAPI_EXE`
- **Onde fica:** `HKCU\Environment` ou sessão do terminal.
- **O que comanda dentro do `agy`:** Caminhos/endpoints de microfone remoto (`mic-serve`), interpretador Python, Node e executável `agentapi`.
- **Estados da variável:** Endereço/caminho do recurso ou executável.
- **O que modifica:** Redireciona entrada de áudio (`ANTIGRAVITY_MIC`) ou binários auxiliares usados pelo agente.

---

## 6. Variáveis internas injetadas pelo `agy` (somente leitura no runtime)

Estas variáveis são definidas pelo próprio `agy` para sub-processos, comandos shell do agente e sidecars (não são destinadas à personalização manual):
- `ANTIGRAVITY_LS_ADDRESS` e `ANTIGRAVITY_CSRF_TOKEN`: endereço `host:port` do Language Server e token CSRF passados aos comandos shell do agente.
- `ANTIGRAVITY_CONVERSATION_ID`, `ANTIGRAVITY_TRAJECTORY_ID`, `ANTIGRAVITY_PROJECT_ID`: IDs da conversa, trajetória e projeto da sessão ativa.
- `ANTIGRAVITY_EXECUTABLE_DATA_DIR`, `ANTIGRAVITY_SIDECAR_UI_TOKEN`, `ANTIGRAVITY_SIDECAR_WEB_PORT`: diretório de dados, token e porta do sidecar.
- `ANTIGRAVITY_PLUGIN_SHIM_DIR`, `ANTIGRAVITY_CONTROL_IN`, `ANTIGRAVITY_CONTROL_OUT`, `ANTIGRAVITY_PERM_GRANTS`: controle interno de plugins e permissões.

## 7. Falsos positivos descartados da varredura

Strings encontradas no binário com prefixo `AGY_` ou `ANTIGRAVITY_` que **não** são variáveis de ambiente (são enums protobuf, eventos de telemetria, assinaturas de seção PE ou constantes internas):
- Eventos/enums: `AGY_ONBOARDING_*`, `ANTIGRAVITY_ANDROID_*`, `ANTIGRAVITY_IOS*`, `ANTIGRAVITY_DESKTOP_PRIMES`, `ANTIGRAVITY_CLICK`, `ANTIGRAVITY_NUDGE_IMPRESSION`, `ANTIGRAVITY_CROSS_SELL`, `ANTIGRAVITY_EDITOR_READY`, `ANTIGRAVITY_EXTENSION_*`, `ANTIGRAVITY_RESEARCH*`, `ANTIGRAVITY_REVIEW`, `ANTIGRAVITY_BROWSER*`, `ANTIGRAVITY_AGENTVCS_ACTION_FAILED`, `ANTIGRAVITY_AUTH_SUCCESS_APP`.
- Marcadores internos de binário/prefixo: `AGY_PE_O`, `AGY_PE_OVLY_0002`, `AGY_RG_OL9`, `AGY_ERROR`, `AGY_CMD`.
