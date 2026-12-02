package studioaudit

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func reciboCom(t *testing.T, tipo Tipo, checks ...Check) Recibo {
	t.Helper()
	r, err := NovoRecibo(tipo, "agenda", strings.Repeat("a", 64), checks, time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// AC-E06.9: um item por check reprovado, com ID, arquivo, linha e correção esperada.
func TestGerarCorrecoesListaUmItemPorCheckReprovado(t *testing.T) {
	dir := t.TempDir()
	ui := reciboCom(t, TipoUIUX,
		Check{ID: "contraste", Status: StatusReprovado, Detalhe: "4.1:1", Arquivo: "web/app.css", Linha: 12, Correcao: "subir o contraste para 7:1"},
		Check{ID: "axe", Status: StatusAprovado})
	ci := reciboCom(t, TipoCiber, Check{ID: "segredos", Status: StatusReprovado, Detalhe: "chave no código"})
	cam, n, err := GerarCorrecoes(dir, "agenda", []Recibo{ui, ci})
	if err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if filepath.Base(cam) != "CORRECOES_agenda.md" {
		t.Fatalf("nome: %s", cam)
	}
	raw, _ := os.ReadFile(cam)
	txt := string(raw)
	for _, quer := range []string{"contraste", "web/app.css", "12", "subir o contraste para 7:1", "segredos", "chave no código"} {
		if !strings.Contains(txt, quer) {
			t.Fatalf("falta %q em:\n%s", quer, txt)
		}
	}
	if strings.Contains(txt, "axe") {
		t.Fatalf("check aprovado não entra:\n%s", txt)
	}
	if strings.Count(txt, "\n- ") != 2 {
		t.Fatalf("esperava 2 itens:\n%s", txt)
	}
}

func TestGerarCorrecoesSemReprovacaoNaoGravaArquivo(t *testing.T) {
	dir := t.TempDir()
	ok := reciboCom(t, TipoUIUX, Check{ID: "axe", Status: StatusAprovado})
	cam, n, err := GerarCorrecoes(dir, "agenda", []Recibo{ok})
	if err != nil || n != 0 || cam != "" {
		t.Fatalf("cam=%q n=%d err=%v", cam, n, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "CORRECOES_agenda.md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("não deve gravar: %v", err)
	}
}

func TestGerarCorrecoesRecusaSlugInvalidoEPastaImpossivel(t *testing.T) {
	if _, _, err := GerarCorrecoes(t.TempDir(), "../x", nil); err == nil {
		t.Fatal("slug inválido deve falhar")
	}
	arq := filepath.Join(t.TempDir(), "arquivo")
	_ = os.WriteFile(arq, []byte("x"), 0o600)
	r := reciboCom(t, TipoUIUX, Check{ID: "axe", Status: StatusReprovado, Detalhe: "x"})
	if _, _, err := GerarCorrecoes(filepath.Join(arq, "sub"), "agenda", []Recibo{r}); err == nil {
		t.Fatal("pasta impossível deve falhar")
	}
}

func TestSugestaoAnticorpoCitaOComando(t *testing.T) {
	if s := SugestaoAnticorpo("agenda"); !strings.Contains(s, "legoloop anticorpos registrar") || !strings.Contains(s, "agenda") {
		t.Fatalf("sugestão: %q", s)
	}
}

func TestCorrecoesPadraoQuandoOCheckNaoTrazLocal(t *testing.T) {
	dir := t.TempDir()
	r := reciboCom(t, TipoEstresse, Check{ID: "carga", Status: StatusReprovado, Detalhe: "p95 alto"})
	cam, _, err := GerarCorrecoes(dir, "agenda", []Recibo{r})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(cam)
	if !strings.Contains(string(raw), "p95 alto") || !strings.Contains(string(raw), "arquivo: n/d") {
		t.Fatalf("padrão:\n%s", raw)
	}
}
