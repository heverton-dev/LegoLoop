package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studiocaderno"
)

const tokensParaCaderno = `:root{--kf-surface-canvas:#F8F9FA;--kf-surface-card:#FFFFFF;--kf-text-primary:#111827;--kf-text-secondary:#4B5563;--kf-app-brand:#CBD5E1;--kf-brand-ink:#111827;--kf-app-brand-text:#111827;}`

func escreverParaCaderno(t *testing.T, caminho, conteudo string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

// appParaCaderno cria o app na pasta da onda e devolve a pasta dele.
func appParaCaderno(t *testing.T, raiz, onda, slug string) string {
	t.Helper()
	app := filepath.Join(raiz, "projetos", "studio-apps", onda, "n02_studio_architect", "studio-"+slug)
	escreverParaCaderno(t, filepath.Join(app, "web", "index.html"), `<html><head><title>Studio Agenda</title><link rel="stylesheet" href="/tokens/tokens.css"></head><body><a href="#/tarefas">t</a></body></html>`)
	escreverParaCaderno(t, filepath.Join(app, "web", "tokens", "tokens.css"), tokensParaCaderno)
	escreverParaCaderno(t, filepath.Join(app, "gate.json"), `{"checks":[{"id":"go-test-race","status":"aprovado"}],"status":"aprovado"}`)
	escreverParaCaderno(t, filepath.Join(app, "studio-app.json"), `{"slug":"studio-`+slug+`","name":"Studio Agenda"}`)
	escreverParaCaderno(t, filepath.Join(app, "studio-"+slug+".zip"), "pacote de teste")
	return app
}

func depsCadernoFalsas(t *testing.T) *studiocaderno.Deps {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return &studiocaderno.Deps{
		Servir: func(_ context.Context, dest, _ string) (string, func(), error) {
			srv := httptest.NewServer(http.FileServer(http.Dir(filepath.Join(dest, "web"))))
			return srv.URL, srv.Close, nil
		},
		Capturar: func(_ context.Context, _ string, _, _ int, destino string) error {
			return os.WriteFile(destino, b.Bytes(), 0o600)
		},
	}
}

func rodarCaderno(t *testing.T, deps *studiocaderno.Deps, args ...string) (int, string, string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	code := Run(context.Background(), append([]string{"studio-caderno"}, args...), Deps{Stdout: &out, Stderr: &errBuf, Home: t.TempDir(), Caderno: deps})
	return code, out.String(), errBuf.String()
}

// AC-REA-005: studio-caderno gerar --onda grava o caderno na pasta do app e o recibo na pasta de recibos da onda.
func TestCadernoGerarComOndaGravaNoAppENoRecibo(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	app := appParaCaderno(t, raiz, "onda-x", "agenda")
	code, out, errOut := rodarCaderno(t, depsCadernoFalsas(t), "gerar", "--onda", "onda-x", "--slug", "agenda")
	if code != 0 || !strings.Contains(out, "gravado em") || !strings.Contains(out, "rodada r1, 2 folhas, 4 prints, 0 pendências") {
		t.Fatalf("code=%d out=%s err=%s", code, out, errOut)
	}
	arquivoNaOnda(t, app, "docs", "caderno-auditoria.html")
	recibo := filepath.Join(raiz, "projetos", "studio-apps", "onda-x", "recibos", "agenda", "CADERNO_RECEIPT.json")
	raw, err := os.ReadFile(recibo)
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		Slug, Onda, Rodada, Status, Arquivo, Zip string
		ZipSHA256                                string `json:"zip_sha256"`
		Folhas, Prints                           int
	}
	// o recibo amarra o caderno ao pacote que as auditorias leram e o deploy vai publicar
	if err := json.Unmarshal(raw, &r); err != nil || r.Zip != "studio-agenda.zip" || len(r.ZipSHA256) != 64 {
		t.Fatalf("pacote do recibo: %+v err=%v", r, err)
	}
	if err := json.Unmarshal(raw, &r); err != nil || r.Slug != "agenda" || r.Onda != "onda-x" || r.Rodada != "r1" || r.Status != "sem_iteracao" || r.Folhas != 2 || r.Prints != 4 || r.Arquivo != "docs/caderno-auditoria.html" {
		t.Fatalf("recibo: %+v err=%v", r, err)
	}
	semArquivosNaRaiz(t, raiz)
}

