package v5

import (
	"fmt"
	"strconv"
	"strings"
)

// Linter descreve uma ferramenta determinística registrada. O runtime executa o Comando,
// com os argumentos do nó no fim, e espera código de saída 0 dentro de LimiteSeg segundos.
type Linter struct {
	ID        string
	Comando   []string
	LimiteSeg int
}

// Linters devolve o cadastro dos linters aceitos pela v5.4. É função, e não variável global,
// para ninguém mudar o cadastro em tempo de execução. Cada id aponta para uma ferramenta que existe.
// Os mesmos ids ficam no enum do schema e no Python do oráculo v5.4 (teste de espelho).
func Linters() []Linter {
	return []Linter{
		{ID: "taxlinter", Comando: []string{"go", "run", "./tools/taxlinter"}, LimiteSeg: 120},
		{ID: "funclen", Comando: []string{"go", "run", "./tools/funclen"}, LimiteSeg: 120},
		{ID: "ticketgate", Comando: []string{"go", "run", "./tools/ticketgate"}, LimiteSeg: 300},
		{ID: "skillgate", Comando: []string{"go", "run", "./tools/skillgate"}, LimiteSeg: 120},
		{ID: "verificar_dossie", Comando: []string{"python", "-I", "skills/legoloop-dossie-pdf/scripts/verificar_dossie.py"}, LimiteSeg: 120},
	}
}

// NoAgenticoDecl aplica o critério único de nó agêntico (D1) a um nó já decodificado:
// execution_type agentic_cluster ou llm_tokens_budget maior que zero.
func NoAgenticoDecl(n Node) bool {
	return n.ExecutionType == tipoClusterAgente || n.ContextBudget.LLMTokensBudget > 0
}

// LinterPorID procura um linter no cadastro.
func LinterPorID(id string) (Linter, bool) {
	for _, l := range Linters() {
		if l.ID == id {
			return l, true
		}
	}
	return Linter{}, false
}

// versaoExigeLinters diz se a version declara a linha 5.4 ou maior (achado A7).
func versaoExigeLinters(v string) bool {
	partes := strings.Split(v, ".")
	if len(partes) < 2 || partes[0] != "5" {
		return false
	}
	menor, err := strconv.Atoi(partes[1])
	return err == nil && menor >= 4
}

// noAgentico usa um critério único, igual ao do Python: agentic_cluster ou llm_tokens_budget maior que 0.
func noAgentico(n obj) bool {
	if textoOuVazio(n, "execution_type") == tipoClusterAgente {
		return true
	}
	cb, ok := objeto(n, "context_budget")
	if !ok {
		return false
	}
	v, ok := inteiro(cb, "llm_tokens_budget")
	return ok && v > 0
}

// regraLinters aplica o achado A7 a cada nó de um documento 5.4 ou maior.
func regraLinters(c *ctx, raiz obj) {
	if !versaoExigeLinters(textoOuVazio(raiz, "version")) {
		return
	}
	for _, n := range nosObjetos(raiz) {
		linterDoNo(c, n)
	}
}

func linterDoNo(c *ctx, n noRef) {
	cam := n.caminho + ".deterministic_linters"
	v := n.m["deterministic_linters"]
	if v == nil {
		if noAgentico(n.m) {
			c.falha(ErrV5A7, cam, "nó agêntico deve declarar ao menos 1 linter determinístico")
		}
		return
	}
	lst, ok := v.([]any)
	if !ok || len(lst) == 0 {
		c.falha(ErrV5A7, cam, "deterministic_linters deve ser uma lista com ao menos 1 item")
		return
	}
	conferirIDsLinters(c, cam, lst)
}

func conferirIDsLinters(c *ctx, cam string, lst []any) {
	vistos := map[string]bool{}
	for i, raw := range lst {
		caminho := fmt.Sprintf("%s[%d]", cam, i)
		id, ok := raw.(string)
		if !ok {
			c.falha(ErrV5A7, caminho, "tipo errado: esperado texto")
			continue
		}
		if _, conhecido := LinterPorID(id); !conhecido {
			c.falha(ErrV5A7, caminho, "linter %q fora do cadastro", id)
		}
		if vistos[id] {
			c.falha(ErrV5A7, caminho, "linter %q repetido", id)
		}
		vistos[id] = true
	}
}
