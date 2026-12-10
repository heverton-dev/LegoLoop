package migrar

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

const arquivoExcecao = "docs/reports/2026-12-10_EXCECAO_DAG_V5.json"

type itemExcecao struct {
	Slug   string `json:"slug"`
	Motivo string `json:"motivo"`
}

type listaExcecao struct {
	Total     int           `json:"total"`
	Processos []itemExcecao `json:"processos"`
}

// excecaoReal roda o dry-run em todos os Processos vivos e devolve os reprovados com a classe do motivo.
func excecaoReal(t *testing.T) listaExcecao {
	t.Helper()
	dir := filepath.Join(raizRepositorio, "processos")
	entradas, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	lista := listaExcecao{Processos: []itemExcecao{}}
	for _, e := range entradas {
		if _, err := os.Stat(filepath.Join(dir, e.Name(), nomeDagProcesso)); err != nil {
			continue
		}
		rel, _, err := SimularV5(dir, e.Name())
		if err != nil {
			lista.Processos = append(lista.Processos, itemExcecao{e.Name(), "ilegível"})
		} else if !rel.Aceito {
			lista.Processos = append(lista.Processos, itemExcecao{e.Name(), classeDoMotivo(rel.Motivo)})
		}
	}
	sort.Slice(lista.Processos, func(i, j int) bool { return lista.Processos[i].Slug < lista.Processos[j].Slug })
	lista.Total = len(lista.Processos)
	return lista
}

// TestExcecaoV5 falha se um Processo entrar ou sair da lista sem registro. GRAVAR_EXCECAO=1 regrava o arquivo.
func TestExcecaoV5(t *testing.T) {
	obtida := excecaoReal(t)
	destino := filepath.Join(raizRepositorio, filepath.FromSlash(arquivoExcecao))
	if os.Getenv("GRAVAR_EXCECAO") == "1" {
		b, _ := json.MarshalIndent(obtida, "", "  ")
		if err := os.WriteFile(destino, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(destino)
	if err != nil {
		t.Fatalf("lista de exceção ausente: %v (rode com GRAVAR_EXCECAO=1)", err)
	}
	var gravada listaExcecao
	if err := json.Unmarshal(b, &gravada); err != nil {
		t.Fatal(err)
	}
	if gravada.Total != len(gravada.Processos) {
		t.Errorf("total %d difere de %d itens", gravada.Total, len(gravada.Processos))
	}
	if !reflect.DeepEqual(gravada, obtida) {
		t.Errorf("a lista mudou: gravada com %d, medida com %d", gravada.Total, obtida.Total)
	}
}

func TestExcecaoV5TemMotivoEMedida(t *testing.T) {
	obtida := excecaoReal(t)
	if obtida.Total != 23 {
		t.Errorf("esperava 23 reprovados, medi %d", obtida.Total)
	}
	for _, p := range obtida.Processos {
		if p.Motivo == "" || p.Motivo == "outro" {
			t.Errorf("%s sem motivo classificado: %q", p.Slug, p.Motivo)
		}
	}
}
