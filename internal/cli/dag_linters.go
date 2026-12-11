package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"context"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

const dagUso = `uso: legoloop dag linters --auditar [--raiz DIR] [--json]
     legoloop dag linters --executar --dag ARQ.json --no ID [--raiz DIR] [ARGS...]
     legoloop dag executar iniciar|proximos|status|abrir|aprovar|concluir --dag ARQ.json --run ID (veja dag executar sem argumento)
     legoloop dag executar guardar [--dir DIR] < payload.json   (gancho Stop do porteiro)

  linters --auditar   lista os nós agênticos dos DAGs v5 de processos/ sem linter determinístico válido (só lê, não altera arquivo)
  linters --executar  roda os linters do nó e bloqueia o nó (código 1) se algum reprovar; a auditoria sai em JSON, um evento por linha
                      ARGS vão ao fim de cada comando de linter e valem a partir de --raiz
`

// nomeDagAcervo é o nome do DAG de cada Processo em processos/<slug>/.
const nomeDagAcervo = "pipe" + "line.dag.json"

// lacunaLinter descreve um nó agêntico sem linter determinístico válido.
type lacunaLinter struct {
	Processo string `json:"processo"`
	No       string `json:"no"`
	Versao   string `json:"versao"`
	Motivo   string `json:"motivo"`
}

// relatorioLinters resume a auditoria do acervo.
type relatorioLinters struct {
	DAGs      int            `json:"dags"`
	Agenticos int            `json:"agenticos"`
	Lacunas   []lacunaLinter `json:"lacunas"`
}

// cmdDag atende o grupo `legoloop dag`. Hoje só existe o subcomando linters, com --auditar e --executar.
func cmdDag(ctx context.Context, args []string, d Deps) int {
	if len(args) > 0 && args[0] == "executar" {
		return cmdDagExecutar(ctx, args[1:], d)
	}
	if len(args) == 0 || args[0] != "linters" {
		fmt.Fprint(d.Stderr, dagUso)
		return 2
	}
	fs := newFlags("dag linters", d)
	auditar := fs.Bool("auditar", false, "lista os nós agênticos sem linter")
	executar := fs.Bool("executar", false, "roda os linters de um nó e bloqueia o nó se algum reprovar")
	arqDag := fs.String("dag", "", "arquivo do DAG v5 (com --executar)")
	no := fs.String("no", "", "id do nó (com --executar)")
	raiz := fs.String("raiz", ".", "diretório raiz do repositório")
	asJSON := fs.Bool("json", false, "emite o relatório em JSON")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if *executar && !*auditar {
		return dagExecutar(ctx, d, opcoesDagExecutar{dag: *arqDag, no: *no, raiz: *raiz, extras: fs.Args()})
	}
	if !*auditar {
		fmt.Fprint(d.Stderr, dagUso)
		return 2
	}
	rel, err := auditarLinters(*raiz)
	if err != nil {
		return fail(d, err)
	}
	return imprimirRelatorioLinters(d, rel, *asJSON)
}

// imprimirRelatorioLinters escreve o relatório da auditoria em JSON ou em texto.
func imprimirRelatorioLinters(d Deps, rel relatorioLinters, asJSON bool) int {
	if asJSON {
		return printJSON(d, rel)
	}
	for _, l := range rel.Lacunas {
		fmt.Fprintf(d.Stdout, "%s\t%s\t%s\t%s\n", l.Processo, l.No, l.Versao, l.Motivo)
	}
	fmt.Fprintf(d.Stdout, "%d nós agênticos sem linter em %d DAGs v5 (%d nós agênticos no total)\n", len(rel.Lacunas), rel.DAGs, rel.Agenticos)
	return 0
}

// auditarLinters lê cada processos/*/ e lista os nós agênticos sem linter válido. Não escreve nada.
func auditarLinters(raiz string) (relatorioLinters, error) {
	rel := relatorioLinters{Lacunas: []lacunaLinter{}}
	arquivos, err := filepath.Glob(filepath.Join(raiz, "processos", "*", nomeDagAcervo))
	if err != nil {
		return rel, err
	}
	sort.Strings(arquivos)
	for _, arq := range arquivos {
		dados, err := os.ReadFile(arq)
		if err != nil {
			return rel, err
		}
		if !versaoMaior5(dados) {
			continue
		}
		if err := auditarDag(&rel, filepath.Base(filepath.Dir(arq)), dados); err != nil {
			return rel, fmt.Errorf("%s: %w", arq, err)
		}
	}
	return rel, nil
}

func auditarDag(rel *relatorioLinters, processo string, dados []byte) error {
	var doc struct {
		Version string    `json:"version"`
		Nodes   []v5.Node `json:"nodes"`
	}
	if err := json.Unmarshal(dados, &doc); err != nil {
		return err
	}
	rel.DAGs++
	for _, n := range doc.Nodes {
		if !v5.NoAgenticoDecl(n) {
			continue
		}
		rel.Agenticos++
		if motivo := motivoSemLinter(n.Linters); motivo != "" {
			rel.Lacunas = append(rel.Lacunas, lacunaLinter{Processo: processo, No: n.ID, Versao: doc.Version, Motivo: motivo})
		}
	}
	return nil
}

// motivoSemLinter devolve vazio quando a lista tem ao menos 1 id e todos estão no cadastro.
func motivoSemLinter(ids []string) string {
	if len(ids) == 0 {
		return "sem_linter"
	}
	for _, id := range ids {
		if _, ok := v5.LinterPorID(id); !ok {
			return "linter_desconhecido"
		}
	}
	return ""
}
