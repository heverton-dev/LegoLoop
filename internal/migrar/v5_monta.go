package migrar

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/processo"
)

// ErrSemMapa marca o nó legado que não tem execution_type declarável no montador do v5.
var ErrSemMapa = errors.New("nó legado sem mapa direto para o v5")

// execucaoDe aplica o mapa D5: skill e unit_no → agentic_cluster, script → deterministic,
// stop_gate → aprovação humana (processo.ExecHumano), subprocesso → subprocess_call. Os demais não têm mapa.
func execucaoDe(n dag.Node) (string, error) {
	switch n.Type {
	case dag.TypeSkill, dag.TypeUnitNo:
		return processo.ExecAgentico, nil
	case dag.TypeScript:
		return processo.ExecDeterministico, nil
	case dag.TypeStopGate:
		return processo.ExecHumano, nil
	case dag.TypeSubprocesso:
		return processo.ExecSubprocesso, nil
	}
	return "", fmt.Errorf("%w: nó %q do tipo %q", ErrSemMapa, n.ID, n.Type)
}

// scriptRefDe declara a referência de execução do nó. Sem ref, o nó vira lacuna declarada.
func scriptRefDe(n dag.Node) string {
	ref := strings.TrimSpace(n.Ref)
	switch {
	case ref == "":
		return "lacuna_declarada"
	case n.Type == dag.TypeSubprocesso, strings.HasPrefix(ref, "skills/"):
		return ref
	}
	return "skills/" + ref
}

// MontarEntradaV5 converte o DAG legado na entrada do montador do v5 (processo.MontarDAGV5).
// Calcula id, onda e contrato de saída pela regra do gerador, que o montador confere.
func MontarEntradaV5(d dag.DAG) (processo.EntradaV5, error) {
	pares, err := TabelaIDs(d)
	if err != nil {
		return processo.EntradaV5{}, err
	}
	porLegado := map[string]dag.Node{}
	for _, n := range d.Nodes {
		porLegado[n.ID] = n
	}
	versao := versaoDe(d)
	ondas := map[string]int{}
	nos := make([]processo.NoEntradaV5, 0, len(pares))
	for _, p := range pares {
		no, err := noEntradaDe(porLegado[p.LegacyID], p, versao, ondas)
		if err != nil {
			return processo.EntradaV5{}, err
		}
		nos = append(nos, no)
	}
	return processo.EntradaV5{
		Nome: nomeProcessoDe(d), Versao: versao, Objetivo: objetivoDe(d), Dominio: "desconhecida",
		Nivel: string(d.Nivel), CriadoEm: dataDe(d), Nos: nos, VersaoDag: processo.VersaoDagGeradaV5,
	}, nil
}

func noEntradaDe(n dag.Node, p ParID, versao string, ondas map[string]int) (processo.NoEntradaV5, error) {
	exec, err := execucaoDe(n)
	if err != nil {
		return processo.NoEntradaV5{}, err
	}
	onda := 0
	for _, dep := range depsDe(n) {
		w, ok := ondas[dep]
		if !ok {
			return processo.NoEntradaV5{}, fmt.Errorf("nó %q depende de %q, que não existe ou vem depois", n.ID, dep)
		}
		onda = max(onda, w+1)
	}
	ondas[n.ID] = onda
	nome := strings.TrimSpace(n.Name)
	if nome == "" {
		nome = n.ID
	}
	return processo.NoEntradaV5{
		ID: p.ID, LegacyID: n.ID, Nome: nome, Execucao: exec, Gate: n.Output.Gate,
		ScriptRef: scriptRefDe(n), Esquema: n.Output.Schema, Depende: depsDe(n), Onda: onda,
		ContratoOut: contratoSaidaDe(p.ID, versao),
	}, nil
}

// nomeProcessoDe devolve o nome do Processo em kebab-case, pois o gerador v5 o usa no dag_id.
// O título legado (com espaços e símbolos) não serve; vale o id do DAG, ou o título se o id faltar.
func nomeProcessoDe(d dag.DAG) string {
	base := d.ID
	if strings.TrimSpace(base) == "" {
		base = d.Name
	}
	return strings.ReplaceAll(slugDe(base), "_", "-")
}

// contratoSaidaDe monta N<NN><Pascal>IR@<versão> a partir do id do nó v5.
func contratoSaidaDe(id, versao string) string {
	var b strings.Builder
	for _, parte := range strings.Split(id, "_") {
		if parte != "" {
			b.WriteString(strings.ToUpper(parte[:1]) + parte[1:])
		}
	}
	return b.String() + "IR@" + versao
}

func versaoDe(d dag.DAG) string {
	if v := strings.TrimSpace(d.Version); v != "" {
		return v
	}
	return "1.0.0"
}

func objetivoDe(d dag.DAG) string {
	if o := strings.TrimSpace(d.Description); o != "" {
		return o
	}
	return d.Name
}

// dataDe lê a data do DAG legado. Sem data válida, usa a época Unix, para manter a saída determinística.
func dataDe(d dag.DAG) time.Time {
	if t, err := time.Parse("2006-01-02", d.Date); err == nil {
		return t
	}
	return time.Unix(0, 0).UTC()
}