func TestCadernoGerarJSONEValidar(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	appParaCaderno(t, raiz, "onda-x", "agenda")
	code, out, errOut := rodarCaderno(t, depsCadernoFalsas(t), "gerar", "--onda", "onda-x", "--slug", "agenda", "--json")
	var r struct{ Arquivo, SHA256 string }
	if code != 0 || json.Unmarshal([]byte(out), &r) != nil || len(r.SHA256) != 64 {
		t.Fatalf("code=%d out=%s err=%s", code, out, errOut)
	}
	if code, out, _ = rodarCaderno(t, nil, "validar", "--onda", "onda-x", "--slug", "agenda"); code != 0 || !strings.Contains(out, "caderno válido") {
		t.Fatalf("validar: code=%d out=%s", code, out)
	}
	code, out, _ = rodarCaderno(t, nil, "validar", "--onda", "onda-x", "--slug", "agenda", "--json")
	var v struct {
		Valido bool
		Falhas []string
	}
	if code != 0 || json.Unmarshal([]byte(out), &v) != nil || !v.Valido || v.Falhas == nil || len(v.Falhas) != 0 {
		t.Fatalf("validar json: code=%d out=%s", code, out)
	}
}

func TestCadernoValidarReprovaCadernoQuebrado(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	app := appParaCaderno(t, raiz, "onda-x", "agenda")
	escreverParaCaderno(t, filepath.Join(app, "docs", "caderno-auditoria.html"), "<html>sem contrato "+string(rune(0x2014))+" nada</html>")
	code, _, errOut := rodarCaderno(t, nil, "validar", "--onda", "onda-x", "--slug", "agenda")
	if code != 1 || !strings.Contains(errOut, "AC-SEP-001") || !strings.Contains(errOut, "nenhuma folha de rota") {
		t.Fatalf("code=%d err=%s", code, errOut)
	}
	code, out, _ := rodarCaderno(t, nil, "validar", "--onda", "onda-x", "--slug", "agenda", "--json")
	var v struct {
		Valido bool
		Falhas []string
	}
	if code != 1 || json.Unmarshal([]byte(out), &v) != nil || v.Valido || len(v.Falhas) < 3 {
		t.Fatalf("validar json: code=%d out=%s", code, out)
	}
	if err := os.Remove(filepath.Join(app, "docs", "caderno-auditoria.html")); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut = rodarCaderno(t, nil, "validar", "--onda", "onda-x", "--slug", "agenda"); code != 1 || !strings.Contains(errOut, "studio-caderno validar:") {
		t.Fatalf("sem caderno: code=%d err=%s", code, errOut)
	}
}

func TestCadernoUsoEJaula(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	appParaCaderno(t, raiz, "onda-x", "agenda")
	casos := map[string][]string{
		"sem subcomando":    {},
		"subcomando ruim":   {"abrir"},
		"sem slug":          {"gerar", "--onda", "onda-x"},
		"slug ruim":         {"gerar", "--onda", "onda-x", "--slug", "../x"},
		"sem onda e dest":   {"gerar", "--slug", "agenda"},
		"flag desconhecida": {"gerar", "--slug", "agenda", "--onda", "onda-x", "--zzz"},
		"dest fora":         {"gerar", "--slug", "agenda", "--dest", "../fora/app"},
		"recibos fora":      {"gerar", "--slug", "agenda", "--onda", "onda-x", "--recibos", "../fora/r"},
	}
	for nome, args := range casos {
		if code, _, _ := rodarCaderno(t, depsCadernoFalsas(t), args...); code != 2 {
			t.Errorf("%s: code=%d, esperava 2", nome, code)
		}
	}
}

