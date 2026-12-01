// Package ssokit é o login único dos apps da suíte Studio Apps.
//
// Este arquivo é a fonte única: cada app recebe uma cópia chamada kfsso.go com "package main" (ver
// docs/LOGIN_UNICO_APPS.md e scripts/apply_sso.js). Todos os nomes começam com kf para não colidir com o app.
//
// Como funciona:
//  1. Os handlers ORIGINAIS de login e cadastro do app ficam em kfInternal, um roteador que não é montado em
//     nenhuma porta (ninguém chega a eles pela rede).
//  2. As rotas públicas POST /api/auth/login e POST /api/auth/register passam a ser as deste arquivo.
//  3. O login valida e-mail e senha no Launcher (POST /api/sso/verify, que também aplica o estado do app para
//     o usuário). Dando certo, entra na conta local do app (a mesma e-mail), criando-a se ainda não existir,
//     sempre pelos handlers originais: sessão, cookie e perfil continuam do jeito que o app já faz.
//  4. O cadastro público fica fechado: a conta nasce no Launcher.
//  5. Sem KF_SSO_SECRET e KF_LAUNCHER_URL no ambiente, ou com o Launcher fora do ar, o app age como antes.
package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

var (
	// kfInternal guarda os handlers originais de login e cadastro do app. Nunca é montado em porta nenhuma.
	kfInternal = http.NewServeMux()
	// kfIdentKey é a chave JSON do identificador no login e no cadastro do app (username ou email).
	kfIdentKey = "username"
	// kfNameKey é a chave JSON do nome no cadastro do app (vazio = o cadastro não pede nome).
	kfNameKey = "displayName"
	// kfAppSlug é o slug do app no catálogo do Launcher.
	kfAppSlug = ""
	kfHTTP    = &http.Client{Timeout: 8 * time.Second}
)

func kfLauncherURL() string {
	return strings.TrimRight(strings.TrimSpace(os.Getenv("KF_LAUNCHER_URL")), "/")
}

func kfSecret() string { return strings.TrimSpace(os.Getenv("KF_SSO_SECRET")) }

func kfEnabled() bool { return kfLauncherURL() != "" && kfSecret() != "" }

// kfSSORoutes monta as rotas públicas do login único no roteador do app.
func kfSSORoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/login", kfLoginHandler)
	mux.HandleFunc("POST /api/auth/register", kfRegisterHandler)
	mux.HandleFunc("GET /api/auth/sso-config", kfConfigHandler)
}

// ---------- gravador de resposta em memória ----------

type kfRec struct {
	h      http.Header
	status int
	body   bytes.Buffer
	wrote  bool
}

func newKfRec() *kfRec { return &kfRec{h: http.Header{}, status: http.StatusOK} }

func (r *kfRec) Header() http.Header { return r.h }
func (r *kfRec) Write(b []byte) (int, error) {
	r.wrote = true
	return r.body.Write(b)
}
func (r *kfRec) WriteHeader(code int) {
	if !r.wrote {
		r.status = code
		r.wrote = true
	}
}

func kfOK(r *kfRec) bool { return r.status >= 200 && r.status < 300 }

// kfServe devolve ao cliente a resposta que o handler original gerou (status, cookies e corpo).
func kfServe(w http.ResponseWriter, rec *kfRec) {
	for k, v := range rec.h {
		if strings.EqualFold(k, "Content-Length") {
			continue
		}
		w.Header()[k] = append([]string(nil), v...)
	}
	w.WriteHeader(rec.status)
	_, _ = w.Write(rec.body.Bytes())
}

func kfJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// kfCallRaw chama o handler original de dentro do processo, com o corpo informado.
func kfCallRaw(orig *http.Request, path string, raw []byte) *kfRec {
	req, err := http.NewRequestWithContext(orig.Context(), http.MethodPost, path, bytes.NewReader(raw))
	if err != nil {
		rec := newKfRec()
		rec.status = http.StatusInternalServerError
		return rec
	}
	req.Header.Set("Content-Type", "application/json")
	for _, h := range []string{"X-Forwarded-Proto", "X-Forwarded-For", "X-Forwarded-Host", "X-Real-Ip", "User-Agent"} {
		if v := orig.Header.Get(h); v != "" {
			req.Header.Set(h, v)
		}
	}
	req.Host = orig.Host
	req.RemoteAddr = orig.RemoteAddr
	req.TLS = orig.TLS
	rec := newKfRec()
	kfInternal.ServeHTTP(rec, req)
	return rec
}

func kfCall(orig *http.Request, path string, body map[string]string) *kfRec {
	b, _ := json.Marshal(body)
	return kfCallRaw(orig, path, b)
}

// ---------- identidade ----------

func kfClientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[len(parts)-1]); ip != "" {
			return ip
		}
	}
	if ip := strings.TrimSpace(r.Header.Get("X-Real-Ip")); ip != "" {
		return ip
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

// kfLocalUsername é o identificador da conta local: o e-mail do Launcher (em minúsculas). Se passar de 48
// caracteres (limite de alguns apps), vira um prefixo mais um hash curto, sempre o mesmo para o mesmo e-mail.
func kfLocalUsername(email string) string {
	e := strings.ToLower(strings.TrimSpace(email))
	if kfIdentKey == "email" || len(e) <= 48 {
		return e
	}
	sum := sha256.Sum256([]byte(e))
	return e[:36] + "." + hex.EncodeToString(sum[:])[:8]
}

// kfDerivedPass é a senha interna das contas locais criadas pelo login único. Ninguém a digita: ela sai do
// segredo da suíte, do app e do e-mail, e nunca vale fora do processo (os handlers originais não têm rota pública).
func kfDerivedPass(email string) string {
	m := hmac.New(sha256.New, []byte(kfSecret()))
	m.Write([]byte(kfAppSlug + ":local-pass:" + strings.ToLower(strings.TrimSpace(email))))
	return hex.EncodeToString(m.Sum(nil))[:40]
}

type kfUser struct{ Name, Email, Role string }

// kfVerify pergunta ao Launcher se e-mail e senha valem. Devolve o status do Launcher e a mensagem dele.
// Erro de rede ou resposta 5xx vira err (o chamador cai no login local).
func kfVerify(r *http.Request, ident, pass string) (kfUser, int, string, error) {
	payload, _ := json.Marshal(map[string]string{"identifier": ident, "password": pass, "appSlug": kfAppSlug})
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, kfLauncherURL()+"/api/sso/verify", bytes.NewReader(payload))
	if err != nil {
		return kfUser{}, 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-KF-SSO-Secret", kfSecret())
	req.Header.Set("X-KF-Client-IP", kfClientIP(r))
	resp, err := kfHTTP.Do(req)
	if err != nil {
		return kfUser{}, 0, "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 500 {
		return kfUser{}, resp.StatusCode, "", io.ErrUnexpectedEOF
	}
	var out struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
		User  struct {
			Name  string `json:"name"`
			Email string `json:"email"`
			Role  string `json:"role"`
		} `json:"user"`
	}
	_ = json.Unmarshal(raw, &out)
	if resp.StatusCode == http.StatusOK && (!out.OK || strings.TrimSpace(out.User.Email) == "") {
		return kfUser{}, resp.StatusCode, "", io.ErrUnexpectedEOF
	}
	return kfUser{Name: out.User.Name, Email: out.User.Email, Role: out.User.Role}, resp.StatusCode, out.Error, nil
}

