package cli

import (
	"slices"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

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

// AC-REA-005: o caderno de auditoria é a ÚLTIMA etapa absoluta dos dois DAGs.
// Todo outro nó (implementação, gates, auditorias, deploy, smoke e catálogo) precede o caderno e nenhum nó depende dele.
func TestCadernoEAUltimaEtapaDosDoisDAGs(t *testing.T) {
	for _, nome := range []string{"legoloop-studio-apps", "legoloop-studio-apps-harness"} {
		d := dagDoProcesso(t, nome)
		ultimo := d.Nodes[len(d.Nodes)-1]
		if ultimo.ID != "n11_caderno_auditoria_final" {
			t.Fatalf("%s: o último nó é %s", nome, ultimo.ID)
		}
		if !slices.Equal(ultimo.DependsOn, []string{"n10_catalogo"}) {
			t.Fatalf("%s: o caderno depende só do catálogo: %v", nome, ultimo.DependsOn)
		}
		precedem := ancestraisDoNo(d, ultimo.ID)
		for _, n := range d.Nodes {
			if n.ID != ultimo.ID && !precedem[n.ID] {
				t.Fatalf("%s: %s deve preceder o caderno", nome, n.ID)
			}
			if slices.Contains(n.DependsOn, ultimo.ID) {
				t.Fatalf("%s: %s não pode depender do caderno", nome, n.ID)
			}
		}
	}
}

// O nó final é determinístico: script, sem modelo, roda studio-caderno gerar por app e declara o recibo.
func TestNoDoCadernoEDeterministicoComRecibo(t *testing.T) {
	for _, nome := range []string{"legoloop-studio-apps", "legoloop-studio-apps-harness"} {
		n := noDoDAG(t, dagDoProcesso(t, nome), "n11_caderno_auditoria_final")
		if n.Type != dag.TypeScript || n.Routing.Model != "none" || n.SpecRef != "AC-REA-005" {
			t.Fatalf("%s: type=%s model=%s spec=%s", nome, n.Type, n.Routing.Model, n.SpecRef)
		}
		quer := []string{"legoloop", "studio-caderno", "gerar", "--onda", "$ONDA", "--slug", "$SLUG", "--json"}
		if !slices.Equal(n.Command, quer) {
			t.Fatalf("%s: comando %v", nome, n.Command)
		}
		if !slices.Equal(n.ContextOut, []string{"CADERNO_RECEIPT.json"}) || !slices.Equal(n.ContextIn, []string{"CATALOGO_SUITE.json"}) || n.Output.Artifact != "CADERNO_RECEIPT.json" {
			t.Fatalf("%s: contexto %v -> %v, artefato %s", nome, n.ContextIn, n.ContextOut, n.Output.Artifact)
		}
		if n.EffectiveMode() != dag.ExecInline || n.TimeoutSec < 600 {
			t.Fatalf("%s: o caderno roda no app real (inline) e precisa de prazo para compilar e fotografar: %s %d", nome, n.EffectiveMode(), n.TimeoutSec)
		}
	}
}
