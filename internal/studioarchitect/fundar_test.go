package studioarchitect

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const aprovoOK = `{"aprovado": true, "data": "2026-12-02T10:00:00Z"}`

func destAprovado(t *testing.T) string {
	t.Helper()
	dest := t.TempDir()
	if err := os.WriteFile(filepath.Join(dest, "especificacao.json"), []byte(aprovoOK), 0o644); err != nil {
		t.Fatal(err)
	}
	return dest
}

func lerArq(t *testing.T, dest, rel string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestFundarCriaOsArquivosParametrizados(t *testing.T) {
	dest := destAprovado(t)
	if _, err := Fundar(Config{Slug: "agenda", Porte: PorteMedio, Dest: dest}); err != nil {
		t.Fatal(err)
	}
	for _, a := range alvosFundacao(true) {
		raw := lerArq(t, dest, a.destino)
		if strings.Contains(strings.ToLower(raw), "exemplo") {
			t.Fatalf("%s ainda contém o marcador exemplo", a.destino)
		}
	}
	stack := lerArq(t, dest, "docker-stack.yml")
	for _, quer := range []string{"studio-agenda", "studio_agenda_data", "Host(`agenda.vpsconexao.org`)", "network_conexao"} {
		if !strings.Contains(stack, quer) {
			t.Fatalf("docker-stack.yml sem %q", quer)
		}
	}
	var m struct {
		Slug     string `json:"slug"`
		Name     string `json:"name"`
		Codemode struct {
			Namespace string `json:"namespace"`
		} `json:"codemode"`
	}
	if err := json.Unmarshal([]byte(lerArq(t, dest, "studio-app.json")), &m); err != nil {
		t.Fatal(err)
	}
	if m.Slug != "studio-agenda" || m.Name != "Studio Agenda" || m.Codemode.Namespace != "studioAgenda" {
		t.Fatalf("studio-app.json divergente: %+v", m)
	}
}

func TestFundarGravaFundacaoJSONComHashes(t *testing.T) {
	dest := destAprovado(t)
	want, err := Fundar(Config{Slug: "agenda", Dest: dest})
	if err != nil {
		t.Fatal(err)
	}
	var got Fundacao
	if err := json.Unmarshal([]byte(lerArq(t, dest, "fundacao.json")), &got); err != nil {
		t.Fatal(err)
	}
	if got.Slug != "agenda" || len(got.Arquivos) != 7 || len(want.Arquivos) != 7 {
		t.Fatalf("fundacao.json divergente: %+v", got)
	}
	for _, a := range got.Arquivos {
		soma := sha256.Sum256([]byte(lerArq(t, dest, a.Caminho)))
		if a.SHA256 != hex.EncodeToString(soma[:]) {
			t.Fatalf("hash divergente em %s", a.Caminho)
		}
	}
	if _, err := os.Stat(filepath.Join(dest, "internal", "platform")); err != nil {
		t.Fatalf("internal/platform deve existir: %v", err)
	}
}

func TestFundarAplicaODominioBase(t *testing.T) {
	dest := destAprovado(t)
	if _, err := Fundar(Config{Slug: "agenda", Dest: dest, Dominio: "hevertonperes.org"}); err != nil {
		t.Fatal(err)
	}
	stack := lerArq(t, dest, "docker-stack.yml")
	if !strings.Contains(stack, "Host(`agenda.hevertonperes.org`)") || strings.Contains(stack, "vpsconexao") {
		t.Fatalf("domínio não aplicado:\n%s", stack)
	}
}

func TestFundarRecusaDominioInvalido(t *testing.T) {
	for _, d := range []string{"semponto", "-x.org", "x.org-", "a..b.org", "X.ORG", "a b.org", ".org", "x`.org"} {
		_, err := Fundar(Config{Slug: "agenda", Dest: destAprovado(t), Dominio: d})
		if !errors.Is(err, ErrDominioInvalido) {
			t.Fatalf("domínio %q: esperava ErrDominioInvalido, obteve %v", d, err)
		}
	}
}

func TestFundarRecusaSlugInvalido(t *testing.T) {
	_, err := Fundar(Config{Slug: "Minha-Agenda", Dest: destAprovado(t)})
	if !errors.Is(err, ErrSlugInvalido) {
		t.Fatalf("esperava ErrSlugInvalido, obteve %v", err)
	}
}

func TestFundarExigeAprovacaoEnaoCriaNada(t *testing.T) {
	dest := t.TempDir()
	_, err := Fundar(Config{Slug: "agenda", Dest: dest})
	if !errors.Is(err, ErrEspecSemAprovo) {
		t.Fatalf("esperava ErrEspecSemAprovo, obteve %v", err)
	}
	nomes, _ := os.ReadDir(dest)
	if len(nomes) != 0 {
		t.Fatalf("nada deve ser criado, obteve %v", nomes)
	}
}

func TestFundarNaoSobrescreveEnaoAlteraNada(t *testing.T) {
	dest := destAprovado(t)
	if err := os.WriteFile(filepath.Join(dest, "AGENTS.md"), []byte("meu"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Fundar(Config{Slug: "agenda", Dest: dest})
	if !errors.Is(err, ErrDestExistente) || !strings.Contains(err.Error(), "AGENTS.md") {
		t.Fatalf("esperava ErrDestExistente citando AGENTS.md, obteve %v", err)
	}
	if lerArq(t, dest, "AGENTS.md") != "meu" {
		t.Fatal("AGENTS.md foi alterado")
	}
	nomes, _ := os.ReadDir(dest)
	if len(nomes) != 2 {
		t.Fatalf("esperava só AGENTS.md e especificacao.json, obteve %v", nomes)
	}
}

func TestFundarForceSobrescreve(t *testing.T) {
	dest := destAprovado(t)
	if err := os.WriteFile(filepath.Join(dest, "AGENTS.md"), []byte("meu"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Fundar(Config{Slug: "agenda", Dest: dest, Force: true}); err != nil {
		t.Fatal(err)
	}
	if lerArq(t, dest, "AGENTS.md") == "meu" {
		t.Fatal("Force deve sobrescrever")
	}
}

func escritorQueFalhaNoN(n int) escritor {
	chamadas := 0
	return func(dest, nome string, raw []byte) error {
		chamadas++
		if chamadas == n {
			return errors.New("falha simulada")
		}
		return gravarBytes(dest, nome, raw)
	}
}

func TestFundarFalhaNoMeioDesfazOsCriados(t *testing.T) {
	dest := destAprovado(t)
	_, err := fundarCom(Config{Slug: "agenda", Dest: dest}, escritorQueFalhaNoN(3))
	if err == nil {
		t.Fatal("esperava falha")
	}
	for _, rel := range []string{"AGENTS.md", "arch_test.go", "docker-stack.yml", "fundacao.json"} {
		if _, e := os.Stat(filepath.Join(dest, rel)); !os.IsNotExist(e) {
			t.Fatalf("%s deve ser desfeito, obteve %v", rel, e)
		}
	}
}

func TestFundarFalhaNoMeioComForceNaoApagaNada(t *testing.T) {
	dest := destAprovado(t)
	if err := os.WriteFile(filepath.Join(dest, "AGENTS.md"), []byte("meu"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := fundarCom(Config{Slug: "agenda", Dest: dest, Force: true}, escritorQueFalhaNoN(3)); err == nil {
		t.Fatal("esperava falha")
	}
	if _, err := os.Stat(filepath.Join(dest, "AGENTS.md")); err != nil {
		t.Fatalf("com Force nada é desfeito: %v", err)
	}
}

func TestFundarFalhaAoGravarFundacaoDesfazOsCriados(t *testing.T) {
	dest := destAprovado(t)
	if err := os.Mkdir(filepath.Join(dest, "fundacao.json.tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Fundar(Config{Slug: "agenda", Dest: dest}); err == nil {
		t.Fatal("esperava falha")
	}
	if _, e := os.Stat(filepath.Join(dest, "AGENTS.md")); !os.IsNotExist(e) {
		t.Fatalf("AGENTS.md deve ser desfeito, obteve %v", e)
	}
}

func TestGravarBytesRecusaDestQueEArquivo(t *testing.T) {
	arq := filepath.Join(t.TempDir(), "arquivo")
	if err := os.WriteFile(arq, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := gravarBytes(arq, "x.txt", []byte("x")); !errors.Is(err, ErrDestInvalido) {
		t.Fatalf("esperava ErrDestInvalido, obteve %v", err)
	}
}

func TestGravarBytesFalhaAoCriarPasta(t *testing.T) {
	dest := t.TempDir()
	if err := os.WriteFile(filepath.Join(dest, "web"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := gravarBytes(dest, "web/tokens/tokens.css", []byte("x")); err == nil {
		t.Fatal("pasta bloqueada por arquivo deve falhar")
	}
}

func caminhosFundados(f Fundacao) map[string]string {
	m := map[string]string{}
	for _, a := range f.Arquivos {
		m[a.Caminho] = a.SHA256
	}
	return m
}

func TestFundarCriaGateTestEMapaPorTier(t *testing.T) {
	casos := []struct {
		nome    string
		cfg     Config
		comMapa bool
	}{
		{"micro", Config{Slug: "agenda", Porte: PorteMicro}, false},
		{"sem porte", Config{Slug: "agenda"}, false},
		{"medio", Config{Slug: "agenda", Porte: PorteMedio}, true},
		{"maior porte", Config{Slug: "agenda", Porte: PorteMacro}, true},
		{"micro legado", Config{Slug: "agenda", Porte: PorteMicro, Legado: true}, true},
	}
	for _, c := range casos {
		c.cfg.Dest = destAprovado(t)
		f, err := Fundar(c.cfg)
		if err != nil {
			t.Fatalf("%s: %v", c.nome, err)
		}
		hashes := caminhosFundados(f)
		if hashes["gate_test.go"] == "" {
			t.Fatalf("%s: gate_test.go deve entrar em fundacao.json com hash", c.nome)
		}
		gate := lerArq(t, c.cfg.Dest, "gate_test.go")
		if !strings.HasPrefix(gate, "//go:build gate") || !strings.Contains(gate, "go test -tags=gate") {
			t.Fatalf("%s: gate_test.go sem a tag gate", c.nome)
		}
		_, temMapa := hashes["MAPA_MODULOS.md"]
		if temMapa != c.comMapa {
			t.Fatalf("%s: MAPA_MODULOS.md esperado=%v, obteve %v", c.nome, c.comMapa, temMapa)
		}
		if c.comMapa {
			mapa := lerArq(t, c.cfg.Dest, "MAPA_MODULOS.md")
			soma := sha256.Sum256([]byte(mapa))
			if !strings.Contains(mapa, "Studio Agenda") || hashes["MAPA_MODULOS.md"] != hex.EncodeToString(soma[:]) {
				t.Fatalf("%s: MAPA_MODULOS.md sem slug ou com hash divergente", c.nome)
			}
		} else if existe(c.cfg.Dest, "MAPA_MODULOS.md") {
			t.Fatalf("%s: MAPA_MODULOS.md não deve existir", c.nome)
		}
	}
}

func TestFundarLePorteDoPorteJSON(t *testing.T) {
	dest := destAprovado(t)
	if _, err := Classificar(Config{Slug: "agenda", Porte: PorteMedio, Dest: dest}); err != nil {
		t.Fatal(err)
	}
	if _, err := Fundar(Config{Slug: "agenda", Dest: dest}); err != nil {
		t.Fatal(err)
	}
	if !existe(dest, "MAPA_MODULOS.md") {
		t.Fatal("o porte medio de porte.json deve gerar MAPA_MODULOS.md")
	}
}

func TestFundarRecusaPorteInvalido(t *testing.T) {
	_, err := Fundar(Config{Slug: "agenda", Porte: Porte("gigante"), Dest: destAprovado(t)})
	if !errors.Is(err, ErrPorteInvalido) {
		t.Fatalf("esperava ErrPorteInvalido, obteve %v", err)
	}
}

func TestFundarRecusaMapaExistenteSoQuandoDeveCriar(t *testing.T) {
	dest := destAprovado(t)
	escreverArq(t, dest, "MAPA_MODULOS.md", "meu mapa\n")
	if _, err := Fundar(Config{Slug: "agenda", Porte: PorteMicro, Dest: dest}); err != nil {
		t.Fatalf("micro não cria o mapa e não deve recusar: %v", err)
	}
	dest = destAprovado(t)
	escreverArq(t, dest, "MAPA_MODULOS.md", "meu mapa\n")
	if _, err := Fundar(Config{Slug: "agenda", Porte: PorteMedio, Dest: dest}); !errors.Is(err, ErrDestExistente) {
		t.Fatalf("medio deve recusar mapa existente: %v", err)
	}
}

// rodarGateGerado roda go test -tags=gate no projeto fundado, com timeout e sem shell.
func rodarGateGerado(t *testing.T, dest string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-tags=gate", "-count=1", "-run", "TestGate", "./...")
	cmd.Dir = dest
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func projetoParaGateGerado(t *testing.T) string {
	t.Helper()
	dest := destAprovado(t)
	if _, err := Fundar(Config{Slug: "agenda", Porte: PorteMedio, Dest: dest}); err != nil {
		t.Fatal(err)
	}
	escreverArq(t, dest, "go.mod", "module example.com/agenda\n\ngo 1.24\n")
	escreverArq(t, dest, "web/index.html", "<p>ok</p>\n")
	escreverArq(t, dest, "internal/app/rotas.go", "package app\n\nimport \"net/http\"\n\n// Rotas registra a operação createItem do manifesto.\nfunc Rotas(mux *http.ServeMux, h http.HandlerFunc) {\n\tmux.HandleFunc(\"POST /api/v1/items\", h)\n}\n")
	return dest
}

func TestGateTestGeradoAprovaAFundacaoLimpa(t *testing.T) {
	pularEmShort(t)
	dest := projetoParaGateGerado(t)
	if out, err := rodarGateGerado(t, dest); err != nil {
		t.Fatalf("gate_test.go gerado deveria aprovar: %v\n%s", err, out)
	}
}

func TestGateTestGeradoReprovaCadaViolacao(t *testing.T) {
	pularEmShort(t)
	casos := []struct{ nome, rel, conteudo, quer string }{
		{"modal", "web/app.js", "alert(1)\n", "alert"},
		{"hex", "web/app.css", "a { color: #ff0000 }\n", "hex"},
		{"borda", "web/app.css", "a { border-left: 3px solid var(--kf-status-ok) }\n", "border-left"},
		{"segredo", ".env", "X=1\n", ".env"},
		{"rota", "internal/app/extra.go", "package app\n\nimport \"net/http\"\n\nfunc Extra(m *http.ServeMux, h http.HandlerFunc) { m.HandleFunc(\"GET /api/v1/extra\", h) }\n", "/api/v1/extra"},
		{"guarda adulterada", "arch_test.go", "package main\n", "sha256"},
	}
	for _, c := range casos {
		dest := projetoParaGateGerado(t)
		escreverArq(t, dest, c.rel, c.conteudo)
		out, err := rodarGateGerado(t, dest)
		if err == nil || !strings.Contains(strings.ToLower(out), strings.ToLower(c.quer)) {
			t.Fatalf("%s: gate gerado deveria reprovar citando %q: %v\n%s", c.nome, c.quer, err, out)
		}
	}
}
