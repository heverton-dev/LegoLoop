package cli

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/triagem"
)

// versaoMaior5 diz se o campo version do JSON declara a linha 5 (por exemplo "5.3.0").
// O parser antigo recusa essa linha, por isso o validate a envia ao validador v5.
func versaoMaior5(dados []byte) bool {
	var cab struct {
		Version string `json:"version"`
	}
	if json.Unmarshal(dados, &cab) != nil {
		return false
	}
	maior, _, _ := strings.Cut(strings.TrimSpace(cab.Version), ".")
	return maior == "5"
}

// validarV5 trata o arquivo quando ele é um DAG v5. O segundo valor diz se o arquivo era v5;
// quando é falso, o chamador segue o caminho do DAG antigo sem mudança.
func validarV5(path string, d Deps) (int, bool) {
	dados, err := readFileArg(path)
	if err != nil || !versaoMaior5(dados) {
		return 0, false
	}
	res := v5.Validar(dados, v5.Opcoes{})
	if !res.Aprovado {
		for _, e := range res.Erros {
			fmt.Fprintln(d.Stderr, "erro:", e)
		}
		return 1, true
	}
	doc, err := v5.Decodificar(dados)
	if err != nil {
		return fail(d, err), true
	}
	if err := exigirTriagemV5(path, doc); err != nil {
		return fail(d, err), true
	}
	fmt.Fprintf(d.Stdout, "✓ %s v%s — %d nós, ondas %d\n", doc.DagID, doc.Version, len(doc.Nodes), contarOndasV5(doc))
	return 0, true
}

// contarOndasV5 conta as ondas distintas do documento.
func contarOndasV5(doc *v5.Document) int {
	ondas := map[int]bool{}
	for _, n := range doc.Nodes {
		ondas[n.Wave] = true
	}
	return len(ondas)
}

// exigirTriagemV5 aplica a regra do processo ao DAG v5: com mais de um nó, a pasta do DAG precisa de uma
// triagem.json que cubra cada nó pelo id ou pelo legacy_id. Outros nomes de arquivo não têm pasta de processo.
func exigirTriagemV5(path string, doc *v5.Document) error {
	b := filepath.Base(path)
	if (b != caminhos.ArquivoDAG && b != caminhos.ArquivoProcessoDAG) || !triagem.Exigida(len(doc.Nodes)) {
		return nil
	}
	nos := make([]triagem.NoAlias, len(doc.Nodes))
	for i, n := range doc.Nodes {
		nos[i] = triagem.NoAlias{ID: n.ID, LegacyID: n.LegacyID}
	}
	return triagem.ConferirAlias(filepath.Dir(path), nos)
}
