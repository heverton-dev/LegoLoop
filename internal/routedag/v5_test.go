package routedag_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/processo"
	"github.com/heverton-dev/LegoLoop/internal/routedag"
)

var agoraV5 = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

// processoV5 monta um processo de n etapas em árvore binária (cada etapa depende da etapa i/2), o que gera ondas paralelas.
func processoV5(n int) processo.Processo {
	p := processo.Processo{
		Nome: "legoloop-gerado", Versao: "1.4.2", Natureza: "software", Objetivo: "Construir com TDD.",
		CriadoEm: time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC),
	}
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("E%03d", i+1)
		var deps []string
		if i > 0 {
			deps = []string{fmt.Sprintf("E%03d", (i-1)/2+1)}
		}
		p.Etapas = append(p.Etapas, processo.Etapa{
			ID: id, Titulo: "Etapa " + id, Tipo: "construir", Peca: "aidd-tdd", Depende: deps,
			Produz: processo.Artefato{Caminho: "out/" + id + ".md", Tipo: "markdown"},
			Gate:   "file_exists('out/" + id + ".md')",
		})
	}
	return p
}

func corpusV5() map[string]processo.Processo {
	c := map[string]processo.Processo{}
	for _, n := range []int{3, 7, 8, 18, 19} {
		c[fmt.Sprintf("%d etapas", n)] = processoV5(n)
	}
	return c
}

func TestConverterV5Valido(t *testing.T) {
	c, err := processo.GerarCadeiaV5(processoV5(8), agoraV5)
	if err != nil {
		t.Fatal(err)
	}
	out, nome, err := routedag.ConverterV5(c.RouteV3)
	if err != nil {
		t.Fatal(err)
	}
	if r := v5.Validar(out, v5.Opcoes{}); !r.Aprovado {
		t.Fatalf("DAG reprovou em v5.Validar: %v", r.Erros)
	}
	if !strings.HasSuffix(nome, ".v5.json") || !strings.Contains(nome, "_DAG_") {
		t.Errorf("nome inesperado: %s", nome)
	}
}

func TestParidadeRouteProcesso(t *testing.T) {
	for nome, p := range corpusV5() {
		c, err := processo.GerarCadeiaV5(p, agoraV5)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		out, _, err := routedag.ConverterV5(c.RouteV3)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		quer, err := processo.GerarDAGV5(p)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		if !bytes.Equal(out, quer) {
			t.Errorf("%s: ConverterV5(ROUTE v3) difere de GerarDAGV5 byte a byte", nome)
		}
	}
}

// muda aplica f sobre a ROUTE v3 decodificada e devolve o JSON resultante.
func muda(t *testing.T, raw []byte, f func(r map[string]any)) []byte {
	t.Helper()
	var r map[string]any
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	f(r)
	out, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// ticketsV5 devolve os nós da ROUTE que têm o campo v5.
func ticketsV5(r map[string]any) []map[string]any {
	var out []map[string]any
	for _, n := range r["nodes"].([]any) {
		if m := n.(map[string]any); m["v5"] != nil {
			out = append(out, m)
		}
	}
	return out
}

func TestConverterV5Recusa(t *testing.T) {
	c, err := processo.GerarCadeiaV5(processoV5(8), agoraV5)
	if err != nil {
		t.Fatal(err)
	}
	v := func(r map[string]any, i int) map[string]any { return ticketsV5(r)[i]["v5"].(map[string]any) }
	casos := []struct {
		nome string
		muda func(r map[string]any)
	}{
		{"schema_version 2", func(r map[string]any) { r["schema_version"] = 2 }},
		{"sem raiz v5", func(r map[string]any) { delete(r, "v5") }},
		{"unit_no sem v5", func(r map[string]any) { delete(ticketsV5(r)[2], "v5") }},
		{"legacy_id repetido", func(r map[string]any) { v(r, 3)["legacy_id"] = v(r, 2)["legacy_id"] }},
		{"dependência desconhecida", func(r map[string]any) { ticketsV5(r)[3]["depends_on"] = []any{"TICK-99.9"} }},
		{"wave trocado", func(r map[string]any) { v(r, 4)["wave"] = 9 }},
		{"contrato_in trocado", func(r map[string]any) { v(r, 4)["contrato_in"] = []any{"outro_contrato"} }},
		{"contrato_out repetido", func(r map[string]any) { v(r, 3)["contrato_out"] = v(r, 2)["contrato_out"] }},
		{"criado_em inválido", func(r map[string]any) { r["v5"].(map[string]any)["criado_em"] = "ontem" }},
	}
	for _, k := range casos {
		out, nome, err := routedag.ConverterV5(muda(t, c.RouteV3, k.muda))
		if !errors.Is(err, routedag.ErrRouteV3) || out != nil || nome != "" {
			t.Errorf("%s: erro %v, saída %d bytes", k.nome, err, len(out))
		}
	}
	if _, _, err := routedag.ConverterV5([]byte("{")); !errors.Is(err, routedag.ErrRouteV3) {
		t.Errorf("JSON quebrado: %v", err)
	}
}

func TestConverterV5Determinismo(t *testing.T) {
	c, err := processo.GerarCadeiaV5(processoV5(18), agoraV5)
	if err != nil {
		t.Fatal(err)
	}
	primeira, _, err := routedag.ConverterV5(c.RouteV3)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 50; i++ {
		out, _, err := routedag.ConverterV5(c.RouteV3)
		if err != nil || !bytes.Equal(out, primeira) {
			t.Fatalf("repetição %d divergiu (%v)", i, err)
		}
	}
}
