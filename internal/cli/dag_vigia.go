package cli

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

const vigiaUso = `uso: legoloop dag executar vigiar [--dir DIR] < payload.json

  Gancho PreToolUse do harness: sai com 2 se a ferramenta grava o artefato de um nó que não está aberto, e com 0 nos outros casos.
  A entrada padrão traz o payload do gancho (tool_input.file_path ou notebook_path).
  Caminho fora do projeto, payload ilegível e estado sem artefatos nunca travam a sessão.
`

// payloadFerramenta guarda os campos do payload do gancho PreToolUse que a vigia usa.
type payloadFerramenta struct {
	Entrada struct {
		Arquivo string `json:"file_path"`
		Caderno string `json:"notebook_path"`
	} `json:"tool_input"`
}

// despacharGancho atende os pedidos de gancho do porteiro. Devolve falso se a ação não é de gancho.
func despacharGancho(args []string, d Deps) (int, bool) {
	if len(args) == 0 {
		return 0, false
	}
	switch args[0] {
	case "guardar":
		return cmdDagGuardar(args[1:], d), true
	case "vigiar":
		return cmdDagVigiar(args[1:], d), true
	}
	return 0, false
}

// cmdDagVigiar recusa a gravação do artefato de nó não aberto: exit 2 devolve o motivo ao modelo.
func cmdDagVigiar(args []string, d Deps) int {
	fs := newFlags("dag executar vigiar", d)
	dir := fs.String("dir", ".", "pasta do projeto, onde fica .legoloop")
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 {
		fmt.Fprint(d.Stderr, vigiaUso)
		return 2
	}
	caminho := caminhoDaFerramenta(d.Stdin)
	if caminho == "" {
		return 0
	}
	barreira, err := runtimev5.EscritaBarrada(*dir, caminho)
	if err != nil || barreira == "" {
		return 0
	}
	fmt.Fprintf(d.Stderr, "Vigia do porteiro: %s é o artefato de um nó que não está aberto (%s).\n", caminho, barreira)
	fmt.Fprintln(d.Stderr, "Rode legoloop dag executar abrir para o nó antes de gravar o arquivo.")
	return 2
}

// caminhoDaFerramenta devolve o arquivo que a ferramenta vai gravar, ou vazio se o payload não traz um.
func caminhoDaFerramenta(r io.Reader) string {
	if r == nil {
		return ""
	}
	raw, err := io.ReadAll(r)
	if err != nil {
		return ""
	}
	var p payloadFerramenta
	if json.Unmarshal(raw, &p) != nil {
		return ""
	}
	if p.Entrada.Arquivo != "" {
		return p.Entrada.Arquivo
	}
	return p.Entrada.Caderno
}
