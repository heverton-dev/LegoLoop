package graduacao

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

func TestHistoricoSemArquivoRetornaZero(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-sem-arq")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	aprov, tot, err := Historico(processo.OSFS(), dir)
	if err != nil {
		t.Fatalf("Historico sem arquivo não deve falhar: %v", err)
	}
	if aprov != 0 || tot != 0 {
		t.Fatalf("esperava (0, 0), obtive (%d, %d)", aprov, tot)
	}
}

func TestHistoricoSomaTodosStopGates(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-soma")
	for i := 0; i < 4; i++ {
		if _, err := Avaliar(context.Background(), dir, execLimpa("sg-01")); err != nil {
			t.Fatal(err)
		}
	}
	exReprov := execLimpa("sg-01")
	exReprov.AprovadoHumano = false
	if _, err := Avaliar(context.Background(), dir, exReprov); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, err := Avaliar(context.Background(), dir, execLimpa("sg-02")); err != nil {
			t.Fatal(err)
		}
	}
	aprov, tot, err := Historico(processo.OSFS(), dir)
	if err != nil {
		t.Fatalf("Historico falhou: %v", err)
	}
	if aprov != 7 || tot != 8 {
		t.Fatalf("esperava (7, 8) somando sg-01 e sg-02, obtive (%d, %d)", aprov, tot)
	}
}

func TestHistoricoErrosSegurancaECorrupcao(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proc-corrupto")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ArquivoGraduacao), []byte("{quebrado"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Historico(processo.OSFS(), dir); !errors.Is(err, ErrGraduacaoCorrompida) {
		t.Fatalf("esperava ErrGraduacaoCorrompida, obtive %v", err)
	}
	if _, _, err := Historico(processo.OSFS(), filepath.ToSlash(dir)+"/../fora"); err == nil {
		t.Fatal("esperava erro de caminho inseguro")
	}
}
