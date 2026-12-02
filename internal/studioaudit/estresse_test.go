package studioaudit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioarchitect"
)

const manifestoEstresse = `{"api":{"basePath":"/api/v1"},"operations":[{"method":"GET","path":"/items"},{"method":"GET","path":"/items/{id}"},{"method":"POST","path":"/items"}]}`

func projetoEstresse(t *testing.T, tier int) ConfigEstresse {
	t.Helper()
	dest := t.TempDir()
	escreverDest(t, dest, "studio-app.json", manifestoEstresse)
	escreverDest(t, dest, "Dockerfile", "FROM scratch\n")
	escreverDest(t, dest, "go.mod", "module example.com/agenda\n\ngo 1.24\n")
	if tier > 0 {
		raw, _ := json.Marshal(map[string]int{"tier": tier})
		escreverDest(t, dest, "porte.json", string(raw))
	}
	return ConfigEstresse{Dest: dest, DirRecibos: filepath.Join(dest, "auditoria"), Slug: "agenda", SHA256Pacote: shaA, Agora: func() time.Time { return agoraTeste },
		Requisicoes: 200, Conexoes: 20, P95Max: 250 * time.Millisecond, Timeout: 20 * time.Second}
}

// appSaudavel responde 200 em /, /health e /ready e 200 nas rotas GET do manifesto.
func appSaudavel(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.WriteHeader(http.StatusOK)
	}
}

type servidorFalso struct {
	srv     *httptest.Server
	subidas int32
	paradas int32
	pastas  []string
	mu      sync.Mutex
	antes   func(dados string) // roda a cada subida, para o teste mexer nos dados
}

func novoServidorFalso(t *testing.T, h http.HandlerFunc) *servidorFalso {
	t.Helper()
	f := &servidorFalso{srv: httptest.NewServer(h)}
	t.Cleanup(f.srv.Close)
	return f
}

func (f *servidorFalso) servir(_ context.Context, _ string, dados string) (string, func(), error) {
	atomic.AddInt32(&f.subidas, 1)
	f.mu.Lock()
	f.pastas = append(f.pastas, dados)
	f.mu.Unlock()
	if f.antes != nil {
		f.antes(dados)
	}
	return f.srv.URL, func() { atomic.AddInt32(&f.paradas, 1) }, nil
}

func depsEstresse(f *servidorFalso) DepsEstresse {
	return DepsEstresse{Servir: f.servir, HTTP: f.srv.Client(), SQLite: sqliteFalso{}}
}

type sqliteFalso struct {
	contagens map[string]int64
	errSnap   error
}

func (s sqliteFalso) Snapshot(_ context.Context, db, destino string) error {
	if s.errSnap != nil {
		return s.errSnap
	}
	raw, err := os.ReadFile(db)
	if err != nil {
		return err
	}
	return os.WriteFile(destino, raw, 0o600)
}

func (s sqliteFalso) Contagens(_ context.Context, db string) (map[string]int64, error) {
	raw, err := os.ReadFile(db)
	if err != nil {
		return nil, err
	}
	out := map[string]int64{}
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if l != "" {
			out[l]++
		}
	}
	return out, nil
}

