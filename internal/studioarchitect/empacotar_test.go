package studioarchitect

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// projetoEmpacotavel monta os arquivos que o pacote exige e roda o gate com dispensa visual.
func projetoEmpacotavel(t *testing.T) string {
	t.Helper()
	dest := projetoGate(t)
	extras := map[string]string{
		"go.mod":              "module example.com/agenda\n\ngo 1.24\n",
		"cmd/server/main.go":  "package main\n\nfunc main() {}\n",
		".env.example":        "PORT=8080\n",
		"build.bat":           "@echo off\n",
		"build.sh":            "#!/bin/sh\n",
		"COMO_INSTALAR.md":    "# Como instalar\n",
		"porte.json":          "{}\n",
		"especificacao.md":    "# x\n",
		".git/config":         "x",
		"node_modules/a/b.js": "x",
	}
	for rel, conteudo := range extras {
		escreverArq(t, dest, rel, conteudo)
	}
	gateAprovado(t, dest)
	return dest
}

func gateAprovado(t *testing.T, dest string) {
	t.Helper()
	_, err := RodarGate(context.Background(), Config{Slug: "agenda", Dest: dest}, OpcoesGate{SemVisual: "teste"}, depsGate(t, 200))
	if err != nil {
		t.Fatalf("gate deveria aprovar: %v", err)
	}
}

func nomesDoZip(t *testing.T, caminho string) map[string]bool {
	t.Helper()
	r, err := zip.OpenReader(caminho)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	nomes := map[string]bool{}
	for _, f := range r.File {
		nomes[f.Name] = true
	}
	return nomes
}

func TestEmpacotarCriaZipSemWrapperESemArtefatosDoProcesso(t *testing.T) {
	dest := projetoEmpacotavel(t)
	nome, err := Empacotar(Config{Slug: "agenda", Dest: dest})
	if err != nil {
		t.Fatal(err)
	}
	if nome != "studio-agenda.zip" {
		t.Fatalf("nome inesperado: %s", nome)
	}
	nomes := nomesDoZip(t, filepath.Join(dest, nome))
	for _, quer := range []string{"Dockerfile", "docker-stack.yml", "studio-app.json", "AGENTS.md", "arch_test.go", "go.mod", "cmd/server/main.go", "web/index.html", "web/tokens/tokens.css", "internal/platform/.gitkeep", ".env.example", "build.bat", "build.sh", "COMO_INSTALAR.md"} {
		if !nomes[quer] {
			t.Fatalf("o zip deve conter %s", quer)
		}
	}
	for _, nao := range []string{"gate.json", "fundacao.json", "especificacao.json", "especificacao.md", "porte.json", "studio-agenda.zip"} {
		if nomes[nao] {
			t.Fatalf("o zip não deve conter %s", nao)
		}
	}
	for n := range nomes {
		if strings.HasPrefix(n, "studio-agenda/") || strings.HasPrefix(n, "/") || strings.Contains(n, "\\") || strings.HasPrefix(n, ".git/") || strings.HasPrefix(n, "node_modules/") {
			t.Fatalf("entrada inválida no zip: %s", n)
		}
	}
}

func TestEmpacotarRegistraOPacoteNoGateJSON(t *testing.T) {
	dest := projetoEmpacotavel(t)
	if _, err := Empacotar(Config{Slug: "agenda", Dest: dest}); err != nil {
		t.Fatal(err)
	}
	var g ResultadoGate
	if err := json.Unmarshal([]byte(lerArq(t, dest, "gate.json")), &g); err != nil {
		t.Fatal(err)
	}
	if g.Pacote != "studio-agenda.zip" || g.Status != statusAprovado {
		t.Fatalf("gate.json inesperado: %+v", g)
	}
}

func TestEmpacotarEDeterministico(t *testing.T) {
	dest := projetoEmpacotavel(t)
	if _, err := Empacotar(Config{Slug: "agenda", Dest: dest}); err != nil {
		t.Fatal(err)
	}
	primeiro := lerArq(t, dest, "studio-agenda.zip")
	if _, err := Empacotar(Config{Slug: "agenda", Dest: dest}); err != nil {
		t.Fatal(err)
	}
	if lerArq(t, dest, "studio-agenda.zip") != primeiro {
		t.Fatal("o mesmo conteúdo deve gerar o mesmo zip")
	}
}

func TestEmpacotarRecusaSlugInvalido(t *testing.T) {
	_, err := Empacotar(Config{Slug: "Agenda", Dest: t.TempDir()})
	if !errors.Is(err, ErrSlugInvalido) {
		t.Fatalf("esperava ErrSlugInvalido, obteve %v", err)
	}
}

func TestEmpacotarSemGateJSON(t *testing.T) {
	dest := t.TempDir()
	_, err := Empacotar(Config{Slug: "agenda", Dest: dest})
	if !errors.Is(err, ErrGateReprovado) || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("esperava ErrGateReprovado com os.ErrNotExist, obteve %v", err)
	}
}

func semZip(t *testing.T, dest string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dest, "studio-agenda.zip")); !os.IsNotExist(err) {
		t.Fatalf("o zip não deve existir, obteve %v", err)
	}
}

func TestEmpacotarRecusaGateReprovado(t *testing.T) {
	dest := projetoGate(t)
	_, _ = RodarGate(context.Background(), Config{Slug: "agenda", Dest: dest}, OpcoesGate{}, depsGate(t, 200))
	_, err := Empacotar(Config{Slug: "agenda", Dest: dest})
	if !errors.Is(err, ErrGateReprovado) {
		t.Fatalf("esperava ErrGateReprovado, obteve %v", err)
	}
	semZip(t, dest)
}

