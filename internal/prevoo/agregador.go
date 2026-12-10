package prevoo

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/dagbruto"
)

// AgregarRequisitos consolida listas de requisitos em um conjunto único ordenado por nome.
func AgregarRequisitos(listas ...[]dag.Requisito) []dag.Requisito {
	mapa := make(map[string]dag.Requisito)
	for _, lista := range listas {
		for _, r := range lista {
			existente, ok := mapa[r.Nome]
			if !ok {
				mapa[r.Nome] = r
				continue
			}
			if r.Obrigatorio {
				existente.Obrigatorio = true
				mapa[r.Nome] = existente
			}
		}
	}
	return ordenarRequisitos(mapa)
}

func ordenarRequisitos(mapa map[string]dag.Requisito) []dag.Requisito {
	chaves := make([]string, 0, len(mapa))
	for k := range mapa {
		chaves = append(chaves, k)
	}
	sort.Strings(chaves)
	out := make([]dag.Requisito, 0, len(chaves))
	for _, k := range chaves {
		out = append(out, mapa[k])
	}
	return out
}

// ExecutarPreVooAgregado roda o pré-voo hermético sobre os requisitos consolidados
// de múltiplos Processos, sem repetição, tempo <= 300 ms e mesmo Stop-Gate.
func ExecutarPreVooAgregado(ctx context.Context, cfg Config, listas ...[]dag.Requisito) (Resultado, error) {
	cfg.Requisitos = AgregarRequisitos(listas...)
	return Executar(ctx, cfg)
}

// CarregarRequisitosDeDAGs lê os requisitos de arquivos DAG nos caminhos informados.
func CarregarRequisitosDeDAGs(caminhos ...string) ([]dag.Requisito, error) {
	var listas [][]dag.Requisito
	for _, cam := range caminhos {
		b, err := os.ReadFile(cam)
		if err != nil {
			return nil, fmt.Errorf("prevoo: ler dag %s: %w", cam, err)
		}
		b, err = dagbruto.DoLegado(b)
		if err != nil {
			return nil, fmt.Errorf("prevoo: ler v5 %s: %w", cam, err)
		}
		var d dag.DAG
		if err := json.Unmarshal(b, &d); err != nil {
			return nil, fmt.Errorf("prevoo: parse dag %s: %w", cam, err)
		}
		listas = append(listas, d.Requisitos)
	}
	return AgregarRequisitos(listas...), nil
}

// SlugsProcessosVideoAnimado devolve os slugs dos 14 Processos do legoloop-video-animado.
func SlugsProcessosVideoAnimado() []string {
	return []string{
		"legoloop-video-roteiro-entrevista", "legoloop-video-roteiro-descoberta", "legoloop-video-roteiro-redacao",
		"legoloop-video-ativos-elenco", "legoloop-video-ativos-cenarios", "legoloop-video-ativos-storyboard",
		"legoloop-video-render-voz", "legoloop-video-render-timeline", "legoloop-video-render-mix", "legoloop-video-render-cortes",
		"legoloop-video-distribuicao-revisao", "legoloop-video-distribuicao-vitrine", "legoloop-video-distribuicao-agenda", "legoloop-video-distribuicao-aprendizado",
	}
}

// CarregarRequisitosVideoAnimado lê os requisitos dos 14 Processos de vídeo a partir de raiz.
func CarregarRequisitosVideoAnimado(raiz string) ([]dag.Requisito, error) {
	slugs := SlugsProcessosVideoAnimado()
	lista := make([]string, 0, len(slugs))
	for _, slug := range slugs {
		lista = append(lista, filepath.Join(raiz, "processos", slug, caminhos.ArquivoDAG))
	}
	return CarregarRequisitosDeDAGs(lista...)
}
