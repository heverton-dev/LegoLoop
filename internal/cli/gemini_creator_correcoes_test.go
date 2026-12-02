package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/geminicreator"
)

// AC-E06.9: --correcoes entra como último anexo e, sem --rodadas, a execução usa 0 rodadas (sem aviso de rodadas).
func TestCmdGeminiCreatorCorrecoesComoUltimoAnexoComZeroRodadas(t *testing.T) {
	dir := t.TempDir()
	spec, mestre := filepath.Join(dir, "spec_01_app.md"), filepath.Join(dir, "mestre.md")
	corr := filepath.Join(dir, "CORRECOES_app.md")
	for _, a := range []string{spec, mestre, corr} {
		_ = os.WriteFile(a, []byte("# x"), 0o600)
	}
	var out, errBuf bytes.Buffer
	args := []string{"--alvo", "gemini-app", "--spec", spec, "--mestre", mestre, "--saida", filepath.Join(dir, "out"), "--correcoes", corr, "--dry-run", "--json"}
	if code := cmdGeminiCreator(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf}); code != 0 {
		t.Fatalf("code=%d %s", code, errBuf.String())
	}
	var rec geminicreator.Recibo
	if err := json.Unmarshal(out.Bytes(), &rec); err != nil {
		t.Fatal(err)
	}
	arqs := rec.Itens[0].Arquivos
	if len(arqs) != 3 || arqs[2] != corr {
		t.Fatalf("arquivos: %v", arqs)
	}
	if strings.Contains(errBuf.String(), "rodadas ignoradas") {
		t.Fatalf("sem --rodadas deve rodar com 0 rodadas: %q", errBuf.String())
	}
}

func TestUsoGeminiCreatorCitaCorrecoes(t *testing.T) {
	if !strings.Contains(usoGeminiCreator, "--correcoes ARQ") {
		t.Fatal("o uso deve citar --correcoes ARQ")
	}
}
