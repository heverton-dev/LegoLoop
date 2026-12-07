package studioapps

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/dag"
)

func pastaHarness() string {
	return filepath.Join("..", "..", "processos", "legoloop-studio-apps-harness")
}

func carregarDAGHarness(t *testing.T) *dag.DAG {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(pastaHarness(), caminhos.ArquivoDAG))
	if err != nil {
		t.Fatal(err)
	}
	d, err := dag.Parse(raw)
	if err != nil {
		t.Fatalf("o DAG deve ser válido: %v", err)
	}
	return d
}

func noPorID(t *testing.T, d *dag.DAG, id string) dag.Node {
	t.Helper()
	for _, n := range d.Nodes {
		if n.ID == id {
			return n
		}
	}
	t.Fatalf("nó %s ausente", id)
	return dag.Node{}
}

// AC-E03.1: o Processo harness tem n00, discovery local e architect, sem nó de Chrome nem de creator.
func TestHarnessDAGTemOsTresNosEmOrdem(t *testing.T) {
	d := carregarDAGHarness(t)
	if d.Name != "legoloop-studio-apps-harness" || len(d.Nodes) < 3 {
		t.Fatalf("DAG inesperado: %s com %d nós", d.Name, len(d.Nodes))
	}
	n00 := noPorID(t, d, "n00_confirmar_modo")
	n01 := noPorID(t, d, "n01_studio_discovery")
	n02 := noPorID(t, d, "n02_studio_architect")
	if n00.Type != "script" || !slices.Equal(n00.Command[:4], []string{"legoloop", "studio-apps", "confirmar", "--modo"}) || !slices.Contains(n00.Command, "harness") {
		t.Fatalf("n00 deve rodar studio-apps confirmar --modo harness: %+v", n00.Command)
	}
	if n01.Type != "script" || !slices.Contains(n01.Command, "studio-apps") || !slices.Contains(n01.Command, "preparar-onda") {
		t.Fatalf("n01 roda o despachante preparar-onda: %+v", n01.Command)
	}
	i := slices.Index(n01.Command, "--alvo")
	if i < 0 || n01.Command[i+1] != "local" {
		t.Fatalf("o preparar-onda do modo harness usa --alvo local: %+v", n01.Command)
	}
	if n02.Type != "subprocesso" || n02.Ref != "legoloop-studio-architect" {
		t.Fatalf("n02 é o subprocesso do architect: %s %s", n02.Type, n02.Ref)
	}
	if len(n00.DependsOn) != 0 || !slices.Equal(n01.DependsOn, []string{"n00_confirmar_modo"}) || !slices.Equal(n02.DependsOn, []string{"n01_studio_discovery"}) {
		t.Fatalf("ordem n00, n01, n02: %v %v %v", n00.DependsOn, n01.DependsOn, n02.DependsOn)
	}
}

// AC-E03.2: sem Chrome. Nenhum nó ou artefato cita o navegador, a porta 9222 ou o creator.
func TestHarnessDAGNaoDependeDoChrome(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(pastaHarness(), caminhos.ArquivoDAG))
	if err != nil {
		t.Fatal(err)
	}
	texto := strings.ToLower(string(raw))
	for _, proibido := range []string{"browser-automation", "browser_session", "9222", "studio-creator", "n01_browser", "chrome"} {
		if strings.Contains(texto, proibido) {
			t.Fatalf("o DAG harness não pode citar %q", proibido)
		}
	}
	d := carregarDAGHarness(t)
	for _, n := range d.Nodes {
		for _, c := range append(append([]string{}, n.ContextIn...), n.ContextOut...) {
			if strings.Contains(strings.ToLower(c), "browser") {
				t.Fatalf("nó %s usa artefato de navegador: %s", n.ID, c)
			}
		}
	}
}

func TestHarnessAnticorposESchemaValidos(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(pastaHarness(), "anticorpos.json"))
	if err != nil {
		t.Fatal(err)
	}
	var a struct {
		Processo string `json:"processo"`
		Schema   string `json:"schema_version"`
		Dominio  []struct {
			Antidoto string `json:"antidoto"`
			Pacote   string `json:"pacote"`
		} `json:"dominio"`
	}
	if err := json.Unmarshal(raw, &a); err != nil {
		t.Fatal(err)
	}
	if a.Processo != "legoloop-studio-apps-harness" || a.Schema != "anticorpos.v1" || len(a.Dominio) == 0 {
		t.Fatalf("anticorpos inesperados: %+v", a)
	}
	for _, x := range a.Dominio {
		if x.Antidoto == "" || !strings.HasPrefix(x.Pacote, "processos/legoloop-studio-apps-harness") {
			t.Fatalf("anticorpo incompleto: %+v", x)
		}
	}
}
