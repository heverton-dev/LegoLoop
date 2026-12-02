---
schema: anticorpos.v1
processo: legoloop-studio-architect
total_anticorpos: 5
globais: 0
dominio: 5
regras_inviolaveis:
  - pacote: "internal/studioarchitect"
    antidoto: "termo modulo trocado por referencia; excecao pontual por arquivo para o valor de entrada macro, como em internal/rote..."
  - pacote: "internal/studioarchitect"
    antidoto: "colunas achadas pelo texto do cabecalho e status migrado, Edge PWA, adiado e descartado, com teste do formato do prot..."
  - pacote: "internal/studioarchitect"
    antidoto: "declarar o embed em pacote na raiz ou dentro de web/; o gate http-raiz compila e sobe o app de verdade e reprova esse..."
  - pacote: "skills/legoloop-studio-architect/references"
    antidoto: "reter o arquivo fora do repositorio, avisar o operador para rotacionar a chave e copiar so depois da limpeza"
  - pacote: "skills/legoloop-studio-architect/references"
    antidoto: "copiar a referencia sem alteracao, como o original; o alerta do hook continua ao ler o arquivo e nao exige nova acao"
---

# 🛡️ Banco de Anticorpos — legoloop-studio-architect

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json`.

## Regras de Domínio (5)

### `internal/studioarchitect`
- **Antídoto:** termo modulo trocado por referencia; excecao pontual por arquivo para o valor de entrada macro, como em internal/roteamento/classe.go
- **Erro Evitado:** termo proibido macro e modulo no codigo novo
- **Causa Raiz:** o valor de entrada macro do porte e o termo modulo violam a Lei 15 do vocabulario canonico
- **Assinatura:** `sha256:14b7c65da833a3bd678bd31c67f529b906619f8996e8cb266d46da2ae22323d3`

### `internal/studioarchitect`
- **Antídoto:** colunas achadas pelo texto do cabecalho e status migrado, Edge PWA, adiado e descartado, com teste do formato do protocolo
- **Erro Evitado:** matriz de rastreabilidade com colunas fixas
- **Causa Raiz:** a validacao assumia 4 colunas e 3 status, mas o protocolo de origem tem 5 colunas e o status Edge PWA
- **Assinatura:** `sha256:1bdac2bd8f82f3e8c86dc28c1f9ae882891afffea5271cf5747e330de89d44d1`

### `internal/studioarchitect`
- **Antídoto:** declarar o embed em pacote na raiz ou dentro de web/; o gate http-raiz compila e sobe o app de verdade e reprova esse defeito
- **Erro Evitado:** go embed web em cmd/server nao encontra o web da raiz
- **Causa Raiz:** o go embed so enxerga pastas abaixo do pacote que o declara; o app de teste copiou o padrao da topologia do modulo CORE-GO
- **Assinatura:** `sha256:8b1973354ec3afbb758a608e78466e94812dcd7483289fcab4fe0e760f692061`

### `skills/legoloop-studio-architect/references`
- **Antídoto:** reter o arquivo fora do repositorio, avisar o operador para rotacionar a chave e copiar so depois da limpeza
- **Erro Evitado:** referencia externa com valor de segredo
- **Causa Raiz:** a skill de origem trouxe um arquivo cuja leitura o hook leak-scan marcou como portador de um valor de segredo
- **Assinatura:** `sha256:1197a50f96b3f978c1ea2966eec8b4498bc880bdc8c0fe5dbecee528386ef82d`

### `skills/legoloop-studio-architect/references`
- **Antídoto:** copiar a referencia sem alteracao, como o original; o alerta do hook continua ao ler o arquivo e nao exige nova acao
- **Erro Evitado:** Emenda 2026-12-02: referencia com valor de segredo mantida pelo operador
- **Causa Raiz:** o operador decidiu manter platform-sso-deploy.md sem alteracao e aceitou a exposicao da chave; o bigbrain nao tem lista de excecoes para o leak-scan
- **Assinatura:** `sha256:c3e5ea612776ff0b62e94a9c78402fe3a75a943dbde443152c3c20abdb99390f`

## Regras Globais (0)

_Nenhuma regra cadastrada nesta seção._

