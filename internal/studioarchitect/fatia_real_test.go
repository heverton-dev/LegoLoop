package studioarchitect

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// projetoReal cria uma fundação real com go.mod e uma fatia internal/agenda.
func projetoReal(t *testing.T, codigo string) string {
	t.Helper()
	dest := destAprovado(t)
	if _, err := Fundar(Config{Slug: "agenda", Dest: dest}); err != nil {
		t.Fatal(err)
	}
	arqs := map[string]string{
		"go.mod":                          "module example.com/agenda\n\ngo 1.22\n",
		"internal/agenda/service.go":      codigo,
		"internal/agenda/service_test.go": "package agenda\n\nimport \"testing\"\n\nfunc TestSoma(t *testing.T) {\n\tif Soma(1, 2) != 3 {\n\t\tt.Fatal(\"soma\")\n\t}\n}\n",
	}
	for rel, conteudo := range arqs {
		if err := gravarBytes(dest, rel, []byte(conteudo)); err != nil {
			t.Fatal(err)
		}
	}
	return dest
}

func TestValidarFatiaComExecutorReal(t *testing.T) {
	if testing.Short() {
		t.Skip("integração com go real: pulada em -short")
	}
	dest := projetoReal(t, "package agenda\n\nfunc Soma(a, b int) int { return a + b }\n")
	reg, err := ValidarFatia(context.Background(), dest, "agenda", Deps{})
	if err != nil {
		t.Fatalf("fatia válida reprovada: %v\n%+v", err, reg)
	}
	if reg.Status != "aprovado" || len(reg.Checks) != 3 {
		t.Fatalf("registro inesperado: %+v", reg)
	}
}

func TestValidarFatiaComExecutorRealReprovaCodigoComErro(t *testing.T) {
	if testing.Short() {
		t.Skip("integração com go real: pulada em -short")
	}
	dest := projetoReal(t, "package agenda\n\nfunc Soma(a, b int) int { x := 1; return a + b }\n")
	reg, err := ValidarFatia(context.Background(), dest, "agenda", Deps{})
	if !errors.Is(err, ErrFatiaReprovada) {
		t.Fatalf("esperava ErrFatiaReprovada, obteve %v", err)
	}
	if reg.Checks[0].Status != "reprovado" {
		t.Fatalf("go-vet deve reprovar variável não usada: %+v", reg.Checks)
	}
	if _, e := os.Stat(filepath.Join(dest, "fatias.json")); e != nil {
		t.Fatalf("fatias.json deve existir: %v", e)
	}
}

func TestValidarFatiaComExecutorRealReprovaViolacaoVSA(t *testing.T) {
	if testing.Short() {
		t.Skip("integração com go real: pulada em -short")
	}
	dest := projetoReal(t, "package agenda\n\nimport _ \"example.com/agenda/internal/outra\"\n\nfunc Soma(a, b int) int { return a + b }\n")
	if err := gravarBytes(dest, "internal/outra/x.go", []byte("package outra\n")); err != nil {
		t.Fatal(err)
	}
	reg, err := ValidarFatia(context.Background(), dest, "agenda", Deps{})
	if !errors.Is(err, ErrFatiaReprovada) {
		t.Fatalf("esperava ErrFatiaReprovada, obteve %v", err)
	}
	if c := reg.Checks[2]; c.ID != "arch-vsa" || c.Status != "reprovado" {
		t.Fatalf("arch-vsa deve reprovar import cruzado: %+v", reg.Checks)
	}
}
