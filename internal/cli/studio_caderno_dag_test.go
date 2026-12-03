package cli

import (
	"slices"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

const noDoCaderno = "n07b_caderno_auditoria"

// ancestraisDoNo devolve todos os nós que precedem id, direta ou indiretamente.
func ancestraisDoNo(d *dag.DAG, id string) map[string]bool {
	por := map[string]dag.Node{}
	for _, n := range d.Nodes {
		por[n.ID] = n
	}
	vistos := map[string]bool{}
	var visitar func(string)
	visitar = func(atual string) {
		for _, dep := range por[atual].DependsOn {
			if !vistos[dep] {
				vistos[dep] = true
				visitar(dep)
			}
		}
	}
	visitar(id)
	return vistos
}

// AC-REA-005: o caderno é uma auditoria de pré-produção. Nasce depois das três auditorias e ANTES do deploy.
// O deploy depende dele; smoke e catálogo vêm depois. Nada que vai para produção precede o caderno.
func TestCadernoFicaEntreAsAuditoriasEODeploy(t *testing.T) {
	producao := []string{"n08_studio_deploy", "n09_smoke_producao", "n10_catalogo"}
	for _, nome := range []string{"legoloop-studio-apps", "legoloop-studio-apps-harness"} {
		d := dagDoProcesso(t, nome)
		cad := noDoDAG(t, d, noDoCaderno)
		if !slices.Equal(cad.DependsOn, []string{"n07_auditoria_estresse"}) {
			t.Fatalf("%s: o caderno vem logo depois da última auditoria: %v", nome, cad.DependsOn)
		}
		precedem := ancestraisDoNo(d, cad.ID)
		for _, id := range []string{"n05_auditoria_uiux", "n06_auditoria_ciber", "n07_auditoria_estresse"} {
			if !precedem[id] {
				t.Fatalf("%s: %s deve preceder o caderno", nome, id)
			}
		}
		if deploy := noDoDAG(t, d, "n08_studio_deploy"); !slices.Contains(deploy.DependsOn, cad.ID) {
			t.Fatalf("%s: o deploy deve depender do caderno: %v", nome, deploy.DependsOn)
		}
		for _, id := range producao {
			if precedem[id] {
				t.Fatalf("%s: %s (produção) não pode preceder o caderno", nome, id)
			}
			if !ancestraisDoNo(d, id)[cad.ID] {
				t.Fatalf("%s: o caderno deve preceder %s", nome, id)
			}
		}
	}
}

// O nó do caderno é determinístico: script, sem modelo, roda studio-caderno gerar por app e declara o recibo.
// O deploy recebe esse recibo como entrada.
func TestNoDoCadernoEDeterministicoComRecibo(t *testing.T) {
	for _, nome := range []string{"legoloop-studio-apps", "legoloop-studio-apps-harness"} {
		d := dagDoProcesso(t, nome)
		n := noDoDAG(t, d, noDoCaderno)
		if n.Type != dag.TypeScript || n.Routing.Model != "none" || n.SpecRef != "AC-REA-005" {
			t.Fatalf("%s: type=%s model=%s spec=%s", nome, n.Type, n.Routing.Model, n.SpecRef)
		}
		quer := []string{"legoloop", "studio-caderno", "gerar", "--onda", "$ONDA", "--slug", "$SLUG", "--json"}
		if !slices.Equal(n.Command, quer) {
			t.Fatalf("%s: comando %v", nome, n.Command)
		}
		entradas := []string{"AUDITORIA_UIUX.json", "AUDITORIA_CIBER.json", "AUDITORIA_ESTRESSE.json"}
		if !slices.Equal(n.ContextIn, entradas) || !slices.Equal(n.ContextOut, []string{"CADERNO_RECEIPT.json"}) || n.Output.Artifact != "CADERNO_RECEIPT.json" {
			t.Fatalf("%s: contexto %v -> %v, artefato %s", nome, n.ContextIn, n.ContextOut, n.Output.Artifact)
		}
		if !slices.Contains(noDoDAG(t, d, "n08_studio_deploy").ContextIn, "CADERNO_RECEIPT.json") {
			t.Fatalf("%s: o deploy recebe o recibo do caderno", nome)
		}
		if n.EffectiveMode() != dag.ExecInline || n.TimeoutSec < 600 {
			t.Fatalf("%s: o caderno roda no app real (inline) e precisa de prazo para compilar e fotografar: %s %d", nome, n.EffectiveMode(), n.TimeoutSec)
		}
	}
}
