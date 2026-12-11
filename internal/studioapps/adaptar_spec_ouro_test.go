package studioapps

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/studiodiscovery"
)

func grafoDeOuro(versao string) *dag.DAG {
	return &dag.DAG{
		Name:    "Processo de ouro",
		Version: versao,
		Nodes: []dag.Node{
			{ID: "n01_entrevista", Name: "Entrevista inicial"},
			{ID: "n02_gerar"},
		},
	}
}

func appDeOuro() studiodiscovery.AppOnda {
	return studiodiscovery.AppOnda{Nome: "App Ouro", Slug: "app-ouro", Cookie: "app_ouro_sessao"}
}

// conferirOuro compara a saida com o arquivo de referencia. GRAVAR_OURO=1 regrava o arquivo.
func conferirOuro(t *testing.T, arquivo, obtido string) {
	t.Helper()
	caminho := filepath.Join("testdata", arquivo)
	if os.Getenv("GRAVAR_OURO") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(caminho, []byte(obtido), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	esperado, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatalf("ler ouro: %v", err)
	}
	if string(esperado) != obtido {
		t.Fatalf("saida difere do ouro %s:\n%s", arquivo, obtido)
	}
}

func TestMontarStudioAppJSONOuro(t *testing.T) {
	obtido, err := montarStudioAppJSON(grafoDeOuro("2.3.1"), appDeOuro(), "Marketing")
	if err != nil {
		t.Fatal(err)
	}
	conferirOuro(t, "studio_app.ouro.json", obtido)
}

func TestMontarStudioAppJSONOuroSemVersaoUsaPadrao(t *testing.T) {
	obtido, err := montarStudioAppJSON(grafoDeOuro("  "), appDeOuro(), "Marketing")
	if err != nil {
		t.Fatal(err)
	}
	conferirOuro(t, "studio_app_sem_versao.ouro.json", obtido)
}
