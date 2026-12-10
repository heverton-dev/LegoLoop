// Package dagbruto devolve o JSON legado de um DAG que pode estar em v5 no nome do arquivo legado.
// Serve aos leitores que decodificam o DAG sem validar (dag.Ler valida e mudaria o comportamento deles).
package dagbruto

import "github.com/heverton-dev/LegoLoop/internal/dag"

// DoLegado devolve o JSON legado reconstruído quando os bytes são um DAG v5.
// Qualquer outra entrada volta sem mudança, byte a byte, para o leitor decidir o que fazer.
func DoLegado(dados []byte) ([]byte, error) {
	doc, err := dag.ParseV5(dados)
	if err != nil {
		return dados, nil
	}
	return dag.JSONLegadoDeV5(doc)
}
