package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/brain"
	"github.com/heverton-dev/LegoLoop/internal/provider"
)

// fabricarComDialeto roda o fabricar em dry-run com o dialeto dado e devolve o código e o rig.
func fabricarComDialeto(t *testing.T, dialeto string) (int, *fabRig) {
	t.Helper()
	srv, _, _ := fakeOllama(t)
	r := newFabRig(t)
	r.d.Discover = func(context.Context) provider.Inventory { return invOllama() }
	r.d.Fabricar = &FabricarDeps{Matriz: matrizCLI(), Clock: func() time.Time { return fabCLINow }, BrainOpts: []brain.Option{brain.WithOllamaURL(srv.URL)}}
	args := r.semModelo("extrator", "--yes", "--sem-entrevista", "--dry-run", "--json", "--dialeto", dialeto)
	return run(t, r.d, args...), r
}

func TestFabricarDialetoFlag(t *testing.T) {
	code, r := fabricarComDialeto(t, "v5")
	if code != 0 {
		t.Fatalf("--dialeto v5 deve sair com 0, saiu %d: %s", code, r.errb)
	}
	var res struct {
		Warnings  []string `json:"warnings"`
		Artifacts struct {
			DagV5Path string `json:"dag_v5_path"`
		} `json:"artifacts"`
	}
	if err := json.Unmarshal(r.out.Bytes(), &res); err != nil {
		t.Fatalf("stdout deve ser JSON: %v\n%s", err, r.out)
	}
	aviso := strings.Contains(strings.Join(res.Warnings, "\n"), "DAG v5 exige 3")
	if res.Artifacts.DagV5Path == "" && !aviso {
		t.Errorf("a flag deve chegar ao Request: sem DAG v5 e sem aviso\n%s", r.out)
	}
}

func TestFabricarDialetoFlagInvalido(t *testing.T) {
	code, r := fabricarComDialeto(t, "v4")
	if code != 2 {
		t.Fatalf("dialeto inválido deve sair com 2, saiu %d", code)
	}
	if !strings.Contains(r.errb.String(), "dialeto") {
		t.Errorf("a mensagem deve citar o dialeto:\n%s", r.errb)
	}
	if len(r.files(t)) != 0 {
		t.Errorf("nada pode ser gravado: %v", r.files(t))
	}
}
