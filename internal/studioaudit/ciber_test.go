package studioaudit

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioarchitect"
)

const codigoBom = `package main

import "net/http"

func cookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: "studio_agenda_session", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.Header.Get("X-Forwarded-Proto") == "https"})
	w.WriteHeader(http.StatusTooManyRequests)
}
`

const manifestoCiber = `{"api":{"basePath":"/api/v1"},"operations":[{"id":"createItem","method":"POST","path":"/items"}]}`

func projetoCiber(t *testing.T) ConfigCiber {
	t.Helper()
	dest := t.TempDir()
	escreverDest(t, dest, "Dockerfile", "FROM scratch\nEXPOSE 8080\nUSER 65532:65532\n")
	escreverDest(t, dest, "cmd/server/main.go", codigoBom)
	escreverDest(t, dest, "studio-app.json", manifestoCiber)
	escreverDest(t, dest, "go.mod", "module example.com/agenda\n\ngo 1.24\n")
	return ConfigCiber{Dest: dest, DirRecibos: filepath.Join(dest, "auditoria"), Slug: "agenda", SHA256Pacote: shaA, Agora: func() time.Time { return agoraTeste }}
}

// appHTTPBom devolve cabeçalhos de segurança em GET / e 403 em mutação com Origin de fora.
func appHTTPBom(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Permissions-Policy", "camera=()")
		return
	}
	if r.Header.Get("Origin") != "" {
		w.WriteHeader(http.StatusForbidden)
	}
}

func depsCiber(t *testing.T, h http.HandlerFunc, modulos string) (DepsCiber, *[]string) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	var chamadas []string
	return DepsCiber{
		HTTP:   srv.Client(),
		Servir: func(context.Context, string) (string, func(), error) { return srv.URL, func() {}, nil },
		Exec: func(_ context.Context, _ string, nome string, args ...string) (studioarchitect.Saida, error) {
			chamadas = append(chamadas, nome+" "+strings.Join(args, " "))
			if nome == "go" {
				return studioarchitect.Saida{Texto: modulos}, nil
			}
			return studioarchitect.Saida{}, nil
		},
	}, &chamadas
}

const soModuloPrincipal = `{"Path":"example.com/agenda","Main":true}`

func TestRodarCiberAprovaProjetoLimpoEGravaOSBOM(t *testing.T) {
	cfg := projetoCiber(t)
	d, chamadas := depsCiber(t, appHTTPBom, soModuloPrincipal)
	r, err := RodarCiber(context.Background(), cfg, d)
	if err != nil || r.Status != StatusAprovado {
		t.Fatalf("projeto limpo: %+v %v", r, err)
	}
	quer := []string{"govulncheck", "arquivos-proibidos", "segredos", "cabecalhos", "csrf", "cookie", "ssrf", "rate-limit", "container-nao-root", "sbom", "licencas"}
	if len(r.Checks) != len(quer) {
		t.Fatalf("checks: %+v", r.Checks)
	}
	for i, id := range quer {
		if r.Checks[i].ID != id || r.Checks[i].Status == StatusReprovado {
			t.Fatalf("check %d: %+v", i, r.Checks[i])
		}
	}
	raw, err := os.ReadFile(filepath.Join(cfg.DirRecibos, "SBOM.json"))
	var mods []map[string]string
	if err != nil || json.Unmarshal(raw, &mods) != nil || len(mods) != 1 || mods[0]["path"] != "example.com/agenda" {
		t.Fatalf("SBOM.json: %v %s", err, raw)
	}
	if len(*chamadas) != 2 || !strings.HasPrefix((*chamadas)[0], "govulncheck") || (*chamadas)[1] != "go list -m -json all" {
		t.Fatalf("comandos: %v", *chamadas)
	}
	if got, e := LerRecibo(cfg.DirRecibos, TipoCiber); e != nil || got.Status != StatusAprovado {
		t.Fatalf("recibo em disco: %+v %v", got, e)
	}
}

