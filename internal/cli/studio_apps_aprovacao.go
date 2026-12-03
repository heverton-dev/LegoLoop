package cli

import (
	"fmt"
	"io"
	"strings"
	"time"
)

// opcoesHarness reúne as opções do harness que não fazem parte da ConfigHarness.
type opcoesHarness struct {
	timeout      time.Duration
	aprovarSpecs bool
}

const orientacaoSemTerminal = `studio-apps harness: a aprovação das especificações é do operador e não há terminal aqui.
Agente: não aprove por ele. Peça ao operador rodar o comando abaixo no seu terminal (Git Bash ou PowerShell) na pasta do repositório.
O harness pergunta uma vez se aprova as especificações de todos os apps e segue sozinho.
Se o operador já autorizou o lote nesta conversa, rode o mesmo comando com --aprovar-specs.
`

// aprovacaoDoLote decide se o architect roda com --yes. A flag --aprovar-specs vale como aceite do operador.
// Com terminal, o harness pergunta uma vez para a onda inteira. Sem terminal, devolve exit 3 e orienta o agente.
func aprovacaoDoLote(d Deps, flag, interativo bool) (bool, int) {
	if flag {
		return true, 0
	}
	if !interativo {
		fmt.Fprint(d.Stderr, orientacaoSemTerminal)
		return false, 3
	}
	fmt.Fprint(d.Stdout, "Aprovar as especificações de todos os apps da onda de uma vez? [S/n] (n = aprovar app por app): ")
	resposta := strings.ToLower(strings.TrimSpace(lerLinhaSemBuffer(d.Stdin)))
	return resposta == "" || resposta == "s" || resposta == "sim" || resposta == "y" || resposta == "yes", 0
}

// lerLinhaSemBuffer lê um byte por vez até a quebra de linha, para não consumir a entrada do architect.
func lerLinhaSemBuffer(r io.Reader) string {
	var linha []byte
	um := make([]byte, 1)
	for {
		n, err := r.Read(um)
		if n == 1 && um[0] == '\n' {
			return string(linha)
		}
		if n == 1 {
			linha = append(linha, um[0])
		}
		if err != nil {
			return string(linha)
		}
	}
}
