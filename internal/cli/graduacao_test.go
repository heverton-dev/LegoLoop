package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/graduacao"
)

func rodarGraduacaoCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	d := Deps{Stdout: &out, Stderr: &errBuf}
	code := Run(context.Background(), append([]string{"graduacao"}, args...), d)
	return code, out.String(), errBuf.String()
}

func TestCmdGraduacaoHelp(t *testing.T) {
	code, out, _ := rodarGraduacaoCLI(t, "--help")
	if code != 0 {
		t.Fatalf("--help esperava exit 0, obtive %d", code)
	}
	if !strings.Contains(out, "graduar") || !strings.Contains(out, "reverter") || !strings.Contains(out, "avaliar") {
		t.Fatalf("ajuda incompleta: %s", out)
	}
}

func TestCmdGraduacaoCicloCompleto_AC_E02_1_E02_4(t *testing.T) {
	raiz := t.TempDir()
	code, out, errb := rodarGraduacaoCLI(t, "status", "meu-proc", "--raiz", raiz, "--json")
	if code != 0 {
		t.Fatalf("status inicial falhou (%d): %s", code, errb)
	}
	arq := filepath.Join(raiz, caminhos.DirProcessos, "meu-proc", graduacao.ArquivoGraduacao)
	if _, err := os.Stat(arq); !os.IsNotExist(err) {
		t.Fatalf("status não deveria criar %s", arq)
	}
	code, out, errb = rodarGraduacaoCLI(t, "graduar", "meu-proc", "sg-01", "--raiz", raiz, "--origem", "cli", "--json")
	if code != 0 {
		t.Fatalf("graduar falhou (%d): %s", code, errb)
	}
	var est graduacao.Estado
	if err := json.Unmarshal([]byte(out), &est); err != nil || est.Modo != graduacao.ModoMecanico {
		t.Fatalf("esperava modo mecânico, obtive out=%s err=%v", out, err)
	}
	code, out, errb = rodarGraduacaoCLI(t, "reverter", "meu-proc", "sg-01", "--raiz", raiz, "--origem", "agente", "--json")
	if code != 0 {
		t.Fatalf("reverter falhou (%d): %s", code, errb)
	}
	if err := json.Unmarshal([]byte(out), &est); err != nil || est.Modo != graduacao.ModoHumano || est.Consecutivas != 0 {
		t.Fatalf("esperava reversão humano/0, obtive out=%s err=%v", out, err)
	}
}

func TestCmdGraduacaoAvaliarEImuneExit2_AC_NF_1(t *testing.T) {
	raiz := t.TempDir()
	code, out, errb := rodarGraduacaoCLI(t, "avaliar", "proc-x", "sg-dep", "--raiz", raiz, "--categoria", graduacao.CategoriaInstala, "--aprovado", "--sombra-concorda", "--json")
	if code != 0 {
		t.Fatalf("avaliar falhou (%d): %s %s", code, out, errb)
	}
	code, _, errb = rodarGraduacaoCLI(t, "graduar", "proc-x", "sg-dep", "--raiz", raiz)
	if code != 2 {
		t.Fatalf("AC-NF.1: gate imune deve sair com exit code 2, obtive %d (%s)", code, errb)
	}
	dir := filepath.Join(raiz, caminhos.DirProcessos, "proc-x")
	reg, existe, err := graduacao.CarregarRegistro(nil, dir)
	if err != nil || !existe {
		t.Fatalf("erro ao ler registro: existe=%v err=%v", existe, err)
	}
	ult := reg.Recibos[len(reg.Recibos)-1]
	if ult.Evento != graduacao.EventoRecusou || ult.Motivo != graduacao.MotivoImune {
		t.Fatalf("recibo recusou/imune esperado, obtive %+v", ult)
	}
}

func TestCmdGraduacaoSlugHostil_AC_NF_2(t *testing.T) {
	raiz := t.TempDir()
	code, _, _ := rodarGraduacaoCLI(t, "graduar", "../fora", "sg-01", "--raiz", raiz)
	if code != 2 {
		t.Fatalf("slug hostil deveria sair com exit 2, obtive %d", code)
	}
}