func TestCiberGovulncheck(t *testing.T) {
	casos := []struct {
		nome   string
		saida  studioarchitect.Saida
		err    error
		motivo string
		quer   string
	}{
		{"ausente sem motivo", studioarchitect.Saida{}, exec.ErrNotFound, "", StatusReprovado},
		{"ausente com motivo", studioarchitect.Saida{}, exec.ErrNotFound, "sem rede", StatusDispensado},
		{"erro tls sem motivo", studioarchitect.Saida{Codigo: 1, Texto: "fetching vulnerabilities: x509: certificate signed by unknown authority"}, nil, "", StatusReprovado},
		{"erro tls com motivo", studioarchitect.Saida{Codigo: 1, Texto: "fetching vulnerabilities: x509: certificate signed by unknown authority"}, nil, "sem CA para vuln.go.dev", StatusDispensado},
		{"achado", studioarchitect.Saida{Codigo: 3, Texto: "GO-2026-0001"}, nil, "x", StatusReprovado},
		{"limpo", studioarchitect.Saida{}, nil, "", StatusAprovado},
		{"falha de execução", studioarchitect.Saida{}, context.DeadlineExceeded, "x", StatusReprovado},
	}
	for _, c := range casos {
		ex := func(context.Context, string, string, ...string) (studioarchitect.Saida, error) { return c.saida, c.err }
		got := checarVulnerabilidades(context.Background(), ex, t.TempDir(), c.motivo)
		if got.ID != "govulncheck" || got.Status != c.quer {
			t.Fatalf("%s: %+v", c.nome, got)
		}
		if c.quer == StatusDispensado && !strings.Contains(got.Detalhe, c.motivo) {
			t.Fatalf("%s: o motivo vai ao detalhe: %+v", c.nome, got)
		}
	}
}

func TestCiberCabecalhosFaltandoReprovam(t *testing.T) {
	for _, faltando := range []string{"Content-Security-Policy", "X-Content-Type-Options", "Referrer-Policy", "X-Frame-Options", "Permissions-Policy"} {
		h := func(w http.ResponseWriter, r *http.Request) {
			appHTTPBom(w, r)
			w.Header().Del(faltando)
		}
		d, _ := depsCiber(t, h, soModuloPrincipal)
		r, _ := RodarCiber(context.Background(), projetoCiber(t), d)
		if ch := checkPor(r, "cabecalhos"); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, faltando) {
			t.Fatalf("sem %s: %+v", faltando, ch)
		}
	}
	d, _ := depsCiber(t, func(w http.ResponseWriter, r *http.Request) {
		appHTTPBom(w, r)
		w.Header().Set("X-Content-Type-Options", "sniff")
	}, soModuloPrincipal)
	r, _ := RodarCiber(context.Background(), projetoCiber(t), d)
	if ch := checkPor(r, "cabecalhos"); ch.Status != StatusReprovado {
		t.Fatalf("nosniff exato: %+v", ch)
	}
}

func checkPor(r Recibo, id string) Check {
	for _, c := range r.Checks {
		if c.ID == id {
			return c
		}
	}
	return Check{ID: id, Status: "ausente"}
}

func TestCiberCSRF(t *testing.T) {
	permissivo := func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusOK)
			return
		}
		appHTTPBom(w, r)
	}
	d, _ := depsCiber(t, permissivo, soModuloPrincipal)
	r, _ := RodarCiber(context.Background(), projetoCiber(t), d)
	if ch := checkPor(r, "csrf"); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "POST /api/v1/items") {
		t.Fatalf("mutação com Origin de fora aceita: %+v", ch)
	}
	semMutacao := projetoCiber(t)
	escreverDest(t, semMutacao.Dest, "studio-app.json", `{"api":{"basePath":"/api/v1"},"operations":[{"id":"lista","method":"GET","path":"/items"}]}`)
	d2, _ := depsCiber(t, appHTTPBom, soModuloPrincipal)
	r2, _ := RodarCiber(context.Background(), semMutacao, d2)
	if ch := checkPor(r2, "csrf"); ch.Status != StatusDispensado {
		t.Fatalf("sem mutação: %+v", ch)
	}
	semManifesto := projetoCiber(t)
	_ = os.Remove(filepath.Join(semManifesto.Dest, "studio-app.json"))
	r3, _ := RodarCiber(context.Background(), semManifesto, d2)
	if ch := checkPor(r3, "csrf"); ch.Status != StatusReprovado {
		t.Fatalf("sem studio-app.json: %+v", ch)
	}
}

func TestCiberAppQueNaoSobeReprovaOsChecksHTTP(t *testing.T) {
	d, _ := depsCiber(t, appHTTPBom, soModuloPrincipal)
	d.Servir = func(context.Context, string) (string, func(), error) { return "", nil, errors.New("go build falhou") }
	r, _ := RodarCiber(context.Background(), projetoCiber(t), d)
	for _, id := range []string{"cabecalhos", "csrf"} {
		if ch := checkPor(r, id); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "o app não subiu") {
			t.Fatalf("%s: %+v", id, ch)
		}
	}
	d.Servir = func(context.Context, string) (string, func(), error) { return "http://127.0.0.1:1", func() {}, nil }
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	r2, _ := RodarCiber(ctx, projetoCiber(t), d)
	if ch := checkPor(r2, "cabecalhos"); ch.Status != StatusReprovado {
		t.Fatalf("porta fechada: %+v", ch)
	}
}

