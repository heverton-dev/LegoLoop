package runtimev5_test

import (
	"context"
	"path/filepath"
	"testing"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

func noGravaEm(id string, onda int, artefato string, deps ...string) v5.Node {
	n := noAgentico(id, onda, deps...)
	n.RuntimeBinding = map[string]any{"artifact_path": artefato}
	return n
}

func barradaOuFalha(t *testing.T, dir, caminho string) string {
	t.Helper()
	b, err := runtimev5.EscritaBarrada(dir, caminho)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestEscritaBarradaSegueOEstadoDoNo prova AC-1: o artefato só libera com o nó aberto.
func TestEscritaBarradaSegueOEstadoDoNo(t *testing.T) {
	nos := []v5.Node{noGravaEm("a", 0, "docs/${TEMA}/a.md"), noGravaEm("b", 1, "saida.json", "a")}
	p := novoPorteiro(t, nos, linterCodigo(0))
	if err := p.Iniciar(); err != nil {
		t.Fatal(err)
	}
	abs := filepath.Join(p.Dir, "docs", "x", "a.md")
	for _, c := range []string{"docs/x/a.md", abs} {
		if b := barradaOuFalha(t, p.Dir, c); b != "r1:a (pendente)" {
			t.Fatalf("%s pendente devia barrar: %q", c, b)
		}
	}
	if err := p.Abrir("a"); err != nil {
		t.Fatal(err)
	}
	if b := barradaOuFalha(t, p.Dir, "docs/x/a.md"); b != "" {
		t.Fatalf("nó aberto libera a escrita: %q", b)
	}
	if b := barradaOuFalha(t, p.Dir, "saida.json"); b != "r1:b (pendente)" {
		t.Fatalf("o artefato de b segue pendente: %q", b)
	}
	if err := p.Concluir(context.Background(), "a"); err != nil {
		t.Fatal(err)
	}
	if b := barradaOuFalha(t, p.Dir, "docs/x/a.md"); b != "r1:a (concluido)" {
		t.Fatalf("nó concluído barra a reescrita: %q", b)
	}
}

// TestEscritaBarradaLiberaOQueNaoECasamento prova que arquivo alheio, fora do projeto, de outro nível e modelo sem parte fixa passam.
func TestEscritaBarradaLiberaOQueNaoECasamento(t *testing.T) {
	nos := []v5.Node{noGravaEm("a", 0, "docs/${TEMA}/a.md"), noGravaEm("b", 1, "${SO}", "a")}
	p := novoPorteiro(t, nos, linterCodigo(0))
	if err := p.Iniciar(); err != nil {
		t.Fatal(err)
	}
	fora := filepath.Join(filepath.Dir(p.Dir), "docs", "x", "a.md")
	for _, c := range []string{"outro.md", "docs/x/y/a.md", "docs/a.md", "qualquer.txt", fora, "../a.md"} {
		if b := barradaOuFalha(t, p.Dir, c); b != "" {
			t.Errorf("%s devia passar: %q", c, b)
		}
	}
	if b := barradaOuFalha(t, t.TempDir(), "docs/x/a.md"); b != "" {
		t.Errorf("sem execução nada barra: %q", b)
	}
}
