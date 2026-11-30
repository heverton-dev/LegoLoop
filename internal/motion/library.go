package motion

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// pecaPorArquetipo liga cada arquetipo de HUD decodificado à peça canônica de
// docs/motion-style/library que o reproduz em Remotion. Tabela imutável por switch.
func pecaPorArquetipo(arquetipo string) string {
	switch arquetipo {
	case "A_lower_third_cards":
		return "CanvasBoardGridScene.tsx"
	case "B_social_proof_cloud":
		return "DepthChatBackdropScene.tsx"
	case "C_feature_glass_panel":
		return "BrandScoreCardScene.tsx"
	}
	return ""
}

// nomeComponente devolve o componente React exportado pela peça do arquetipo.
func nomeComponente(arquetipo string) string {
	return strings.TrimSuffix(pecaPorArquetipo(arquetipo), ".tsx")
}

// pecasNecessarias devolve tema e peças únicas na ordem dos arquetipos.
func pecasNecessarias(arquetipos []string) []string {
	out := []string{"theme.tsx"}
	vistas := map[string]bool{"theme.tsx": true}
	for _, a := range arquetipos {
		peca := pecaPorArquetipo(a)
		if peca == "" || vistas[peca] {
			continue
		}
		vistas[peca] = true
		out = append(out, peca)
	}
	return out
}

// copiarPecasDaBiblioteca copia tema e peças para src/library do bundle Remotion.
func copiarPecasDaBiblioteca(libDir, bundleDir string, arquetipos []string) error {
	dest := filepath.Join(bundleDir, "src", "library")
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return fmt.Errorf("motion: erro criando library do bundle: %w", err)
	}
	for _, nome := range pecasNecessarias(arquetipos) {
		orig := filepath.Join(libDir, nome)
		if _, err := os.Stat(orig); err != nil {
			return fmt.Errorf("%w: peça %s ausente em %s", ErrInvalidInput, nome, libDir)
		}
		if err := copiarArquivo(orig, filepath.Join(dest, nome)); err != nil {
			return err
		}
	}
	return nil
}

func copiarArquivo(origem, destino string) error {
	src, err := os.Open(origem)
	if err != nil {
		return fmt.Errorf("motion: abrindo %s: %w", origem, err)
	}
	defer src.Close()
	dst, err := os.Create(destino)
	if err != nil {
		return fmt.Errorf("motion: criando %s: %w", destino, err)
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		return fmt.Errorf("motion: copiando %s: %w", origem, err)
	}
	return dst.Close()
}

// ResolverLibraryDir localiza docs/motion-style/library. Usa o caminho explícito
// quando dado e, senão, sobe do diretório corrente até achar o catálogo.
func ResolverLibraryDir(explicito string) (string, error) {
	if strings.TrimSpace(explicito) != "" {
		if err := validateSafePath(explicito); err != nil {
			return "", fmt.Errorf("%w: caminho de biblioteca inválido", ErrInvalidInput)
		}
		return explicito, nil
	}
	raiz, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("motion: sem diretório corrente: %w", err)
	}
	for dir := raiz; ; {
		cand := filepath.Join(dir, "docs", "motion-style", "library")
		if _, err := os.Stat(filepath.Join(cand, "catalog.json")); err == nil {
			return cand, nil
		}
		pai := filepath.Dir(dir)
		if pai == dir {
			return "", fmt.Errorf("%w: biblioteca docs/motion-style/library não encontrada", ErrInvalidInput)
		}
		dir = pai
	}
}