func TestCadernoGerarFalhaDeAmbienteSaiComUm(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	appParaCaderno(t, raiz, "onda-x", "agenda")
	quebrada := depsCadernoFalsas(t)
	quebrada.Servir = func(context.Context, string, string) (string, func(), error) { return "", nil, os.ErrPermission }
	code, _, errOut := rodarCaderno(t, quebrada, "gerar", "--onda", "onda-x", "--slug", "agenda")
	if code != 1 || !strings.Contains(errOut, "studio-caderno gerar:") {
		t.Fatalf("code=%d err=%s", code, errOut)
	}
	// recibo: a pasta do recibo é um arquivo, então não dá para gravá-lo
	recibos := filepath.Join(raiz, "projetos", "studio-apps", "onda-x", "recibos", "agenda")
	escreverParaCaderno(t, recibos, "arquivo no lugar da pasta")
	code, _, errOut = rodarCaderno(t, depsCadernoFalsas(t), "gerar", "--onda", "onda-x", "--slug", "agenda")
	if code != 1 || !strings.Contains(errOut, "o recibo falhou") {
		t.Fatalf("recibo: code=%d err=%s", code, errOut)
	}
}

func TestCadernoComDestExplicitoUsaRecibosDentroDoApp(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	app := appParaCaderno(t, raiz, "onda-x", "agenda")
	rel, err := filepath.Rel(raiz, app)
	if err != nil {
		t.Fatal(err)
	}
	code, out, errOut := rodarCaderno(t, depsCadernoFalsas(t), "gerar", "--slug", "agenda", "--dest", rel, "--rodada", "r4")
	if code != 0 || !strings.Contains(out, "rodada r4") {
		t.Fatalf("code=%d out=%s err=%s", code, out, errOut)
	}
	arquivoNaOnda(t, app, "auditoria", "CADERNO_RECEIPT.json")
}

func TestCadernoDepsReaisOuAusenciaDoNavegador(t *testing.T) {
	deps, err := depsDoCaderno(Deps{})
	if err == nil && (deps.Servir == nil || deps.Capturar == nil) {
		t.Fatal("deps reais precisam de servidor e capturador")
	}
	if err != nil && !strings.Contains(err.Error(), "Chrome") {
		t.Fatalf("erro deve orientar a instalar o Chrome: %v", err)
	}
	inj := depsCadernoFalsas(t)
	if got, err := depsDoCaderno(Deps{Caderno: inj}); err != nil || got.Servir == nil {
		t.Fatalf("injeção de teste deve valer: %v", err)
	}
}

// O verbo entra no registro de verbos com memória da onda e no mapa de comandos.
func TestCadernoEstaNosVerbosENaMemoria(t *testing.T) {
	if !slices.Contains(Verbos(), "studio-caderno") {
		t.Fatal("studio-caderno deve estar em Verbos()")
	}
	onda, passo, ok := passoDaMemoria([]string{"studio-caderno", "gerar", "--onda", "onda-x", "--slug", "agenda"})
	if !ok || onda != "onda-x" || passo != "studio-caderno gerar:agenda" {
		t.Fatalf("memória: %s %q %v", onda, passo, ok)
	}
}

type escritaCadernoQuebrada struct{}

func (escritaCadernoQuebrada) Write([]byte) (int, error) { return 0, os.ErrClosed }

// Sem Chrome nem Edge na maquina, o comando para com uma mensagem que manda instalar o navegador.
func TestCadernoGerarSemNavegadorSaiComUm(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	appParaCaderno(t, raiz, "onda-x", "agenda")
	t.Setenv("CHROME_PATH", "")
	t.Setenv("ProgramFiles", "")
	t.Setenv("ProgramFiles(x86)", "")
	t.Setenv("LocalAppData", "")
	t.Setenv("PATH", t.TempDir())
	code, _, errOut := rodarCaderno(t, nil, "gerar", "--onda", "onda-x", "--slug", "agenda")
	if code != 1 || !strings.Contains(errOut, "Chrome") {
		t.Fatalf("code=%d err=%s", code, errOut)
	}
}

