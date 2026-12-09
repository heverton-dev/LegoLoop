package studioaudit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioarchitect"
)

// ConfigCiber reune a entrada da auditoria de cibersegurança.
type ConfigCiber struct {
	Dest         string // projeto extraído
	DirRecibos   string // recebe AUDITORIA_CIBER.json e SBOM.json; vazio usa <Dest>/auditoria
	Slug         string
	SHA256Pacote string
	Zip          string // pacote .zip, varrido junto com o projeto
	SemVuln      string // motivo que dispensa o govulncheck ausente
	Agora        func() time.Time
}

// DepsCiber reune as bordas. Campo nulo usa o real: go e govulncheck, o servidor do app e um cliente sem redirecionamento.
type DepsCiber struct {
	Exec   studioarchitect.Executor
	Servir studioarchitect.Servidor
	HTTP   *http.Client
}

// comPadroesCiber troca cada borda nula pela real: go e govulncheck, o servidor do app e o cliente HTTP.
func comPadroesCiber(d DepsCiber) DepsCiber {
	if d.Exec == nil {
		d.Exec = studioarchitect.ExecutorGo
	}
	if d.Servir == nil {
		d.Servir = studioarchitect.ServirReal(d.Exec)
	}
	d.HTTP = clienteHTTP(d.HTTP)
	return d
}

// RodarCiber executa os 11 checks de cibersegurança, grava AUDITORIA_CIBER.json e SBOM.json e devolve o recibo.
// O detalhe de um check nunca traz valor de segredo. Recibo reprovado também é gravado (ErrAuditoriaReprovada).
func RodarCiber(ctx context.Context, cfg ConfigCiber, d DepsCiber) (Recibo, error) {
	if err := validarSlug(cfg.Slug); err != nil {
		return Recibo{}, err
	}
	agora := cfg.Agora
	if agora == nil {
		agora = time.Now
	}
	dir := cfg.DirRecibos
	if dir == "" {
		dir = filepath.Join(cfg.Dest, "auditoria")
	}
	d = comPadroesCiber(d)
	vuln := checarVulnerabilidades(ctx, d.Exec, cfg.Dest, cfg.SemVuln)
	cab, csrf := checarHTTP(ctx, cfg.Dest, d)
	mods, errMods := listarModulos(ctx, d.Exec, cfg.Dest)
	checks := []Check{
		vuln, checarArquivosProibidos(cfg.Dest, cfg.Zip), checarSegredos(cfg.Dest, cfg.Zip),
		cab, csrf, checarCookie(cfg.Dest), checarSSRF(cfg.Dest), checarRateLimit(cfg.Dest), checarContainer(cfg.Dest),
		checarSBOM(dir, mods, errMods), checarLicencas(mods, errMods),
	}
	r, err := NovoRecibo(TipoCiber, cfg.Slug, cfg.SHA256Pacote, checks, agora())
	if err != nil {
		return Recibo{}, err
	}
	if err := GravarRecibo(dir, r); err != nil {
		return r, err
	}
	if r.Status == StatusReprovado {
		return r, ErrAuditoriaReprovada
	}
	return r, nil
}

func clienteHTTP(c *http.Client) *http.Client {
	if c == nil {
		c = &http.Client{Timeout: 5 * time.Second}
	}
	copia := *c
	copia.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &copia
}

// checarVulnerabilidades roda govulncheck ./... Ferramenta ausente reprova; só um motivo declarado a dispensa.
func checarVulnerabilidades(ctx context.Context, ex studioarchitect.Executor, dest, motivo string) Check {
	const id = "govulncheck"
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	s, err := ex(ctx, dest, "govulncheck", "./...")
	switch {
	case errors.Is(err, exec.ErrNotFound) && motivo != "":
		return Check{ID: id, Status: StatusDispensado, Detalhe: "govulncheck ausente; motivo: " + motivo}
	case errors.Is(err, exec.ErrNotFound):
		return reprovado(id, "govulncheck ausente: instale a ferramenta ou declare o motivo da dispensa")
	case err != nil:
		return reprovado(id, err.Error())
	case s.Codigo != 0 && s.Codigo != 3 && motivo != "" && studioarchitect.GovulncheckErroRedeTLS(s.Texto):
		return Check{ID: id, Status: StatusDispensado, Detalhe: "govulncheck sem acesso à base; motivo: " + motivo}
	case s.Codigo != 0:
		return reprovado(id, fmt.Sprintf("exit %d: %s", s.Codigo, strings.TrimSpace(s.Texto)))
	}
	return Check{ID: id, Status: StatusAprovado}
}

