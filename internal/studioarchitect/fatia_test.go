package studioarchitect

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type chamada struct {
	dir, nome string
	args      string
}

// executorFalso devolve a saída de resp para cada comando e registra as chamadas.
func executorFalso(calls *[]chamada, resp func(args string) (Saida, error)) Executor {
	return func(_ context.Context, dir, nome string, args ...string) (Saida, error) {
		a := strings.Join(args, " ")
		*calls = append(*calls, chamada{dir, nome, a})
		return resp(a)
	}
}

func verde(string) (Saida, error) { return Saida{}, nil }

func destComFatia(t *testing.T, dominio string, comArch bool) string {
	t.Helper()
	dest := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dest, "internal", dominio), 0o755); err != nil {
		t.Fatal(err)
	}
	if comArch {
		if err := os.WriteFile(filepath.Join(dest, "arch_test.go"), []byte("package main\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dest
}

func lerFatias(t *testing.T, dest string) ArquivoFatias {
	t.Helper()
	var a ArquivoFatias
	if err := json.Unmarshal([]byte(lerArq(t, dest, "fatias.json")), &a); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestValidarFatiaTodosVerdes(t *testing.T) {
	dest := destComFatia(t, "pedidos", true)
	var calls []chamada
	fixo := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	reg, err := ValidarFatia(context.Background(), dest, "pedidos", Deps{Exec: executorFalso(&calls, verde), Agora: func() time.Time { return fixo }})
	if err != nil {
		t.Fatal(err)
	}
	if reg.Status != "aprovado" || len(reg.Checks) != 3 || reg.Timestamp != "2026-12-02T10:00:00Z" {
		t.Fatalf("registro inesperado: %+v", reg)
	}
	quer := []string{"vet ./...", "test -race ./...", "test -count=1 -run TestVSAArchitecture ."}
	if len(calls) != 3 {
		t.Fatalf("esperava 3 chamadas, obteve %v", calls)
	}
	for i, c := range calls {
		if c.nome != "go" || c.dir != dest || c.args != quer[i] {
			t.Fatalf("chamada %d inesperada: %+v", i, c)
		}
	}
	if a := lerFatias(t, dest); len(a.Fatias) != 1 || a.Fatias[0].Dominio != "pedidos" {
		t.Fatalf("fatias.json inesperado: %+v", a)
	}
}

func TestValidarFatiaReprovaMasRodaTodosOsChecks(t *testing.T) {
	dest := destComFatia(t, "pedidos", true)
	var calls []chamada
	resp := func(a string) (Saida, error) {
		if strings.HasPrefix(a, "vet") {
			return Saida{Codigo: 1, Texto: "declared and not used"}, nil
		}
		return Saida{}, nil
	}
	reg, err := ValidarFatia(context.Background(), dest, "pedidos", Deps{Exec: executorFalso(&calls, resp)})
	if !errors.Is(err, ErrFatiaReprovada) {
		t.Fatalf("esperava ErrFatiaReprovada, obteve %v", err)
	}
	if len(calls) != 3 || reg.Status != "reprovado" {
		t.Fatalf("deve rodar os 3 checks e reprovar: %d chamadas, %+v", len(calls), reg)
	}
	if c := reg.Checks[0]; c.ID != "go-vet" || c.Status != "reprovado" || !strings.Contains(c.Detalhe, "declared and not used") || !strings.Contains(c.Detalhe, "exit 1") {
		t.Fatalf("go-vet mal registrado: %+v", c)
	}
	if a := lerFatias(t, dest); a.Fatias[0].Status != "reprovado" {
		t.Fatalf("o resultado reprovado também entra em fatias.json: %+v", a)
	}
}

func TestValidarFatiaErroDeExecucaoReprovaOCheck(t *testing.T) {
	dest := destComFatia(t, "pedidos", true)
	var calls []chamada
	resp := func(a string) (Saida, error) {
		if strings.HasPrefix(a, "test -race") {
			return Saida{}, context.DeadlineExceeded
		}
		return Saida{}, nil
	}
	reg, err := ValidarFatia(context.Background(), dest, "pedidos", Deps{Exec: executorFalso(&calls, resp)})
	if !errors.Is(err, ErrFatiaReprovada) {
		t.Fatalf("esperava ErrFatiaReprovada, obteve %v", err)
	}
	if c := reg.Checks[1]; c.ID != "go-test-race" || c.Status != "reprovado" || !strings.Contains(c.Detalhe, "deadline") {
		t.Fatalf("go-test-race mal registrado: %+v", c)
	}
}

func TestValidarFatiaSemArchTestReprovaSemRodar(t *testing.T) {
	dest := destComFatia(t, "pedidos", false)
	var calls []chamada
	reg, err := ValidarFatia(context.Background(), dest, "pedidos", Deps{Exec: executorFalso(&calls, verde)})
	if !errors.Is(err, ErrFatiaReprovada) {
		t.Fatalf("esperava ErrFatiaReprovada, obteve %v", err)
	}
	if len(calls) != 2 {
		t.Fatalf("o check arch não deve chamar o executor: %v", calls)
	}
	if c := reg.Checks[2]; c.ID != "arch-vsa" || c.Status != "reprovado" || !strings.Contains(c.Detalhe, "arch_test.go ausente") {
		t.Fatalf("arch-vsa mal registrado: %+v", c)
	}
}

func TestValidarFatiaInexistente(t *testing.T) {
	dest := t.TempDir()
	var calls []chamada
	_, err := ValidarFatia(context.Background(), dest, "pedidos", Deps{Exec: executorFalso(&calls, verde)})
	if !errors.Is(err, ErrFatiaInexistente) {
		t.Fatalf("esperava ErrFatiaInexistente, obteve %v", err)
	}
	if len(calls) != 0 {
		t.Fatal("nenhum comando deve rodar")
	}
	if _, e := os.Stat(filepath.Join(dest, "fatias.json")); !os.IsNotExist(e) {
		t.Fatalf("fatias.json não deve existir, obteve %v", e)
	}
}

func TestValidarFatiaNomeInvalido(t *testing.T) {
	for _, n := range []string{"", "../x", "Pedidos", "a b", "1pedidos", "_x", "a/b", "pedidos."} {
		_, err := ValidarFatia(context.Background(), t.TempDir(), n, Deps{Exec: executorFalso(new([]chamada), verde)})
		if !errors.Is(err, ErrFatiaInvalida) {
			t.Fatalf("nome %q: esperava ErrFatiaInvalida, obteve %v", n, err)
		}
	}
}

func TestValidarFatiaAcumulaESubstitui(t *testing.T) {
	dest := destComFatia(t, "pedidos", true)
	if err := os.MkdirAll(filepath.Join(dest, "internal", "faturamento"), 0o755); err != nil {
		t.Fatal(err)
	}
	falha := func(string) (Saida, error) { return Saida{Codigo: 1}, nil }
	deps := Deps{Exec: executorFalso(new([]chamada), falha)}
	_, _ = ValidarFatia(context.Background(), dest, "pedidos", deps)
	deps.Exec = executorFalso(new([]chamada), verde)
	if _, err := ValidarFatia(context.Background(), dest, "faturamento", deps); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidarFatia(context.Background(), dest, "pedidos", deps); err != nil {
		t.Fatal(err)
	}
	a := lerFatias(t, dest)
	if len(a.Fatias) != 2 || a.Fatias[0].Dominio != "pedidos" || a.Fatias[0].Status != "aprovado" || a.Fatias[1].Dominio != "faturamento" {
		t.Fatalf("acumulação inesperada: %+v", a)
	}
}

func TestValidarFatiaNaoSobrescreveFatiasCorrompido(t *testing.T) {
	dest := destComFatia(t, "pedidos", true)
	if err := os.WriteFile(filepath.Join(dest, "fatias.json"), []byte("não é json"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := ValidarFatia(context.Background(), dest, "pedidos", Deps{Exec: executorFalso(new([]chamada), verde)})
	if err == nil || errors.Is(err, ErrFatiaReprovada) {
		t.Fatalf("esperava erro de JSON inválido, obteve %v", err)
	}
	if lerArq(t, dest, "fatias.json") != "não é json" {
		t.Fatal("fatias.json corrompido não pode ser sobrescrito")
	}
}

func TestValidarFatiaFalhaAoLerFatias(t *testing.T) {
	dest := destComFatia(t, "pedidos", true)
	if err := os.Mkdir(filepath.Join(dest, "fatias.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := ValidarFatia(context.Background(), dest, "pedidos", Deps{Exec: executorFalso(new([]chamada), verde)})
	if err == nil {
		t.Fatal("fatias.json que é pasta deve falhar")
	}
}