func TestRodarEstresseTier1AprovaOsCincoChecks(t *testing.T) {
	cfg := projetoEstresse(t, 1)
	f := novoServidorFalso(t, appSaudavel)
	r, err := RodarEstresse(context.Background(), cfg, depsEstresse(f))
	if err != nil || r.Status != StatusAprovado {
		t.Fatalf("estresse Tier 1: %+v %v", r, err)
	}
	quer := []string{"sobe-200", "rotas-manifesto", "carga", "reinicio", "backup-restauracao"}
	if len(r.Checks) != len(quer) {
		t.Fatalf("checks: %+v", r.Checks)
	}
	for i, id := range quer {
		if r.Checks[i].ID != id || r.Checks[i].Status != StatusAprovado {
			t.Fatalf("check %d: %+v", i, r.Checks[i])
		}
	}
	if f.subidas != 4 || f.paradas != 4 {
		t.Fatalf("1 subida da carga mais 3 reinícios, todas paradas: subidas=%d paradas=%d", f.subidas, f.paradas)
	}
	for _, p := range f.pastas[1:] {
		if p != f.pastas[0] {
			t.Fatalf("os reinícios usam a mesma pasta de dados: %v", f.pastas)
		}
	}
	if _, e := os.Stat(f.pastas[0]); !os.IsNotExist(e) {
		t.Fatalf("a pasta de dados temporária deve ser apagada: %v", e)
	}
	if got, e := LerRecibo(cfg.DirRecibos, TipoEstresse); e != nil || got.Status != StatusAprovado {
		t.Fatalf("recibo em disco: %+v %v", got, e)
	}
}

func TestEstresseSobe200ExigeOsTresCaminhos(t *testing.T) {
	for _, ruim := range []string{"/", "/health", "/ready"} {
		f := novoServidorFalso(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == ruim {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
		})
		r, _ := RodarEstresse(context.Background(), projetoEstresse(t, 3), depsEstresse(f))
		if ch := checkPor(r, "sobe-200"); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, ruim) {
			t.Fatalf("%s: %+v", ruim, ch)
		}
	}
}

func TestEstresseRotasDoManifesto(t *testing.T) {
	f := novoServidorFalso(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/items":
			w.WriteHeader(http.StatusUnauthorized)
		case r.URL.Path == "/api/v1/items/1":
			w.WriteHeader(http.StatusForbidden)
		}
	})
	r, _ := RodarEstresse(context.Background(), projetoEstresse(t, 3), depsEstresse(f))
	if ch := checkPor(r, "rotas-manifesto"); ch.Status != StatusAprovado {
		t.Fatalf("2xx, 401 e 403 passam: %+v", ch)
	}
	falha := novoServidorFalso(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api") {
			w.WriteHeader(http.StatusNotFound)
		}
	})
	r2, _ := RodarEstresse(context.Background(), projetoEstresse(t, 3), depsEstresse(falha))
	if ch := checkPor(r2, "rotas-manifesto"); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "/api/v1/items 404") {
		t.Fatalf("404: %+v", ch)
	}
	sem := projetoEstresse(t, 3)
	escreverDest(t, sem.Dest, "studio-app.json", `{"api":{"basePath":"/api"},"operations":[{"method":"POST","path":"/x"}]}`)
	r3, _ := RodarEstresse(context.Background(), sem, depsEstresse(f))
	if ch := checkPor(r3, "rotas-manifesto"); ch.Status != StatusAprovado {
		t.Fatalf("sem rota GET: %+v", ch)
	}
	_ = os.Remove(filepath.Join(sem.Dest, "studio-app.json"))
	r4, _ := RodarEstresse(context.Background(), sem, depsEstresse(f))
	if ch := checkPor(r4, "rotas-manifesto"); ch.Status != StatusReprovado {
		t.Fatalf("sem manifesto: %+v", ch)
	}
}

// AC-E06.6: 200 requisições com 20 conexões, zero 5xx e p95 até 250 ms.
func TestEstresseCargaContaRequisicoesEConexoes(t *testing.T) {
	var total, atual, maximo int32
	f := novoServidorFalso(t, func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&atual, 1)
		for {
			m := atomic.LoadInt32(&maximo)
			if n <= m || atomic.CompareAndSwapInt32(&maximo, m, n) {
				break
			}
		}
		atomic.AddInt32(&total, 1)
		time.Sleep(5 * time.Millisecond)
		atomic.AddInt32(&atual, -1)
	})
	cfg := projetoEstresse(t, 3)
	r, _ := RodarEstresse(context.Background(), cfg, depsEstresse(f))
	if ch := checkPor(r, "carga"); ch.Status != StatusAprovado || !strings.Contains(ch.Detalhe, "200 requisições") {
		t.Fatalf("carga: %+v", ch)
	}
	if maximo < 2 || maximo > 20 {
		t.Fatalf("concorrência observada %d fora de 2 a 20", maximo)
	}
}

