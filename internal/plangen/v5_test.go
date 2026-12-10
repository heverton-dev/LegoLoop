package plangen_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/plangen"
)

func raizTeste() plangen.RaizV5 {
	return plangen.RaizV5{
		ProcessoNome: "legoloop-gerado", ProcessoVersao: "1.4.2", Objetivo: "Construir com TDD.", Dominio: "software",
		Nivel: "micro", CriadoEm: "2026-12-10T08:00:00Z",
	}
}

// ticketsComV5 devolve os tickets do teste, cada um com o campo V5 (a onda do primeiro é 0).
func ticketsComV5(t *testing.T) []plangen.Ticket {
	t.Helper()
	lista := generated(t).Tickets
	for i := range lista {
		lista[i].V5 = &plangen.TicketV5{
			NoID: fmt.Sprintf("n%02d_etapa", i+1), LegacyID: fmt.Sprintf("E%02d", i+1), Nome: "Etapa " + fmt.Sprint(i+1),
			ExecutionType: "agentic_cluster", Wave: i, ContratoIn: []string{}, ContratoOut: fmt.Sprintf("N%02dEtapaIR@1.0.0", i+1),
			ScriptRef: "skills/aidd-tdd", Gate: "file_exists('a.md')",
		}
	}
	return lista
}

// TestTicketV5: JSON antigo lê e volta igual; o campo V5 guarda tudo, inclusive a onda 0.
func TestTicketV5(t *testing.T) {
	antigo := `{"id":"TICK-01.1","title":"x","epic_id":"E01","nature":"nano","execution_mode":"sequential","depends_on":[],"target_files":[],"spec_criteria":[],"validation_cmd":"","human_gate_after":false}`
	var a plangen.Ticket
	if err := json.Unmarshal([]byte(antigo), &a); err != nil || a.V5 != nil {
		t.Fatalf("JSON antigo: %v, V5=%v", err, a.V5)
	}
	volta, err := json.Marshal(a)
	if err != nil || strings.Contains(string(volta), `"v5"`) {
		t.Errorf("o ticket sem V5 passou a gravar v5: %s (%v)", volta, err)
	}
	com := ticketsComV5(t)[0]
	b, err := json.Marshal(com)
	if err != nil {
		t.Fatal(err)
	}
	var c plangen.Ticket
	if err := json.Unmarshal(b, &c); err != nil || !reflect.DeepEqual(c.V5, com.V5) {
		t.Errorf("V5 não fez ida e volta: %+v contra %+v (%v)", c.V5, com.V5, err)
	}
	if !strings.Contains(string(b), `"wave":0`) || !strings.Contains(string(b), `"contrato_in":[]`) {
		t.Errorf("a onda 0 ou a lista vazia sumiu: %s", b)
	}
}

func lerRoute(t *testing.T, caminho string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestRenderComV5(t *testing.T) {
	tickets := ticketsComV5(t)
	base, spec := writeSpec(t)
	res, err := plangen.Render(base, spec, tickets, plangen.SupervisionEpic, fixedNow, plangen.ComV5(raizTeste()))
	if err != nil {
		t.Fatal(err)
	}
	route := lerRoute(t, res.RouteJSONPath)
	if route["schema_version"] != float64(3) || route["$schema"] != "https://legoloop.dev/schemas/route.v3.json" {
		t.Errorf("cabeçalho: %v %v", route["schema_version"], route["$schema"])
	}
	raiz, _ := route["v5"].(map[string]any)
	if raiz["processo_nome"] != "legoloop-gerado" || raiz["criado_em"] != "2026-12-10T08:00:00Z" {
		t.Errorf("raiz v5: %v", raiz)
	}
	var vistos []string
	for _, n := range route["nodes"].([]any) {
		no := n.(map[string]any)
		if v, ok := no["v5"].(map[string]any); ok {
			vistos = append(vistos, v["legacy_id"].(string))
		}
	}
	if len(vistos) != len(tickets) || vistos[0] != "E01" || vistos[len(vistos)-1] != fmt.Sprintf("E%02d", len(tickets)) {
		t.Errorf("nós com v5: %v", vistos)
	}

	base2, spec2 := writeSpec(t)
	parcial := ticketsComV5(t)
	parcial[0].V5 = nil
	if _, err := plangen.Render(base2, spec2, parcial, plangen.SupervisionEpic, fixedNow, plangen.ComV5(raizTeste())); !errors.Is(err, plangen.ErrV5Misto) {
		t.Errorf("opção com V5 parcial: %v", err)
	}
	if _, err := plangen.Render(base2, spec2, ticketsComV5(t), plangen.SupervisionEpic, fixedNow); !errors.Is(err, plangen.ErrV5Misto) {
		t.Errorf("V5 sem a opção: %v", err)
	}
	if _, err := plangen.Render(base2, spec2, generated(t).Tickets, plangen.SupervisionEpic, fixedNow, plangen.ComV5(raizTeste())); !errors.Is(err, plangen.ErrV5Misto) {
		t.Errorf("opção sem nenhum V5: %v", err)
	}
}