func TestCiberChecksEstaticosDoCodigo(t *testing.T) {
	casos := []struct {
		nome, id, arq, codigo string
	}{
		{"cookie sem HttpOnly", "cookie", "cmd/server/c.go", "package main\n\nvar _ = &http.Cookie{Name: \"x\", SameSite: http.SameSiteLaxMode, Secure: true}\n"},
		{"cookie sem SameSite Lax", "cookie", "cmd/server/c.go", "package main\n\nvar _ = &http.Cookie{Name: \"x\", HttpOnly: true, SameSite: http.SameSiteNoneMode}\n"},
		{"DefaultClient", "ssrf", "internal/app/f.go", "package app\n\nvar _ = http.DefaultClient\n"},
		{"http.Get", "ssrf", "internal/app/f.go", "package app\n\nfunc f() { _, _ = http.Get(\"https://x\") }\n"},
	}
	for _, c := range casos {
		cfg := projetoCiber(t)
		escreverDest(t, cfg.Dest, c.arq, c.codigo)
		d, _ := depsCiber(t, appHTTPBom, soModuloPrincipal)
		r, _ := RodarCiber(context.Background(), cfg, d)
		if ch := checkPor(r, c.id); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, c.arq) {
			t.Fatalf("%s: %+v", c.nome, ch)
		}
	}
	semCookie := projetoCiber(t)
	escreverDest(t, semCookie.Dest, "cmd/server/main.go", "package main\n\nfunc main() { _ = 429 }\n")
	if ch := checarCookie(semCookie.Dest); ch.Status != StatusAprovado {
		t.Fatalf("sem cookie: %+v", ch)
	}
	secureSemProto := projetoCiber(t)
	escreverDest(t, secureSemProto.Dest, "cmd/server/main.go", "package main\n\nvar _ = &http.Cookie{Name: \"x\", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: true}\n")
	if ch := checarCookie(secureSemProto.Dest); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "X-Forwarded-Proto") {
		t.Fatalf("Secure sob X-Forwarded-Proto: %+v", ch)
	}
}

func TestCiberRateLimitEContainer(t *testing.T) {
	sem429 := projetoCiber(t)
	escreverDest(t, sem429.Dest, "cmd/server/main.go", "package main\n\nfunc main() {}\n")
	if ch := checarRateLimit(sem429.Dest); ch.Status != StatusReprovado {
		t.Fatalf("sem limite de taxa: %+v", ch)
	}
	for _, df := range []string{"FROM scratch\n", "FROM scratch\nUSER 0\n", "FROM scratch\nUSER 65532:65532\nUSER root\n", "FROM scratch\nUSER 1000\n"} {
		cfg := projetoCiber(t)
		escreverDest(t, cfg.Dest, "Dockerfile", df)
		if ch := checarContainer(cfg.Dest); ch.Status != StatusReprovado {
			t.Fatalf("%q: %+v", df, ch)
		}
	}
	sem := t.TempDir()
	if ch := checarContainer(sem); ch.Status != StatusReprovado {
		t.Fatalf("sem Dockerfile: %+v", ch)
	}
}

func moduloComLicenca(t *testing.T, nome, texto string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), nome)
	escreverDest(t, dir, "LICENSE", texto)
	raw, _ := json.Marshal(map[string]any{"Path": "github.com/x/" + nome, "Version": "v1.0.0", "Dir": dir})
	return string(raw)
}

const textoMIT = "MIT License\n\nPermission is hereby granted, free of charge, to any person obtaining a copy\n"
const textoBSD = "Redistribution and use in source and binary forms, with or without modification, are permitted\n"
const textoApache = "Apache License\nVersion 2.0, January 2004\n"

func TestCiberLicencas(t *testing.T) {
	bons := soModuloPrincipal + moduloComLicenca(t, "a", textoMIT) + moduloComLicenca(t, "b", textoBSD) + moduloComLicenca(t, "c", textoApache)
	d, _ := depsCiber(t, appHTTPBom, bons)
	r, err := RodarCiber(context.Background(), projetoCiber(t), d)
	if ch := checkPor(r, "licencas"); err != nil || ch.Status != StatusAprovado || !strings.Contains(ch.Detalhe, "MIT") || !strings.Contains(ch.Detalhe, "BSD") || !strings.Contains(ch.Detalhe, "Apache-2.0") {
		t.Fatalf("MIT, BSD e Apache: %+v %v", ch, err)
	}
	for nome, mods := range map[string]string{
		"desconhecida": soModuloPrincipal + moduloComLicenca(t, "d", "GNU GENERAL PUBLIC LICENSE Version 3\n"),
		"sem arquivo":  soModuloPrincipal + `{"Path":"github.com/x/e","Version":"v1","Dir":"` + filepath.ToSlash(t.TempDir()) + `"}`,
		"sem cache":    soModuloPrincipal + `{"Path":"github.com/x/f","Version":"v1"}`,
	} {
		d2, _ := depsCiber(t, appHTTPBom, mods)
		r2, _ := RodarCiber(context.Background(), projetoCiber(t), d2)
		if ch := checkPor(r2, "licencas"); ch.Status != StatusReprovado || !strings.Contains(ch.Detalhe, "github.com/x/") {
			t.Fatalf("%s: %+v", nome, ch)
		}
	}
}

