package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/processo"
	"github.com/heverton-dev/LegoLoop/internal/routedag"
)

var dataPlanoV5 = time.Date(2026, 11, 21, 0, 0, 0, 0, time.UTC)

func etapaDoPlanoV5(id string, deps ...string) processo.Etapa {
	return processo.Etapa{
		ID: id, Titulo: "Etapa " + id, Tipo: "construir", Peca: "aidd-tdd", Depende: deps,
		Produz: processo.Artefato{Caminho: "out/" + id + ".md", Tipo: "markdown"},
		Gate:   "file_exists('out/" + id + ".md')",
	}
}

// processoDoPlanoV5 devolve um processo válido com n etapas em cadeia.
func processoDoPlanoV5(n int) processo.Processo {
	p := processo.Processo{
		Nome: "legoloop-teste", Versao: "1.0.0", Natureza: "software", Objetivo: "Construir com TDD.",
		CriadoEm: time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC),
	}
	var ant []string
	for i := 1; i <= n; i++ {
		id := "E0" + string(rune('0'+i))
		p.Etapas = append(p.Etapas, etapaDoPlanoV5(id, ant...))
		ant = []string{id}
	}
	return p
}

// ambienteFabricarPlanoV5 grava a INTENT aprovada, a SPEC da cadeia e o processo. Devolve raiz, SPEC e processo.
func ambienteFabricarPlanoV5(t *testing.T, p processo.Processo) (raiz, spec, arqProcesso string, cadeia *processo.CadeiaV5) {
	t.Helper()
	cadeia, err := processo.GerarCadeiaV5(p, dataPlanoV5)
	if err != nil {
		t.Fatal(err)
	}
	raiz = t.TempDir()
	spec = filepath.Join(raiz, "docs", "specs", "2026-11-21_SPEC_TESTE.md")
	cabeca := "---\nid: SPEC-TESTE\n---\n\n> **Referência da Intenção:** [docs/intents/2026-11-21_INTENT_TESTE.md](../intents/2026-11-21_INTENT_TESTE.md)  \n\n"
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	arqProcesso = filepath.Join(raiz, "teste.processo.json")
	arquivos := map[string]string{
		spec:        cabeca + cadeia.Spec,
		arqProcesso: string(b),
		filepath.Join(raiz, "docs", "intents", "2026-11-21_INTENT_TESTE.md"): "---\nid: INTENT-TESTE\nstatus: APPROVED\n---\n# INTENT\n",
	}
	for arq, conteudo := range arquivos {
		if err := os.MkdirAll(filepath.Dir(arq), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(arq, []byte(conteudo), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return raiz, spec, arqProcesso, cadeia
}

func argsPlanoV5(raiz, spec, arqProcesso string, extra ...string) []string {
	args := []string{"plano", "--dialeto", "v5", "--raiz", raiz, "--spec", spec, "--processo", arqProcesso, "--data", "2026-11-21"}
	return append(args, extra...)
}

func TestFabricarPlanoV5(t *testing.T) {
	raiz, spec, arqProcesso, cadeia := ambienteFabricarPlanoV5(t, processoDoPlanoV5(3))
	var out, errb bytes.Buffer
	code := cmdFabricar(context.Background(), argsPlanoV5(raiz, spec, arqProcesso, "--json"), Deps{Stdout: &out, Stderr: &errb})
	if code != 0 {
		t.Fatalf("fabricar plano --dialeto v5 falhou: %d %s %s", code, out.String(), errb.String())
	}
	var res fabricarPlanoResult
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("saída não é JSON: %v", err)
	}
	for _, p := range []string{res.PlanMarkdownPath, res.RouteJSONPath, res.DagJSONPath, res.DagV5JSONPath} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("arquivo esperado ausente: %s (%v)", p, err)
		}
	}
	conferirDAGV5Gravado(t, res, cadeia)
	if _, err := os.Stat(filepath.Join(raiz, "docs", "progress", "2026-11-21_plan-teste", "progresso.json")); err != nil {
		t.Fatalf("progresso ausente: %v", err)
	}
}

func conferirDAGV5Gravado(t *testing.T, res fabricarPlanoResult, cadeia *processo.CadeiaV5) {
	t.Helper()
	dagV5, err := os.ReadFile(res.DagV5JSONPath)
	if err != nil {
		t.Fatal(err)
	}
	if r := v5.Validar(dagV5, v5.Opcoes{}); !r.Aprovado {
		t.Fatalf("DAG v5 gravado reprovou: %v", r.Erros)
	}
	if !bytes.Equal(dagV5, cadeia.DAGV5) {
		t.Fatal("o DAG v5 gravado difere de GerarCadeiaV5")
	}
	route, err := os.ReadFile(res.RouteJSONPath)
	if err != nil {
		t.Fatal(err)
	}
	paridade, _, err := routedag.ConverterV5(route)
	if err != nil || !bytes.Equal(paridade, dagV5) {
		t.Fatalf("ConverterV5(ROUTE) difere do DAG v5 gravado (%v)", err)
	}
	if filepath.Dir(res.DagV5JSONPath) != filepath.Dir(res.DagJSONPath) {
		t.Fatalf("o DAG v5 deve ficar ao lado do legado: %s e %s", res.DagV5JSONPath, res.DagJSONPath)
	}
}
