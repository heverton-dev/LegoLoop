package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/dag"
)

func dagDoProcesso(t *testing.T, nome string) *dag.DAG {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "processos", nome, caminhos.ArquivoDAG))
	if err != nil {
		t.Fatal(err)
	}
	d, err := dag.Parse(raw)
	if err != nil {
		t.Fatalf("%s deve ser válido: %v", nome, err)
	}
	return d
}

func noDoDAG(t *testing.T, d *dag.DAG, id string) dag.Node {
	t.Helper()
	for _, n := range d.Nodes {
		if n.ID == id {
			return n
		}
	}
	t.Fatalf("nó %s ausente em %s", id, d.Name)
	return dag.Node{}
}

// AC-E06.13 e AC-REA-005: o DAG de automação tem 12 nós na ordem da SPEC, com o caderno de auditoria por último.
func TestDAGAutomacaoTemDozeNosNaOrdem(t *testing.T) {
	d := dagDoProcesso(t, "legoloop-studio-apps")
	quer := []string{"n00_confirmar_modo", "n01_browser_automation", "n02_studio_discovery", "n03_studio_creator", "n04_gate_architect",
		"n05_auditoria_uiux", "n06_auditoria_ciber", "n07_auditoria_estresse", "n08_studio_deploy", "n09_smoke_producao", "n10_catalogo", "n11_caderno_auditoria_final"}
	var ids []string
	for _, n := range d.Nodes {
		ids = append(ids, n.ID)
	}
	if !slices.Equal(ids, quer) {
		t.Fatalf("nós: %v", ids)
	}
	if d.Name != "legoloop-studio-apps" || len(d.Nodes) != 12 {
		t.Fatalf("DAG de automação: %s com %d nós", d.Name, len(d.Nodes))
	}
}

// AC-E06.13: n08 depende de n05, n06 e n07 nos dois DAGs.
func TestDeployDependeDasTresAuditoriasNosDoisDAGs(t *testing.T) {
	for _, nome := range []string{"legoloop-studio-apps", "legoloop-studio-apps-harness"} {
		n08 := noDoDAG(t, dagDoProcesso(t, nome), "n08_studio_deploy")
		for _, dep := range []string{"n05_auditoria_uiux", "n06_auditoria_ciber", "n07_auditoria_estresse"} {
			if !slices.Contains(n08.DependsOn, dep) {
				t.Fatalf("%s: n08 deve depender de %s: %v", nome, dep, n08.DependsOn)
			}
		}
	}
}

// AC-E06.13: auditorias, n00, n04, n09 e n10 são script com routing.model none.
func TestNosDeterministicosSaoScriptSemModelo(t *testing.T) {
	casos := map[string][]string{
		"legoloop-studio-apps":         {"n00_confirmar_modo", "n04_gate_architect", "n05_auditoria_uiux", "n06_auditoria_ciber", "n07_auditoria_estresse", "n09_smoke_producao", "n10_catalogo", "n11_caderno_auditoria_final"},
		"legoloop-studio-apps-harness": {"n00_confirmar_modo", "n05_auditoria_uiux", "n06_auditoria_ciber", "n07_auditoria_estresse", "n09_smoke_producao", "n10_catalogo", "n11_caderno_auditoria_final"},
	}
	for nome, ids := range casos {
		d := dagDoProcesso(t, nome)
		for _, id := range ids {
			n := noDoDAG(t, d, id)
			if n.Type != dag.TypeScript || n.Routing.Model != "none" || len(n.Command) == 0 || n.Command[0] != "legoloop" {
				t.Fatalf("%s/%s: type=%s model=%s command=%v", nome, id, n.Type, n.Routing.Model, n.Command)
			}
		}
	}
}

// AC-E06.13: os comandos chamam os verbos novos com as flags certas.
func TestComandosDosNosChamamOsVerbosNovos(t *testing.T) {
	for _, nome := range []string{"legoloop-studio-apps", "legoloop-studio-apps-harness"} {
		d := dagDoProcesso(t, nome)
		for id, sub := range map[string][]string{
			"n05_auditoria_uiux": {"studio-audit", "uiux"}, "n06_auditoria_ciber": {"studio-audit", "ciber"}, "n07_auditoria_estresse": {"studio-audit", "estresse"},
			"n09_smoke_producao": {"studio-deploy", "smoke"}, "n10_catalogo": {"studio-catalogo", "registrar"}, "n11_caderno_auditoria_final": {"studio-caderno", "gerar"},
		} {
			cmd := noDoDAG(t, d, id).Command
			if len(cmd) < 3 || cmd[1] != sub[0] || cmd[2] != sub[1] {
				t.Fatalf("%s/%s: %v", nome, id, cmd)
			}
		}
	}
	gate := noDoDAG(t, dagDoProcesso(t, "legoloop-studio-apps"), "n04_gate_architect").Command
	if !slices.Contains(gate, "studio-architect") || !slices.Contains(gate, "gate") {
		t.Fatalf("n04 roda studio-architect gate: %v", gate)
	}
}

// AC-E06.13: n03 passa --prompts-afunilamento com o caminho explícito da referência.
func TestN03PassaOCaminhoExplicitoDosPromptsDeAfunilamento(t *testing.T) {
	cmd := noDoDAG(t, dagDoProcesso(t, "legoloop-studio-apps"), "n03_studio_creator").Command
	i := slices.Index(cmd, "--prompts-afunilamento")
	if i < 0 || i+1 >= len(cmd) || cmd[i+1] != "docs/references/ref-legoloop-studio-apps/prompts_afunilamento.json" {
		t.Fatalf("n03: %v", cmd)
	}
	if _, err := os.Stat(filepath.Join("..", "..", filepath.FromSlash(cmd[i+1]))); err != nil {
		t.Fatalf("o arquivo citado deve existir: %v", err)
	}
	if !slices.Contains(cmd, "studio-creator") {
		t.Fatalf("n03 roda studio-creator: %v", cmd)
	}
}

// AC-E06.13: o DAG harness segue a mesma ordem a partir de n05 e não cita o navegador.
func TestDAGHarnessContinuaAteOCatalogo(t *testing.T) {
	d := dagDoProcesso(t, "legoloop-studio-apps-harness")
	n05 := noDoDAG(t, d, "n05_auditoria_uiux")
	if !slices.Equal(n05.DependsOn, []string{"n02_studio_architect"}) {
		t.Fatalf("n05 depende do architect: %v", n05.DependsOn)
	}
	if n10 := noDoDAG(t, d, "n10_catalogo"); !slices.Equal(n10.DependsOn, []string{"n09_smoke_producao"}) {
		t.Fatalf("n10 depende do smoke: %v", n10.DependsOn)
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "processos", "legoloop-studio-apps-harness", caminhos.ArquivoDAG))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(raw)), "chrome") {
		t.Fatal("o DAG harness não cita o navegador")
	}
}
