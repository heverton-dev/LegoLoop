package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/dag"
)

// relatarNivel imprime o nível calculado pela composição e os avisos de divergência. Nunca falha o validate:
// o nível é informação, e o DAG legado sem filho encontrado só gera aviso.
func relatarNivel(d Deps, path string, p *dag.DAG) {
	res := resolvedorDeProcessos(path)
	nivel, err := dag.CalcularNivel(p.Nodes, res)
	if err != nil {
		fmt.Fprintf(d.Stderr, "aviso: nivel não calculado: %v\n", err)
		return
	}
	fmt.Fprintf(d.Stdout, "nivel: %s\n", nivel)
	if p.Nivel != "" && p.Nivel != nivel {
		fmt.Fprintf(d.Stderr, "aviso: nivel declarado %s, calculado %s\n", p.Nivel, nivel)
	}
	etapas, err := dag.ContarEtapas(p.Nodes, res)
	if err != nil {
		fmt.Fprintf(d.Stderr, "aviso: etapas não contadas: %v\n", err)
		return
	}
	if faixa := dag.FaixaPorEtapas(etapas); faixa != nivel {
		fmt.Fprintf(d.Stderr, "aviso: %d etapas pedem a faixa %s, mas o nivel calculado é %s\n", etapas, faixa, nivel)
	}
}

// resolvedorDeProcessos lê o filho de um nó subprocesso em <processos>/<ref>/, onde <processos> é a pasta
// que contém a pasta do DAG validado; a pasta ./processos do diretório atual é o plano B.
func resolvedorDeProcessos(path string) dag.Resolver {
	bases := []string{"processos"}
	if abs, err := filepath.Abs(path); err == nil {
		bases = append([]string{filepath.Dir(filepath.Dir(abs))}, bases...)
	}
	return func(ref string) ([]dag.Node, error) {
		if !filepath.IsLocal(ref) || filepath.Base(ref) != ref {
			return nil, fmt.Errorf("ref %q fora do acervo", ref)
		}
		for _, base := range bases {
			for _, arquivo := range []string{caminhos.ArquivoDAG, caminhos.ArquivoProcessoDAG} {
				nos, achou, err := lerNosDoFilho(filepath.Join(base, ref, arquivo))
				if err != nil {
					return nil, err
				}
				if achou {
					return nos, nil
				}
			}
		}
		return nil, fmt.Errorf("processo %q não encontrado", ref)
	}
}

// lerNosDoFilho devolve os nós do DAG filho; achou=false quando o arquivo não existe.
func lerNosDoFilho(caminho string) (nos []dag.Node, achou bool, err error) {
	raw, err := os.ReadFile(caminho)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	filho, err := dag.Parse(raw)
	if err != nil {
		return nil, false, fmt.Errorf("DAG filho %s inválido: %w", caminho, err)
	}
	return filho.Nodes, true, nil
}
