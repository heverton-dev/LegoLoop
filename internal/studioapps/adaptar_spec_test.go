package studioapps

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/studioarchitect"
	"github.com/heverton-dev/LegoLoop/internal/studiodiscovery"
)

const specProcessoExemplo = `# SPEC — Processo de Auditoria Fiscal

> **Status:** APPROVED
> **Template:** TEMPLATE_SPEC.md v2.0.0

## 1. Premissas Técnicas Assumidas

- Execução determinística sobre notas fiscais em JSON.

## 2. Fronteiras de Ação & Regras de Governança

- Não alterar documentos originais fora da pasta de saída.

## 3. Visão Geral, Arquitetura & Costuras de Teste

- Processo em duas etapas: coletar notas e emitir parecer.

## 4. Contratos de Dados & Schemas Formais

- Entrada: ` + "`notas_entrada.json`" + ` com lista de notas fiscais.
- Saída: ` + "`out/parecer.json`" + ` com status de conformidade.

## 5. Critérios Binários de Aceite por Nó (BDD)

* [ ] ` + "`AC-E01.1`" + `: **Coleta válida** — Dado um lote válido, quando e01 executa, então grava ` + "`out/coleta.json`" + `.
* [ ] ` + "`AC-E02.1`" + `: **Parecer emitido** — Dado ` + "`out/coleta.json`" + `, quando e02 executa, então grava ` + "`out/parecer.json`" + `.

## 6. Comandos Operacionais & Critério de Conclusão Global

- Validar via ` + "`legoloop validate`" + `.
`

const dagProcessoExemplo = `{
  "id": "legoloop-fiscal",
  "name": "legoloop-fiscal",
  "description": "Auditoria determinística de notas fiscais",
  "version": "1.2.0",
  "nodes": [
    {
      "id": "e01",
      "name": "coletar_notas",
      "type": "script",
      "command": ["legoloop", "fiscal", "coletar"],
      "routing": {"mode": "suggested", "model": "sonnet"},
      "output": {
        "artifact": "out/coleta.json",
        "gate": "file_exists('out/coleta.json')"
      }
    },
    {
      "id": "e02",
      "name": "emitir_parecer",
      "type": "script",
      "depends_on": ["e01"],
      "command": ["legoloop", "fiscal", "parecer"],
      "routing": {"mode": "suggested", "model": "sonnet"},
      "output": {
        "artifact": "out/parecer.json",
        "gate": "file_exists('out/parecer.json')"
      }
    }
  ]
}
`

func escreverEntradasAdaptar(t *testing.T) (specPath, dagPath string) {
	t.Helper()
	raiz := t.TempDir()
	specPath = filepath.Join(raiz, "2026-12-07_SPEC_FISCAL.md")
	dagPath = filepath.Join(raiz, "2026-12-07_DAG_FISCAL.json")
	if err := os.WriteFile(specPath, []byte(specProcessoExemplo), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dagPath, []byte(dagProcessoExemplo), 0o600); err != nil {
		t.Fatal(err)
	}
	return specPath, dagPath
}

func TestAdaptarSpecProcessoGeraPacoteAprovadoPorDiscoveryEArchitect(t *testing.T) {
	specPath, dagPath := escreverEntradasAdaptar(t)
	dest := filepath.Join(t.TempDir(), "n01_studio_discovery")

	res, err := AdaptarSpecProcesso(ConfigAdaptarSpec{
		SpecProcesso: specPath,
		DAGProcesso:  dagPath,
		Categoria:    "Financas",
		DirSaida:     dest,
	})
	if err != nil {
		t.Fatalf("AdaptarSpecProcesso falhou: %v", err)
	}
	if res.App.Slug != "studio-fiscal" {
		t.Fatalf("slug = %q, esperado studio-fiscal", res.App.Slug)
	}
	if !res.Recibo.Aprovado || len(res.Recibo.Violacoes) != 0 {
		t.Fatalf("DISCOVERY_RECEIPT reprovado: %+v", res.Recibo)
	}

	// Conferir que o arquivo gerado existe e satisfaz o contrato do studio-architect.
	specBytes, err := os.ReadFile(res.ArquivoSpec)
	if err != nil {
		t.Fatalf("ler spec gerada: %v", err)
	}
	specTexto := string(specBytes)
	for _, trecho := range []string{"coletar_notas", "emitir_parecer", "AC-E01.1", `"schema": "studio-app/1"`, `"slug": "studio-fiscal"`} {
		if !strings.Contains(specTexto, trecho) {
			t.Errorf("spec gerada sem trecho esperado %q", trecho)
		}
	}

	dirArchitect := t.TempDir()
	if err := os.WriteFile(filepath.Join(dirArchitect, "especificacao.md"), specBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := studioarchitect.ValidarEspecificacao(dirArchitect, false); err != nil {
		t.Fatalf("studioarchitect.ValidarEspecificacao reprovou a spec adaptada: %v", err)
	}

	// Conferir reauditoria independente do lote gerado.
	manifest, err := studiodiscovery.CarregarManifestoOnda(res.ArquivoManifesto)
	if err != nil {
		t.Fatalf("carregar wave_manifest.json: %v", err)
	}
	if _, err := studiodiscovery.AuditarLote(dest, manifest, nil); err != nil {
		t.Fatalf("AuditarLote independente falhou: %v", err)
	}
}

func TestAdaptarSpecProcessoNomeExplicitoEPaletaBloqueada(t *testing.T) {
	specPath, dagPath := escreverEntradasAdaptar(t)
	dest := filepath.Join(t.TempDir(), "saida")
	bloqueadas := []string{"#38BDF8", "#034E7B"}

	res, err := AdaptarSpecProcesso(ConfigAdaptarSpec{
		SpecProcesso:    specPath,
		DAGProcesso:     dagPath,
		NomeApp:         "Studio Auditor",
		Categoria:       "Auditoria",
		DirSaida:        dest,
		PaletaBloqueada: bloqueadas,
	})
	if err != nil {
		t.Fatalf("AdaptarSpecProcesso falhou: %v", err)
	}
	if res.App.Slug != "studio-auditor" {
		t.Fatalf("slug = %q, esperado studio-auditor", res.App.Slug)
	}
	if res.App.CorHex == "#38BDF8" || res.App.BrandTextHex == "#034E7B" {
		t.Fatalf("cor colidiu com paleta bloqueada: %s / %s", res.App.CorHex, res.App.BrandTextHex)
	}
}

func TestAdaptarSpecProcessoEntradasInvalidas(t *testing.T) {
	specPath, dagPath := escreverEntradasAdaptar(t)
	casos := []struct {
		nome string
		cfg  ConfigAdaptarSpec
	}{
		{"sem spec", ConfigAdaptarSpec{DAGProcesso: dagPath, DirSaida: t.TempDir()}},
		{"sem dag", ConfigAdaptarSpec{SpecProcesso: specPath, DirSaida: t.TempDir()}},
		{"sem dir saida", ConfigAdaptarSpec{SpecProcesso: specPath, DAGProcesso: dagPath}},
		{"spec inexistente", ConfigAdaptarSpec{SpecProcesso: filepath.Join(t.TempDir(), "nao.md"), DAGProcesso: dagPath, DirSaida: t.TempDir()}},
		{"dag inexistente", ConfigAdaptarSpec{SpecProcesso: specPath, DAGProcesso: filepath.Join(t.TempDir(), "nao.json"), DirSaida: t.TempDir()}},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			if _, err := AdaptarSpecProcesso(tc.cfg); err == nil {
				t.Fatalf("esperava erro para %s", tc.nome)
			}
		})
	}
}
