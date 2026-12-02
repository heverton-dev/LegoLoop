package studioarchitect

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	if _, err := Fundar(Config{Slug: "agenda", Dest: dest}); err != nil {
		t.Fatal(err)
	}
	for _, a := range alvosFundacao() {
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
	if got.Slug != "agenda" || len(got.Arquivos) != 6 || len(want.Arquivos) != 6 {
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
