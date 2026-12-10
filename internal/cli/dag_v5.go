package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

const dagV5Uso = `uso: legoloop dag-v5 <arquivo.processo.json> [--saida DIR] [--json]

Lê um processo, gera o DAG v5 e grava em DIR (padrão docs/dags).
O nome do arquivo tem data e termina em .v5.json. Arquivo que já existe não é sobrescrito.
Processo com menos de 3 etapas é recusado.
`

// dagV5Resultado é a saída --json do comando.
type dagV5Resultado struct {
	Arquivo string `json:"arquivo"`
	Bytes   int    `json:"bytes"`
}

// cmdDagV5 gera o DAG v5 de um processo e o grava em disco.
func cmdDagV5(_ context.Context, args []string, d Deps) int {
	fs := newFlags("dag-v5", d)
	saida := fs.String("saida", "docs/dags", "pasta onde o DAG v5 é gravado")
	asJSON := fs.Bool("json", false, "imprime o resultado em JSON")
	pos, rest := posicionais(args, 1)
	if err := fs.Parse(rest); err != nil {
		return 2
	}
	if pos = append(pos, fs.Args()...); len(pos) != 1 {
		fmt.Fprint(d.Stderr, dagV5Uso)
		return 2
	}
	res, err := gravarDagV5(pos[0], *saida, time.Now().UTC())
	if err != nil {
		return fail(d, err)
	}
	if *asJSON {
		return printJSON(d, res)
	}
	fmt.Fprintf(d.Stdout, "DAG v5 gravado em %s (%d bytes)\n", res.Arquivo, res.Bytes)
	return 0
}

// gravarDagV5 lê o processo, projeta o DAG v5 e o grava sem sobrescrever.
func gravarDagV5(arquivo, saida string, now time.Time) (dagV5Resultado, error) {
	var r dagV5Resultado
	b, err := os.ReadFile(arquivo)
	if err != nil {
		return r, err
	}
	var p processo.Processo
	if err := json.Unmarshal(b, &p); err != nil {
		return r, fmt.Errorf("processo %s: %w", arquivo, err)
	}
	pr, err := processo.ProjetarV5(p, now)
	if err != nil {
		return r, err
	}
	if err := os.MkdirAll(saida, 0o755); err != nil {
		return r, err
	}
	r.Arquivo = filepath.Join(saida, pr.DAGV5Nome)
	r.Bytes = len(pr.DAGV5)
	return r, escreverNovo(r.Arquivo, pr.DAGV5)
}

// escreverNovo grava o arquivo só se ele ainda não existe.
func escreverNovo(caminho string, dados []byte) error {
	f, err := os.OpenFile(caminho, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, errEsc := f.Write(dados)
	errFim := f.Close()
	if errEsc != nil {
		return errEsc
	}
	return errFim
}
