package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/studioarchitect"
)

const especCLI = `# Especificação

## Árvore VSA
internal/agenda/handler.go

## Entidades, erros e interfaces
Compromisso.

## Persistência e migrações
JSON atômico.

## Rotas HTTP e studio-app.json
GET /api/v1/ping
`

func rodarSA(t *testing.T, ad *studioarchitect.Deps, args ...string) (int, string, string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	code := cmdStudioArchitect(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf, Architect: ad})
	return code, out.String(), errBuf.String()
}

func escreverSA(t *testing.T, dest, rel, conteudo string) {
	t.Helper()
	alvo := filepath.Join(dest, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(alvo), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(alvo, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

func destComEspec(t *testing.T) string {
	t.Helper()
	dest := t.TempDir()
	escreverSA(t, dest, "especificacao.md", especCLI)
	escreverSA(t, dest, "especificacao.json", `{"aprovado": true, "data": "2026-12-02T10:00:00Z"}`)
	return dest
}

func TestStudioArchitectSemSubcomandoOuDesconhecido(t *testing.T) {
	code, _, errOut := rodarSA(t, nil)
	if code != 2 || !strings.Contains(errOut, "uso: legoloop studio-architect") {
		t.Fatalf("sem subcomando: code=%d err=%s", code, errOut)
	}
	if code, _, _ := rodarSA(t, nil, "inexistente"); code != 2 {
		t.Fatalf("subcomando desconhecido deve sair com 2, obteve %d", code)
	}
}

func TestStudioArchitectClassificar(t *testing.T) {
	dest := t.TempDir()
	code, out, errOut := rodarSA(t, nil, "classificar", "--slug", "agenda", "--porte", string(studioarchitect.PorteMedio), "--dest", dest, "--json")
	if code != 0 {
		t.Fatalf("code=%d err=%s", code, errOut)
	}
	var c studioarchitect.Classificacao
	if err := json.Unmarshal([]byte(out), &c); err != nil || c.Tier != 2 || c.Motor != "sqlite_wal" {
		t.Fatalf("classificação inesperada: %+v %v", c, err)
	}
	if _, err := os.Stat(filepath.Join(dest, "porte.json")); err != nil {
		t.Fatalf("porte.json deve existir: %v", err)
	}
}

func TestStudioArchitectClassificarTexto(t *testing.T) {
	code, out, _ := rodarSA(t, nil, "classificar", "--slug", "agenda", "--porte", string(studioarchitect.PorteMicro), "--dest", t.TempDir())
	if code != 0 || !strings.Contains(out, "tier=1") {
		t.Fatalf("saída em texto inesperada: code=%d out=%s", code, out)
	}
}

func TestStudioArchitectClassificarEntradaInvalida(t *testing.T) {
	casos := [][]string{
		{"classificar", "--slug", "agenda", "--porte", "grande"},
		{"classificar", "--slug", "Minha-Agenda", "--porte", string(studioarchitect.PorteMicro)},
		{"classificar", "--bandeira-inexistente"},
	}
	for _, a := range casos {
		if code, _, _ := rodarSA(t, nil, append(a, "--dest", t.TempDir())...); code != 2 {
			t.Fatalf("%v: esperava exit 2, obteve %d", a, code)
		}
	}
}

func TestStudioArchitectEspecificacao(t *testing.T) {
	if code, _, errOut := rodarSA(t, nil, "especificacao", "--dest", destComEspec(t)); code != 0 {
		t.Fatalf("especificação válida e aprovada: code=%d err=%s", code, errOut)
	}
	if code, _, _ := rodarSA(t, nil, "especificacao", "--dest", t.TempDir()); code != 1 {
		t.Fatalf("sem especificação deve sair com 1, obteve %d", code)
	}
}

func TestStudioArchitectEspecificacaoSemAprovacao(t *testing.T) {
	dest := t.TempDir()
	escreverSA(t, dest, "especificacao.md", especCLI)
	if code, _, errOut := rodarSA(t, nil, "especificacao", "--dest", dest); code != 1 || !strings.Contains(errOut, "sem aprova") {
		t.Fatalf("sem aprovação deve sair com 1: code=%d err=%s", code, errOut)
	}
}

func TestStudioArchitectFundacao(t *testing.T) {
	dest := destComEspec(t)
	code, out, errOut := rodarSA(t, nil, "fundacao", "--slug", "agenda", "--dest", dest, "--dominio-base", "hevertonperes.org", "--json")
	if code != 0 {
		t.Fatalf("code=%d err=%s", code, errOut)
	}
	var f studioarchitect.Fundacao
	if err := json.Unmarshal([]byte(out), &f); err != nil || len(f.Arquivos) != 7 {
		t.Fatalf("fundação inesperada: %+v %v", f, err)
	}
	stack, _ := os.ReadFile(filepath.Join(dest, "docker-stack.yml"))
	if !strings.Contains(string(stack), "agenda.hevertonperes.org") {
		t.Fatal("o domínio base deve entrar na stack")
	}
}

func TestStudioArchitectFundacaoRecusaSobrescreverEAceitaForce(t *testing.T) {
	dest := destComEspec(t)
	args := []string{"fundacao", "--slug", "agenda", "--dest", dest}
	if code, _, _ := rodarSA(t, nil, args...); code != 0 {
		t.Fatalf("primeira fundação deve passar, obteve %d", code)
	}
	if code, _, errOut := rodarSA(t, nil, args...); code != 1 || !strings.Contains(errOut, "existente") {
		t.Fatalf("segunda fundação deve recusar: code=%d err=%s", code, errOut)
	}
	if code, out, _ := rodarSA(t, nil, append(args, "--force")...); code != 0 || !strings.Contains(out, "studio-architect fundacao") {
		t.Fatalf("--force deve sobrescrever: code=%d out=%s", code, out)
	}
}

func TestStudioArchitectFundacaoEntradaInvalida(t *testing.T) {
	dest := destComEspec(t)
	casos := [][]string{
		{"fundacao", "--slug", "Agenda", "--dest", dest},
		{"fundacao", "--slug", "agenda", "--dest", dest, "--dominio-base", "semponto"},
	}
	for _, a := range casos {
		if code, _, _ := rodarSA(t, nil, a...); code != 2 {
			t.Fatalf("%v: esperava exit 2, obteve %d", a, code)
		}
	}
}

func TestStudioArchitectFundacaoExigeEspecificacaoValida(t *testing.T) {
	dest := t.TempDir()
	escreverSA(t, dest, "especificacao.md", "# vazio\n")
	escreverSA(t, dest, "especificacao.json", `{"aprovado": true, "data": "2026-12-02T10:00:00Z"}`)
	if code, _, errOut := rodarSA(t, nil, "fundacao", "--slug", "agenda", "--dest", dest); code != 1 || !strings.Contains(errOut, "incompleta") {
		t.Fatalf("especificação incompleta deve barrar a fundação: code=%d err=%s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(dest, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("nada deve ser criado, obteve %v", err)
	}
}

func TestStudioArchitectFatiaEntradaInvalida(t *testing.T) {
	if code, _, _ := rodarSA(t, nil, "fatia", "--dest", t.TempDir(), "--fatia", "../x"); code != 2 {
		t.Fatalf("nome inválido deve sair com 2, obteve %d", code)
	}
	if code, _, _ := rodarSA(t, nil, "fatia", "--dest", t.TempDir(), "--fatia", "pedidos"); code != 1 {
		t.Fatalf("fatia inexistente deve sair com 1, obteve %d", code)
	}
}

func depsFalsasSA(t *testing.T, status int) *studioarchitect.Deps {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if status == http.StatusOK {
			w.Header().Set("Content-Security-Policy", "default-src 'self'")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Permissions-Policy", "geolocation=()")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			if r.Method == http.MethodPost && r.Header.Get("Origin") != "" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
		}
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return &studioarchitect.Deps{
		Exec: func(context.Context, string, string, ...string) (studioarchitect.Saida, error) {
			return studioarchitect.Saida{}, nil
		},
		Servir: func(context.Context, string) (string, func(), error) { return srv.URL, func() {}, nil },
	}
}

func TestStudioArchitectFatiaVerde(t *testing.T) {
	dest := destComEspec(t)
	escreverSA(t, dest, "internal/pedidos/service.go", "package pedidos\n")
	escreverSA(t, dest, "arch_test.go", "package main\n")
	code, out, errOut := rodarSA(t, depsFalsasSA(t, 200), "fatia", "--dest", dest, "--fatia", "pedidos", "--json")
	if code != 0 {
		t.Fatalf("code=%d err=%s", code, errOut)
	}
	var r studioarchitect.RegistroFatia
	if err := json.Unmarshal([]byte(out), &r); err != nil || r.Status != "aprovado" || r.Dominio != "pedidos" {
		t.Fatalf("registro inesperado: %+v %v", r, err)
	}
}

func TestStudioArchitectFatiaReprovadaSaiComUm(t *testing.T) {
	dest := destComEspec(t)
	escreverSA(t, dest, "internal/pedidos/service.go", "package pedidos\n")
	falha := &studioarchitect.Deps{Exec: func(context.Context, string, string, ...string) (studioarchitect.Saida, error) {
		return studioarchitect.Saida{Codigo: 1, Texto: "quebrou"}, nil
	}}
	code, out, errOut := rodarSA(t, falha, "fatia", "--dest", dest, "--fatia", "pedidos")
	if code != 1 || !strings.Contains(errOut, "reprovada") || !strings.Contains(out, "reprovado") {
		t.Fatalf("fatia reprovada: code=%d out=%s err=%s", code, out, errOut)
	}
}

func projetoCompletoSA(t *testing.T) string {
	t.Helper()
	dest := destComEspec(t)
	if code, _, errOut := rodarSA(t, nil, "fundacao", "--slug", "agenda", "--dest", dest); code != 0 {
		t.Fatalf("fundação: code=%d err=%s", code, errOut)
	}
	extras := map[string]string{
		"Dockerfile": "FROM scratch\nEXPOSE 8080\nUSER 65532:65532\n", "web/index.html": "<title>Agenda • Studio</title><p>ok</p>\n", "web/app.css": "main{min-height:100dvh}\n",
		"go.mod": "module example.com/agenda\n\ngo 1.24\n", "internal/app/rotas.go": "package app\n\nimport \"net/http\"\n\n// Rotas registra a operação createItem do manifesto.\nfunc Rotas(mux *http.ServeMux, h http.HandlerFunc) {\n\tmux.HandleFunc(\"POST /api/v1/items\", func(w http.ResponseWriter, r *http.Request) {\n\t\tif r.Header.Get(\"X-Limit\") != \"\" {\n\t\t\tw.WriteHeader(http.StatusTooManyRequests)\n\t\t\treturn\n\t\t}\n\t\th(w, r)\n\t})\n}\n", ".env.example": "PORT=8080\n", "build.bat": "x", "build.sh": "x", "COMO_INSTALAR.md": "x",
	}
	for rel, c := range extras {
		escreverSA(t, dest, rel, c)
	}
	return dest
}

func TestStudioArchitectGateEEmpacotar(t *testing.T) {
	dest := projetoCompletoSA(t)
	code, out, errOut := rodarSA(t, depsFalsasSA(t, 200), "gate", "--slug", "agenda", "--dest", dest, "--sem-visual", "sem navegador", "--empacotar", "--json")
	if code != 0 {
		t.Fatalf("gate deveria aprovar: code=%d out=%s err=%s", code, out, errOut)
	}
	var r studioarchitect.ResultadoGate
	if err := json.Unmarshal([]byte(out), &r); err != nil || r.Status != "aprovado" || r.Pacote != "studio-agenda.zip" {
		t.Fatalf("resultado inesperado: %+v %v", r, err)
	}
	if _, err := os.Stat(filepath.Join(dest, "studio-agenda.zip")); err != nil {
		t.Fatalf("o zip deve existir: %v", err)
	}
}

func TestStudioArchitectGateTextoMostraOsChecksQueFalham(t *testing.T) {
	dest := projetoCompletoSA(t)
	code, out, errOut := rodarSA(t, depsFalsasSA(t, 301), "gate", "--slug", "agenda", "--dest", dest, "--sem-visual", "x")
	if code != 1 || !strings.Contains(out, "http-raiz") || !strings.Contains(errOut, "reprovado") {
		t.Fatalf("gate reprovado: code=%d out=%s err=%s", code, out, errOut)
	}
}

func TestStudioArchitectGateSlugInvalido(t *testing.T) {
	if code, _, _ := rodarSA(t, depsFalsasSA(t, 200), "gate", "--slug", "Agenda", "--dest", t.TempDir()); code != 2 {
		t.Fatalf("slug inválido deve sair com 2, obteve %d", code)
	}
}

func TestStudioArchitectGateComDestInexistente(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "nao-existe")
	if code, _, _ := rodarSA(t, depsFalsasSA(t, 200), "gate", "--slug", "agenda", "--dest", dest, "--sem-visual", "x", "--sem-vuln", "x"); code != 1 {
		t.Fatalf("dest inexistente deve sair com 1, obteve %d", code)
	}
}

func TestStudioArchitectEmpacotarSozinho(t *testing.T) {
	dest := projetoCompletoSA(t)
	if code, _, _ := rodarSA(t, depsFalsasSA(t, 200), "gate", "--slug", "agenda", "--dest", dest, "--sem-visual", "x"); code != 0 {
		t.Fatalf("gate deveria aprovar, obteve %d", code)
	}
	code, out, _ := rodarSA(t, nil, "empacotar", "--slug", "agenda", "--dest", dest)
	if code != 0 || !strings.Contains(out, "studio-agenda.zip") {
		t.Fatalf("empacotar: code=%d out=%s", code, out)
	}
	if code, _, _ := rodarSA(t, nil, "empacotar", "--slug", "agenda", "--dest", t.TempDir()); code != 1 {
		t.Fatalf("sem gate.json deve sair com 1, obteve %d", code)
	}
	if code, _, _ := rodarSA(t, nil, "empacotar", "--slug", "Agenda", "--dest", dest); code != 2 {
		t.Fatalf("slug inválido deve sair com 2, obteve %d", code)
	}
}

func TestStudioArchitectEmpacotarJSON(t *testing.T) {
	dest := projetoCompletoSA(t)
	_, _, _ = rodarSA(t, depsFalsasSA(t, 200), "gate", "--slug", "agenda", "--dest", dest, "--sem-visual", "x")
	code, out, _ := rodarSA(t, nil, "empacotar", "--slug", "agenda", "--dest", dest, "--json")
	var m map[string]string
	if err := json.Unmarshal([]byte(out), &m); code != 0 || err != nil || m["pacote"] != "studio-agenda.zip" {
		t.Fatalf("empacotar --json: code=%d out=%s err=%v", code, out, err)
	}
}

func TestStudioArchitectClassificarEdgeCarregaReferencias(t *testing.T) {
	dest := t.TempDir()
	code, out, errOut := rodarSA(t, nil, "classificar", "--slug", "agenda", "--porte", "medio", "--edge", "--dest", dest, "--json")
	if code != 0 {
		t.Fatalf("classificar --edge: code=%d err=%s", code, errOut)
	}
	var c studioarchitect.Classificacao
	if err := json.Unmarshal([]byte(out), &c); err != nil || !c.Edge {
		t.Fatalf("edge deve constar na classificação: %+v %v", c, err)
	}
	if !strings.Contains(strings.Join(c.Modulos["n04"], ","), "EDGE-OFFLINE") || !strings.Contains(strings.Join(c.Modulos["n04"], ","), "TIER-DB") {
		t.Fatalf("n04 deve carregar TIER-DB e EDGE-OFFLINE: %v", c.Modulos)
	}
}

func TestStudioArchitectClassificarGravaSpecAppEBastao(t *testing.T) {
	dest, ins := t.TempDir(), t.TempDir()
	escreverSA(t, ins, "spec_01_agenda.md", "# spec do app\n")
	escreverSA(t, ins, "bastao.md", "# bastao\n")
	code, out, errOut := rodarSA(t, nil, "classificar", "--slug", "agenda", "--porte", "micro", "--dest", dest,
		"--spec-app", filepath.Join(ins, "spec_01_agenda.md"), "--bastao", filepath.Join(ins, "bastao.md"), "--json")
	if code != 0 {
		t.Fatalf("classificar: code=%d err=%s", code, errOut)
	}
	var c studioarchitect.Classificacao
	if err := json.Unmarshal([]byte(out), &c); err != nil || c.SpecApp == nil || len(c.SpecApp.SHA256) != 64 || c.Bastao == nil || len(c.Bastao.SHA256) != 64 {
		t.Fatalf("spec_app e bastao devem constar com SHA-256: %+v %v", c, err)
	}
	if _, err := os.Stat(filepath.Join(dest, "porte.json")); err != nil {
		t.Fatalf("porte.json deve existir: %v", err)
	}
}

func TestStudioArchitectClassificarInsumoAusenteSaiCom2(t *testing.T) {
	dest := t.TempDir()
	code, _, errOut := rodarSA(t, nil, "classificar", "--slug", "agenda", "--porte", "micro", "--dest", dest, "--spec-app", filepath.Join(dest, "nao-existe.md"))
	if code != 2 || !strings.Contains(errOut, "arquivo de entrada ausente") {
		t.Fatalf("insumo ausente deve sair com 2: code=%d err=%s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(dest, "porte.json")); !os.IsNotExist(err) {
		t.Fatalf("porte.json não deve existir: %v", err)
	}
}

func TestStudioArchitectEspecificacaoHarnessExigeAsTresEntradas(t *testing.T) {
	dest := destComEspec(t)
	ins := t.TempDir()
	for _, n := range []string{"spec.md", "bastao.md", "mestre.md"} {
		escreverSA(t, ins, n, "# "+n+"\n")
	}
	if code, _, errOut := rodarSA(t, nil, "especificacao", "--dest", dest, "--harness"); code != 2 || !strings.Contains(errOut, "arquivo de entrada ausente") {
		t.Fatalf("sem porte.json: code=%d err=%s", code, errOut)
	}
	if code, _, errOut := rodarSA(t, nil, "classificar", "--slug", "agenda", "--porte", "micro", "--dest", dest, "--spec-app", filepath.Join(ins, "spec.md"), "--bastao", filepath.Join(ins, "bastao.md"), "--spec-mestre", filepath.Join(ins, "mestre.md")); code != 0 {
		t.Fatalf("classificar: %d %s", code, errOut)
	}
	if code, _, errOut := rodarSA(t, nil, "especificacao", "--dest", dest, "--harness"); code != 0 {
		t.Fatalf("com as três entradas: %d %s", code, errOut)
	}
	if err := os.Remove(filepath.Join(ins, "mestre.md")); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := rodarSA(t, nil, "especificacao", "--dest", dest, "--harness"); code != 2 {
		t.Fatalf("spec mestre sumiu: %d", code)
	}
}

// O n02 usa modelo e nenhum humano responde nele: o aprovo do operador entra no n03 por --aprovado-por.
func TestStudioArchitectFundacaoComAprovadoPorGravaOAprovoEFunda(t *testing.T) {
	dest := t.TempDir()
	escreverSA(t, dest, "especificacao.md", especCLI)
	escreverSA(t, dest, "especificacao.json", `{"aprovado": false}`)
	code, _, errOut := rodarSA(t, nil, "fundacao", "--slug", "agenda", "--dest", dest, "--aprovado-por", "operador", "--json")
	if code != 0 {
		t.Fatalf("code=%d err=%s", code, errOut)
	}
	raw, _ := os.ReadFile(filepath.Join(dest, "especificacao.json"))
	if !strings.Contains(string(raw), `"aprovado_por": "operador"`) || !strings.Contains(string(raw), `"aprovado": true`) {
		t.Fatalf("aprovo do operador não gravado: %s", raw)
	}
}

func TestStudioArchitectFundacaoSemAprovadoPorNaoAprovaSozinha(t *testing.T) {
	dest := t.TempDir()
	escreverSA(t, dest, "especificacao.md", especCLI)
	escreverSA(t, dest, "especificacao.json", `{"aprovado": false}`)
	if code, _, errOut := rodarSA(t, nil, "fundacao", "--slug", "agenda", "--dest", dest, "--aprovado-por", ""); code != 1 || !strings.Contains(errOut, "sem aprova") {
		t.Fatalf("sem operador não funda: code=%d err=%s", code, errOut)
	}
}

func TestStudioArchitectFundacaoComAprovadoPorExigeEspecificacaoValida(t *testing.T) {
	dest := t.TempDir()
	escreverSA(t, dest, "especificacao.md", "# vazio\n")
	if code, _, _ := rodarSA(t, nil, "fundacao", "--slug", "agenda", "--dest", dest, "--aprovado-por", "operador"); code != 1 {
		t.Fatalf("aprovar não dispensa a especificação válida: %d", code)
	}
	if _, err := os.Stat(filepath.Join(dest, "especificacao.json")); err == nil {
		t.Fatal("não grava o aprovo de especificação inválida")
	}
}

// O n02 verifica so a estrutura da especificacao: o aprovo do operador so entra no n03.
func TestStudioArchitectEspecificacaoSemAprovoValidaSoAEstrutura(t *testing.T) {
	dest := t.TempDir()
	escreverSA(t, dest, "especificacao.md", especCLI)
	if code, _, errOut := rodarSA(t, nil, "especificacao", "--sem-aprovo", "--dest", dest); code != 0 {
		t.Fatalf("estrutura valida sem aprovo deve passar: code=%d err=%s", code, errOut)
	}
	escreverSA(t, dest, "especificacao.md", "# vazio\n")
	if code, _, errOut := rodarSA(t, nil, "especificacao", "--sem-aprovo", "--dest", dest); code != 1 || !strings.Contains(errOut, "incompleta") {
		t.Fatalf("estrutura incompleta reprova mesmo sem aprovo: code=%d err=%s", code, errOut)
	}
}