// Saida que falha ao escrever o JSON vira exit 1, no gerar e no validar.
func TestCadernoSaidaJSONQueFalhaSaiComUm(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	appParaCaderno(t, raiz, "onda-x", "agenda")
	var errBuf bytes.Buffer
	code := Run(context.Background(), []string{"studio-caderno", "gerar", "--onda", "onda-x", "--slug", "agenda", "--json"},
		Deps{Stdout: escritaCadernoQuebrada{}, Stderr: &errBuf, Home: t.TempDir(), Caderno: depsCadernoFalsas(t)})
	if code != 1 {
		t.Fatalf("gerar --json: code=%d err=%s", code, errBuf.String())
	}
	code = Run(context.Background(), []string{"studio-caderno", "validar", "--onda", "onda-x", "--slug", "agenda", "--json"},
		Deps{Stdout: escritaCadernoQuebrada{}, Stderr: &errBuf, Home: t.TempDir()})
	if code != 1 {
		t.Fatalf("validar --json: code=%d err=%s", code, errBuf.String())
	}
}

// O harness cria a pasta do app sem o prefixo studio-. O caderno acha a pasta com o zip, com ou sem o prefixo.
func TestAppDaOndaParaCadernoAceitaPastaSemPrefixo(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	base := filepath.Join("projetos", "studio-apps", "onda-x", "n02_studio_architect")
	padrao := filepath.Join(base, "studio-agenda")
	if got := appDaOndaParaCaderno("onda-x", "agenda"); got != padrao {
		t.Fatalf("sem nenhuma pasta, o padrão é com prefixo: %s", got)
	}
	if err := os.MkdirAll(filepath.Join(raiz, padrao), 0o755); err != nil {
		t.Fatal(err)
	}
	semPrefixo := filepath.Join(base, "agenda")
	escreverParaCaderno(t, filepath.Join(raiz, semPrefixo, "studio-agenda.zip"), "zip")
	if got := appDaOndaParaCaderno("onda-x", "agenda"); got != semPrefixo {
		t.Fatalf("a pasta com o zip vale mais que a vazia: %s", got)
	}
	escreverParaCaderno(t, filepath.Join(raiz, padrao, "studio-agenda.zip"), "zip")
	if got := appDaOndaParaCaderno("onda-x", "agenda"); got != padrao {
		t.Fatalf("com os dois zips, o prefixo vence: %s", got)
	}
	if err := os.RemoveAll(filepath.Join(raiz, padrao)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(raiz, semPrefixo, "studio-agenda.zip")); err != nil {
		t.Fatal(err)
	}
	if got := appDaOndaParaCaderno("onda-x", "agenda"); got != semPrefixo {
		t.Fatalf("sem zip, vale a pasta que existe: %s", got)
	}
}

// Aprovacao do operador: so com o sim dele no chat. O comando grava a aprovacao da rodada e do zip do caderno.
func TestCadernoAprovarGravaAprovacaoDoOperador(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	appParaCaderno(t, raiz, "onda-x", "agenda")
	if code, _, errOut := rodarCaderno(t, depsCadernoFalsas(t), "gerar", "--onda", "onda-x", "--slug", "agenda"); code != 0 {
		t.Fatalf("gerar: code=%d err=%s", code, errOut)
	}
	code, out, errOut := rodarCaderno(t, nil, "aprovar", "--onda", "onda-x", "--slug", "agenda", "--por", "operador")
	if code != 0 || !strings.Contains(out, "caderno r1 de agenda aprovado por operador") {
		t.Fatalf("aprovar: code=%d out=%s err=%s", code, out, errOut)
	}
	raw, err := os.ReadFile(filepath.Join(raiz, "projetos", "studio-apps", "onda-x", "recibos", "agenda", "CADERNO_APROVACAO.json"))
	var ap struct {
		Slug, Rodada string
		AprovadoPor  string `json:"aprovado_por"`
		ZipSHA256    string `json:"zip_sha256"`
	}
	if err != nil || json.Unmarshal(raw, &ap) != nil || ap.Slug != "agenda" || ap.Rodada != "r1" || len(ap.ZipSHA256) != 64 || ap.AprovadoPor != "operador" {
		t.Fatalf("aprovacao: %s %v", raw, err)
	}
	semArquivosNaRaiz(t, raiz)
}

