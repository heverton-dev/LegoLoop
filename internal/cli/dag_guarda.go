package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

const guardaUso = `uso: legoloop dag executar guardar [--dir DIR] < payload.json

  Gancho Stop do harness: sai com 2 se algum nó do porteiro está aberto e não concluído, e com 0 nos outros casos.
  A entrada padrão traz o payload do gancho; "stop_hook_active" verdadeiro libera a parada, para não repetir o bloqueio.
  Pasta .legoloop ausente, estado ilegível e payload ilegível nunca travam a sessão.
`

// payloadParada guarda o único campo do payload do gancho Stop que a guarda usa.
type payloadParada struct {
	JaBloqueou bool `json:"stop_hook_active"`
}

// cmdDagGuardar impede o agente de parar com nó aberto: exit 2 devolve o motivo ao modelo.
func cmdDagGuardar(args []string, d Deps) int {
	fs := newFlags("dag executar guardar", d)
	dir := fs.String("dir", ".", "pasta do projeto, onde fica .legoloop")
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 {
		fmt.Fprint(d.Stderr, guardaUso)
		return 2
	}
	if paradaJaBloqueada(d.Stdin) {
		return 0
	}
	abertos, err := runtimev5.NosAbertos(*dir)
	if err != nil || len(abertos) == 0 {
		return 0
	}
	fmt.Fprintf(d.Stderr, "Guarda do porteiro: há nó aberto sem conclusão (%s).\n", strings.Join(abertos, ", "))
	fmt.Fprintln(d.Stderr, "Rode legoloop dag executar concluir para cada nó e responda de novo.")
	return 2
}

// paradaJaBloqueada diz se o harness já bloqueou esta parada uma vez. Entrada ausente ou ilegível dá falso.
func paradaJaBloqueada(r io.Reader) bool {
	if r == nil {
		return false
	}
	raw, err := io.ReadAll(r)
	if err != nil {
		return false
	}
	var p payloadParada
	return json.Unmarshal(raw, &p) == nil && p.JaBloqueou
}
