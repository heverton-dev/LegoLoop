package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/studioapps"
)

func criarRepositorioProcessoCLI(t *testing.T) (string, string) {
	t.Helper()
	raiz := t.TempDir()
	dirProc := filepath.Join(raiz, "processos", "legoloop-fiscal")
	if err := os.MkdirAll(dirProc, 0o755); err != nil {
		t.Fatal(err)
	}
	spec := "# SPEC — Processo Fiscal\n\n## 1. Objetivo\nAuditar notas fiscais localmente com relatórios exportáveis.\n"
	dagJSON := `{
  "id": "legoloop-fiscal",
  "name": "legoloop-fiscal",
  "version": "1.0.0",
  "description": "Auditoria fiscal automatizada.",
  "nodes": [
    {"id": "e01_coleta", "name": "Coletar notas", "type": "script", "command": ["echo", "ok"], "routing": {"mode": "suggested", "model": "sonnet"}, "output": {"artifact": "out/coleta.json", "gate": "exit_code == 0"}, "depends_on": []},
    {"id": "e02_relatorio", "name": "Gerar resumo", "type": "script", "command": ["echo", "ok"], "routing": {"mode": "suggested", "model": "sonnet"}, "output": {"artifact": "out/resumo.json", "gate": "exit_code == 0"}, "depends_on": ["e01_coleta"]}
  ]
}`
	if err := os.WriteFile(filepath.Join(dirProc, "SPEC.md"), []byte(spec), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dirProc, caminhos.ArquivoDAG), []byte(dagJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	mestre := filepath.Join(raiz, "spec_v8.md")
	if err := os.WriteFile(mestre, []byte("# v8\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return raiz, mestre
}

func TestCLIStudioAppsIniciarEPrepararOndaViaProcesso(t *testing.T) {
	raiz, mestre := criarRepositorioProcessoCLI(t)
	t.Chdir(raiz)

	var out, errBuf bytes.Buffer
	d := Deps{Home: t.TempDir(), Stdout: &out, Stderr: &errBuf}

	// 1. Sem --processo com --origem processo devolve pendente "processo" com exit 3.
	code := cmdStudioApps(context.Background(), []string{
		"iniciar", "--json", "--origem", "processo", "--onda", "onda-proc", "--mestre", mestre, "--raiz", raiz,
	}, d)
	if code != 3 {
		t.Fatalf("esperava exit 3 pendente processo, obteve %d stderr=%s", code, errBuf.String())
	}
	var pend studioapps.Resultado
	if err := json.Unmarshal(out.Bytes(), &pend); err != nil || pend.Pendente == nil || pend.Pendente.ID != "processo" {
		t.Fatalf("pendente inesperado: %+v err=%v", pend, err)
	}

	// 2. Com --processo e --modo harness grava MODO.json com spec_origem e dag_origem.
	out.Reset()
	errBuf.Reset()
	code = cmdStudioApps(context.Background(), []string{
		"iniciar", "--origem", "processo", "--processo", "legoloop-fiscal", "--modo", "harness", "--onda", "onda-proc", "--mestre", mestre, "--raiz", raiz,
	}, d)
	if code != 0 {
		t.Fatalf("iniciar processo falhou: %d stderr=%s", code, errBuf.String())
	}

	// 3. preparar-onda despacha o adaptador e gera DISCOVERY_RECEIPT.json aprovado.
	out.Reset()
	errBuf.Reset()
	code = cmdStudioApps(context.Background(), []string{
		"preparar-onda", "--onda", "onda-proc", "--categoria", "Financas", "--json",
	}, d)
	if code != 0 {
		t.Fatalf("preparar-onda falhou: %d stderr=%s", code, errBuf.String())
	}
	var res studioapps.ResultadoPrepararOnda
	if err := json.Unmarshal(out.Bytes(), &res); err != nil || res.UsarDiscovery || res.Adaptacao == nil || !res.Adaptacao.Recibo.Aprovado {
		t.Fatalf("resultado preparar-onda inesperado: %+v err=%v", res, err)
	}
	if res.Adaptacao.Porte != "medio" || res.Adaptacao.Tier != 2 {
		t.Fatalf("porte/tier inesperados: %s/%d", res.Adaptacao.Porte, res.Adaptacao.Tier)
	}
}

func TestCLIStudioAppsPrepararOndaDespachaDiscovery(t *testing.T) {
	raiz, mestre := criarRepositorioProcessoCLI(t)
	t.Chdir(raiz)

	var out, errBuf bytes.Buffer
	d := Deps{Home: t.TempDir(), Stdout: &out, Stderr: &errBuf}
	code := cmdStudioApps(context.Background(), []string{
		"iniciar", "--origem", "descoberta", "--modo", "harness", "--onda", "onda-disc", "--mestre", mestre,
	}, d)
	if code != 0 {
		t.Fatalf("iniciar descoberta falhou: %d stderr=%s", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	code = cmdStudioApps(context.Background(), []string{
		"preparar-onda", "--onda", "onda-disc", "--categoria", "Financas", "--vertical", "Contabil", "--ancora", "Studio Fiscal", "--alvo", "local", "--json",
	}, d)
	if code != 0 || !strings.Contains(out.String(), `"local"`) {
		t.Fatalf("preparar-onda descoberta falhou: %d out=%s stderr=%s", code, out.String(), errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(raiz, "projetos", "studio-apps", "onda-disc", "n01_studio_discovery")); err != nil {
		t.Fatalf("pasta n01_studio_discovery ausente no caminho descoberta: %v", err)
	}
}

func TestCLIStudioAppsAdaptarSpecPorSlug(t *testing.T) {
	raiz, _ := criarRepositorioProcessoCLI(t)
	dest := filepath.Join(t.TempDir(), "n01")
	var out, errBuf bytes.Buffer
	d := Deps{Home: t.TempDir(), Stdout: &out, Stderr: &errBuf}

	code := cmdStudioApps(context.Background(), []string{
		"adaptar-spec", "--processo", "legoloop-fiscal", "--raiz", raiz, "--dest", dest,
	}, d)
	if code != 0 || !strings.Contains(out.String(), "porte=medio") {
		t.Fatalf("adaptar-spec por slug falhou: code=%d out=%s err=%s", code, out.String(), errBuf.String())
	}
}
