package migrar

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/dagbruto"
)

// nomeDagProcesso é o nome do arquivo de DAG dentro de cada Processo.
const nomeDagProcesso = "pipe" + "line.dag.json"

// Classes do inventário (Plano B, B0).
const (
	ClasseVivo      = "C1"
	ClasseEspelho   = "C2"
	ClasseHistorico = "C3"
	ClasseExemplo   = "C4"
	ClasseIndefinda = "indefinido"
)

// Linha descreve um DAG legado do acervo.
type Linha struct {
	Caminho          string         `json:"caminho"`
	Classe           string         `json:"classe"`
	Nos              int            `json:"nos"`
	Tipos            map[string]int `json:"tipos"`
	IDsIncompativeis int            `json:"ids_incompativeis"`
	Bloqueios        []string       `json:"bloqueios"`
	SchemaVersion    int            `json:"schema_version"`
}

// Totais resume o inventário por classe e por bloqueio.
type Totais struct {
	Total       int            `json:"total"`
	PorClasse   map[string]int `json:"por_classe"`
	PorBloqueio map[string]int `json:"por_bloqueio"`
}

// Inventario é o resultado de GerarInventario. A ordem das linhas é a do caminho.
type Inventario struct {
	Linhas []Linha `json:"linhas"`
	Totais Totais  `json:"totais"`
}

type alvoInventario struct {
	rel    string
	origem string
}

const (
	origemProcesso = "processo"
	origemDocsDags = "docs_dags"
	origemExemplo  = "exemplo"
)

// GerarInventario varre o acervo sob raiz e classifica cada DAG legado. Não grava nada.
func GerarInventario(raiz string) (Inventario, error) {
	alvos, err := alvosInventario(raiz)
	if err != nil {
		return Inventario{}, err
	}
	slugs := slugsDeProcessos(alvos)
	inv := Inventario{Linhas: []Linha{}}
	for _, a := range alvos {
		inv.Linhas = append(inv.Linhas, linhaDe(raiz, a, slugs))
	}
	inv.Totais = somarTotais(inv.Linhas)
	return inv, nil
}

func alvosInventario(raiz string) ([]alvoInventario, error) {
	padroes := []alvoInventario{
		{filepath.Join("processos", "*", nomeDagProcesso), origemProcesso},
		{filepath.Join("docs", "dags", "*.json"), origemDocsDags},
		{filepath.Join("docs", "examples", "*", nomeDagProcesso), origemExemplo},
	}
	var alvos []alvoInventario
	for _, p := range padroes {
		achados, err := filepath.Glob(filepath.Join(raiz, p.rel))
		if err != nil {
			return nil, err
		}
		for _, c := range achados {
			rel, err := filepath.Rel(raiz, c)
			if err != nil {
				return nil, err
			}
			alvos = append(alvos, alvoInventario{filepath.ToSlash(rel), p.origem})
		}
	}
	sort.Slice(alvos, func(i, j int) bool { return alvos[i].rel < alvos[j].rel })
	return alvos, nil
}

// slugsDeProcessos devolve o nome do diretório de cada Processo vivo.
func slugsDeProcessos(alvos []alvoInventario) map[string]bool {
	slugs := map[string]bool{}
	for _, a := range alvos {
		if a.origem == origemProcesso {
			slugs[filepath.Base(filepath.Dir(a.rel))] = true
		}
	}
	return slugs
}

func linhaDe(raiz string, a alvoInventario, slugs map[string]bool) Linha {
	l := Linha{Caminho: a.rel, Tipos: map[string]int{}, Bloqueios: []string{}}
	b, err := os.ReadFile(filepath.Join(raiz, filepath.FromSlash(a.rel)))
	var d dag.DAG
	if err == nil {
		b, err = dagbruto.DoLegado(b)
	}
	if err == nil {
		err = json.Unmarshal(b, &d)
	}
	if err != nil {
		l.Classe = ClasseIndefinda
		l.Bloqueios = append(l.Bloqueios, "ilegivel")
		return l
	}
	descreverNos(&l, d)
	l.Classe = classeDe(a, d, slugs)
	l.Bloqueios = bloqueiosDe(l, d)
	return l
}

func descreverNos(l *Linha, d dag.DAG) {
	l.Nos = len(d.Nodes)
	l.SchemaVersion = d.SchemaVersion
	for _, n := range d.Nodes {
		l.Tipos[string(n.Type)]++
		if !idCompativel(n.ID) {
			l.IDsIncompativeis++
		}
	}
}

func classeDe(a alvoInventario, d dag.DAG, slugs map[string]bool) string {
	switch {
	case len(d.Nodes) == 0:
		return ClasseIndefinda
	case a.origem == origemProcesso:
		return ClasseVivo
	case a.origem == origemExemplo:
		return ClasseExemplo
	case slugs[d.ID]:
		return ClasseEspelho
	}
	return ClasseHistorico
}

func bloqueiosDe(l Linha, d dag.DAG) []string {
	b := []string{}
	if l.Nos == 0 {
		return append(b, "sem_nos")
	}
	if l.Nos == 1 {
		b = append(b, "peca_unica")
	}
	if l.Tipos[string(dag.TypeSubprocesso)] > 0 {
		b = append(b, "subprocesso")
	}
	if l.Tipos[string(dag.TypeMCP)] > 0 {
		b = append(b, "mcp")
	}
	if d.Trigger != nil {
		b = append(b, "trigger")
	}
	return b
}

func somarTotais(linhas []Linha) Totais {
	t := Totais{PorClasse: map[string]int{}, PorBloqueio: map[string]int{}}
	for _, l := range linhas {
		t.Total++
		t.PorClasse[l.Classe]++
		for _, b := range l.Bloqueios {
			t.PorBloqueio[b]++
		}
	}
	return t
}

// idCompativel confere o padrão de id do DAG v5: n, 2 ou 3 dígitos, sublinhado e [a-z0-9_]+.
func idCompativel(id string) bool {
	if len(id) < 5 || id[0] != 'n' {
		return false
	}
	i := 1
	for i < len(id) && id[i] >= '0' && id[i] <= '9' {
		i++
	}
	if d := i - 1; d < 2 || d > 3 || i+1 >= len(id) || id[i] != '_' {
		return false
	}
	for _, c := range id[i+1:] {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' {
			return false
		}
	}
	return true
}
