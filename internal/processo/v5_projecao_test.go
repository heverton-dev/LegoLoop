package processo_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/processo"
)

func TestVerificarV5(t *testing.T) {
	p := quatro()
	pr, err := processo.ProjetarV5(p, agora)
	if err != nil {
		t.Fatalf("ProjetarV5: %v", err)
	}
	if !strings.HasSuffix(pr.DAGV5Nome, ".v5.json") || strings.TrimSuffix(pr.DAGV5Nome, ".v5.json") != strings.TrimSuffix(pr.DAGNome, ".json") {
		t.Errorf("nome do DAG v5: %q (legado %q)", pr.DAGV5Nome, pr.DAGNome)
	}
	exigeAprovado(t, "ProjetarV5", pr.DAGV5)
	if err := pr.VerificarV5(p); err != nil {
		t.Fatalf("resultado íntegro reprovou: %v", err)
	}

	troca := *pr
	troca.DAGV5 = []byte(strings.Replace(string(pr.DAGV5), `"legacy_id": "e02"`, `"legacy_id": "e99"`, 1))
	if err := troca.VerificarV5(p); !errors.Is(err, processo.ErrIncoerente) {
		t.Errorf("legacy_id trocado devia dar ErrIncoerente: %v", err)
	}

	var d map[string]any
	if err := json.Unmarshal(pr.DAGV5, &d); err != nil {
		t.Fatal(err)
	}
	nos := d["nodes"].([]any)
	nos[0], nos[1] = nos[1], nos[0]
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	ordem := *pr
	ordem.DAGV5 = b
	if err := ordem.VerificarV5(p); !errors.Is(err, processo.ErrIncoerente) {
		t.Errorf("ordem trocada devia dar ErrIncoerente: %v", err)
	}

	vazio := *pr
	vazio.DAGV5 = []byte("não é json")
	if err := vazio.VerificarV5(p); !errors.Is(err, processo.ErrIncoerente) {
		t.Errorf("JSON ilegível devia dar ErrIncoerente: %v", err)
	}
}

func TestProjetarV5NaoMudaLegado(t *testing.T) {
	p := quatro()
	legado, err := processo.Projetar(p, agora)
	if err != nil {
		t.Fatal(err)
	}
	novo, err := processo.ProjetarV5(p, agora)
	if err != nil {
		t.Fatal(err)
	}
	if legado.DAGV5 != nil || legado.DAGV5Nome != "" {
		t.Error("Projetar não pode preencher o DAG v5")
	}
	if hashDe(legado.DAG) != hashDe(novo.DAG) || legado.Spec != novo.Spec || legado.Plan != novo.Plan || hashDe(legado.Route) != hashDe(novo.Route) {
		t.Error("ProjetarV5 mudou uma projeção legada")
	}
}

func TestProjetarV5Pequeno(t *testing.T) {
	p := valido()
	p.Etapas = p.Etapas[:2]
	if _, err := processo.ProjetarV5(p, agora); !errors.Is(err, processo.ErrV5Pequeno) {
		t.Errorf("esperava ErrV5Pequeno: %v", err)
	}
}
