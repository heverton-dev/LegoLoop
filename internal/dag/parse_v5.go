package dag

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

// ErrMajor5 indica um documento DAG IR-First de major 5. Esse documento não vira *DAG:
// o adaptador para o runtime pertence à Fase 5. A leitura tipada é ParseV5.
var ErrMajor5 = errors.New("dag: documento de major 5 não vira *DAG; use ParseV5")

// ehMajor5 informa se o campo version do objeto raiz é um texto que começa com "5.".
// Entrada que não é JSON de objeto devolve false e segue o caminho legado.
func ehMajor5(data []byte) bool {
	var raiz struct {
		Version any `json:"version"`
	}
	if json.Unmarshal(data, &raiz) != nil {
		return false
	}
	v, ok := raiz.Version.(string)
	return ok && strings.HasPrefix(v, "5.")
}

// erroMajor5 valida o documento pelo pacote v5 e devolve ErrMajor5 junto com os erros das regras.
func erroMajor5(data []byte) error {
	_, err := v5.Decodificar(data)
	return errors.Join(ErrMajor5, err)
}

// ParseV5 lê um documento DAG IR-First v5 e devolve a versão tipada.
// Documento reprovado devolve erro compatível com errors.Is para cada código de regra.
func ParseV5(data []byte) (*v5.Document, error) {
	if len(data) > MaxDAGBytes {
		return nil, fmt.Errorf("dag: contrato excede %d bytes", MaxDAGBytes)
	}
	return v5.Decodificar(data)
}
