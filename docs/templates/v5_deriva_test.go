package templates_test

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/docs/templates"
	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/processo"
)

// etapaExemplo monta uma etapa do Processo de exemplo dos templates v5.
func etapaExemplo(id, execucao string, deps ...string) processo.Etapa {
	return processo.Etapa{
		ID: id, Titulo: "Etapa " + id, Tipo: "construir", Peca: "aidd-tdd", Depende: deps, Execucao: execucao,
		Produz: processo.Artefato{Caminho: "out/" + id + ".md", Tipo: "markdown"},
		Gate:   "file_exists('out/" + id + ".md')",
	}
}

// processoExemplo tem 4 etapas: agêntica, determinística, humana e agêntica.
func processoExemplo() processo.Processo {
	return processo.Processo{
		Nome: "legoloop-exemplo", Versao: "1.0.0", Natureza: "software", Objetivo: "Exemplo de processo com quatro etapas.",
		CriadoEm: time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC),
		Etapas: []processo.Etapa{
			etapaExemplo("E01", ""),
			etapaExemplo("E02", processo.ExecDeterministico, "E01"),
			etapaExemplo("E03", processo.ExecHumano, "E02"),
			etapaExemplo("E04", "", "E03"),
		},
	}
}

// conferirOuGravar compara o arquivo com os bytes gerados. GRAVAR_BASELINE=1 regrava o arquivo.
func conferirOuGravar(t *testing.T, nome string, gerado []byte) {
	t.Helper()
	if os.Getenv("GRAVAR_BASELINE") == "1" {
		if err := os.WriteFile(nome, gerado, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	atual, err := os.ReadFile(nome)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(atual, gerado) {
		t.Errorf("%s difere do gerador; regrave com GRAVAR_BASELINE=1", nome)
	}
}

// TestTemplateDAGV5 prova que TEMPLATE_DAG_V5.json nasce do gerador e passa no validador v5.
func TestTemplateDAGV5(t *testing.T) {
	gerado, err := processo.GerarDAGV5(processoExemplo())
	if err != nil {
		t.Fatal(err)
	}
	conferirOuGravar(t, "TEMPLATE_DAG_V5.json", gerado)
	embutido := templates.DAGV5()
	if !bytes.Equal(embutido, gerado) {
		t.Fatal("o template embutido difere do gerador")
	}
	if r := v5.Validar(embutido, v5.Opcoes{}); !r.Aprovado {
		t.Fatalf("o template reprovou em v5.Validar: %v", r.Erros)
	}
	exigirFormaV5(t, embutido)
}

// exigirFormaV5 confere HITL com hash fixado, legacy_id em todo nó e o gatilho do documento.
func exigirFormaV5(t *testing.T, dados []byte) {
	t.Helper()
	d, err := v5.Decodificar(dados)
	if err != nil {
		t.Fatal(err)
	}
	humanos := 0
	for _, n := range d.Nodes {
		if n.LegacyID == "" {
			t.Errorf("o nó %s não tem legacy_id", n.ID)
		}
		if n.ExecutionType == processo.ExecHumano {
			humanos++
			if !n.HashPinned {
				t.Errorf("o nó humano %s não tem hash_pinned", n.ID)
			}
		}
	}
	if humanos != 1 {
		t.Errorf("o template tem %d nós humanos, esperado 1", humanos)
	}
	if !bytes.Contains(dados, []byte(`"trigger"`)) {
		t.Error("o template não tem trigger")
	}
}
