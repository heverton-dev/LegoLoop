package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/migrar"
)

const usoMigrarV5 = "uso: legoloop migrar-v5 inventario [--raiz .] [--saida arquivo]\n" +
	"     legoloop migrar-v5 <slug> --dry-run [--dir processos] [--saida pasta]\n" +
	"     legoloop migrar-v5 <slug> --gravar [--regravar] [--dir processos]\n" +
	"     legoloop migrar-v5 <slug> --swap [--dir processos]\n" +
	"     legoloop migrar-v5 <slug> --reverter [--dir processos]\n" +
	"     legoloop migrar-v5 onda <0|1|2|3> [--dir processos] [--gravar [--regravar]]\n" +
	"     legoloop migrar-v5 onda <0|1|2|3> --swap|--reverter [--dir processos]\n"

// runMigrarV5 despacha o comando migrar-v5. Códigos: 0 aceito, 1 reprovou, 2 uso errado.
func runMigrarV5(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usoMigrarV5)
		return 2
	}
	if args[0] == "inventario" {
		return runMigrarV5Inventario(args[1:], stdout, stderr)
	}
	if args[0] == "onda" {
		return runMigrarV5Onda(args[1:], stdout, stderr)
	}
	return runMigrarV5Dry(args[0], args[1:], stdout, stderr)
}

// runMigrarV5Dry propõe o v5 de um Processo sem gravar em processos/. Código 1 quando não aceita.
func runMigrarV5Dry(slug string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("migrar-v5 "+slug, flag.ContinueOnError)
	fs.SetOutput(stderr)
	dryRun := fs.Bool("dry-run", true, "só propõe; neste ciclo é o único modo")
	dir := fs.String("dir", caminhos.DirProcessos, "diretório raiz dos processos")
	saida := fs.String("saida", "", "pasta onde gravar <slug>.v5.json")
	gravar := fs.Bool("gravar", false, "grava o v5 e ids.v5.json ao lado do legado")
	regravar := fs.Bool("regravar", false, "com --gravar, troca o v5 antigo e guarda o original em .legoloop-bak")
	swap := fs.Bool("swap", false, "move o legado para .legoloop-bak/ e põe o v5 no nome do legado")
	reverter := fs.Bool("reverter", false, "desfaz o --swap")
	if err := fs.Parse(args); err != nil || modosInvalidos(*dryRun, *gravar, *regravar, *swap, *reverter) {
		fmt.Fprint(stderr, usoMigrarV5)
		return 2
	}
	if *swap || *reverter {
		return trocarUmProcesso(*dir, slug, *reverter, stdout, stderr)
	}
	if *gravar {
		return gravarUmProcesso(*dir, slug, *regravar, stdout, stderr)
	}
	rel, doc, err := migrar.SimularV5(*dir, slug)
	if err != nil {
		fmt.Fprintf(stderr, "erro ao simular %s: %v\n", slug, err)
		return 1
	}
	if *saida != "" && doc != nil {
		if err := gravarProposta(*saida, slug, doc); err != nil {
			fmt.Fprintf(stderr, "erro ao gravar a proposta: %v\n", err)
			return 1
		}
	}
	b, _ := json.MarshalIndent(rel, "", "  ")
	fmt.Fprintf(stdout, "%s\n", b)
	if !rel.Aceito {
		return 1
	}
	return 0
}

// modosInvalidos recusa combinações de flags: no máximo um modo de escrita, e --regravar só com --gravar.
func modosInvalidos(dryRun, gravar, regravar, swap, reverter bool) bool {
	escritas := 0
	for _, ativo := range []bool{gravar, swap, reverter} {
		if ativo {
			escritas++
		}
	}
	return escritas > 1 || (escritas == 0 && !dryRun) || (regravar && !gravar)
}

// trocarUmProcesso faz o swap ou o reverter. Código 1 em recusa; nada é movido nesse caso.
func trocarUmProcesso(dir, slug string, reverter bool, stdout, stderr io.Writer) int {
	acao, feito := "swap", migrar.SwapV5
	if reverter {
		acao, feito = "reverter", migrar.ReverterV5
	}
	if err := feito(dir, slug); err != nil {
		fmt.Fprintf(stderr, "erro no %s de %s: %v\n", acao, slug, err)
		return 1
	}
	fmt.Fprintf(stdout, "%s concluído para %s\n", acao, slug)
	return 0
}

// gravarUmProcesso grava o v5 ao lado do legado e imprime o relatório. Código 1 em reprovação ou conflito.
func gravarUmProcesso(dir, slug string, regravar bool, stdout, stderr io.Writer) int {
	rel, err := gravarOuRegravar(dir, slug, regravar)
	b, _ := json.MarshalIndent(rel, "", "  ")
	fmt.Fprintf(stdout, "%s\n", b)
	if err != nil {
		fmt.Fprintf(stderr, "erro ao gravar %s: %v\n", slug, err)
		return 1
	}
	return 0
}

// gravarOuRegravar grava ao lado do legado; com regravar troca o v5 antigo e guarda o original.
func gravarOuRegravar(dir, slug string, regravar bool) (migrar.RelatorioV5, error) {
	if regravar {
		return migrar.RegravarV5(dir, slug)
	}
	return migrar.GravarV5(dir, slug)
}

func gravarProposta(pasta, slug string, doc []byte) error {
	if err := os.MkdirAll(pasta, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(pasta, slug+".v5.json"), doc, 0o644)
}

func runMigrarV5Inventario(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("migrar-v5 inventario", flag.ContinueOnError)
	fs.SetOutput(stderr)
	raiz := fs.String("raiz", ".", "raiz do repositório")
	saida := fs.String("saida", "", "arquivo de saída (padrão: saída padrão)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	inv, err := migrar.GerarInventario(*raiz)
	if err != nil {
		fmt.Fprintf(stderr, "erro ao gerar o inventário: %v\n", err)
		return 1
	}
	b, err := json.MarshalIndent(inv, "", "  ")
	if err != nil {
		fmt.Fprintf(stderr, "erro ao codificar o inventário: %v\n", err)
		return 1
	}
	return emitirInventario(append(b, '\n'), *saida, stdout, stderr)
}

func emitirInventario(b []byte, saida string, stdout, stderr io.Writer) int {
	if saida == "" {
		_, _ = stdout.Write(b)
		return 0
	}
	if err := os.WriteFile(saida, b, 0o644); err != nil {
		fmt.Fprintf(stderr, "erro ao gravar %s: %v\n", saida, err)
		return 1
	}
	fmt.Fprintf(stdout, "inventário gravado em %s\n", saida)
	return 0
}
