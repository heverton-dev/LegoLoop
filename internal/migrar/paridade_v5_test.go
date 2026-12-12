package migrar

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// diferencasAceitas lista, por slug, os campos que a leitura do v5 pode trazer diferentes do legado.
// Fica vazia: a paridade é exata (AC-E04). Um item novo exige justificativa no REPORT.
var diferencasAceitas = map[string][]string{}

func jsonCanonico(t *testing.T, d *dag.DAG) string {
	t.Helper()
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func lerPorParse(t *testing.T, caminho string) *dag.DAG {
	t.Helper()
	b, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	d, err := dag.Parse(b)
	if err != nil {
		t.Fatalf("%s: dag.Parse: %v", caminho, err)
	}
	return d
}

func lerPorLer(t *testing.T, caminho string) *dag.DAG {
	t.Helper()
	b, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	d, err := dag.Ler(b)
	if err != nil {
		t.Fatalf("%s: dag.Ler: %v", caminho, err)
	}
	return d
}

// provarParidade confere que Ler(v5) reconstrói exatamente o que Parse(legado) lê.
func provarParidade(t *testing.T, slug string) {
	t.Helper()
	pasta := filepath.Join(raizRepositorio, "processos", slug)
	legado := lerPorParse(t, caminhoDoLegado(pasta))
	v5Lido := lerPorLer(t, caminhoDoV5(pasta))
	if len(diferencasAceitas[slug]) > 0 {
		t.Fatalf("%s: diferenças aceitas não são previstas neste ciclo", slug)
	}
	if jsonCanonico(t, legado) != jsonCanonico(t, v5Lido) {
		t.Errorf("%s: Ler(v5) difere de Parse(legado)", slug)
	}
}

func slugsDosGravados(t *testing.T) []string {
	t.Helper()
	piloto, err := SelecionarPiloto(raizRepositorio)
	if err != nil {
		t.Fatal(err)
	}
	slugs := []string{piloto}
	for _, seletor := range []func(string) ([]string, error){SelecionarOndaUm, SelecionarOndaDois, SelecionarOndaTres} {
		onda, err := seletor(raizRepositorio)
		if err != nil {
			t.Fatal(err)
		}
		slugs = append(slugs, onda...)
	}
	return slugs
}

func TestParidadeV5Piloto(t *testing.T) {
	piloto, err := SelecionarPiloto(raizRepositorio)
	if err != nil {
		t.Fatal(err)
	}
	provarParidade(t, piloto)
}

func TestParidadeV5(t *testing.T) {
	slugs := slugsDosGravados(t)
	if len(slugs) != 60 {
		t.Fatalf("esperava 60 Processos gravados (piloto + 34 + 12 + 13), vieram %d", len(slugs))
	}
	for _, slug := range slugs {
		provarParidade(t, slug)
	}
}
