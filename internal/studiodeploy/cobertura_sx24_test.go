package studiodeploy

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func arquivoComoPasta(t *testing.T) string {
	t.Helper()
	arq := filepath.Join(t.TempDir(), "arquivo")
	if err := os.WriteFile(arq, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(arq, "sub")
}

func TestCFBasePadraoEMultipartSemZip(t *testing.T) {
	if cfBasePadrao("") != "https://api.cloudflare.com/client/v4" || cfBasePadrao("http://x") != "http://x" {
		t.Fatal("cfBasePadrao")
	}
	if _, _, err := montarMultipartPackage(filepath.Join(t.TempDir(), "falta.zip"), MetadadosPacote{}, "u", false); !errors.Is(err, ErrPacoteInvalido) {
		t.Fatalf("zip ausente: %v", err)
	}
}

func TestMoverParaEmProducaoEGravarReciboSeguroErros(t *testing.T) {
	rec := &ReciboDeploy{}
	if err := moverParaEmProducao(Config{}, rec); err != nil {
		t.Fatalf("sem pasta não move: %v", err)
	}
	if err := moverParaEmProducao(Config{EmProducao: arquivoComoPasta(t)}, rec); err == nil {
		t.Fatal("pasta impossível deve falhar")
	}
	if err := moverParaEmProducao(Config{EmProducao: t.TempDir(), ZipPath: filepath.Join(t.TempDir(), "falta.zip")}, rec); err == nil {
		t.Fatal("zip ausente deve falhar")
	}
	if err := gravarReciboSeguro("", ReciboDeploy{}); err != nil {
		t.Fatalf("sem pasta não grava: %v", err)
	}
	if err := gravarReciboSeguro(arquivoComoPasta(t), ReciboDeploy{}); err == nil {
		t.Fatal("pasta impossível deve falhar")
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "DEPLOY_RECEIPT.json.tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := gravarReciboSeguro(dir, ReciboDeploy{}); err == nil {
		t.Fatal("tmp ocupado deve falhar")
	}
}

func TestSondarComSNIDevolveStatusEErro(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }))
	codigo, err := sondarComSNI(srv.URL, "", time.Millisecond)
	if err != nil || codigo != 200 {
		t.Fatalf("200: %d %v", codigo, err)
	}
	srv.Close()
	if _, err := sondarComSNI(srv.URL, "", time.Millisecond); err == nil {
		t.Fatal("servidor fechado deve falhar")
	}
	falha := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(503) }))
	defer falha.Close()
	if codigo, _ := sondarComSNI(falha.URL, "", time.Millisecond); codigo != 503 {
		t.Fatalf("503: %d", codigo)
	}
}

func TestClienteHTTPSComFallbackVPSUsaOHostDaVPS(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	alvo := "https://nao-existe.invalid:" + u.Port() + "/"
	_, err := clienteHTTPSComFallbackVPS("127.0.0.1").Get(alvo)
	if err == nil {
		t.Fatal("o certificado não cobre o nome: deve falhar na verificação")
	}
	if _, err := clienteHTTPSComFallbackVPS("").Get("https://nao-existe.invalid:1/"); err == nil {
		t.Fatal("sem fallback deve falhar")
	}
}

func TestSmokeFalhasPequenas(t *testing.T) {
	if c := checarCertificado(nil, time.Now(), 7); c.Status != StatusSmokeReprovado {
		t.Fatalf("sem certificado: %+v", c)
	}
	if _, err := pedirHTTPS(context.Background(), nil, "http://[::1"); err == nil {
		t.Fatal("URL inválida deve falhar")
	}
	https, tlsCheck := checarHTTPS(context.Background(), &http.Client{Timeout: time.Second}, "https://127.0.0.1:1/", time.Now(), 7)
	if https.Status != StatusSmokeReprovado || tlsCheck.Status != StatusSmokeReprovado {
		t.Fatalf("GET falho: %+v %+v", https, tlsCheck)
	}
	if err := gravarReciboSmoke("", ReciboSmoke{}); err != nil {
		t.Fatalf("sem pasta não grava: %v", err)
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "SMOKE_RECEIPT.json.tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := gravarReciboSmoke(dir, ReciboSmoke{}); err == nil {
		t.Fatal("tmp ocupado deve falhar")
	}
}

func TestReverterFalhasDeDisco(t *testing.T) {
	cfg := configReverter(t)
	cfg.ParaDeploy = arquivoComoPasta(t)
	if _, err := Reverter(context.Background(), cfg, DepsSmoke{SSH: (&sshGravador{}).runner(), Destino: "root@vps"}); !errors.Is(err, ErrReverterFalhou) {
		t.Fatalf("pasta impossível: %v", err)
	}
	cfg = configReverter(t)
	cfg.DirSaida = arquivoComoPasta(t)
	if _, err := Reverter(context.Background(), cfg, DepsSmoke{SSH: (&sshGravador{}).runner(), Destino: "root@vps"}); err == nil || errors.Is(err, ErrReverterFalhou) {
		t.Fatalf("recibo impossível deve devolver o erro de gravação: %v", err)
	}
}
