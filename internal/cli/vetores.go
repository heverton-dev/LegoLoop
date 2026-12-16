package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/vetores"
)

func cmdVetores(_ context.Context, args []string, d Deps) int {
	if len(args) == 0 {
		return fail(d, errors.New("uso: legoloop vetores <indexar|buscar|cluster|telemetria|status> [opções]"))
	}
	sub := strings.ToLower(strings.TrimSpace(args[0]))
	rest := args[1:]

	switch sub {
	case "indexar":
		return runVetoresIndexar(rest, d)
	case "buscar":
		return runVetoresBuscar(rest, d)
	case "cluster":
		return runVetoresCluster(rest, d)
	case "telemetria":
		return runVetoresTelemetria(rest, d)
	case "status":
		return runVetoresStatus(rest, d)
	default:
		return fail(d, fmt.Errorf("subcomando vetores desconhecido: %s", sub))
	}
}

func resolverBancoVetores(dbFlag, raizFlag string) string {
	if strings.TrimSpace(dbFlag) != "" {
		return dbFlag
	}
	base := raizFlag
	if strings.TrimSpace(base) == "" {
		base = "."
	}
	return filepath.Join(base, ".legoloop", "vetores.db")
}

func runVetoresIndexar(args []string, d Deps) int {
	var dbPath, raiz string
	var asJSON bool
	fs := newFlags("vetores indexar", d)
	fs.StringVar(&dbPath, "db", "", "caminho do banco SQLite WAL")
	fs.StringVar(&raiz, "raiz", ".", "diretorio raiz para indexacao")
	fs.BoolVar(&asJSON, "json", false, "imprime saida em JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	st, err := vetores.Abrir(resolverBancoVetores(dbPath, raiz))
	if err != nil {
		return fail(d, err)
	}
	defer st.Close()

	n, err := st.IndexarDiretorios(raiz)
	if err != nil {
		return fail(d, err)
	}
	status, err := st.Status()
	if err != nil {
		return fail(d, err)
	}
	status["indexed_now"] = n
	if asJSON {
		return printJSON(d, status)
	}
	fmt.Fprintf(d.Stdout, "Indexados %d documentos em %s (total=%v)\n", n, st.Path(), status["documents"])
	return 0
}

func runVetoresBuscar(args []string, d Deps) int {
	var dbPath, query, modo, kind string
	var topK int
	var asJSON bool
	fs := newFlags("vetores buscar", d)
	fs.StringVar(&dbPath, "db", "", "caminho do banco SQLite WAL")
	fs.StringVar(&query, "q", "", "consulta semantica ou textual")
	fs.StringVar(&modo, "modo", "hibrido", "estrategia: hibrido, bm25 ou vetorial")
	fs.StringVar(&kind, "kind", "", "filtrar tipo de documento")
	fs.IntVar(&topK, "top-k", 5, "numero maximo de resultados")
	fs.BoolVar(&asJSON, "json", false, "imprime saida em JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if strings.TrimSpace(query) == "" && fs.NArg() > 0 {
		query = strings.Join(fs.Args(), " ")
	}
	if strings.TrimSpace(query) == "" {
		return fail(d, errors.New("informe --q CONSULTA"))
	}

	st, err := vetores.Abrir(resolverBancoVetores(dbPath, "."))
	if err != nil {
		return fail(d, err)
	}
	defer st.Close()

	hits, err := st.BuscarHibrido(query, vetores.BuscaOpcoes{TopK: topK, Modo: modo, Kind: kind})
	if err != nil {
		return fail(d, err)
	}
	if asJSON {
		return printJSON(d, hits)
	}
	w := table(d.Stdout)
	fmt.Fprintln(w, "ID\tKIND\tSCORE\tCOS\tBM25\tTITULO")
	for _, h := range hits {
		fmt.Fprintf(w, "%s\t%s\t%.4f\t%.4f\t%.4f\t%s\n", h.ID, h.Kind, h.Score, h.ScoreVetorial, h.ScoreBM25, h.Title)
	}
	_ = w.Flush()
	return 0
}

func runVetoresCluster(args []string, d Deps) int {
	var dbPath string
	var k int
	var asJSON bool
	fs := newFlags("vetores cluster", d)
	fs.StringVar(&dbPath, "db", "", "caminho do banco SQLite WAL")
	fs.IntVar(&k, "k", 0, "quantidade de clusters (0 = automatico)")
	fs.BoolVar(&asJSON, "json", false, "imprime saida em JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	st, err := vetores.Abrir(resolverBancoVetores(dbPath, "."))
	if err != nil {
		return fail(d, err)
	}
	defer st.Close()

	clusters, err := st.ClusterizarSemantico(k)
	if err != nil {
		return fail(d, err)
	}
	if asJSON {
		return printJSON(d, clusters)
	}
	w := table(d.Stdout)
	fmt.Fprintln(w, "CLUSTER\tSIZE\tLABEL\tTERMS")
	for _, c := range clusters {
		fmt.Fprintf(w, "%d\t%d\t%s\t%s\n", c.ClusterID, c.Size, c.Label, strings.Join(c.TopTerms, ","))
	}
	_ = w.Flush()
	return 0
}

func runVetoresTelemetria(args []string, d Deps) int {
	var dbPath, targetID, targetKind, repo string
	var success bool
	var qcScore, durationS, creditsUsed float64
	var asJSON bool
	fs := newFlags("vetores telemetria", d)
	fs.StringVar(&dbPath, "db", "", "caminho do banco SQLite WAL")
	fs.StringVar(&targetID, "target", "", "id do alvo (skill, processo, estilo, episodio)")
	fs.StringVar(&targetKind, "kind", "processo", "tipo do alvo")
	fs.StringVar(&repo, "repo", "legoloop", "repositorio origem")
	fs.BoolVar(&success, "ok", true, "indica sucesso da execucao")
	fs.Float64Var(&qcScore, "qc", 1.0, "nota de qualidade 0..1")
	fs.Float64Var(&durationS, "duracao", 0, "duracao em segundos")
	fs.Float64Var(&creditsUsed, "creditos", 0, "creditos gastos")
	fs.BoolVar(&asJSON, "json", false, "imprime saida em JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if strings.TrimSpace(targetID) == "" {
		return fail(d, errors.New("informe --target ID"))
	}

	st, err := vetores.Abrir(resolverBancoVetores(dbPath, "."))
	if err != nil {
		return fail(d, err)
	}
	defer st.Close()

	if err := st.RegistrarTelemetria(vetores.EventoTelemetria{
		TargetID:    targetID,
		TargetKind:  targetKind,
		Repo:        repo,
		Success:     success,
		QCScore:     qcScore,
		DurationS:   durationS,
		CreditsUsed: creditsUsed,
	}); err != nil {
		return fail(d, err)
	}
	taxas, err := st.TaxasReais(targetID)
	if err != nil {
		return fail(d, err)
	}
	if asJSON {
		return printJSON(d, taxas)
	}
	fmt.Fprintf(d.Stdout, "Telemetria registrada: target=%s total=%d sucessos=%d qc_medio=%.4f\n", taxas.TargetID, taxas.Total, taxas.Sucessos, taxas.QCMedio)
	return 0
}

func runVetoresStatus(args []string, d Deps) int {
	var dbPath string
	var asJSON bool
	fs := newFlags("vetores status", d)
	fs.StringVar(&dbPath, "db", "", "caminho do banco SQLite WAL")
	fs.BoolVar(&asJSON, "json", false, "imprime saida em JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	st, err := vetores.Abrir(resolverBancoVetores(dbPath, "."))
	if err != nil {
		return fail(d, err)
	}
	defer st.Close()

	status, err := st.Status()
	if err != nil {
		return fail(d, err)
	}
	if asJSON {
		return printJSON(d, status)
	}
	return printJSON(d, status)
}
