package orchestrix

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/provider"
)

func TestNoDeCodigoEmHarnessHomologado(t *testing.T) {
	dir := t.TempDir()
	o := &Orchestrix{
		Inventory: provider.Inventory{CLIs: []provider.CLI{{Name: "omp", Path: os.Args[0]}}},
		ExtraEnv:  []string{"LEGOLOOP_HELPER=omp"},
	}
	text, usage, err := o.callHarnessInDir(context.Background(), provider.SourceOmp, "homologado", "omp:x", "PROMPT-DO-NO", dir, "low")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "PROMPT-DO-NO") || usage.Input != 40 || usage.Output != 7 {
		t.Fatalf("text = %q, usage = %+v", text, usage)
	}
	if _, err := os.Lstat(filepath.Join(dir, promptFile)); err == nil {
		t.Fatal("prompt.md deveria sair da pasta de trabalho")
	}
}

func TestNoDeCodigoEmHarnessReprovadoRecusado(t *testing.T) {
	o := &Orchestrix{
		Inventory: provider.Inventory{CLIs: []provider.CLI{{Name: "omp", Path: filepath.Join(t.TempDir(), "inexistente")}}},
	}
	for _, estado := range []string{"reprovado", "pendente", ""} {
		_, _, err := o.callHarnessInDir(context.Background(), provider.SourceOmp, estado, "omp:x", "p", t.TempDir(), "")
		if err == nil || !strings.Contains(err.Error(), "recusado") {
			t.Fatalf("estado %q: err = %v", estado, err)
		}
	}
}

func nodeOutroHarness(estado string) (*Orchestrix, func(string) dag.Node) {
	o := unitOrchestrix("")
	o.Inventory.CLIs = append(o.Inventory.CLIs, provider.CLI{Name: "omp", Path: os.Args[0]})
	o.ExtraEnv = []string{"LEGOLOOP_HELPER=omp"}
	o.EstadoHarness = func(harness, via string) string {
		if harness == "omp" && via == "oficial" {
			return estado
		}
		return ""
	}
	return o, func(id string) dag.Node {
		n := unitNode(id, "out/"+id+".json", "exit_code == 0", nil)
		n.ContextOut = nil
		n.Routing = dag.RoutingConfig{Mode: dag.ModeManual, Harness: "omp", Via: "oficial", Model: "omp:x"}
		return n
	}
}

func TestNoOutroHarnessReprovadoRecusado(t *testing.T) {
	repo := newRepoT(t)
	o, no := nodeOutroHarness("reprovado")
	_, err := o.Execute(context.Background(), no("n1"), repo)
	if err == nil || !strings.Contains(err.Error(), "recusado") {
		t.Fatalf("err = %v", err)
	}
	if c := worktreeCount(t, repo); c != 1 {
		t.Fatalf("worktree vazou: %d", c)
	}
}

func TestNoOutroHarnessHomologadoExecuta(t *testing.T) {
	repo := newRepoT(t)
	o, no := nodeOutroHarness("homologado")
	if _, err := o.Execute(context.Background(), no("n1"), repo); err != nil {
		t.Fatal(err)
	}
	if c := worktreeCount(t, repo); c != 1 {
		t.Fatalf("worktree vazou: %d", c)
	}
}

func TestDespacharViaGatewayPreencheResult(t *testing.T) {
	dir := t.TempDir()
	o := &Orchestrix{
		Inventory: provider.Inventory{
			CLIs:      []provider.CLI{{Name: "omp", Path: os.Args[0]}},
			RouterURL: "http://127.0.0.1:20128/v1",
		},
		RouterKey:    "chave-secreta-gw",
		RouterKeyURL: "http://127.0.0.1:20128/v1",
		ExtraEnv:     []string{"LEGOLOOP_HELPER=omp"},
	}
	text, res, err := o.DespacharViaGateway(context.Background(), GatewayRequest{
		Source: provider.SourceOmp,
		Estado: "homologado",
		Via:    viaRouter,
		Model:  "omp:x",
		Prompt: "PROMPT-GW",
		Dir:    dir,
		Effort: dag.EffortLow,
		Notes:  []string{"nota-previa"},
	})
	if err != nil {
		t.Fatalf("DespacharViaGateway erro: %v", err)
	}
	if !strings.Contains(text, "PROMPT-GW") {
		t.Fatalf("texto inesperado: %q", text)
	}
	if res.Harness != "omp" || res.Via != viaRouter || res.Model != "x" {
		t.Fatalf("Result Harness/Via/Model incorreto: %+v", res)
	}
	if res.Tokens.Input != 40 || res.Tokens.Output != 7 {
		t.Fatalf("Tokens incorretos: %+v", res.Tokens)
	}
	notas := strings.Join(res.Notes, " | ")
	if !strings.Contains(notas, "nota-previa") || !strings.Contains(notas, "gateway:") {
		t.Fatalf("Notes esperava nota-previa e gateway:, obteve: %v", res.Notes)
	}
}

func TestDespacharViaGatewayErros(t *testing.T) {
	o := &Orchestrix{
		Inventory: provider.Inventory{CLIs: []provider.CLI{{Name: "omp", Path: os.Args[0]}}},
	}
	casos := []struct {
		nome string
		req  GatewayRequest
		sub  string
	}{
		{"dir vazio", GatewayRequest{Source: provider.SourceOmp, Estado: "homologado"}, "pasta de trabalho vazia"},
		{"nao homologado", GatewayRequest{Source: provider.SourceOmp, Estado: "pendente", Dir: t.TempDir()}, "recusado"},
		{"desconhecido", GatewayRequest{Source: provider.Source("desconhecido"), Estado: "homologado", Dir: t.TempDir()}, "executor desconhecido"},
		{"sem credencial 9router", GatewayRequest{Source: provider.SourceOmp, Estado: "homologado", Via: viaRouter, Model: "9router/code", Dir: t.TempDir()}, "base confiável"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, res, err := o.DespacharViaGateway(context.Background(), c.req)
			if err == nil || !strings.Contains(err.Error(), c.sub) {
				t.Fatalf("esperava erro contendo %q, obteve %v (res=%+v)", c.sub, err, res)
			}
		})
	}
}
