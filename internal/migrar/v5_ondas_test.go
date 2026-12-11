package migrar

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// dagTeste monta um DAG legado em cadeia com um nó por tipo informado.
func dagTeste(slug string, tipos ...string) string {
	nos := make([]string, 0, len(tipos))
	for i, tp := range tipos {
		deps := "[]"
		if i > 0 {
			deps = fmt.Sprintf(`["n%d"]`, i-1)
		}
		nos = append(nos, fmt.Sprintf(`{"id":"n%d","name":"N%d","type":%q,"depends_on":%s,"output":{"artifact":"a%d.txt","gate":"exit_code == 0"}}`, i, i, tp, deps, i))
	}
	return fmt.Sprintf(`{"id":%q,"name":%q,"version":"1.0.0","nodes":[%s]}`, slug, slug, strings.Join(nos, ","))
}

func gravarDagTeste(t *testing.T, raiz, slug, conteudo string) {
	t.Helper()
	pasta := filepath.Join(raiz, "processos", slug)
	if err := os.MkdirAll(pasta, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pasta, nomeDagProcesso), []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

func raizComCinco(t *testing.T) string {
	t.Helper()
	raiz := t.TempDir()
	gravarDagTeste(t, raiz, "a-pequeno", dagTeste("a-pequeno", "script", "skill"))
	gravarDagTeste(t, raiz, "b-misto", dagTeste("b-misto", "script", "skill", "stop_gate"))
	gravarDagTeste(t, raiz, "c-maior", dagTeste("c-maior", "script", "skill", "skill", "stop_gate"))
	gravarDagTeste(t, raiz, "d-sub", dagTeste("d-sub", "script", "skill", "subprocesso"))
	gravarDagTeste(t, raiz, "e-grande", dagTeste("e-grande", "script", "skill", "skill", "skill", "skill", "skill", "skill", "stop_gate"))
	return raiz
}

func TestOndasV5Piloto(t *testing.T) {
	slug, err := SelecionarPiloto(raizComCinco(t))
	if err != nil || slug != "b-misto" {
		t.Errorf("piloto %q (erro %v), esperado b-misto", slug, err)
	}
}

func TestOndasV5OndaUm(t *testing.T) {
	onda, err := SelecionarOndaUm(raizComCinco(t))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(onda, []string{"c-maior"}) {
		t.Errorf("onda 1 %v, esperado [c-maior]", onda)
	}
}

func TestOndasV5SemPiloto(t *testing.T) {
	raiz := t.TempDir()
	gravarDagTeste(t, raiz, "so-script", dagTeste("so-script", "script", "script", "script"))
	if _, err := SelecionarPiloto(raiz); err == nil {
		t.Error("sem candidato, o piloto deveria dar erro")
	}
}

func TestOndasV5AcervoReal(t *testing.T) {
	raiz := raizRepositorio
	piloto, err := SelecionarPiloto(raiz)
	// A regra R4 escolhe o menor aceito. Desde o legoloop-dossie-pdf (3 nós), ele é o piloto da regra;
	// o legoloop-fabricar, antigo piloto, tem 8 nós desde o ciclo 12 (etapa do PDF) e entra na onda 2.
	if err != nil || piloto != "legoloop-dossie-pdf" {
		t.Fatalf("piloto %q (erro %v)", piloto, err)
	}
	onda, err := SelecionarOndaUm(raiz)
	if err != nil || len(onda) != 34 {
		t.Fatalf("onda 1 com %d Processos (erro %v), esperado 34", len(onda), err)
	}
	if slices.Contains(onda, "legoloop-fabricar") {
		t.Error("o legoloop-fabricar tem 8 nós e deveria estar na onda 2")
	}
	otra, _ := SelecionarOndaUm(raiz)
	if !reflect.DeepEqual(onda, otra) {
		t.Error("duas execuções deram listas diferentes")
	}
	for _, s := range onda {
		if s == piloto {
			t.Error("o piloto não pode estar na onda 1")
		}
	}
}
