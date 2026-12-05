---
name: legoloop-brain
description: Consulta e gerencia a memoria universal dos 8 harnesses no Studio Brain via CLI local (recall, ingest, cofre ler, gatilho, doctor e servidor web loopback), sem expor segredos nem alterar transcricoes originais.
---

# Skill `legoloop-brain`

## Quando usar
Use esta Skill quando o usuario ou um Processo precisar consultar sessoes passadas (`recall`), executar carga ou varredura dos 8 harnesses (`claude`, `agy`, `opencode`, `mimo`, `omp`, `hermes`, `orca`, `legoloop`), ler copia bruta do cofre, gerenciar gatilhos ou abrir o painel web local do Studio Brain.

## Pre-requisitos
1. Binario `studio-brain.exe` compilado e acessivel no PATH ou em `C:\Users\trcnologia\Desktop\APPS\studio-brain\studio-brain.exe`.
2. Banco proprio em `DATA_DIR/brain.db` (SQLite WAL) e cofre append-only em `DATA_DIR/cofre`.
3. Fontes dos harnesses acessadas exclusivamente em modo somente leitura (`mode=ro` / `os.Open`).

## Comandos oficiais

### Consultar memoria (recall FTS5 com teto de 4 KB e maximo de 12 KB)
```powershell
studio-brain recall --query "<termo>" --projeto "<projeto>" --harness "<harness>"
```

### Carga inicial e varredura incremental
```powershell
studio-brain ingest --carga-inicial
studio-brain ingest --varrer
studio-brain ingest --harness claude --sessao "<id>"
```

### Leitura reconstituida do cofre (fora do servidor HTTP)
```powershell
studio-brain cofre ler --sessao "<harness>:<id>"
```

### Gatilhos nativos por harness (com copia de seguranca datada)
```powershell
studio-brain gatilho instalar --harness claude
studio-brain gatilho testar --harness claude
studio-brain gatilho remover --harness claude
```

### Diagnostico e contagem das 8 fontes
```powershell
studio-brain doctor --contagem
```

### Servidor web loopback (`127.0.0.1:47321`)
```powershell
studio-brain serve --addr 127.0.0.1:47321
```

## Comando `/brain` e instrucoes globais
- O comando `/brain` nos harnesses suportados (`claude`, `agy`, `opencode`, `mimo`, `omp`, `hermes`, `orca`, `legoloop`) aciona `studio-brain recall` para recuperar contexto sem carregar transcricoes inteiras.
- Gravacao de instrucoes globais nos harnesses ocorre somente apos aprovacao explicita do usuario e criacao de copia de seguranca datada.

## Saidas e Gates
- `recall` aplica redacao previa de segredos e sinaliza `cortado=true` ao atingir o teto configurado.
- `doctor --contagem` compara unidades nas 8 fontes com linhas em `sessao`, saindo com `0` quando iguais e `1` em caso de divergencia.
- O cofre bruto gzip nunca e servido por rotas HTTP nem indexado no FTS5.
