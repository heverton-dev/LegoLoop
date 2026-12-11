package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/migrar"
)

// resumoOnda é a saída do subcomando onda.
type resumoOnda struct {
	Onda    string   `json:"onda"`
	Gravar  bool     `json:"gravar"`
	Total   int      `json:"total"`
	Aceitos int      `json:"aceitos"`
	Falhas  []string `json:"falhas"`
}

// runMigrarV5Onda escolhe os Processos da onda por regra mecânica e roda cada um.
// Sem --gravar só propõe. Códigos: 0 tudo aceito, 1 houve falha, 2 uso errado.
func runMigrarV5Onda(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usoMigrarV5)
		return 2
	}
	fs := flag.NewFlagSet("migrar-v5 onda", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", caminhos.DirProcessos, "diretório de processos (a raiz é o diretório pai)")
	gravar := fs.Bool("gravar", false, "grava o v5 ao lado do legado")
	regravar := fs.Bool("regravar", false, "com --gravar, troca o v5 antigo e guarda o original em .legoloop-bak")
	swap := fs.Bool("swap", false, "troca todos os Processos da onda: tudo ou nada")
	reverter := fs.Bool("reverter", false, "desfaz o --swap de todos os Processos da onda: tudo ou nada")
	if err := fs.Parse(args[1:]); err != nil || modosDeOndaInvalidos(*gravar, *regravar, *swap, *reverter) {
		return 2
	}
	slugs, err := slugsDaOnda(args[0], filepath.Dir(*dir))
	if err != nil {
		fmt.Fprintf(stderr, "%v\n", err)
		return 2
	}
	if *swap || *reverter {
		return rodarOndaTroca(args[0], slugs, *dir, *reverter, stdout)
	}
	resumo := rodarOnda(args[0], slugs, *dir, *gravar, *regravar)
	b, _ := json.MarshalIndent(resumo, "", "  ")
	fmt.Fprintf(stdout, "%s\n", b)
	if len(resumo.Falhas) > 0 {
		return 1
	}
	return 0
}

func slugsDaOnda(onda, raiz string) ([]string, error) {
	switch onda {
	case "0":
		piloto, err := migrar.SelecionarPiloto(raiz)
		if err != nil {
			return nil, err
		}
		return []string{piloto}, nil
	case "1":
		return migrar.SelecionarOndaUm(raiz)
	case "2":
		return migrar.SelecionarOndaDois(raiz)
	case "3":
		return migrar.SelecionarOndaTres(raiz)
	}
	return nil, fmt.Errorf("onda %q desconhecida: use 0, 1, 2 ou 3", onda)
}

func rodarOnda(onda string, slugs []string, dir string, gravar, regravar bool) resumoOnda {
	r := resumoOnda{Onda: onda, Gravar: gravar, Total: len(slugs), Falhas: []string{}}
	for _, s := range slugs {
		var rel migrar.RelatorioV5
		var err error
		if gravar {
			rel, err = gravarOuRegravar(dir, s, regravar)
		} else {
			rel, _, err = migrar.SimularV5(dir, s)
		}
		switch {
		case err != nil:
			r.Falhas = append(r.Falhas, s+": "+err.Error())
		case !rel.Aceito:
			r.Falhas = append(r.Falhas, s+": "+rel.Motivo)
		default:
			r.Aceitos++
		}
	}
	return r
}

// modosDeOndaInvalidos recusa --regravar sem --gravar e a mistura de --swap, --reverter e --gravar.
func modosDeOndaInvalidos(gravar, regravar, swap, reverter bool) bool {
	return (regravar && !gravar) || (swap && reverter) || ((swap || reverter) && gravar)
}

// resumoOndaTroca é a saída do subcomando onda com --swap ou --reverter.
type resumoOndaTroca struct {
	Onda       string   `json:"onda"`
	Total      int      `json:"total"`
	Feitos     []string `json:"feitos"`
	JaFeitos   []string `json:"ja_feitos"`
	Revertidos []string `json:"revertidos"`
	Falhas     []string `json:"falhas"`
}

// rodarOndaTroca troca ou reverte a onda inteira, tudo ou nada. Código 1 em falha; nada fica trocado pela metade.
func rodarOndaTroca(onda string, slugs []string, dir string, reverter bool, stdout io.Writer) int {
	lote := migrar.SwapLoteV5
	if reverter {
		lote = migrar.ReverterLoteV5
	}
	res, err := lote(dir, slugs)
	r := resumoOndaTroca{Onda: onda, Total: len(slugs), Feitos: listaOuVazia(res.Feitos),
		JaFeitos: listaOuVazia(res.JaFeitos), Revertidos: listaOuVazia(res.Revertidos), Falhas: []string{}}
	if err != nil {
		r.Falhas = append(r.Falhas, err.Error())
	}
	b, _ := json.MarshalIndent(r, "", "  ")
	fmt.Fprintf(stdout, "%s\n", b)
	if err != nil {
		return 1
	}
	return 0
}

func listaOuVazia(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}
