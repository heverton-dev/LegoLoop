package migrar

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// docPilotoV5 monta o v5 do piloto a partir do DAG legado, sem gravar nada.
func docPilotoV5(t *testing.T) []byte {
	t.Helper()
	piloto, err := SelecionarPiloto(raizRepositorio)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(caminhoDoLegado(filepath.Join(raizRepositorio, "processos", piloto)))
	if err != nil {
		t.Fatal(err)
	}
	var d dag.DAG
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	doc, _, err := MontarDocumentoV5(d)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// TestSentinelaV5 documenta o contrato de leitura: dag.Parse segue recusando o v5 do piloto
// e dag.Ler (o ponto único dos consumidores) lê o mesmo documento.
func TestSentinelaV5(t *testing.T) {
	doc := docPilotoV5(t)
	if _, err := dag.Parse(doc); !errors.Is(err, dag.ErrMajor5) {
		t.Fatalf("dag.Parse deveria recusar o v5 com ErrMajor5, veio %v: o bloqueio do swap mudou", err)
	}
	if _, err := dag.ParseV5(doc); err != nil {
		t.Errorf("dag.ParseV5 deveria ler o v5 do piloto: %v", err)
	}
	if _, err := dag.Ler(doc); err != nil {
		t.Errorf("dag.Ler deveria ler o v5 do piloto: %v", err)
	}
}
