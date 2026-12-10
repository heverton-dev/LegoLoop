package processo

import (
	"regexp"
	"slices"
	"testing"
)

var reContratoV5 = regexp.MustCompile(`^[A-Za-z0-9_]+IR@[0-9]+\.[0-9]+\.[0-9]+$`)

func TestContratosV5(t *testing.T) {
	es := []Etapa{etapaV5("coleta"), etapaV5("Analise de dados", "coleta"), etapaV5("relatório", "Analise de dados")}
	es[1].Produz.Esquema = "schemas/analise.json"
	nos := nosV5(es)
	if nos["coleta"] != "n01_coleta" || nos["Analise de dados"] != "n02_analise_de_dados" || nos["relatório"] != "n03_relatorio" {
		t.Fatalf("ids dos nós: %v", nos)
	}
	contratos, saida := registroV5(es, nos, "1.2.0")
	if len(contratos) != 3 {
		t.Fatalf("esperava 3 contratos, obtive %d", len(contratos))
	}
	for _, nome := range saida {
		if !reContratoV5.MatchString(nome) {
			t.Errorf("nome de contrato fora do padrão: %q", nome)
		}
		if _, ok := contratos[nome].(map[string]any); !ok {
			t.Errorf("contrato %q fora do registro", nome)
		}
	}
	if saida["coleta"] != "N01ColetaIR@1.2.0" || saida["Analise de dados"] != "N02AnaliseDeDadosIR@1.2.0" {
		t.Errorf("nomes: %v", saida)
	}
	raiz := contratos[saida["coleta"]].(map[string]any)
	if raiz["provisional"] != true || raiz["schema_ref"] != nil {
		t.Errorf("contrato sem esquema deve ser provisório: %v", raiz)
	}
	comEsq := contratos[saida["Analise de dados"]].(map[string]any)
	if comEsq["schema_ref"] != "schemas/analise.json" || comEsq["provisional"] != nil {
		t.Errorf("contrato com esquema deve levar schema_ref: %v", comEsq)
	}
	if !slices.Equal(comEsq["preconditions"].([]string), []string{"N01ColetaIR@1.2.0.valid"}) {
		t.Errorf("precondições: %v", comEsq["preconditions"])
	}
	if !slices.Equal(raiz["preconditions"].([]string), []string{"input_accessible"}) {
		t.Errorf("precondição da raiz: %v", raiz["preconditions"])
	}
	if got := entradasV5(es[2], saida); !slices.Equal(got, []string{"N02AnaliseDeDadosIR@1.2.0"}) {
		t.Errorf("input_contracts do nó 3: %v", got)
	}
	if got := entradasV5(es[0], saida); len(got) != 0 {
		t.Errorf("a raiz não tem entrada: %v", got)
	}
}