func TestEstresseCargaReprova5xxELatencia(t *testing.T) {
	var n int32
	com5xx := novoServidorFalso(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" && atomic.AddInt32(&n, 1) == 7 {
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	r, _ := RodarEstresse(context.Background(), projetoEstresse(t, 3), depsEstresse(com5xx))
	if ch := checkPor(r, "carga"); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "5xx") {
		t.Fatalf("5xx: %+v", ch)
	}
	lento := novoServidorFalso(t, func(w http.ResponseWriter, r *http.Request) { time.Sleep(60 * time.Millisecond) })
	cfg := projetoEstresse(t, 3)
	cfg.Requisicoes, cfg.Conexoes, cfg.P95Max = 30, 5, 20*time.Millisecond
	r2, _ := RodarEstresse(context.Background(), cfg, depsEstresse(lento))
	if ch := checkPor(r2, "carga"); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "p95") {
		t.Fatalf("p95: %+v", ch)
	}
}

func TestEstresseReinicioConfereOsDadosNosTiers1e2(t *testing.T) {
	cfg := projetoEstresse(t, 1)
	f := novoServidorFalso(t, appSaudavel)
	f.antes = func(dados string) {
		if f.subidas == 3 { // o segundo reinício apaga os dados
			_ = os.Remove(filepath.Join(dados, "agenda_data.json"))
		}
	}
	r, _ := RodarEstresse(context.Background(), cfg, depsEstresse(f))
	if ch := checkPor(r, "reinicio"); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "reinício 2") {
		t.Fatalf("dados perdidos: %+v", ch)
	}
	t3 := novoServidorFalso(t, appSaudavel)
	r3, _ := RodarEstresse(context.Background(), projetoEstresse(t, 3), depsEstresse(t3))
	if ch := checkPor(r3, "reinicio"); ch.Status != StatusDispensado || t3.subidas != 1 {
		t.Fatalf("Tier 3 dispensa o reinício: %+v subidas=%d", ch, t3.subidas)
	}
}

func TestEstresseReinicioReprovaQuandoOAppNaoVoltaOuDeixaDeResponder(t *testing.T) {
	f := novoServidorFalso(t, appSaudavel)
	chamadas := 0
	d := depsEstresse(f)
	d.Servir = func(ctx context.Context, dest, dados string) (string, func(), error) {
		chamadas++
		if chamadas == 2 {
			return "", nil, errors.New("processo morreu ao reiniciar")
		}
		return f.servir(ctx, dest, dados)
	}
	r, _ := RodarEstresse(context.Background(), projetoEstresse(t, 1), d)
	if ch := checkPor(r, "reinicio"); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "morreu") {
		t.Fatalf("app que não volta: %+v", ch)
	}
}

// AC-NF.3: app que nunca responde. O nó volta dentro do prazo mais 5 s e o processo é parado.
func TestEstresseAppQueNuncaRespondeNaoTravaEPara(t *testing.T) {
	f := novoServidorFalso(t, func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	cfg := projetoEstresse(t, 1)
	cfg.Timeout = 400 * time.Millisecond
	inicio := time.Now()
	r, err := RodarEstresse(context.Background(), cfg, depsEstresse(f))
	if dur := time.Since(inicio); dur > cfg.Timeout+5*time.Second {
		t.Fatalf("demorou %s, acima do prazo mais 5 s", dur)
	}
	if !errors.Is(err, ErrAuditoriaReprovada) || r.Status != StatusReprovado || f.subidas != f.paradas || f.subidas == 0 {
		t.Fatalf("reprovado e tudo parado: %+v %v subidas=%d paradas=%d", r, err, f.subidas, f.paradas)
	}
}

func TestEstresseAppQueNaoSobeReprovaTudo(t *testing.T) {
	d := DepsEstresse{Servir: func(context.Context, string, string) (string, func(), error) {
		return "", nil, errors.New("go build falhou")
	}}
	r, err := RodarEstresse(context.Background(), projetoEstresse(t, 2), d)
	if !errors.Is(err, ErrAuditoriaReprovada) {
		t.Fatalf("esperava reprovado: %v", err)
	}
	for _, id := range []string{"sobe-200", "rotas-manifesto", "carga", "reinicio"} {
		if ch := checkPor(r, id); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "o app não subiu") {
			t.Fatalf("%s: %+v", id, ch)
		}
	}
}

