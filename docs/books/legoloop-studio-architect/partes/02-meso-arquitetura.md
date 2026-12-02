# Meso — Arquitetura

## Os 5 nós

| Nó | Comando | Artefato | Gate |
| :--- | :--- | :--- | :--- |
| `n01_classificar` | `legoloop studio-architect classificar` | `porte.json` | `exit_code == 0` |
| `n02_especificar` | agente, depois `especificacao` | `especificacao.md` e `especificacao.json` | 4 seções e `aprovado: true` |
| `n03_fundacao` | `legoloop studio-architect fundacao` | `fundacao.json` | `exit_code == 0` |
| `n04_fatias` | agente, depois `fatia` | `fatias.json` | todas as fatias `aprovado` |
| `n05_gate_e_pacote` | `legoloop studio-architect gate --empacotar` | `gate.json` e `studio-<palavra>.zip` | `exit_code == 0` |

## Contratos de dados

- **`Config`:** `Slug`, `Porte`, `Legado`, `Dest`, `Dominio` e `Force`.
- **`Classificacao`:** `slug`, `porte`, `tier`, `motor`, `legado` e `modulos`, uma lista de referências por nó.
- **`Fundacao`:** `slug` e a lista de arquivos com o SHA-256 de cada um.
- **`RegistroFatia`:** `dominio`, `status`, `checks` e `timestamp`.
- **`ResultadoGate`:** `slug`, `checks`, `pacote`, `status` e `timestamp`.
- **`Check`:** `id`, `status` (aprovado, reprovado ou dispensado) e `detalhe`.

## Costuras de teste

- **Funções do motor:** `Classificar`, `ValidarEspecificacao`, `VerificarAprovacao`, `Fundar`, `ValidarFatia`, `RodarGate` e `Empacotar`.
- **`Deps`:** `Exec` (executa `go` e `govulncheck`), `Agora` (relógio) e `Servir` (sobe o app). Os testes trocam as três.
- **Executor real:** só aceita `go` e `govulncheck`, usa `exec.CommandContext` com prazo e lê stdin do dispositivo nulo.

## Carga lazy das referências

| Nó | Referências |
| :--- | :--- |
| n02 | `CORE-GO` e `CORE-OPS`, mais `REFACTOR` com `--legado` |
| n04 | `CORE-GO` e `CORE-UI` |
| n05 | `QUALITY` |

## Fluxo de artefatos

```
porte.json → especificacao.md + especificacao.json → fundacao.json → fatias.json → gate.json → studio-<palavra>.zip
```

Cada nó consome o artefato do anterior. O empacotamento ainda recusa arquivo alterado depois do gate.