func kfString(in map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := in[k].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

// ---------- rotas públicas ----------

func kfLoginHandler(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		kfJSON(w, http.StatusBadRequest, map[string]string{"error": "Dados inválidos."})
		return
	}
	local := func() { kfServe(w, kfCallRaw(r, "/api/auth/login", raw)) } // login local, como o app sempre fez
	if !kfEnabled() {
		local()
		return
	}
	var in map[string]any
	if json.Unmarshal(raw, &in) != nil {
		local()
		return
	}
	ident := kfString(in, kfIdentKey, "username", "email", "identifier")
	pass, _ := in["password"].(string)
	if ident == "" || pass == "" {
		local()
		return
	}

	u, status, msg, verr := kfVerify(r, ident, pass)
	if verr != nil { // Launcher fora do ar: o login local segue funcionando
		local()
		return
	}
	switch status {
	case http.StatusOK:
	case http.StatusUnauthorized:
		if msg == "" {
			msg = "E-mail ou senha incorretos."
		}
		kfJSON(w, http.StatusUnauthorized, map[string]string{"error": msg})
		return
	case http.StatusForbidden, http.StatusTooManyRequests:
		if msg == "" {
			msg = "Acesso não liberado para esta conta."
		}
		kfJSON(w, status, map[string]string{"error": msg})
		return
	default:
		local()
		return
	}

	email := strings.ToLower(strings.TrimSpace(u.Email))
	luser := kfLocalUsername(email)
	derived := kfDerivedPass(email)
	tryLogin := func(p string) *kfRec {
		return kfCall(r, "/api/auth/login", map[string]string{kfIdentKey: luser, "password": p})
	}
	// 1) conta local que já existe com a mesma senha (ex.: o admin do app, que usa a mesma senha do Launcher)
	// 2) conta local criada pelo login único (senha interna derivada)
	for _, p := range []string{pass, derived} {
		rec := tryLogin(p)
		if kfOK(rec) || rec.status == http.StatusForbidden || rec.status == http.StatusTooManyRequests {
			kfServe(w, rec) // inclui conta bloqueada pelo admin do app
			return
		}
	}
	// 3) a conta local ainda não existe: o cadastro original a cria e já abre a sessão
	body := map[string]string{kfIdentKey: luser, "password": derived}
	if kfNameKey != "" {
		name := strings.TrimSpace(u.Name)
		if len([]rune(name)) < 2 {
			name = luser
		}
		body[kfNameKey] = name
	}
	rec := kfCall(r, "/api/auth/register", body)
	if kfOK(rec) {
		kfServe(w, rec)
		return
	}
	if rec.status == http.StatusConflict {
		kfJSON(w, http.StatusConflict, map[string]string{"error": "Já existe neste app uma conta antiga com este usuário e outra senha. Peça ao administrador para ajustá-la."})
		return
	}
	kfJSON(w, http.StatusBadGateway, map[string]string{"error": "Não foi possível preparar sua conta neste app. Tente de novo ou fale com o administrador."})
}

func kfRegisterURL(r *http.Request) string {
	scheme := "https"
	if p := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); p == "http" || p == "https" {
		scheme = p
	}
	return kfLauncherURL() + "/?register=1&next=" + url.QueryEscape(scheme+"://"+r.Host+"/")
}

func kfRegisterHandler(w http.ResponseWriter, r *http.Request) {
	if !kfEnabled() {
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		kfServe(w, kfCallRaw(r, "/api/auth/register", raw))
		return
	}
	kfJSON(w, http.StatusForbidden, map[string]string{
		"error":       "O cadastro é feito no Studio Launcher. Crie sua conta lá e entre aqui com ela.",
		"registerUrl": kfRegisterURL(r),
	})
}

// kfConfigHandler diz ao navegador se o login único está ligado neste app (sem nenhum segredo).
func kfConfigHandler(w http.ResponseWriter, r *http.Request) {
	if !kfEnabled() {
		kfJSON(w, http.StatusOK, map[string]any{"enabled": false})
		return
	}
	kfJSON(w, http.StatusOK, map[string]any{"enabled": true, "launcherUrl": kfLauncherURL(), "registerUrl": kfRegisterURL(r)})
}
