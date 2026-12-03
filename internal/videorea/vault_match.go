package videorea

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/matriz"
)

// CurateAgainstMatrixWithVault executa a curadoria e ranqueia peças reais do Cofre via internal/matriz.
func CurateAgainstMatrixWithVault(dossier *ForensicsDossier, registryPath string) (*CurationReport, error) {
	report, err := CurateAgainstMatrix(dossier)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(registryPath) == "" {
		registryPath = defaultRegistryMatrixPath()
	}
	if registryPath != "" {
		if matched := rankVaultPieces(dossier, registryPath); len(matched) > 0 {
			report.MatchedVaultPieces = matched
		}
	}
	return report, nil
}

func defaultRegistryMatrixPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	p := filepath.Join(home, ".aidd", "canonical", "registry_matrix.json")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return ""
}

func rankVaultPieces(dossier *ForensicsDossier, registryPath string) []MatchedVaultPiece {
	reg, err := matriz.LerRegistro(registryPath)
	if err != nil || reg == nil {
		return nil
	}
	needs := deriveMatrizNeeds(dossier)
	ranked := matriz.Rank(needs, reg.Entradas, 0.20)
	var out []MatchedVaultPiece
	for _, r := range ranked {
		if r.Excluida || r.Aptidao <= 0 {
			continue
		}
		out = append(out, MatchedVaultPiece{
			Ref:     r.Entrada.Ref,
			Nome:    r.Entrada.Nome,
			Tipo:    r.Entrada.Tipo,
			Aptidao: r.Aptidao,
			Motivo:  r.Motivo,
		})
		if len(out) >= 8 {
			break
		}
	}
	return out
}

func deriveMatrizNeeds(d *ForensicsDossier) matriz.Needs {
	combined := strings.ToLower(strings.Join([]string{
		d.Title, d.TranscribedText, strings.Join(d.Processes, " "), strings.Join(d.Concepts, " "),
	}, " "))
	var casos []string
	keywordCases := []string{
		"roteiro", "retencao", "gancho", "thumbnail", "youtube", "publicacao",
		"edicao", "corte", "audio", "transcricao", "motion", "video", "automacao",
	}
	for _, kw := range keywordCases {
		if strings.Contains(combined, kw) {
			casos = append(casos, kw)
		}
	}
	if len(casos) == 0 {
		casos = []string{"video", "automacao"}
	}
	return matriz.Needs{Natureza: "qualquer", Casos: casos}
}
