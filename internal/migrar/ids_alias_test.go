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

// TestIDsSemPrefixoDuplicado cobre a D2 do ciclo 4: nenhum ID gravado repete o prefixo nNN_
// e cada alias é único nos dois sentidos.
func TestIDsSemPrefixoDuplicado(t *testing.T) {
	for slug, pares := range lerIDsGravados(t) {
		legados, novos := map[string]bool{}, map[string]bool{}
		for _, p := range pares {
			// A D1 tira um prefixo só. Se o legado traz dois (ex.: n03_n10_frontier_engines), o segundo é nome real.
			semUm := reprefixoLegado.ReplaceAllString(p.LegacyID, "")
			if reprefixoDuplo.MatchString(p.ID) && !reprefixoLegado.MatchString(semUm) {
				t.Errorf("%s: prefixo repetido em %q -> %q", slug, p.LegacyID, p.ID)
			}
			if legados[p.LegacyID] || novos[p.ID] {
				t.Errorf("%s: alias repetido em %q -> %q", slug, p.LegacyID, p.ID)
			}
			legados[p.LegacyID], novos[p.ID] = true, true
		}
	}
}
