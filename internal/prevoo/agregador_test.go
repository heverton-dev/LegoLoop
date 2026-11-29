package prevoo_test

import (
	"context"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/prevoo"
)

func TestExecutarPreVooAgregado_SemRepeticaoEComTempoAbaixo300ms(t *testing.T) {
	lista1 := []dag.Requisito{
		{Nome: "ffmpeg", Obrigatorio: false, Deteccao: dag.Deteccao{Tipo: "binario_no_path", Alvo: "ffmpeg"}},
		{Nome: "legoloop", Obrigatorio: true, Deteccao: dag.Deteccao{Tipo: "binario_no_path", Alvo: "legoloop"}},
	}
	lista2 := []dag.Requisito{
		{Nome: "ffmpeg", Obrigatorio: true, Deteccao: dag.Deteccao{Tipo: "binario_no_path", Alvo: "ffmpeg"}},
		{Nome: "node", Obrigatorio: false, Deteccao: dag.Deteccao{Tipo: "binario_no_path", Alvo: "node"}},
	}
	lista3 := []dag.Requisito{
		{Nome: "legoloop", Obrigatorio: true, Deteccao: dag.Deteccao{Tipo: "binario_no_path", Alvo: "legoloop"}},
		{Nome: "python", Obrigatorio: false, Deteccao: dag.Deteccao{Tipo: "binario_no_path", Alvo: "python"}},
	}

	det := &mockDetector{
		binarios: map[string]bool{"ffmpeg": true, "legoloop": true, "node": true, "python": true},
	}

	cfg := prevoo.Config{
		SO:       "linux",
		Detector: det,
	}

	inicio := time.Now()
	res, err := prevoo.ExecutarPreVooAgregado(context.Background(), cfg, lista1, lista2, lista3)
	duracao := time.Since(inicio)

	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if duracao > 300*time.Millisecond {
		t.Errorf("duração %v excedeu limite de 300 ms", duracao)
	}
	if len(res.Itens) != 4 {
		t.Fatalf("esperado 4 itens únicos, obteve %d", len(res.Itens))
	}
	nomesEsperados := []string{"ffmpeg", "legoloop", "node", "python"}
	for i, nome := range nomesEsperados {
		if res.Itens[i].Nome != nome {
			t.Errorf("item %d esperado %s, obteve %s", i, nome, res.Itens[i].Nome)
		}
	}
}

func TestExecutarPreVooAgregado_StopGateUnico(t *testing.T) {
	lista1 := []dag.Requisito{
		{
			Nome:        "pacote_ausente",
			Obrigatorio: true,
			Deteccao:    dag.Deteccao{Tipo: "binario_no_path", Alvo: "pacote_ausente"},
			Instalacao:  dag.Instalacao{Linux: "apt install pacote_ausente"},
		},
	}
	lista2 := []dag.Requisito{
		{
			Nome:        "pacote_ausente",
			Obrigatorio: true,
			Deteccao:    dag.Deteccao{Tipo: "binario_no_path", Alvo: "pacote_ausente"},
			Instalacao:  dag.Instalacao{Linux: "apt install pacote_ausente"},
		},
	}

	det := &mockDetector{binarios: map[string]bool{}}
	perg := &mockPerguntador{respostas: []string{"0"}}

	cfg := prevoo.Config{
		SO:          "linux",
		Detector:    det,
		Perguntador: perg,
	}

	_, err := prevoo.ExecutarPreVooAgregado(context.Background(), cfg, lista1, lista2)
	if err == nil {
		t.Fatal("esperava erro de cancelamento pelo Stop-Gate")
	}
	if len(perg.perguntas) != 1 {
		t.Errorf("Stop-Gate deveria ser acionado exatamente 1 vez, foi %d", len(perg.perguntas))
	}
}
