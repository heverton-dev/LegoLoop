package migrar

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

var reprefixoLegado = regexp.MustCompile(`^n\d{2,3}_`)
var reprefixoDuplo = regexp.MustCompile(`^n\d{2,3}_n\d{2,3}_`)

func lerIDsGravados(t *testing.T) map[string][]ParID {
	t.Helper()
	achados, err := filepath.Glob(filepath.Join(raizRepositorio, "processos", "*", nomeIDsV5))
	if err != nil || len(achados) == 0 {
		t.Fatalf("nenhum %s gravado (%v)", nomeIDsV5, err)
	}
	saida := map[string][]ParID{}
	for _, c := range achados {
		b, err := os.ReadFile(c)
		if err != nil {
			t.Fatal(err)
		}
		var pares []ParID
		if err := json.Unmarshal(b, &pares); err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		saida[filepath.Base(filepath.Dir(c))] = pares
	}
	return saida
}

// TestIDsSemPrefixoDuplicado cobre o AC-E03.1 revisado (D4 adiada): o prefixo nNN_ repetido só nasce
// de ID legado que já traz nNN_, e cada alias é único nos dois sentidos. A remoção do prefixo exige
// mudar internal/processo e fica para o ciclo seguinte.
func TestIDsSemPrefixoDuplicado(t *testing.T) {
	total := 0
	for slug, pares := range lerIDsGravados(t) {
		legados, novos := map[string]bool{}, map[string]bool{}
		for _, p := range pares {
			if reprefixoDuplo.MatchString(p.ID) != reprefixoLegado.MatchString(p.LegacyID) {
				t.Errorf("%s: prefixo repetido sem causa em %q -> %q", slug, p.LegacyID, p.ID)
			}
			if legados[p.LegacyID] || novos[p.ID] {
				t.Errorf("%s: alias repetido em %q -> %q", slug, p.LegacyID, p.ID)
			}
			legados[p.LegacyID], novos[p.ID] = true, true
			if reprefixoDuplo.MatchString(p.ID) {
				total++
			}
		}
	}
	t.Logf("nós com prefixo repetido por causa do ID legado: %d", total)
}
