package processo_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/processo"
)

// cadeiaV5 monta um processo de n etapas: cada etapa depende da etapa i/2 (árvore binária), o que gera ondas paralelas.
func cadeiaV5(n int) processo.Processo {
	p := valido()
	p.Nome, p.Versao = "legoloop-gerado", "1.4.2"
	p.CriadoEm = time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)
	p.Etapas = nil
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("E%03d", i+1)
		var deps []string
		if i > 0 {
			deps = []string{fmt.Sprintf("E%03d", (i-1)/2+1)}
		}
		p.Etapas = append(p.Etapas, etapa(id, deps...))
	}
	return p
}

func exigeAprovado(t *testing.T, nome string, b []byte) {
	t.Helper()
	r := v5.Validar(b, v5.Opcoes{})
	if !r.Aprovado {
		t.Errorf("%s reprovou em v5.Validar: %v", nome, r.Erros)
	}
}

func TestDAGV5Valido(t *testing.T) {
	for _, n := range []int{3, 7, 8, 18, 19, 120} {
		b, err := processo.GerarDAGV5(cadeiaV5(n))
		if err != nil {
			t.Fatalf("%d etapas: %v", n, err)
		}
		exigeAprovado(t, fmt.Sprintf("%d etapas", n), b)
	}
	misto := cadeiaV5(6)
	misto.Etapas[1].Execucao = processo.ExecDeterministico
	misto.Etapas[2].Execucao = processo.ExecBarreira
	misto.Etapas[3].Execucao = processo.ExecHumano
	misto.Etapas[4].Natureza, misto.Etapas[4].Compoe, misto.Etapas[4].Peca = processo.NaturezaProcesso, "legoloop-outro@1.0.0", ""
	misto.Etapas[5].Produz.Esquema = "schemas/saida.json"
	b, err := processo.GerarDAGV5(misto)
	if err != nil {
		t.Fatalf("misto: %v", err)
	}
	exigeAprovado(t, "misto", b)
	conferirMisto(t, b)
}

func TestProcessoPequeno(t *testing.T) {
	for _, n := range []int{0, 1, 2} {
		p := cadeiaV5(3)
		p.Etapas = p.Etapas[:n]
		b, err := processo.GerarDAGV5(p)
		if !errors.Is(err, processo.ErrV5Pequeno) || !errors.Is(err, processo.ErrInvalido) || b != nil {
			t.Errorf("%d etapas: erro %v, %d bytes", n, err, len(b))
		}
	}
}

func TestDeterminismoV5(t *testing.T) {
	p := cadeiaV5(8)
	primeiro, err := processo.GerarDAGV5(p)
	if err != nil {
		t.Fatal(err)
	}
	quer := hashDe(primeiro)
	for i := 0; i < 50; i++ {
		b, err := processo.GerarDAGV5(p)
		if err != nil || hashDe(b) != quer {
			t.Fatalf("repetição %d divergiu (%v)", i, err)
		}
	}
}

func conferirMisto(t *testing.T, b []byte) {
	t.Helper()
	var d struct {
		Politica struct {
			Max int `json:"max_parallel_workers"`
		} `json:"runtime_execution_policy"`
		Clusters map[string]json.RawMessage `json:"clusters"`
		Nodes    []map[string]any           `json:"nodes"`
	}
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	if d.Politica.Max != 4 {
		t.Errorf("max_parallel_workers = %d", d.Politica.Max)
	}
	for _, k := range []string{"cluster_deterministic", "cluster_agentic", "cluster_human"} {
		if _, ok := d.Clusters[k]; !ok {
			t.Errorf("falta o cluster %s", k)
		}
	}
	esperado := []string{processo.ExecAgentico, processo.ExecDeterministico, processo.ExecBarreira, processo.ExecHumano, processo.ExecSubprocesso, processo.ExecAgentico}
	for i, n := range d.Nodes {
		if n["execution_type"] != esperado[i] || n["legacy_id"] != fmt.Sprintf("E%03d", i+1) {
			t.Errorf("nó %d: %v %v", i, n["execution_type"], n["legacy_id"])
		}
		if n["runtime_binding"].(map[string]any)["status"] != "requires_runtime_adapter" {
			t.Errorf("nó %d: runtime_binding.status", i)
		}
		if (n["hash_pinned"] == true) != (esperado[i] == processo.ExecHumano) {
			t.Errorf("nó %d: hash_pinned = %v", i, n["hash_pinned"])
		}
	}
}
