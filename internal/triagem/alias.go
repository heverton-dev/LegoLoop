package triagem

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// NoAlias é o nó de um DAG v5 visto pela triagem: o id novo e o id antigo (legacy_id), se houver.
type NoAlias struct {
	ID       string
	LegacyID string
}

// ConferirAlias faz o mesmo que Conferir, mas aceita que a regra da triagem use o id do nó ou o legacy_id dele.
// Assim a triagem escrita para o DAG antigo continua valendo depois da troca de id.
func ConferirAlias(dir string, nos []NoAlias) error {
	s, err := lerTriagem(dir, len(nos))
	if err != nil {
		return err
	}
	var falta []string
	for _, n := range nos {
		if !coberto(s, n) {
			falta = append(falta, n.ID)
		}
	}
	if len(falta) > 0 {
		return fmt.Errorf("%s não cobre os nós %v", ArquivoTriagem, falta)
	}
	return nil
}

func coberto(s TriagemSpec, n NoAlias) bool {
	return slices.ContainsFunc(s.Etapas, func(e RegraEtapa) bool {
		return e.ID == n.ID || (n.LegacyID != "" && e.ID == n.LegacyID)
	})
}

func lerTriagem(dir string, nos int) (TriagemSpec, error) {
	var s TriagemSpec
	b, err := os.ReadFile(filepath.Join(dir, ArquivoTriagem))
	if err != nil {
		return s, fmt.Errorf("o processo tem %d nós e precisa de %s: %w", nos, ArquivoTriagem, err)
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return s, fmt.Errorf("%s ilegível: %w", ArquivoTriagem, err)
	}
	if err := s.Validar(); err != nil {
		return s, fmt.Errorf("%s inválida: %w", ArquivoTriagem, err)
	}
	return s, nil
}
