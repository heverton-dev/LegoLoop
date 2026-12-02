package studioaudit

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// NomeCorrecoes devolve o nome do arquivo de correções do slug.
func NomeCorrecoes(slug string) string { return "CORRECOES_" + slug + ".md" }

// GerarCorrecoes grava CORRECOES_<slug>.md em dir com um item por check reprovado.
// Sem check reprovado, não grava nada e devolve caminho vazio.
func GerarCorrecoes(dir, slug string, recibos []Recibo) (string, int, error) {
	if err := validarSlug(slug); err != nil {
		return "", 0, err
	}
	var itens []string
	for _, r := range recibos {
		for _, c := range r.Checks {
			if c.Status == StatusReprovado {
				itens = append(itens, itemDeCorrecao(r.Tipo, c))
			}
		}
	}
	if len(itens) == 0 {
		return "", 0, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", 0, err
	}
	cab := "# Correções de " + slug + "\n\nAplique cada correção abaixo e entregue o zip completo do app.\n\n"
	cam := filepath.Join(dir, NomeCorrecoes(slug))
	if err := os.WriteFile(cam, []byte(cab+strings.Join(itens, "")), 0o600); err != nil {
		return "", 0, err
	}
	return cam, len(itens), nil
}

func itemDeCorrecao(t Tipo, c Check) string {
	arq, linha, corr := c.Arquivo, "n/d", c.Correcao
	if arq == "" {
		arq = "n/d"
	}
	if c.Linha > 0 {
		linha = fmt.Sprint(c.Linha)
	}
	if corr == "" {
		corr = "corrigir o defeito: " + c.Detalhe
	}
	return fmt.Sprintf("- %s/%s — arquivo: %s — linha: %s — defeito: %s — correção esperada: %s\n", t, c.ID, arq, linha, c.Detalhe, corr)
}

// SugestaoAnticorpo devolve a linha que sugere registrar o achado como anticorpo.
func SugestaoAnticorpo(slug string) string {
	return "Sugestão: legoloop anticorpos registrar (auditoria reprovada em " + slug + ")"
}
