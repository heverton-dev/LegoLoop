package migrar

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

func lerDagLegado(t *testing.T, pasta string) dag.DAG {
	t.Helper()
	b, err := os.ReadFile(caminhoDoLegado(pasta))
	if err != nil {
		t.Fatal(err)
	}
	var d dag.DAG
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	return d
}

// provarDocumentoGravado confere o v5 gravado nos três validadores e contra o montador (AC-E05.1).
func provarDocumentoGravado(t *testing.T, slug, pasta string, d dag.DAG) {
	t.Helper()
	doc, err := os.ReadFile(caminhoDoV5(pasta))
	if err != nil {
		t.Fatalf("%s: v5 ausente: %v", slug, err)
	}
	if _, err := v5.Decodificar(doc); err != nil {
		t.Errorf("%s: validador Go reprovou: %v", slug, err)
	}
	if cob, err := ConferirCobertura(d, doc); err != nil || !cob.Completa() {
		t.Errorf("%s: cobertura incompleta: %+v (%v)", slug, cob, err)
	}
	script := filepath.Join(raizRepositorio, "internal", "dag", "v5", "oraculo54", "validate_dag_ir_v5.4.py")
	if r, err := ValidarComPython(script, doc); err != nil || r.Status != "PASS" {
		t.Errorf("%s: oráculo Python: %+v (%v)", slug, r, err)
	}
	esperado, _, err := MontarDocumentoV5(d)
	if err != nil || !bytes.Equal(esperado, doc) {
		t.Errorf("%s: o v5 gravado difere do montador (%v)", slug, err)
	}
}

// provarAlias confere que ids.v5.json e o DAG legado têm os mesmos legacy_id (D7).
func provarAlias(t *testing.T, slug, pasta string, d dag.DAG) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(pasta, nomeIDsV5))
	if err != nil {
		t.Fatalf("%s: ids.v5.json ausente: %v", slug, err)
	}
	var pares []ParID
	if err := json.Unmarshal(b, &pares); err != nil {
		t.Fatalf("%s: ids.v5.json ilegível: %v", slug, err)
	}
	legados := map[string]bool{}
	for _, n := range d.Nodes {
		legados[n.ID] = true
	}
	if len(pares) != len(legados) {
		t.Errorf("%s: %d pares para %d nós", slug, len(pares), len(legados))
	}
	for _, p := range pares {
		if !legados[p.LegacyID] {
			t.Errorf("%s: legacy_id %q não existe no legado", slug, p.LegacyID)
		}
	}
}

func provarGravado(t *testing.T, slug string) {
	t.Helper()
	pasta := filepath.Join(raizRepositorio, "processos", slug)
	d := lerDagLegado(t, pasta)
	provarDocumentoGravado(t, slug, pasta, d)
	provarAlias(t, slug, pasta, d)
}

// TestOndaUmV5 prova os Processos da onda 1 gravados ao lado do legado (AC-E06.1).
func TestOndaUmV5(t *testing.T) {
	slugs, err := SelecionarOndaUm(raizRepositorio)
	if err != nil {
		t.Fatal(err)
	}
	if len(slugs) != 35 {
		t.Fatalf("a onda 1 deveria ter 35 Processos (o legoloop-fabricar foi para a onda 2; legoloop-layers-to-landing, legoloop-layers-extract, legoloop-github-publisher e legoloop-dag-v5 entraram), veio %d", len(slugs))
	}
	for _, slug := range slugs {
		provarGravado(t, slug)
	}
}

// TestOndaDoisV5 prova os Processos da onda 2 (mais de 7 nós, sem subprocesso) gravados ao lado (AC-E07.1).
func TestOndaDoisV5(t *testing.T) {
	slugs, err := SelecionarOndaDois(raizRepositorio)
	if err != nil {
		t.Fatal(err)
	}
	if len(slugs) != 12 {
		t.Fatalf("a onda 2 deveria ter 12 Processos (8 + legoloop-fabricar, com 8 nós desde o ciclo 12, + legoloop-video-generativo e legoloop-artes-agnostico, com 10 nós cada, + legoloop-video-tutorial, com 17 nós), veio %d: %v", len(slugs), slugs)
	}
	for _, slug := range slugs {
		provarGravado(t, slug)
	}
}

// TestOndaTresV5 prova os Processos da onda 3 (com subprocesso, até 7 nós) gravados ao lado (AC-E07.1).
func TestOndaTresV5(t *testing.T) {
	slugs, err := SelecionarOndaTres(raizRepositorio)
	if err != nil {
		t.Fatal(err)
	}
	if len(slugs) != 14 {
		t.Fatalf("a onda 3 deveria ter 14 Processos (12 + legoloop-artes-landing, macro de 3 subprocessos, + legoloop-artes-no-ar, mega de 3 nós), veio %d: %v", len(slugs), slugs)
	}
	for _, slug := range slugs {
		provarGravado(t, slug)
	}
}

// TestOndaZeroV5 prova o piloto gravado ao lado do legado (AC-E05.1).
func TestOndaZeroV5(t *testing.T) {
	piloto, err := SelecionarPiloto(raizRepositorio)
	if err != nil {
		t.Fatal(err)
	}
	provarGravado(t, piloto)
}
