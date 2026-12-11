package migrar

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

var estadoDoPiloto = []string{"triagem.json", "memoria_execucao.json", "anticorpos.json"}

// idsDaTriagem devolve os IDs de etapa que a triagem cita: etapas[].id e criterio_ambiguidade.etapas.
func idsDaTriagem(t *testing.T, caminho string) []string {
	t.Helper()
	var tri struct {
		Etapas []struct {
			ID string `json:"id"`
		} `json:"etapas"`
		Criterio struct {
			Etapas []string `json:"etapas"`
		} `json:"criterio_ambiguidade"`
	}
	if err := json.Unmarshal(mustLer(t, caminho), &tri); err != nil {
		t.Fatal(err)
	}
	ids := append([]string{}, tri.Criterio.Etapas...)
	for _, e := range tri.Etapas {
		ids = append(ids, e.ID)
	}
	return ids
}

// TestEstadoPilotoSobreviveAoSwap cobre o AC-E04.2: em cópia do piloto, o swap não muda os três arquivos
// de estado e cada ID da triagem existe no DAG que dag.Ler devolve depois do swap.
func TestEstadoPilotoSobreviveAoSwap(t *testing.T) {
	dir, slug := copiaDoPiloto(t)
	pasta := filepath.Join(dir, slug)
	antes := map[string]string{}
	for _, nome := range estadoDoPiloto {
		antes[nome] = somaDe(t, filepath.Join(pasta, nome))
	}
	if err := SwapV5(dir, slug); err != nil {
		t.Fatal(err)
	}
	for _, nome := range estadoDoPiloto {
		if somaDe(t, filepath.Join(pasta, nome)) != antes[nome] {
			t.Errorf("o swap mudou %s", nome)
		}
	}
	nos := map[string]bool{}
	for _, n := range lerPorLer(t, filepath.Join(pasta, nomeDagProcesso)).Nodes {
		nos[n.ID] = true
	}
	ids := idsDaTriagem(t, filepath.Join(pasta, "triagem.json"))
	minimo := map[string]int{"legoloop-fabricar": 14, "legoloop-dossie-pdf": 6}[slug]
	if minimo == 0 {
		minimo = 1
	}
	if len(ids) < minimo {
		t.Fatalf("a triagem de %s deveria citar %d IDs, citou %d", slug, minimo, len(ids))
	}
	for _, id := range ids {
		if !nos[id] {
			t.Errorf("a triagem cita %q e o DAG lido depois do swap não tem esse nó", id)
		}
	}
}

// TestEstadoPilotoReverterDevolveOsBytes prova que o reverter fecha o ciclo sobre o estado também.
func TestEstadoPilotoReverterDevolveOsBytes(t *testing.T) {
	dir, slug := copiaDoPiloto(t)
	pasta := filepath.Join(dir, slug)
	legado := somaDe(t, filepath.Join(pasta, nomeDagProcesso))
	if err := SwapV5(dir, slug); err != nil {
		t.Fatal(err)
	}
	if err := ReverterV5(dir, slug); err != nil {
		t.Fatal(err)
	}
	if somaDe(t, filepath.Join(pasta, nomeDagProcesso)) != legado {
		t.Error("o reverter não devolveu o DAG legado byte a byte")
	}
}
