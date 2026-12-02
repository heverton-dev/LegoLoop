# Macro — Fundação

## O problema

A skill `studio-apps-go-architect` descreve 5 etapas de engenharia. Ela vive fora do Cofre e não tem gates executáveis. Cada agente a segue de um jeito, e o Quality Gate depende de o agente lembrar cada comando.

## A resposta

O Processo `legoloop-studio-architect` transforma as 5 etapas em 5 nós com gate binário. O que tem resposta única roda em Go, sem LLM. O que exige julgamento fica com o LLM, e o motor só valida o artefato dele.

| Etapa da skill | Nó | Quem faz |
| :--- | :--- | :--- |
| Classificar o porte | `n01_classificar` | Go. O operador declara o porte. |
| Especificar antes de codificar | `n02_especificar` | LLM, com Stop-Gate humano. |
| Construir a fundação | `n03_fundacao` | Go. Copia e parametriza os templates. |
| Implementar por fatia vertical | `n04_fatias` | LLM, com gate de fatia em Go. |
| Executar o Quality Gate e empacotar | `n05_gate_e_pacote` | Go. |

## Por que não tudo determinístico

Escrever o código de um app novo é geração. Nenhum script resolve isso. Por isso os nós n02 e n04 usam LLM. A fronteira é clara: o LLM escreve, o motor prova.

## Regras que valem sempre

- Taxonomia: `Studio <Palavra>`, `studio-<palavra>` e `studio-<palavra>.zip`.
- Negócio em `internal/<dominio>/` e infraestrutura em `internal/platform/`. Import direto entre domínios é proibido.
- Tokens `--kf-*` sem cor hexadecimal solta, zero emoji e zero `alert`, `confirm` e `prompt`.
- Todo comando de shell usa `timeout` e `< /dev/null`.
- Nenhum servidor sobe em segundo plano pelo shell. Os testes de servidor rodam em Go.
