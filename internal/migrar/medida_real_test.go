package migrar

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// MedidaReal é o resultado do dry-run sobre todos os Processos vivos (AC-E06.1).
type MedidaReal struct {
	Total      int            `json:"total"`
	Aceitos    int            `json:"aceitos"`
	Reprovados int            `json:"reprovados"`
	Motivos    map[string]int `json:"motivos"`
	Reprovas   []string       `json:"reprovas"`
}

func medirProcessos(t *testing.T) MedidaReal {
	t.Helper()
	dir := filepath.Join(raizRepositorio, "processos")
	entradas, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := MedidaReal{Motivos: map[string]int{}, Reprovas: []string{}}
	for _, e := range entradas {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, e.Name(), nomeDagProcesso)); err != nil {
			continue
		}
		m.Total++
		registrarMedida(&m, dir, e.Name())
	}
	sort.Strings(m.Reprovas)
	return m
}

func registrarMedida(m *MedidaReal, dir, slug string) {
	rel, _, err := SimularV5(dir, slug)
	motivo := rel.Motivo
	if err != nil {
		motivo = "ilegível: " + err.Error()
	}
	if err == nil && rel.Aceito {
		m.Aceitos++
		return
	}
	m.Reprovados++
	m.Motivos[classeDoMotivo(motivo)]++
	m.Reprovas = append(m.Reprovas, slug+" -> "+motivo)
}

// classeDoMotivo agrupa os motivos de reprova em poucas classes contáveis.
func classeDoMotivo(motivo string) string {
	switch {
	case strings.Contains(motivo, "pequeno demais"):
		return "pequeno_demais"
	case strings.Contains(motivo, "sem mapa"), strings.Contains(motivo, "ErrSemMapa"):
		return "tipo_sem_mapa"
	case strings.Contains(motivo, "dag_id"):
		return "dag_id_invalido"
	case strings.Contains(motivo, "cobertura"):
		return "cobertura_incompleta"
	case strings.Contains(motivo, "Python"), strings.Contains(motivo, "python"):
		return "oraculo_python"
	}
	return "outro"
}

func TestMedidaRealV5(t *testing.T) {
	m := medirProcessos(t)
	if m.Total == 0 {
		t.Fatal("nenhum Processo medido")
	}
	if m.Aceitos+m.Reprovados != m.Total {
		t.Fatalf("soma errada: %+v", m)
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	t.Logf("medida real:\n%s", b)
	if os.Getenv("GRAVAR_MEDIDA") == "1" {
		destino := filepath.Join(raizRepositorio, "docs", "reports", "2026-12-10_MEDIDA_REAL_DAG_V5.json")
		if err := os.WriteFile(destino, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