func reescreverGate(t *testing.T, dest string, mudar func(*ResultadoGate)) {
	t.Helper()
	var g ResultadoGate
	if err := json.Unmarshal([]byte(lerArq(t, dest, "gate.json")), &g); err != nil {
		t.Fatal(err)
	}
	mudar(&g)
	if err := gravarJSON(dest, "gate.json", g); err != nil {
		t.Fatal(err)
	}
}

func TestEmpacotarRecusaGateAdulterado(t *testing.T) {
	casos := map[string]func(*ResultadoGate){
		"dispensa sem motivo": func(g *ResultadoGate) {
			for i := range g.Checks {
				if g.Checks[i].Status == statusDispensado {
					g.Checks[i].Detalhe = ""
				}
			}
		},
		"check reprovado":       func(g *ResultadoGate) { g.Checks[0].Status = statusReprovado },
		"status reprovado":      func(g *ResultadoGate) { g.Status = statusReprovado },
		"sem checks":            func(g *ResultadoGate) { g.Checks = nil },
		"outro slug":            func(g *ResultadoGate) { g.Slug = "outro" },
		"data fora de RFC 3339": func(g *ResultadoGate) { g.Timestamp = "ontem" },
	}
	for nome, mudar := range casos {
		dest := projetoEmpacotavel(t)
		reescreverGate(t, dest, mudar)
		if _, err := Empacotar(Config{Slug: "agenda", Dest: dest}); !errors.Is(err, ErrGateReprovado) {
			t.Fatalf("%s: esperava ErrGateReprovado, obteve %v", nome, err)
		}
		semZip(t, dest)
	}
}

func TestEmpacotarRecusaGateComJSONInvalido(t *testing.T) {
	dest := projetoEmpacotavel(t)
	escreverArq(t, dest, "gate.json", "não é json")
	if _, err := Empacotar(Config{Slug: "agenda", Dest: dest}); !errors.Is(err, ErrGateReprovado) {
		t.Fatalf("esperava ErrGateReprovado, obteve %v", err)
	}
}

func TestEmpacotarExigeOsArquivosObrigatorios(t *testing.T) {
	for _, rel := range []string{"Dockerfile", "docker-stack.yml", "go.mod", "studio-app.json", ".env.example", "AGENTS.md", "build.bat", "build.sh", "COMO_INSTALAR.md"} {
		dest := projetoEmpacotavel(t)
		if err := os.Remove(filepath.Join(dest, rel)); err != nil {
			t.Fatal(err)
		}
		_, err := Empacotar(Config{Slug: "agenda", Dest: dest})
		if !errors.Is(err, ErrPacoteIncompleto) || !strings.Contains(err.Error(), rel) {
			t.Fatalf("%s: esperava ErrPacoteIncompleto citando o arquivo, obteve %v", rel, err)
		}
		semZip(t, dest)
	}
}

func TestEmpacotarExigeAPastaWeb(t *testing.T) {
	dest := projetoEmpacotavel(t)
	if err := os.RemoveAll(filepath.Join(dest, "web")); err != nil {
		t.Fatal(err)
	}
	_, err := Empacotar(Config{Slug: "agenda", Dest: dest})
	if !errors.Is(err, ErrPacoteIncompleto) || !strings.Contains(err.Error(), "web/") {
		t.Fatalf("esperava ErrPacoteIncompleto citando web/, obteve %v", err)
	}
}

func TestEmpacotarRecusaArquivoProibidoApareceuDepoisDoGate(t *testing.T) {
	dest := projetoEmpacotavel(t)
	escreverArq(t, dest, ".env", "SEGREDO=1")
	_, err := Empacotar(Config{Slug: "agenda", Dest: dest})
	if !errors.Is(err, ErrArquivoProibido) || !strings.Contains(err.Error(), ".env") {
		t.Fatalf("esperava ErrArquivoProibido citando .env, obteve %v", err)
	}
	semZip(t, dest)
}

func TestEmpacotarRecusaGateDesatualizado(t *testing.T) {
	dest := projetoEmpacotavel(t)
	futuro := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(dest, "Dockerfile"), futuro, futuro); err != nil {
		t.Fatal(err)
	}
	_, err := Empacotar(Config{Slug: "agenda", Dest: dest})
	if !errors.Is(err, ErrGateDesatualizado) || !strings.Contains(err.Error(), "Dockerfile") {
		t.Fatalf("esperava ErrGateDesatualizado citando Dockerfile, obteve %v", err)
	}
	semZip(t, dest)
}

func TestEmpacotarIgnoraArquivoDoProcessoMesmoAlterado(t *testing.T) {
	dest := projetoEmpacotavel(t)
	futuro := time.Now().Add(time.Hour)
	for _, rel := range []string{"fatias.json", "porte.json", "especificacao.md"} {
		escreverArq(t, dest, rel, "{}")
		if err := os.Chtimes(filepath.Join(dest, rel), futuro, futuro); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Empacotar(Config{Slug: "agenda", Dest: dest}); err != nil {
		t.Fatalf("artefato do processo não conta para o gate desatualizado: %v", err)
	}
}

func TestEscreverZipFalhaComArquivoAusente(t *testing.T) {
	var buf bytes.Buffer
	if err := escreverZip(&buf, t.TempDir(), []string{"nao-existe.txt"}, time.Now()); err == nil {
		t.Fatal("arquivo ausente deve falhar")
	}
}

func TestListarPacoteFalhaComDestInexistente(t *testing.T) {
	if _, err := listarPacote(filepath.Join(t.TempDir(), "nao-existe"), "studio-agenda.zip"); err == nil {
		t.Fatal("dest inexistente deve falhar")
	}
}
