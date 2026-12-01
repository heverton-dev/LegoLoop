package studiodiscovery

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"
)

// CalcularScore aplica a formula deterministica 30/30/20/20 validando faixa [0,100].
func CalcularScore(c Candidato) (float64, error) {
	if strings.TrimSpace(c.Nome) == "" {
		return 0, fmt.Errorf("%w: nome do candidato vazio", ErrEntradaInvalida)
	}
	notas := []float64{c.Adocao, c.Paywall, c.Dor, c.Gratuidade}
	for _, n := range notas {
		if math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || n > 100 {
			return 0, fmt.Errorf("%w: nota %.2f fora de [0,100]", ErrEntradaInvalida, n)
		}
	}
	bruto := 0.30*c.Adocao + 0.30*c.Paywall + 0.20*c.Dor + 0.20*c.Gratuidade
	return math.Round(bruto*100) / 100, nil
}

// Ranquear pontua candidatos, remove duplicatas contra existentes e retorna o Top N.
func Ranquear(candidatos []Candidato, existentes []string, limite int) ([]CandidatoRanqueado, error) {
	if limite <= 0 {
		limite = SelecaoFinalPadrao
	}
	bloqueados := construirConjuntoExistentes(existentes)
	itens := make([]CandidatoRanqueado, 0, len(candidatos))
	for _, c := range candidatos {
		score, err := CalcularScore(c)
		if err != nil {
			return nil, err
		}
		chave := chaveIdentificacao(c.Nome)
		if chave == "" || bloqueados[chave] {
			continue
		}
		itens = append(itens, CandidatoRanqueado{
			Nome: strings.TrimSpace(c.Nome), Adocao: c.Adocao, Paywall: c.Paywall,
			Dor: c.Dor, Gratuidade: c.Gratuidade, Score: score,
			CorHex: strings.TrimSpace(c.CorHex), BrandTextHex: strings.TrimSpace(c.BrandTextHex),
		})
	}
	return ordenarEFiltrarUnicos(itens, limite), nil
}

func ordenarEFiltrarUnicos(itens []CandidatoRanqueado, limite int) []CandidatoRanqueado {
	sort.SliceStable(itens, func(i, j int) bool {
		if itens[i].Score != itens[j].Score {
			return itens[i].Score > itens[j].Score
		}
		if itens[i].Adocao != itens[j].Adocao {
			return itens[i].Adocao > itens[j].Adocao
		}
		if itens[i].Paywall != itens[j].Paywall {
			return itens[i].Paywall > itens[j].Paywall
		}
		return strings.ToLower(itens[i].Nome) < strings.ToLower(itens[j].Nome)
	})
	vistos := make(map[string]bool, len(itens))
	saida := make([]CandidatoRanqueado, 0, min(limite, len(itens)))
	for _, it := range itens {
		chave := chaveIdentificacao(it.Nome)
		if vistos[chave] {
			continue
		}
		vistos[chave] = true
		it.Ordem = len(saida) + 1
		saida = append(saida, it)
		if len(saida) >= limite {
			break
		}
	}
	return saida
}

func construirConjuntoExistentes(existentes []string) map[string]bool {
	m := make(map[string]bool, len(existentes))
	for _, e := range existentes {
		if chave := chaveIdentificacao(e); chave != "" {
			m[chave] = true
		}
	}
	return m
}

func chaveIdentificacao(nome string) string {
	s := strings.ToLower(removerAcentosASCII(strings.TrimSpace(nome)))
	s = strings.TrimPrefix(s, "studio ")
	s = strings.TrimPrefix(s, "studio-")
	s = strings.TrimPrefix(s, "studio_")
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// NormalizarIdentidade deriva Nome, Slug, Cookie, Pacote e valida categoria de palavra unica.
func NormalizarIdentidade(nomeBruto, categoria string) (IdentidadeApp, error) {
	cat, err := validarPalavraUnica(categoria, "categoria")
	if err != nil {
		return IdentidadeApp{}, err
	}
	termo, err := extrairPalavraStudio(nomeBruto)
	if err != nil {
		return IdentidadeApp{}, err
	}
	palavraASCII := strings.ToLower(removerAcentosASCII(termo))
	if !somenteAlfanumerico(palavraASCII) {
		return IdentidadeApp{}, fmt.Errorf("%w: termo %q invalido", ErrTaxonomiaInvalida, nomeBruto)
	}
	nomeExibicao := formatarPalavraStudio(termo)
	return IdentidadeApp{
		Nome:       "Studio " + nomeExibicao,
		Palavra:    palavraASCII,
		Slug:       "studio-" + palavraASCII,
		Cookie:     "studio_" + palavraASCII + "_session",
		Pacote:     "studio-" + palavraASCII + ".zip",
		Subdominio: palavraASCII,
		Categoria:  cat,
	}, nil
}

func extrairPalavraStudio(nomeBruto string) (string, error) {
	limpo := strings.TrimSpace(nomeBruto)
	if limpo == "" {
		return "", fmt.Errorf("%w: nome vazio", ErrTaxonomiaInvalida)
	}
	lower := strings.ToLower(limpo)
	for _, pref := range []string{"studio ", "studio-", "studio_"} {
		if strings.HasPrefix(lower, pref) {
			limpo = strings.TrimSpace(limpo[len(pref):])
			break
		}
	}
	return validarPalavraUnica(limpo, "nome")
}

func validarPalavraUnica(valor, campo string) (string, error) {
	v := strings.TrimSpace(valor)
	if v == "" {
		return "", fmt.Errorf("%w: %s vazio", ErrTaxonomiaInvalida, campo)
	}
	for _, r := range v {
		if unicode.IsSpace(r) || r == '-' || r == '_' || r == '/' {
			return "", fmt.Errorf("%w: %s %q deve ter palavra unica", ErrTaxonomiaInvalida, campo, v)
		}
	}
	return v, nil
}

func formatarPalavraStudio(termo string) string {
	if termo == strings.ToUpper(termo) {
		return termo
	}
	runas := []rune(termo)
	runas[0] = unicode.ToUpper(runas[0])
	return string(runas)
}

func somenteAlfanumerico(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')) {
			return false
		}
	}
	return true
}

func removerAcentosASCII(s string) string {
	replacer := strings.NewReplacer(
		"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
		"é", "e", "è", "e", "ê", "e", "ë", "e",
		"í", "i", "ì", "i", "î", "i", "ï", "i",
		"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
		"ú", "u", "ù", "u", "û", "u", "ü", "u",
		"ç", "c", "ñ", "n",
		"Á", "A", "À", "A", "Â", "A", "Ã", "A", "Ä", "A",
		"É", "E", "È", "E", "Ê", "E", "Ë", "E",
		"Í", "I", "Ì", "I", "Î", "I", "Ï", "I",
		"Ó", "O", "Ò", "O", "Ô", "O", "Õ", "O", "Ö", "O",
		"Ú", "U", "Ù", "U", "Û", "U", "Ü", "U",
		"Ç", "C", "Ñ", "N",
	)
	return replacer.Replace(s)
}
