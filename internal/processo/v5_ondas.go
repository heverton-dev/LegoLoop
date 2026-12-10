package processo

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	limiteMicroV5    = 7
	limiteStandardV5 = 18
	minimoEtapasV5   = 3
)

var dobraAcentosV5 = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ç", "c", "ñ", "n",
)

// slugV5 deixa o texto em minúsculas ASCII com sublinhado; vazio vira "etapa".
func slugV5(s string) string {
	var b strings.Builder
	sep := false
	for _, r := range dobraAcentosV5.Replace(strings.ToLower(s)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if sep && b.Len() > 0 {
				b.WriteByte('_')
			}
			sep = false
			b.WriteRune(r)
		} else {
			sep = true
		}
	}
	if b.Len() == 0 {
		return "etapa"
	}
	return b.String()
}

// prefixoNNV5 casa o prefixo nNN_ (2 ou 3 dígitos) que o ID legado já traz.
var prefixoNNV5 = regexp.MustCompile(`(?i)^n[0-9]{2,3}_`)

// idV5 monta o id do nó (nNN_slug). O índice (a partir de 1) garante unicidade; 3 dígitos se o processo passa de 99 etapas.
// O prefixo nNN_ do ID legado sai antes do slug, para não repetir o prefixo (D1 do ciclo 4).
func idV5(indice, total int, id string) string {
	largura := 2
	if total > 99 {
		largura = 3
	}
	return fmt.Sprintf("n%0*d_%s", largura, indice, slugV5(prefixoNNV5.ReplaceAllString(id, "")))
}

// ondasV5 dá a onda de cada etapa pelo id: raiz 0 e, nas demais, 1 mais a maior onda das dependências.
// Devolve também o número de ondas distintas.
func ondasV5(es []Etapa) (map[string]int, int) {
	deps := make(map[string][]string, len(es))
	for _, e := range es {
		deps[e.ID] = e.Depende
	}
	ondas := make(map[string]int, len(es))
	var de func(id string) int
	de = func(id string) int {
		if w, ok := ondas[id]; ok {
			return w
		}
		w := 0
		for _, d := range deps[id] {
			w = max(w, de(d)+1)
		}
		ondas[id] = w
		return w
	}
	total := 0
	for _, e := range es {
		total = max(total, de(e.ID)+1)
	}
	return ondas, total
}

// tierV5 escolhe o tier pela contagem de nós (micro 3 a 7, standard 8 a 18, enterprise 19 ou mais).
func tierV5(n int) string {
	switch {
	case n <= limiteMicroV5:
		return "micro"
	case n <= limiteStandardV5:
		return "standard"
	}
	return "enterprise"
}

// racionalV5 explica a escolha do tier com a contagem, a faixa e as ondas.
func racionalV5(n int, tier string, ondas int) string {
	var faixa string
	switch tier {
	case "micro":
		faixa = fmt.Sprintf("%d a %d", minimoEtapasV5, limiteMicroV5)
	case "standard":
		faixa = fmt.Sprintf("%d a %d", limiteMicroV5+1, limiteStandardV5)
	default:
		faixa = fmt.Sprintf("%d ou mais", limiteStandardV5+1)
	}
	return fmt.Sprintf("O processo tem %d etapas, uma por nó. O tier %s cobre a faixa de %s nós. As dependências formam %d ondas.", n, tier, faixa, ondas)
}