// checarHTTP sobe o app uma vez e roda os checks que dependem dele: cabeçalhos e CSRF.
func checarHTTP(ctx context.Context, dest string, d DepsCiber) (Check, Check) {
	url, parar, err := d.Servir(ctx, dest)
	if err == nil {
		defer parar()
		err = esperarApp(ctx, d.HTTP, url)
	}
	if err != nil {
		det := "o app não subiu: " + err.Error()
		return reprovado("cabecalhos", det), reprovado("csrf", det)
	}
	return checarCabecalhos(ctx, d.HTTP, url), checarCSRF(ctx, d.HTTP, url, dest)
}

// esperarApp tenta GET / até o servidor responder, por no máximo 5 s.
func esperarApp(ctx context.Context, cli *http.Client, url string) error {
	var ultimo error
	for i := 0; i < 50; i++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/", nil)
		if err != nil {
			return err
		}
		if resp, err := cli.Do(req); err == nil {
			return resp.Body.Close()
		} else {
			ultimo = err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return ultimo
}

// checarCabecalhos exige os cinco cabeçalhos de segurança em GET / (AC-SEC-001).
func checarCabecalhos(ctx context.Context, cli *http.Client, url string) Check {
	const id = "cabecalhos"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/", nil)
	if err != nil {
		return reprovado(id, err.Error())
	}
	resp, err := cli.Do(req)
	if err != nil {
		return reprovado(id, "GET / falhou: "+err.Error())
	}
	if err := resp.Body.Close(); err != nil {
		return reprovado(id, err.Error())
	}
	var faltam []string
	for _, h := range []string{"Content-Security-Policy", "Referrer-Policy", "X-Frame-Options", "Permissions-Policy"} {
		if strings.TrimSpace(resp.Header.Get(h)) == "" {
			faltam = append(faltam, h)
		}
	}
	if !strings.EqualFold(strings.TrimSpace(resp.Header.Get("X-Content-Type-Options")), "nosniff") {
		faltam = append(faltam, "X-Content-Type-Options: nosniff")
	}
	if len(faltam) > 0 {
		return reprovado(id, "faltam em GET /: "+strings.Join(faltam, ", "))
	}
	return Check{ID: id, Status: StatusAprovado}
}

type operacaoManifesto struct {
	API struct {
		BasePath string `json:"basePath"`
	} `json:"api"`
	Operations []struct {
		Method string `json:"method"`
		Path   string `json:"path"`
	} `json:"operations"`
}

// checarCSRF envia uma mutação por cookie com Origin de fora e exige 403 (anti-CSRF).
func checarCSRF(ctx context.Context, cli *http.Client, url, dest string) Check {
	const id = "csrf"
	raw, err := os.ReadFile(filepath.Join(dest, "studio-app.json"))
	if err != nil {
		return reprovado(id, "studio-app.json ausente: não há rota de mutação para conferir")
	}
	var m operacaoManifesto
	if err := json.Unmarshal(raw, &m); err != nil {
		return reprovado(id, "studio-app.json inválido: "+err.Error())
	}
	for _, op := range m.Operations {
		if op.Method == http.MethodGet || op.Method == "" {
			continue
		}
		caminho := m.API.BasePath + op.Path
		req, err := http.NewRequestWithContext(ctx, op.Method, url+caminho, strings.NewReader("{}"))
		if err != nil {
			return reprovado(id, err.Error())
		}
		req.Header.Set("Cookie", "studio_auditoria_session=x")
		req.Header.Set("Origin", "https://origem-externa.invalid")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		resp, err := cli.Do(req)
		if err != nil {
			return reprovado(id, op.Method+" "+caminho+" falhou: "+err.Error())
		}
		if _, err := io.Copy(io.Discard, resp.Body); err != nil {
			return reprovado(id, err.Error())
		}
		if err := resp.Body.Close(); err != nil || resp.StatusCode != http.StatusForbidden {
			return reprovado(id, fmt.Sprintf("%s %s com Origin de fora devolveu %d (esperado 403)", op.Method, caminho, resp.StatusCode))
		}
		return Check{ID: id, Status: StatusAprovado, Detalhe: op.Method + " " + caminho + " recusada com 403"}
	}
	return Check{ID: id, Status: StatusDispensado, Detalhe: "sem operação de mutação no studio-app.json"}
}

// codigoGo devolve o texto dos .go do app que não são teste, por caminho relativo.
func codigoGo(dest string) (map[string]string, []string) {
	mapa := map[string]string{}
	var ordem []string
	err := filepath.WalkDir(dest, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && (ignoraPasta(d.Name()) || d.Name() == "web") {
			return fs.SkipDir
		}
		if d.IsDir() || filepath.Ext(p) != ".go" || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		if raw, e := os.ReadFile(p); e == nil {
			rel, _ := filepath.Rel(dest, p)
			mapa[filepath.ToSlash(rel)] = string(raw)
			ordem = append(ordem, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return nil, nil
	}
	return mapa, ordem
}

// linhasQueCasam devolve "arquivo:linha" de cada linha dos .go que casa re.
func linhasQueCasam(dest string, re *regexp.Regexp) []string {
	mapa, ordem := codigoGo(dest)
	var out []string
	for _, arq := range ordem {
		for i, l := range strings.Split(mapa[arq], "\n") {
			if re.MatchString(l) {
				out = append(out, fmt.Sprintf("%s:%d", arq, i+1))
			}
		}
	}
	return out
}

// checarSSRF reprova http.DefaultClient e os atalhos http.Get, Post, Head e PostForm.
func checarSSRF(dest string) Check {
	const id = "ssrf"
	if a := linhasQueCasam(dest, regexp.MustCompile(`http\.DefaultClient|\bhttp\.(?:Get|Post|Head|PostForm)\(`)); len(a) > 0 {
		return reprovado(id, "cliente HTTP padrão sem bloqueio de rede privada: "+resumir(a))
	}
	return Check{ID: id, Status: StatusAprovado}
}

// checarRateLimit exige limite de taxa no código (resposta 429).
func checarRateLimit(dest string) Check {
	const id = "rate-limit"
	if len(linhasQueCasam(dest, regexp.MustCompile(`StatusTooManyRequests|rate\.NewLimiter|\b429\b`))) == 0 {
		return reprovado(id, "nenhum limite de taxa (StatusTooManyRequests) no código")
	}
	return Check{ID: id, Status: StatusAprovado}
}

// checarCookie confere cada http.Cookie: HttpOnly, SameSite Lax e Secure sob X-Forwarded-Proto.
func checarCookie(dest string) Check {
	const id = "cookie"
	mapa, ordem := codigoGo(dest)
	literal := regexp.MustCompile(`(?s)http\.Cookie\{.*?\}`)
	var problemas []string
	temCookie, temProto := false, false
	for _, arq := range ordem {
		temProto = temProto || strings.Contains(mapa[arq], "X-Forwarded-Proto")
		for _, c := range literal.FindAllString(mapa[arq], -1) {
			temCookie = true
			if !regexp.MustCompile(`HttpOnly:\s*true`).MatchString(c) || !regexp.MustCompile(`SameSite:\s*http\.SameSiteLaxMode`).MatchString(c) {
				problemas = append(problemas, arq+": cookie sem HttpOnly ou sem SameSite Lax")
			}
		}
	}
	switch {
	case !temCookie:
		return Check{ID: id, Status: StatusAprovado, Detalhe: "sem cookie no código"}
	case !temProto:
		problemas = append(problemas, "Secure não depende de X-Forwarded-Proto")
	}
	if len(problemas) > 0 {
		return reprovado(id, strings.Join(problemas, "; "))
	}
	return Check{ID: id, Status: StatusAprovado}
}

// checarContainer exige que o último USER do Dockerfile seja 65532:65532.
func checarContainer(dest string) Check {
	const id = "container-nao-root"
	raw, err := os.ReadFile(filepath.Join(dest, "Dockerfile"))
	if err != nil {
		return reprovado(id, "Dockerfile ausente")
	}
	usuarios := regexp.MustCompile(`(?m)^\s*USER\s+(\S+)\s*$`).FindAllStringSubmatch(string(raw), -1)
	if len(usuarios) == 0 || usuarios[len(usuarios)-1][1] != "65532:65532" {
		return reprovado(id, "o último USER do Dockerfile deve ser 65532:65532")
	}
	return Check{ID: id, Status: StatusAprovado}
}

// modulo é uma linha de go list -m -json all.
type modulo struct {
	Path    string
	Version string
	Main    bool
	Dir     string
}

// listarModulos roda go list -m -json all e decodifica a sequência de objetos JSON.
func listarModulos(ctx context.Context, ex studioarchitect.Executor, dest string) ([]modulo, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	s, err := ex(ctx, dest, "go", "list", "-m", "-json", "all")
	if err != nil {
		return nil, err
	}
	if s.Codigo != 0 {
		return nil, fmt.Errorf("go list falhou (exit %d): %s", s.Codigo, strings.TrimSpace(s.Texto))
	}
	dec := json.NewDecoder(bytes.NewReader([]byte(s.Texto)))
	var mods []modulo
	for dec.More() {
		var m modulo
		if err := dec.Decode(&m); err != nil {
			return nil, fmt.Errorf("saída de go list inválida: %v", err)
		}
		mods = append(mods, m)
	}
	return mods, nil
}

// checarSBOM grava SBOM.json com as dependências do app (go list -m -json all).
func checarSBOM(dir string, mods []modulo, err error) Check {
	const id = "sbom"
	if err != nil {
		return reprovado(id, err.Error())
	}
	itens := make([]map[string]string, len(mods))
	for i, m := range mods {
		itens[i] = map[string]string{"path": m.Path, "version": m.Version}
	}
	raw, err := json.MarshalIndent(itens, "", "  ")
	if err == nil {
		if err = os.MkdirAll(dir, 0o755); err == nil {
			err = os.WriteFile(filepath.Join(dir, "SBOM.json"), append(raw, '\n'), 0o600)
		}
	}
	if err != nil {
		return reprovado(id, err.Error())
	}
	return Check{ID: id, Status: StatusAprovado, Detalhe: fmt.Sprintf("%d dependências", len(mods))}
}

// checarLicencas exige MIT, BSD ou Apache-2.0 em toda dependência de terceiros. Desconhecida reprova.
func checarLicencas(mods []modulo, err error) Check {
	const id = "licencas"
	if err != nil {
		return reprovado(id, err.Error())
	}
	var linhas, ruins []string
	for _, m := range mods {
		if m.Main {
			continue
		}
		lic := licencaDoModulo(m.Dir)
		if lic == "" {
			ruins = append(ruins, m.Path+": licença desconhecida ou fora do cache de dependências")
			continue
		}
		linhas = append(linhas, m.Path+": "+lic)
	}
	switch {
	case len(ruins) > 0:
		return reprovado(id, strings.Join(ruins, "; "))
	case len(linhas) == 0:
		return Check{ID: id, Status: StatusAprovado, Detalhe: "sem dependência de terceiros"}
	}
	return Check{ID: id, Status: StatusAprovado, Detalhe: strings.Join(linhas, "; ")}
}

// licencaDoModulo classifica o arquivo de licença da pasta da dependência: MIT, BSD, Apache-2.0 ou vazio.
func licencaDoModulo(dir string) string {
	if dir == "" {
		return ""
	}
	for _, nome := range []string{"LICENSE", "LICENSE.md", "LICENSE.txt", "COPYING"} {
		raw, err := os.ReadFile(filepath.Join(dir, nome))
		if err != nil {
			continue
		}
		texto := string(raw)
		switch {
		case strings.Contains(texto, "Apache License") && strings.Contains(texto, "Version 2.0"):
			return "Apache-2.0"
		case strings.Contains(texto, "Mozilla Public License") && strings.Contains(texto, "2.0"):
			return "MPL-2.0"
		case strings.Contains(texto, "Permission is hereby granted, free of charge"):
			return "MIT"
		case strings.Contains(texto, "Redistribution and use in source and binary forms"):
			return "BSD"
		}
	}
	return ""
}