func TestEstresseRecusaConfigInvalidaEUsaPadroes(t *testing.T) {
	cfg := projetoEstresse(t, 1)
	cfg.Slug = "Agenda"
	f := novoServidorFalso(t, appSaudavel)
	if _, err := RodarEstresse(context.Background(), cfg, depsEstresse(f)); !errors.Is(err, ErrReciboInvalido) {
		t.Fatalf("slug inválido: %v", err)
	}
	padrao := projetoEstresse(t, 1)
	padrao.Agora, padrao.DirRecibos, padrao.Requisicoes, padrao.Conexoes, padrao.P95Max, padrao.Timeout = nil, "", 0, 0, 0, 0
	r, err := RodarEstresse(context.Background(), padrao, depsEstresse(f))
	if err != nil || r.CriadoEm == "" {
		t.Fatalf("padrões: %+v %v", r, err)
	}
	invalido := projetoEstresse(t, 0)
	escreverDest(t, invalido.Dest, "porte.json", "{nao json")
	r2, _ := RodarEstresse(context.Background(), invalido, depsEstresse(f))
	if ch := checkPor(r2, "backup-restauracao"); ch.Status != StatusReprovado {
		t.Fatalf("porte.json inválido: %+v", ch)
	}
}

// AC-NF.3 com processo de verdade: o binário dorme e não escuta; após o prazo o processo não existe mais.
func TestEstresseProcessoRealQueNuncaRespondeEMorto(t *testing.T) {
	if testing.Short() {
		t.Skip("compila e roda um binário real")
	}
	cfg := projetoEstresse(t, 3)
	pidArq := filepath.Join(t.TempDir(), "pid.txt")
	main := "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"time\"\n)\n\nfunc main() {\n\t_ = os.WriteFile(%q, []byte(fmt.Sprint(os.Getpid())), 0o600)\n\ttime.Sleep(time.Hour)\n}\n"
	escreverDest(t, cfg.Dest, "cmd/server/main.go", fmt.Sprintf(main, filepath.ToSlash(pidArq)))
	cfg.Timeout = 8 * time.Second
	d := DepsEstresse{Servir: studioarchitect.ServirRealComDados(studioarchitect.ExecutorGo)}
	inicio := time.Now()
	r, err := RodarEstresse(context.Background(), cfg, d)
	if dur := time.Since(inicio); dur > cfg.Timeout+5*time.Second {
		t.Fatalf("demorou %s", dur)
	}
	if !errors.Is(err, ErrAuditoriaReprovada) || r.Status != StatusReprovado {
		t.Fatalf("esperava reprovado: %+v %v", r, err)
	}
	raw, e := os.ReadFile(pidArq)
	if e != nil {
		t.Fatalf("o binário não chegou a rodar: %v", e)
	}
	var pid int
	if _, e := fmt.Sscan(string(raw), &pid); e != nil || processoVivo(pid) {
		t.Fatalf("o processo %d ainda vive depois do teste", pid)
	}
}

func processoVivo(pid int) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	if runtime.GOOS == "windows" {
		return true // no Windows FindProcess só acha processo que existe
	}
	return p.Signal(syscall.Signal(0)) == nil
}
