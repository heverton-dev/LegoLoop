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
	if err := fs.Parse(args[1:]); err != nil || (*regravar && !*gravar) {
		return 2
	}
	slugs, err := slugsDaOnda(args[0], filepath.Dir(*dir))
	if err != nil {
		fmt.Fprintf(stderr, "%v\n", err)
		return 2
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
