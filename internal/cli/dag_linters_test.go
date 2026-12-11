package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func gravarDagAcervo(t *testing.T, raiz, slug, conteudo string) string {
	t.Helper()
	pasta := filepath.Join(raiz, "processos", slug)
	if err := os.MkdirAll(pasta, 0o755); err != nil {
		t.Fatal(err)
	}
	arq := filepath.Join(pasta, nomeDagAcervo)
	if err := os.WriteFile(arq, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
	return arq
}

func rodarDag(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Run(context.Background(), append([]string{"dag"}, args...), Deps{Stdout: &out, Stderr: &errb})
	return code, out.String(), errb.String()
}

const dagAntigo53 = `{"version":"5.3.0","nodes":[
 {"id":"n01","execution_type":"agentic_cluster","context_budget":{"llm_tokens_budget":3000}},
 {"id":"n02","execution_type":"deterministic","context_budget":{"llm_tokens_budget":500}},
 {"id":"n03","execution_type":"deterministic","context_budget":{"llm_tokens_budget":0}}]}`

const dagNovo54 = `{"version":"5.4.0","nodes":[
 {"id":"n01","execution_type":"agentic_cluster","context_budget":{"llm_tokens_budget":3000},"deterministic_linters":["taxlinter"]},
 {"id":"n02","execution_type":"agentic_cluster","context_budget":{"llm_tokens_budget":3000},"deterministic_linters":["inventado"]}]}`

func TestAuditarLinters(t *testing.T) {
	raiz := t.TempDir()
	antigo := gravarDagAcervo(t, raiz, "a-antigo", dagAntigo53)
	gravarDagAcervo(t, raiz, "b-novo", dagNovo54)
	gravarDagAcervo(t, raiz, "c-legado", `{"version":"1.0.0","nodes":[{"id":"x","execution_type":"agentic_cluster"}]}`)
	antes, _ := os.ReadFile(antigo)

	code, saida, erro := rodarDag("linters", "--auditar", "--raiz", raiz, "--json")
	if code != 0 {
		t.Fatalf("código %d: %s", code, erro)
	}
	var rel relatorioLinters
	if err := json.Unmarshal([]byte(saida), &rel); err != nil {
		t.Fatalf("JSON inválido: %v: %s", err, saida)
	}
	if rel.DAGs != 2 || rel.Agenticos != 4 || len(rel.Lacunas) != 3 {
		t.Fatalf("esperava 2 DAGs, 4 agênticos e 3 lacunas, veio %+v", rel)
	}
	quer := []lacunaLinter{
		{"a-antigo", "n01", "5.3.0", "sem_linter"},
		{"a-antigo", "n02", "5.3.0", "sem_linter"},
		{"b-novo", "n02", "5.4.0", "linter_desconhecido"},
	}
	for i, l := range quer {
		if rel.Lacunas[i] != l {
			t.Errorf("lacuna %d: %+v, esperava %+v", i, rel.Lacunas[i], l)
		}
	}
	depois, _ := os.ReadFile(antigo)
	if !bytes.Equal(antes, depois) {
		t.Error("a auditoria alterou um arquivo")
	}
}

func TestAuditarLintersTexto(t *testing.T) {
	raiz := t.TempDir()
	gravarDagAcervo(t, raiz, "a-antigo", dagAntigo53)
	code, saida, _ := rodarDag("linters", "--auditar", "--raiz", raiz)
	if code != 0 || !strings.Contains(saida, "a-antigo\tn01\t5.3.0\tsem_linter") || !strings.Contains(saida, "2 nós agênticos sem linter em 1 DAGs v5 (2 nós agênticos no total)") {
		t.Errorf("código %d, saída %q", code, saida)
	}
}

func TestDagUsoEErros(t *testing.T) {
	for nome, args := range map[string][]string{"sem subcomando": nil, "subcomando errado": {"x"}, "sem --auditar": {"linters"}, "flag inválida": {"linters", "--nada"}} {
		if code, _, _ := rodarDag(args...); code != 2 {
			t.Errorf("%s: código %d, esperava 2", nome, code)
		}
	}
	raiz := t.TempDir()
	gravarDagAcervo(t, raiz, "quebrado", `{"version":"5.3.0","nodes":"x"}`)
	if code, _, erro := rodarDag("linters", "--auditar", "--raiz", raiz); code == 0 || erro == "" {
		t.Errorf("DAG quebrado devia falhar: código %d, erro %q", code, erro)
	}
}
