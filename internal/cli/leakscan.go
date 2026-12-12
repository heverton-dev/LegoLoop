package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/heverton-dev/LegoLoop/internal/leakscan"
)

// cmdLeakScan lista os arquivos que guardam segredos em texto puro. Nunca imprime o valor.
func cmdLeakScan(_ context.Context, args []string, d Deps) int {
	fs := flag.NewFlagSet("leak-scan", flag.ContinueOnError)
	fs.SetOutput(d.Stderr)
	jsonOut := fs.Bool("json", false, "saída em JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	pastas := fs.Args()
	if len(pastas) == 0 {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(d.Stderr, "erro: %v\n", err)
			return 1
		}
		pastas = []string{filepath.Join(home, ".claude", "projects")}
	}
	achados, err := leakscan.Escanear(pastas)
	if err != nil {
		fmt.Fprintf(d.Stderr, "erro: %v\n", err)
		return 1
	}
	if *jsonOut {
		enc := json.NewEncoder(d.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(achados); err != nil {
			fmt.Fprintf(d.Stderr, "erro: %v\n", err)
			return 1
		}
	} else {
		for _, a := range achados {
			fmt.Fprintf(d.Stdout, "%s (%d bytes)\n", a.Caminho, a.Bytes)
			for _, x := range a.Achados {
				fmt.Fprintf(d.Stdout, "  %s: %d ocorrências, %d distintos, hash %v\n", x.Tipo, x.Ocorrencias, x.Distintos, x.Hashes)
			}
		}
		fmt.Fprintf(d.Stdout, "%d arquivos com segredos em texto puro.\n", len(achados))
	}
	if len(achados) > 0 {
		return 1
	}
	return 0
}
