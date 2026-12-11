package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

// opcoesDagExecutar reúne o que `dag linters --executar` precisa.
type opcoesDagExecutar struct {
	dag    string
	no     string
	raiz   string
	extras []string
}

// dagExecutar roda os linters declarados pelo nó (runtimev5.ExecutarLinters) e bloqueia o nó no primeiro que reprovar.
// A auditoria (um evento JSON por linha) vai para a saída padrão. Código 0 libera o nó, 1 bloqueia, 2 é erro de uso.
// Os argumentos extras vão ao fim de cada comando de linter e valem a partir da pasta --raiz.
func dagExecutar(ctx context.Context, d Deps, o opcoesDagExecutar) int {
	if o.dag == "" || o.no == "" {
		fmt.Fprint(d.Stderr, dagUso)
		return 2
	}
	n, err := lerNoDoDag(o.dag, o.no)
	if err != nil {
		return fail(d, err)
	}
	aud := runtimev5.NovaAuditoria(d.Stdout, traceDoNo(o.dag, o.no))
	if err := runtimev5.ExecutarLinters(ctx, n, aud, runtimev5.ExecutorEm(o.raiz, o.extras)); err != nil {
		fmt.Fprintln(d.Stderr, err)
		return 1
	}
	return 0
}

// traceDoNo monta o trace_id da auditoria: pasta do Processo (processos/<slug>/) e id do nó.
func traceDoNo(arquivoDag, id string) string {
	abs, err := filepath.Abs(arquivoDag)
	if err != nil {
		abs = arquivoDag
	}
	return filepath.Base(filepath.Dir(abs)) + ":" + id
}

// lerNoDoDag lê o DAG v5 e devolve o nó de id dado.
func lerNoDoDag(arquivo, id string) (v5.Node, error) {
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return v5.Node{}, err
	}
	var doc struct {
		Nodes []v5.Node `json:"nodes"`
	}
	if err := json.Unmarshal(dados, &doc); err != nil {
		return v5.Node{}, fmt.Errorf("%s: %w", arquivo, err)
	}
	for _, n := range doc.Nodes {
		if n.ID == id {
			return n, nil
		}
	}
	return v5.Node{}, fmt.Errorf("%s: nó %q não existe", arquivo, id)
}
