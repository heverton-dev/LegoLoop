package studio

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/a2ui"
	"github.com/heverton-dev/LegoLoop/internal/browser"
	"github.com/heverton-dev/LegoLoop/internal/studioapps"
)

// servidorStudioApps monta o Studio com a spec v8 no projeto e um cardápio de 1 par no home.
func servidorStudioApps(t *testing.T) *Server {
	t.Helper()
	s, _ := newServer(t)
	spec := filepath.Join(s.ProjectDir, filepath.FromSlash(studioAppsMestre))
	if err := os.MkdirAll(filepath.Dir(spec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(spec, []byte("# v8\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s.Home = t.TempDir()
	c := browser.Cardapio{SchemaVersion: browser.SchemaCardapio, Pares: []browser.Par{{ID: "Default@chatgpt", ContaDir: "Default", ContaNome: "Principal", ChatID: "chatgpt", Plano: "Plus", LoginEm: "2026-12-01T00:00:00Z"}}}
	if err := c.Salvar(s.Home); err != nil {
		t.Fatal(err)
	}
	return s
}

func aguardarSuperficieStudio(t *testing.T, s *Server, id string) {
	t.Helper()
	fim := time.Now().Add(3 * time.Second)
	for time.Now().Before(fim) {
		if _, ok := s.A2UIHub().Surface(studioAppsSessao, "studio-apps:"+id); ok {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("superfície %s não apareceu", id)
}

// AC-E02.4: a via Studio pergunta pelo A2UI e grava MODO.json com via studio.
func TestStudioAppsIniciarPerguntaPeloA2UIEGravaOModo(t *testing.T) {
	s := servidorStudioApps(t)
	h := s.Handler()
	feito := make(chan *httptest.ResponseRecorder, 1)
	go func() { feito <- do(t, h, http.MethodPost, "/api/studio-apps/iniciar", `{}`) }()
	passos := [][2]string{{"origem", "descoberta"}, {"modo", "automacao"}, {"chat", "chatgpt"}, {"conta", "Default"}}
	for _, p := range passos {
		aguardarSuperficieStudio(t, s, p[0])
		if err := s.A2UIHub().SubmitAction(a2ui.Action{SessionID: studioAppsSessao, SurfaceID: "studio-apps:" + p[0], Origin: "ui", Name: "escolher", Payload: map[string]any{"valor": p[1]}}); err != nil {
			t.Fatal(err)
		}
	}
	rec := <-feito
	var res studioapps.Resultado
	decode(t, rec, &res)
	if rec.Code != http.StatusOK || res.Escolha == nil || res.Escolha.Via != studioapps.ViaStudio || res.Escolha.ChatID != "chatgpt" || res.Escolha.ContaNome != "Principal" {
		t.Fatalf("resposta: %d %s", rec.Code, rec.Body.String())
	}
	raw, err := os.ReadFile(filepath.Join(s.ProjectDir, studioapps.ArquivoModo))
	if err != nil || !strings.Contains(string(raw), `"via": "studio"`) {
		t.Fatalf("MODO.json no projeto: %v %s", err, raw)
	}
}

func TestStudioAppsIniciarViaReversaPeloA2UI(t *testing.T) {
	s := servidorStudioApps(t)
	h := s.Handler()
	feito := make(chan *httptest.ResponseRecorder, 1)
	go func() { feito <- do(t, h, http.MethodPost, "/api/studio-apps/iniciar", `{"quebrar_vendor_lock":true}`) }()
	passos := [][2]string{
		{"origem", "reversa"},
		{"alvo_reversa", "https://github.com/org/legado-app"},
		{"base_legal_reversa", "software_proprio"},
		{"modo", "harness"},
	}
	for _, p := range passos {
		aguardarSuperficieStudio(t, s, p[0])
		if err := s.A2UIHub().SubmitAction(a2ui.Action{SessionID: studioAppsSessao, SurfaceID: "studio-apps:" + p[0], Origin: "ui", Name: "escolher", Payload: map[string]any{"valor": p[1]}}); err != nil {
			t.Fatal(err)
		}
	}
	rec := <-feito
	var res studioapps.Resultado
	decode(t, rec, &res)
	if rec.Code != http.StatusOK || res.Escolha == nil || res.Escolha.Origem != studioapps.OrigemReversa || !res.Escolha.QuebrarVendorLock {
		t.Fatalf("reversa A2UI: %d %s", rec.Code, rec.Body.String())
	}
}

func TestStudioAppsIniciarComCorpoCompletoNaoPergunta(t *testing.T) {
	s := servidorStudioApps(t)
	rec := do(t, s.Handler(), http.MethodPost, "/api/studio-apps/iniciar", `{"origem":"descoberta","modo":"harness"}`)
	var res studioapps.Resultado
	decode(t, rec, &res)
	if rec.Code != http.StatusOK || res.Escolha == nil || res.Escolha.Modo != studioapps.ModoHarness {
		t.Fatalf("harness: %d %s", rec.Code, rec.Body.String())
	}
}

func TestStudioAppsIniciarRecusaEntradasInvalidas(t *testing.T) {
	s := servidorStudioApps(t)
	h := s.Handler()
	casos := []struct {
		corpo string
		code  int
	}{
		{`{nao json`, http.StatusBadRequest},
		{`{"dest":"C:/fora"}`, http.StatusBadRequest},
		{`{"origem":"invalida","modo":"harness"}`, http.StatusUnprocessableEntity},
		{`{"origem":"descoberta","modo":"xyz"}`, http.StatusUnprocessableEntity},
		{`{"origem":"descoberta","modo":"automacao","chat":"inexistente"}`, http.StatusUnprocessableEntity},
		{`{"origem":"descoberta","modo":"automacao","chat":"chatgpt","conta":"Fantasma"}`, http.StatusUnprocessableEntity},
	}
	for _, c := range casos {
		if rec := do(t, h, http.MethodPost, "/api/studio-apps/iniciar", c.corpo); rec.Code != c.code {
			t.Fatalf("%s: esperava %d, obteve %d %s", c.corpo, c.code, rec.Code, rec.Body.String())
		}
	}
	if _, err := os.Stat(filepath.Join(s.ProjectDir, studioapps.ArquivoModo)); !os.IsNotExist(err) {
		t.Fatalf("entrada inválida não grava MODO.json: %v", err)
	}
}

func TestStudioAppsIniciarSemSpecOuCardapioCorrompidoDa500(t *testing.T) {
	s, _ := newServer(t)
	s.Home = t.TempDir()
	if rec := do(t, s.Handler(), http.MethodPost, "/api/studio-apps/iniciar", `{"origem":"descoberta","modo":"harness"}`); rec.Code != http.StatusInternalServerError {
		t.Fatalf("sem a spec v8: %d", rec.Code)
	}
	com := servidorStudioApps(t)
	cam := browser.CaminhoCardapio(com.Home)
	if err := os.WriteFile(cam, []byte("{nao json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if rec := do(t, com.Handler(), http.MethodPost, "/api/studio-apps/iniciar", `{"origem":"descoberta","modo":"automacao"}`); rec.Code != http.StatusInternalServerError {
		t.Fatalf("cardápio corrompido: %d", rec.Code)
	}
}

func TestStudioAppsPaginaRedirecionaParaASessao(t *testing.T) {
	s := servidorStudioApps(t)
	rec := do(t, s.Handler(), http.MethodGet, "/studio-apps", "")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/sessao/"+studioAppsSessao {
		t.Fatalf("redirecionamento: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if _, err := s.A2UIHub().GetSession(studioAppsSessao); err != nil {
		t.Fatalf("a sessão deve existir: %v", err)
	}
}

func TestStudioAppsRespostaTemFormatoJSON(t *testing.T) {
	s := servidorStudioApps(t)
	rec := do(t, s.Handler(), http.MethodPost, "/api/studio-apps/iniciar", `{"origem":"descoberta","modo":"harness"}`)
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil || m["escolha"] == nil {
		t.Fatalf("corpo: %v %s", err, rec.Body.String())
	}
}