func TestCiberSBOMFalhaQuandoGoListFalha(t *testing.T) {
	d, _ := depsCiber(t, appHTTPBom, "")
	d.Exec = func(_ context.Context, _ string, nome string, _ ...string) (studioarchitect.Saida, error) {
		if nome == "go" {
			return studioarchitect.Saida{Codigo: 1, Texto: "go: erro"}, nil
		}
		return studioarchitect.Saida{}, nil
	}
	r, _ := RodarCiber(context.Background(), projetoCiber(t), d)
	for _, id := range []string{"sbom", "licencas"} {
		if ch := checkPor(r, id); ch.Status != StatusReprovado {
			t.Fatalf("%s: %+v", id, ch)
		}
	}
	d.Exec = func(_ context.Context, _ string, nome string, _ ...string) (studioarchitect.Saida, error) {
		if nome == "go" {
			return studioarchitect.Saida{Texto: "{nao json"}, nil
		}
		return studioarchitect.Saida{}, nil
	}
	if r, _ := RodarCiber(context.Background(), projetoCiber(t), d); checkPor(r, "sbom").Status != StatusReprovado {
		t.Fatalf("saída que não é JSON: %+v", checkPor(r, "sbom"))
	}
}

// AC-E06.5: o valor do segredo não aparece no recibo, na saída, no erro nem no arquivo.
func TestCiberSegredoNuncaVazaEmLugarNenhum(t *testing.T) {
	cfg := projetoCiber(t)
	escreverDest(t, cfg.Dest, "internal/app/k.go", "package app\n\nconst k = `"+chavePrivadaFalsa()+"`\nconst t = \""+tokenFalso()+"\"\n")
	d, _ := depsCiber(t, appHTTPBom, soModuloPrincipal)
	r, err := RodarCiber(context.Background(), cfg, d)
	if !errors.Is(err, ErrAuditoriaReprovada) || checkPor(r, "segredos").Status != StatusReprovado {
		t.Fatalf("segredo deve reprovar: %+v %v", r, err)
	}
	em := []string{err.Error()}
	j, _ := json.Marshal(r)
	em = append(em, string(j))
	raw, e := os.ReadFile(filepath.Join(cfg.DirRecibos, NomeArquivo(TipoCiber)))
	if e != nil {
		t.Fatal(e)
	}
	em = append(em, string(raw))
	entradas, _ := os.ReadDir(cfg.DirRecibos)
	for _, en := range entradas {
		b, _ := os.ReadFile(filepath.Join(cfg.DirRecibos, en.Name()))
		em = append(em, string(b))
	}
	for _, texto := range em {
		for _, valor := range []string{tokenFalso(), "MIIBOgIBAAJBAKj34", "PRIVATE KEY-----\nMII"} {
			if strings.Contains(texto, valor) {
				t.Fatalf("o segredo vazou em: %.120s", texto)
			}
		}
	}
}

func TestCiberRecusaConfigInvalida(t *testing.T) {
	cfg := projetoCiber(t)
	cfg.Slug = "Agenda"
	d, _ := depsCiber(t, appHTTPBom, soModuloPrincipal)
	if _, err := RodarCiber(context.Background(), cfg, d); !errors.Is(err, ErrReciboInvalido) {
		t.Fatalf("slug inválido: %v", err)
	}
	cfg2 := projetoCiber(t)
	cfg2.Agora = nil
	cfg2.DirRecibos = ""
	r, err := RodarCiber(context.Background(), cfg2, d)
	if err != nil || r.CriadoEm == "" {
		t.Fatalf("padrões: %+v %v", r, err)
	}
	if _, e := os.Stat(filepath.Join(cfg2.Dest, "auditoria", NomeArquivo(TipoCiber))); e != nil {
		t.Fatalf("pasta padrão <dest>/auditoria: %v", e)
	}
}
