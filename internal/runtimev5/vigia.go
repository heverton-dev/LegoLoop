package runtimev5

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
)

// EscritaBarrada diz se gravar o arquivo caminho viola o porteiro. Devolve "execução:nó (estado)" do primeiro
// nó não aberto cujo artefato casa com o caminho, ou vazio se a escrita é livre. Caminho fora do projeto,
// estado antigo sem artefatos e pasta ausente liberam a escrita.
func EscritaBarrada(dir, caminho string) (string, error) {
	rel, ok := relativoAoProjeto(dir, caminho)
	if !ok {
		return "", nil
	}
	execucoes, err := execucoesEm(dir)
	if err != nil {
		return "", err
	}
	for _, ex := range execucoes {
		if b := barreiraDaExecucao(ex, rel); b != "" {
			return b, nil
		}
	}
	return "", nil
}

// barreiraDaExecucao procura, em ordem de id, o nó não aberto cujo artefato casa com rel.
func barreiraDaExecucao(ex Execucao, rel string) string {
	ids := make([]string, 0, len(ex.Artefatos))
	for id := range ex.Artefatos {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		padrao := padraoDoArtefato(ex.Artefatos[id])
		if padrao == nil || !padrao.MatchString(rel) {
			continue
		}
		if est := ex.Nos[id].Estado; est != NoAberto {
			return fmt.Sprintf("%s:%s (%s)", ex.RunID, id, est)
		}
	}
	return ""
}

// relativoAoProjeto devolve o caminho relativo a dir, com barras normais. Falso se ele cai fora de dir.
func relativoAoProjeto(dir, caminho string) (string, bool) {
	raiz, err := filepath.Abs(dir)
	if err != nil {
		return "", false
	}
	if !filepath.IsAbs(caminho) {
		caminho = filepath.Join(raiz, caminho)
	}
	rel, err := filepath.Rel(raiz, caminho)
	if err != nil || !filepath.IsLocal(rel) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// padraoDoArtefato transforma o modelo do artefato em expressão regular: ${NOME} casa com um nome de um nível.
// Modelo sem parte fixa não gera padrão, para não barrar qualquer arquivo.
func padraoDoArtefato(modelo string) *regexp.Regexp {
	modelo = filepath.ToSlash(strings.TrimSpace(modelo))
	if strings.TrimSpace(padraoVariavel.ReplaceAllString(modelo, "")) == "" {
		return nil
	}
	var b strings.Builder
	b.WriteString("^")
	fim := 0
	for _, loc := range padraoVariavel.FindAllStringIndex(modelo, -1) {
		b.WriteString(regexp.QuoteMeta(modelo[fim:loc[0]]))
		b.WriteString("[^/]+")
		fim = loc[1]
	}
	b.WriteString(regexp.QuoteMeta(modelo[fim:]))
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	if err != nil {
		return nil
	}
	return re
}

// artefatosDoDoc devolve o artifact_path de cada nó agêntico que o declara. Mapa vazio vira nulo no estado.
func artefatosDoDoc(doc v5.Document) map[string]string {
	mapa := map[string]string{}
	for _, n := range doc.Nodes {
		if caminho, _ := n.RuntimeBinding["artifact_path"].(string); caminho != "" && v5.NoAgenticoDecl(n) {
			mapa[n.ID] = caminho
		}
	}
	if len(mapa) == 0 {
		return nil
	}
	return mapa
}