func TestCadernoAprovarJSONERecusas(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	app := appParaCaderno(t, raiz, "onda-x", "agenda")
	code, _, errOut := rodarCaderno(t, nil, "aprovar", "--onda", "onda-x", "--slug", "agenda", "--por", "operador")
	if code != 1 || !strings.Contains(errOut, "caderno de auditoria ausente") {
		t.Fatalf("sem caderno: code=%d err=%s", code, errOut)
	}
	if code, _, errOut = rodarCaderno(t, nil, "aprovar", "--onda", "onda-x", "--slug", "agenda"); code != 2 || !strings.Contains(errOut, "--por") {
		t.Fatalf("sem --por: code=%d err=%s", code, errOut)
	}
	if code, _, errOut = rodarCaderno(t, depsCadernoFalsas(t), "gerar", "--onda", "onda-x", "--slug", "agenda"); code != 0 {
		t.Fatalf("gerar: code=%d err=%s", code, errOut)
	}
	code, out, errOut := rodarCaderno(t, nil, "aprovar", "--onda", "onda-x", "--slug", "agenda", "--por", "operador", "--json")
	var ap struct {
		AprovadoPor string `json:"aprovado_por"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &ap) != nil || ap.AprovadoPor != "operador" {
		t.Fatalf("aprovar --json: code=%d out=%s err=%s", code, out, errOut)
	}
	// o zip muda depois do caderno: a aprovacao nao vale e o comando recusa uma nova
	escreverParaCaderno(t, filepath.Join(app, "studio-agenda.zip"), "outro pacote")
	if code, _, errOut = rodarCaderno(t, nil, "aprovar", "--onda", "onda-x", "--slug", "agenda", "--por", "operador"); code != 1 || !strings.Contains(errOut, "outro pacote") {
		t.Fatalf("zip alterado: code=%d err=%s", code, errOut)
	}
	code = Run(context.Background(), []string{"studio-caderno", "aprovar", "--onda", "onda-x", "--slug", "agenda", "--por", "operador", "--json"},
		Deps{Stdout: escritaCadernoQuebrada{}, Stderr: &bytes.Buffer{}, Home: t.TempDir()})
	if code != 1 {
		t.Fatalf("saida que falha: code=%d", code)
	}
}

func TestCadernoAprovarRecusaCadernoComPendencia(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	app := appParaCaderno(t, raiz, "onda-x", "agenda")
	if err := os.Remove(filepath.Join(app, "gate.json")); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := rodarCaderno(t, depsCadernoFalsas(t), "gerar", "--onda", "onda-x", "--slug", "agenda"); code != 0 {
		t.Fatalf("gerar: code=%d err=%s", code, errOut)
	}
	code, _, errOut := rodarCaderno(t, nil, "aprovar", "--onda", "onda-x", "--slug", "agenda", "--por", "operador")
	if code != 1 || !strings.Contains(errOut, "pendências técnicas") {
		t.Fatalf("caderno com pendencia nao se aprova: code=%d err=%s", code, errOut)
	}
}

func TestCadernoAprovarUsaORelogioInjetado(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	appParaCaderno(t, raiz, "onda-x", "agenda")
	deps := depsCadernoFalsas(t)
	deps.Agora = func() time.Time { return time.Date(2026, 12, 3, 15, 0, 0, 0, time.UTC) }
	if code, _, errOut := rodarCaderno(t, deps, "gerar", "--onda", "onda-x", "--slug", "agenda"); code != 0 {
		t.Fatalf("gerar: code=%d err=%s", code, errOut)
	}
	code, out, errOut := rodarCaderno(t, deps, "aprovar", "--onda", "onda-x", "--slug", "agenda", "--por", "operador", "--json")
	if code != 0 || !strings.Contains(out, "2026-12-03T15:00:00Z") {
		t.Fatalf("aprovar: code=%d out=%s err=%s", code, out, errOut)
	}
}
