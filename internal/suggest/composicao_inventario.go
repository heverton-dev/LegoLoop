package suggest

import (
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/matriz"
	"github.com/heverton-dev/LegoLoop/internal/processo"
)

// CarregarDepsComposicao lê registry_matrix.json e os processos do cofre para montar DepsComposicao.
func CarregarDepsComposicao(vault string) (DepsComposicao, error) {
	reg, err := matriz.LerRegistro(filepath.Join(vault, "registry_matrix.json"))
	if err != nil {
		return DepsComposicao{}, err
	}
	pecas := make([]PecaInventariada, 0, len(reg.Entradas))
	for _, e := range reg.Entradas {
		pecas = append(pecas, EntradaParaPeca(e))
	}
	procs, _ := processo.ProcessosDoCofre(vault)
	existentes := make([]ProcessoExistente, 0, len(procs))
	for _, p := range procs {
		ids := make([]string, 0, len(p.Etapas))
		for _, et := range p.Etapas {
			ids = append(ids, et.ID)
		}
		existentes = append(existentes, ProcessoExistente{Nome: p.Nome, Pecas: ids})
	}
	return DepsComposicao{Pecas: pecas, Existentes: existentes}, nil
}

// EntradaParaPeca converte uma entrada da matriz em PecaInventariada sem misturar etapas genéricas quando há casos de uso.
func EntradaParaPeca(e matriz.Entrada) PecaInventariada {
	id := strings.TrimSpace(e.Nome)
	if id == "" {
		id = e.Ref
	}
	rep := e.Rating.TotalScore
	if rep <= 0 {
		rep = 0.5
	}
	p := PecaInventariada{
		ID:        id,
		Nome:      e.Nome,
		Reputacao: rep,
		TemGate:   true,
	}
	if e.Perfil != nil {
		if len(e.Perfil.CasosDeUso) > 0 {
			p.Tags = append(p.Tags, e.Perfil.CasosDeUso...)
		} else {
			p.Tags = append(p.Tags, e.Perfil.Etapas...)
		}
		p.Descricao = strings.Join(e.Perfil.CasosDeUso, " ")
		if len(e.Perfil.Consome) > 0 {
			p.Entrada = e.Perfil.Consome[0]
		}
		if len(e.Perfil.Produz) > 0 {
			p.Saida = e.Perfil.Produz[0]
		}
	}
	if e.ContratoIO != nil && p.Saida == "" && len(e.ContratoIO.Sai) > 0 {
		p.Saida = e.ContratoIO.Sai[0]
	}
	return p
}
