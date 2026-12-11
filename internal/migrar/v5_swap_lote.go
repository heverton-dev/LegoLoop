package migrar

import (
	"errors"
	"fmt"
)

// ResultadoLoteV5 resume um lote: Feitos mudaram de estado nesta chamada, JaFeitos já estavam no
// estado pedido e Revertidos foram desfeitos porque outro slug do lote falhou.
type ResultadoLoteV5 struct {
	Feitos     []string
	JaFeitos   []string
	Revertidos []string
}

// SwapLoteV5 troca os slugs em ordem. É tudo ou nada: se um slug falha, desfaz os que este lote
// trocou, na ordem inversa, e devolve o erro com o slug. Slug já trocado conta como já feito.
func SwapLoteV5(dir string, slugs []string) (ResultadoLoteV5, error) {
	return rodarLoteV5(dir, slugs, SwapV5, ReverterV5, jaTrocadoV5)
}

// ReverterLoteV5 desfaz o swap dos slugs em ordem, também tudo ou nada. Slug já no legado conta como já feito.
func ReverterLoteV5(dir string, slugs []string) (ResultadoLoteV5, error) {
	return rodarLoteV5(dir, slugs, ReverterV5, SwapV5, func(d, s string) bool { return !jaTrocadoV5(d, s) })
}

// jaTrocadoV5 vale quando o backup existe e o v5 não está mais ao lado do legado.
func jaTrocadoV5(dir, slug string) bool {
	c := caminhosDoSwap(dir, slug)
	return existe(c.backup) && !existe(c.v5)
}

func rodarLoteV5(dir string, slugs []string, agir, desfazer func(string, string) error, jaFeito func(string, string) bool) (ResultadoLoteV5, error) {
	var r ResultadoLoteV5
	for _, s := range slugs {
		if jaFeito(dir, s) {
			r.JaFeitos = append(r.JaFeitos, s)
			continue
		}
		if err := agir(dir, s); err != nil {
			return desfazerLoteV5(dir, r, desfazer, fmt.Errorf("lote: %s: %w", s, err))
		}
		r.Feitos = append(r.Feitos, s)
	}
	return r, nil
}

// desfazerLoteV5 desfaz o que o lote fez, do último para o primeiro, e junta os erros da reversão à causa.
func desfazerLoteV5(dir string, r ResultadoLoteV5, desfazer func(string, string) error, causa error) (ResultadoLoteV5, error) {
	for i := len(r.Feitos) - 1; i >= 0; i-- {
		if err := desfazer(dir, r.Feitos[i]); err != nil {
			causa = errors.Join(causa, fmt.Errorf("desfazer %s: %w", r.Feitos[i], err))
			continue
		}
		r.Revertidos = append(r.Revertidos, r.Feitos[i])
	}
	r.Feitos = nil
	return r, causa
}
