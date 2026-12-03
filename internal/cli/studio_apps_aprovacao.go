package cli

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// opcoesHarness reúne as opções do harness que não fazem parte da ConfigHarness.
type opcoesHarness struct {
	timeout      time.Duration
	aprovarSpecs bool
	semVuln      string
	semVisual    string
}

const orientacaoSemTerminal = `studio-apps harness: a aprovação das especificações é do operador e não há terminal aqui.
Agente: não aprove por ele. Peça ao operador rodar o comando abaixo no seu terminal (Git Bash ou PowerShell) na pasta do repositório.
O harness pergunta uma vez se aprova as especificações de todos os apps e segue sozinho.
Mais simples: pergunte ao operador no chat se aprova as especificações do lote. Com o sim dele, rode o mesmo comando com --aprovar-specs.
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
	fmt.Fprintln(d.Stdout, "Agente sem teclado: não espere e não aprove por ele. Pergunte ao operador no chat e, com o sim dele, rode o mesmo comando com --aprovar-specs.")
	fmt.Fprint(d.Stdout, "Aprovar as especificações de todos os apps da onda de uma vez? [S/n] (n = cancelar): ")
	linha, leu := lerLinhaSemBuffer(d.Stdin)
	if !leu {
		fmt.Fprintln(d.Stdout)
		fmt.Fprint(d.Stderr, orientacaoSemTerminal)
		return false, 3
	}
	resposta := strings.ToLower(strings.TrimSpace(linha))
	return resposta == "" || resposta == "s" || resposta == "sim" || resposta == "y" || resposta == "yes", 0
}

// lerLinhaSemBuffer lê um byte por vez até a quebra de linha, para não consumir a entrada do architect.
// O segundo valor é falso quando a entrada fechou sem nenhum byte (ninguém respondeu).
func lerLinhaSemBuffer(r io.Reader) (string, bool) {
	var linha []byte
	um := make([]byte, 1)
	for {
		n, err := r.Read(um)
		if n == 1 && um[0] == '\n' {
			return string(linha), true
		}
		if n == 1 {
			linha = append(linha, um[0])
		}
		if err != nil {
			return string(linha), len(linha) > 0
		}
	}
}

// stdinPodePerguntar diz se vale perguntar no teclado: console ou pipe (o mintty do Git Bash entrega o teclado
// como pipe). Arquivo comum e leitor em memória não perguntam.
func stdinPodePerguntar(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok || f == nil {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	// No Windows, os.SameFile confunde console e NUL. O NUL cai no exit 3 porque a leitura devolve EOF.
	return fi.Mode()&(os.ModeNamedPipe|os.ModeCharDevice) != 0
}
