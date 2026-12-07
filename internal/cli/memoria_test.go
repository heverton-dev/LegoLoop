package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/studioapps"
)

func memoriaDaOnda(t *testing.T, raiz, onda string) studioapps.Memoria {
	t.Helper()
	m, err := studioapps.LerMemoria(filepath.Join(raiz, "projetos", "studio-apps", onda))
	if err != nil {
		t.Fatalf("memória da onda %s: %v", onda, err)
	}
	return m
}

func iniciarHarness(t *testing.T, onda string) int {
	t.Helper()
	mestre := filepath.Join(t.TempDir(), "spec_v8.md")
	if err := os.WriteFile(mestre, []byte("# v8\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, _ := rodarOnda(t, "studio-apps", "iniciar", "--origem", "descoberta", "--modo", "harness", "--onda", onda, "--mestre", mestre)
	return code
}

// O primeiro comando com --onda cria a memória e registra o passo concluído.
func TestPrimeiroComandoCriaAMemoriaDaOnda(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	if code := iniciarHarness(t, "onda-x"); code != 0 {
		t.Fatalf("code=%d", code)
	}
	m := memoriaDaOnda(t, raiz, "onda-x")
	if p := m.Passos["studio-apps iniciar"]; p.Status != studioapps.PassoConcluido || p.Tentativas != 1 {
		t.Fatalf("passos: %+v", m.Passos)
	}
}

// Comando que falha fica na memória como falhou, com o passo e o app.
func TestComandoQueFalhaFicaNaMemoriaComoFalhou(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	code, _, _ := rodarOnda(t, "studio-audit", "uiux", "--onda", "onda-x", "--slug", "agenda")
	if code == 0 {
		t.Fatal("sem zip a auditoria deve falhar")
	}
	m := memoriaDaOnda(t, raiz, "onda-x")
	if p := m.Passos["studio-audit uiux:agenda"]; p.Status != studioapps.PassoFalhou || !strings.Contains(p.Detalhe, "exit") {
		t.Fatalf("passos: %+v", m.Passos)
	}
}

// Pergunta pendente (exit 3) não é falha: o passo fica iniciado, aguardando o operador.
func TestPerguntaPendenteFicaIniciadaNaMemoria(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	code, _, _ := rodarOnda(t, "studio-apps", "iniciar", "--json", "--onda", "onda-x")
	if code != 3 {
		t.Fatalf("code=%d", code)
	}
	p := memoriaDaOnda(t, raiz, "onda-x").Passos["studio-apps iniciar"]
	if p.Status != studioapps.PassoIniciado || !strings.Contains(p.Detalhe, "operador") {
		t.Fatalf("passo: %+v", p)
	}
}

// Sem --onda ou com onda inválida, nenhuma memória nasce e nada vai à raiz.
func TestSemOndaOuOndaInvalidaNaoCriaMemoria(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	rodarOnda(t, "studio-apps", "fechar")
	rodarOnda(t, "studio-apps", "fechar", "--onda", "../fora")
	rodarOnda(t, "studio-apps", "fechar", "--onda", "A B")
	semArquivosNaRaiz(t, raiz)
	if _, err := os.Stat(filepath.Join(raiz, "projetos")); err == nil {
		t.Fatal("nada deve nascer sem onda válida")
	}
}

// estado lê sem gravar passo, e --json sai válido com o próximo comando.
func TestEstadoMostraOndeParouENaoRegistraPasso(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	if code := iniciarHarness(t, "onda-x"); code != 0 {
		t.Fatalf("code=%d", code)
	}
	code, out, errOut := rodarOnda(t, "studio-apps", "estado", "--onda", "onda-x")
	if code != 0 || !strings.Contains(out, "modo") || !strings.Contains(out, "Próximo:") || !strings.Contains(out, "studio-discovery executar --onda onda-x") {
		t.Fatalf("code=%d out=%s err=%s", code, out, errOut)
	}
	if _, ok := memoriaDaOnda(t, raiz, "onda-x").Passos["studio-apps estado"]; ok {
		t.Fatal("estado não registra passo")
	}
	code, out, _ = rodarOnda(t, "studio-apps", "estado", "--onda", "onda-x", "--json")
	var e studioapps.Estado
	if err := json.Unmarshal([]byte(out), &e); err != nil || code != 0 || e.Onda != "onda-x" || e.Memoria == nil || e.Proximo == "" {
		t.Fatalf("json: code=%d %s %v", code, out, err)
	}
}

func TestEstadoExigeOndaValida(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"studio-apps", "estado"}, {"studio-apps", "estado", "--onda", "../x"}, {"studio-apps", "estado", "--xx"}} {
		if code, _, errOut := rodarOnda(t, args...); code != 2 || errOut == "" {
			t.Fatalf("%v: code=%d err=%q", args, code, errOut)
		}
	}
}

// encerrar só apaga a memória com --confirmar, e os artefatos ficam.
func TestEncerrarApagaAMemoriaSoComConfirmacao(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	if code := iniciarHarness(t, "onda-x"); code != 0 {
		t.Fatalf("code=%d", code)
	}
	memoria := filepath.Join(raiz, "projetos", "studio-apps", "onda-x", studioapps.ArquivoMemoria)
	if code, _, errOut := rodarOnda(t, "studio-apps", "encerrar", "--onda", "onda-x"); code != 2 || !strings.Contains(errOut, "--confirmar") {
		t.Fatalf("sem confirmação não apaga: code=%d err=%s", code, errOut)
	}
	if _, err := os.Stat(memoria); err != nil {
		t.Fatalf("a memória deve ficar: %v", err)
	}
	code, out, errOut := rodarOnda(t, "studio-apps", "encerrar", "--onda", "onda-x", "--confirmar")
	if code != 0 || !strings.Contains(out, "encerrada") {
		t.Fatalf("code=%d out=%s err=%s", code, out, errOut)
	}
	if _, err := os.Stat(memoria); !os.IsNotExist(err) {
		t.Fatalf("a memória deve sumir: %v", err)
	}
	arquivoNaOnda(t, raiz, "projetos", "studio-apps", "onda-x", "n00_confirmar_modo", "MODO.json")
	if code, _, _ := rodarOnda(t, "studio-apps", "encerrar", "--onda", "onda-x", "--confirmar"); code != 1 {
		t.Fatalf("encerrar de novo avisa com 1: %d", code)
	}
	if _, err := os.Stat(memoria); !os.IsNotExist(err) {
		t.Fatal("o encerramento não recria a memória")
	}
}

func TestHarnessAceitaRefazer(t *testing.T) {
	var out, errBuf bytes.Buffer
	cfg, _, ok := flagsDoHarness([]string{"--onda", "onda-x", "--bastao", "b.md", "--refazer"}, Deps{Stdout: &out, Stderr: &errBuf})
	if !ok || !cfg.Refazer {
		t.Fatalf("--refazer: ok=%v cfg=%+v err=%s", ok, cfg, errBuf.String())
	}
	cfg, _, ok = flagsDoHarness([]string{"--onda", "onda-x", "--bastao", "b.md"}, Deps{Stdout: &out, Stderr: &errBuf})
	if !ok || cfg.Refazer {
		t.Fatalf("por padrão retoma: %+v", cfg)
	}
	_ = context.Background()
}
