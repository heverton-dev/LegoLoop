package migrar

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/processo"
)

// motivoPequeno é o motivo registrado (D8) para estes Processos ficarem fora das ondas.
const motivoPequeno = "pequeno demais para o DAG v5 (mínimo 3 etapas)"

// pequenosForaDeOnda é a lista fixa dos 23 Processos que não migram para o v5.
// Se a lista mudar, o teste falha e obriga a registrar a mudança.
var pequenosForaDeOnda = []string{
	"legoloop-canonizar",
	"legoloop-design-ui",
	"legoloop-especificacao",
	"legoloop-fabricar-peca-unica",
	"legoloop-planejamento",
	"legoloop-studio-creator",
	"legoloop-studio-deploy",
	"legoloop-video-ativos-cenarios",
	"legoloop-video-ativos-elenco",
	"legoloop-video-ativos-storyboard",
	"legoloop-video-distribuicao-agenda",
	"legoloop-video-distribuicao-aprendizado",
	"legoloop-video-distribuicao-revisao",
	"legoloop-video-distribuicao-vitrine",
	"legoloop-video-rea-relatorio",
	"legoloop-video-rea-transcrever",
	"legoloop-video-render-cortes",
	"legoloop-video-render-mix",
	"legoloop-video-render-timeline",
	"legoloop-video-render-voz",
	"legoloop-video-roteiro-descoberta",
	"legoloop-video-roteiro-entrevista",
	"legoloop-video-roteiro-redacao",
}

// slugsSemV5NoAcervo devolve os Processos com DAG legado e sem v5 gravado.
func slugsSemV5NoAcervo(t *testing.T) []string {
	t.Helper()
	legados, err := filepath.Glob(filepath.Join(raizRepositorio, "processos", "*", nomeDagProcesso))
	if err != nil {
		t.Fatal(err)
	}
	var slugs []string
	for _, l := range legados {
		pasta := filepath.Dir(l)
		if temV5(pasta) {
			continue
		}
		slugs = append(slugs, filepath.Base(pasta))
	}
	slices.Sort(slugs)
	return slugs
}

func TestPequenosForaDeOnda(t *testing.T) {
	obtidos := slugsSemV5NoAcervo(t)
	esperados := slices.Clone(pequenosForaDeOnda)
	slices.Sort(esperados)
	if !slices.Equal(obtidos, esperados) {
		t.Fatalf("a lista de pequenos mudou.\nesperados (%d): %v\nobtidos (%d): %v", len(esperados), esperados, len(obtidos), obtidos)
	}
}

func TestPequenosSaoPequenosDeVerdade(t *testing.T) {
	for _, slug := range pequenosForaDeOnda {
		dados, err := os.ReadFile(filepath.Join(raizRepositorio, "processos", slug, nomeDagProcesso))
		if err != nil {
			t.Fatalf("%s: %v", slug, err)
		}
		d, err := dag.Ler(dados)
		if err != nil {
			t.Fatalf("%s: %v", slug, err)
		}
		if _, _, err := MontarDocumentoV5(*d); !errors.Is(err, processo.ErrV5Pequeno) {
			t.Errorf("%s: esperava ErrV5Pequeno (%s), veio %v (nós: %d)", slug, motivoPequeno, err, len(d.Nodes))
		}
	}
}
