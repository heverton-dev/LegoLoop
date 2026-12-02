package studioarchitect

import (
	"fmt"
	"strings"
)

// colunasMatriz guarda o índice de cada coluna que a validação lê. A origem é sempre
// a primeira coluna. As outras são achadas pelo texto do cabeçalho.
type colunasMatriz struct {
	origem, destino, status, motivo int
}

// validarMatriz confere a Matriz de Rastreabilidade (AC-REA-001). O status é migrado,
// Edge PWA, adiado ou descartado. Os dois últimos exigem justificativa.
func validarMatriz(ss []secao) error {
	i, ok := acharSecao(ss, "matriz de rastreabilidade")
	if !ok {
		return fmt.Errorf("%w: seção ausente", ErrMatrizInvalida)
	}
	linhas := linhasDeTabela(corpoDe(ss, i))
	if len(linhas) < 2 {
		return fmt.Errorf("%w: tabela sem linhas de dados", ErrMatrizInvalida)
	}
	col, err := localizarColunas(linhas[0])
	if err != nil {
		return err
	}
	for _, l := range linhas[1:] {
		if err := validarLinhaMatriz(l, col); err != nil {
			return err
		}
	}
	return nil
}

// localizarColunas acha destino, status e justificativa pelo texto do cabeçalho.
func localizarColunas(cab []string) (colunasMatriz, error) {
	col := colunasMatriz{origem: 0, destino: -1, status: -1, motivo: -1}
	for i, h := range cab {
		switch h = dobrar(h); {
		case strings.Contains(h, "justificativa") || strings.Contains(h, "motivo"):
			col.motivo = i
		case strings.Contains(h, "status"):
			col.status = i
		case strings.Contains(h, "destino") || strings.Contains(h, "fatia"):
			col.destino = i
		}
	}
	obrigatorias := []struct {
		nome string
		idx  int
	}{{"destino", col.destino}, {"status", col.status}, {"justificativa", col.motivo}}
	for _, o := range obrigatorias {
		if o.idx < 0 {
			return col, fmt.Errorf("%w: cabeçalho sem coluna de %s", ErrMatrizInvalida, o.nome)
		}
	}
	return col, nil
}

// linhasDeTabela extrai as linhas da tabela Markdown, sem separadores.
// A primeira linha devolvida é o cabeçalho.
func linhasDeTabela(corpo []string) [][]string {
	var out [][]string
	for _, l := range corpo {
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "|") {
			continue
		}
		if cel := celulas(l); !ehSeparador(cel) {
			out = append(out, cel)
		}
	}
	return out
}

// celulas divide uma linha de tabela em células sem espaço nas pontas.
func celulas(linha string) []string {
	linha = strings.TrimSuffix(strings.TrimPrefix(linha, "|"), "|")
	partes := strings.Split(linha, "|")
	for i := range partes {
		partes[i] = strings.TrimSpace(partes[i])
	}
	return partes
}

// ehSeparador reconhece a linha | --- | :---: | de uma tabela Markdown.
func ehSeparador(cel []string) bool {
	for _, c := range cel {
		if strings.Trim(c, "-: ") != "" {
			return false
		}
	}
	return true
}

// validarLinhaMatriz confere uma linha de dados da matriz.
func validarLinhaMatriz(c []string, col colunasMatriz) error {
	if len(c) <= max(col.destino, col.status, col.motivo) || c[col.origem] == "" || c[col.destino] == "" {
		return fmt.Errorf("%w: linha %q deve ter origem, destino, status e justificativa", ErrMatrizInvalida, strings.Join(c, " | "))
	}
	switch dobrar(strings.Trim(c[col.status], "`* ")) {
	case "migrado", "edge pwa":
		return nil
	case "adiado", "descartado":
		if c[col.motivo] == "" {
			return fmt.Errorf("%w: %q exige justificativa", ErrMatrizInvalida, c[col.origem])
		}
		return nil
	}
	return fmt.Errorf("%w: status %q inválido em %q", ErrMatrizInvalida, c[col.status], c[col.origem])
}
