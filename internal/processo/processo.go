// Package processo é o núcleo compartilhado das funções do LegoLoop que lidam com processos fabricados
// (fabricar, listar, refinar, remover, compor): o modelo do processo, a validação e a gravação atômica no
// cofre. Não tem regra de negócio de nenhuma função, e as funções nunca se importam entre si.
package processo

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/gate"
)

var (
	// ErrInvalido: o contrato do processo não é satisfeito.
	ErrInvalido = errors.New("processo: contrato inválido")
	// ErrCiclo: as etapas (ou, no futuro, os processos compostos) formam um ciclo.
	ErrCiclo = errors.New("processo: composição com ciclo")
)

var (
	reNome   = regexp.MustCompile(`^legoloop-[a-z0-9]+(-[a-z0-9]+)*$`)
	reSemver = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
)

// Artefato é o que uma etapa produz.
type Artefato struct {
	Caminho string `json:"caminho"`
	Tipo    string `json:"tipo"`              // markdown | json | codigo | dados | marcador
	Promete bool   `json:"promete"`           // true = promete conteúdo; gate só de existência não basta
	Esquema string `json:"esquema,omitempty"` // JSON: caminho do JSON Schema que o artefato deve cumprir
}

// Naturezas canônicas do nó. A validação aceita qualquer natureza (o vocabulário de nós é aberto por
// acréscimo); estas são só as referências usadas pelo motor.
const (
	NaturezaPeca        = "peca"        // executável (skill, script, hook, gate, mcp)
	NaturezaSubprocesso = "subprocesso" // peça que embrulha processo
	NaturezaProcesso    = "processo"    // composição: a etapa é outro processo
)

// Etapa é a unidade única do processo. SPEC, PLAN, ROUTE, DAG, documento do Studio e skill são projeções dela.
type Etapa struct {
	ID     string `json:"id"`
	Titulo string `json:"titulo"`
	Tipo   string `json:"tipo"` // etapa do vocabulário (ex.: "construir")
	Peca   string `json:"peca"` // "" = lacuna declarada
	// Natureza do nó: peca | subprocesso | processo. Vazua vale peca; composição (Compoe) exige processo.
	// Qualquer outra natureza é aceita (vocabulário aberto por acréscimo).
	Natureza string   `json:"natureza,omitempty"`
	Casos    []string `json:"casos,omitempty"`  // casos de uso pedidos para esta etapa (o listar usa na lacuna)
	Compoe   string   `json:"compoe,omitempty"` // "nome@versao" se a etapa é outro processo
	// Origem só vale com Compoe: o caminho do artefato dentro do processo composto. Produz.Caminho é o caminho
	// no processo que recebe a etapa. Vazia = o mesmo caminho dos dois lados (etapas compostas antigas).
	Origem  string   `json:"origem,omitempty"`
	Consome []string `json:"consome"`
	Produz  Artefato `json:"produz"`
	Gate    string   `json:"gate"` // expressão da DSL de internal/gate
	Depende []string `json:"depende"`
	// Execucao é o modo de execução no DAG v5 (valores em v5_execucao.go). Vazio vale agentic_cluster.
	// Não vale com Compoe (a etapa composta vira subprocess_call).
	Execucao string `json:"execucao,omitempty"`
}

// Processo é o que o cofre guarda: durável e reutilizável. Cada execução dele é efêmera.
type Processo struct {
	Nome     string `json:"nome"`             // legoloop-<kebab>
	Versao   string `json:"versao"`           // semver
	Natureza string `json:"natureza"`         // vocabulário; "desconhecida" nos processos da v1
	Rotulo   string `json:"rotulo,omitempty"` // antiga categoria, opcional
	// Nivel é a classe do processo pela composição (nano a mega); vazio = não declarado. O fabricar grava o nível calculado.
	Nivel     dag.Nivel `json:"nivel,omitempty"`
	Objetivo  string    `json:"objetivo"`
	Etapas    []Etapa   `json:"etapas"`
	CriadoEm  time.Time `json:"criado_em"`
	Historico []string  `json:"historico,omitempty"` // versões anteriores guardadas
}

func invalido(format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalido}, a...)...)
}

// Validate confere o contrato antes de qualquer E/S.
func (p Processo) Validate() error {
	switch {
	case !reNome.MatchString(p.Nome):
		return invalido("nome %q (use legoloop-<kebab-case>)", p.Nome)
	case !reSemver.MatchString(p.Versao):
		return invalido("versão %q (use maior.menor.correção)", p.Versao)
	case strings.TrimSpace(p.Natureza) == "":
		return invalido("natureza vazia")
	case strings.TrimSpace(p.Objetivo) == "":
		return invalido("objetivo vazio")
	case p.Nivel != "" && !p.Nivel.Valido():
		return invalido("nível %q (use NANO, MICRO, MACRO, HIPER ou MEGA)", p.Nivel)
	case len(p.Etapas) == 0:
		return invalido("o processo precisa de ao menos uma etapa")
	}
	ids, err := indexar(p.Etapas)
	if err != nil {
		return err
	}
	for _, e := range p.Etapas {
		if err := e.validate(ids); err != nil {
			return err
		}
	}
	return grafo(p.Etapas)
}

// indexar garante IDs não vazios e únicos.
func indexar(es []Etapa) (map[string]bool, error) {
	ids := make(map[string]bool, len(es))
	for _, e := range es {
		if strings.TrimSpace(e.ID) == "" {
			return nil, invalido("etapa sem id")
		}
		if ids[e.ID] {
			return nil, invalido("id de etapa duplicado %q", e.ID)
		}
		ids[e.ID] = true
	}
	return ids, nil
}

func (e Etapa) validate(ids map[string]bool) error {
	for _, d := range e.Depende {
		if !ids[d] {
			return invalido("etapa %q depende de %q, que não existe", e.ID, d)
		}
	}
	if strings.TrimSpace(e.Gate) == "" {
		return invalido("etapa %q sem gate", e.ID)
	}
	g, err := gate.Compile(e.Gate)
	if err != nil {
		return invalido("etapa %q: o gate não compila: %v", e.ID, err)
	}
	c := e.Produz.Caminho
	if !caminhoLocal(c) {
		return invalido("etapa %q: o artefato %q precisa de caminho relativo dentro do projeto", e.ID, c)
	}
	if err := e.validarOrigem(); err != nil {
		return err
	}
	if err := e.validarNatureza(); err != nil {
		return err
	}
	if err := e.validarExecucao(); err != nil {
		return err
	}
	return gateNaoTrivial(e, g)
}

// validarNatureza aceita qualquer natureza (vocabulário de nós aberto por acréscimo). Só a coerência com a
// composição vale: a etapa que compõe outro processo é um processo, nunca peça ou subprocesso.
func (e Etapa) validarNatureza() error {
	if e.Compoe != "" && e.Natureza != "" && e.Natureza != NaturezaProcesso {
		return invalido("etapa %q compõe %q e a natureza precisa ser %q", e.ID, e.Compoe, NaturezaProcesso)
	}
	return nil
}

// caminhoLocal: relativo e dentro da raiz. filepath.IsLocal já recusa o vazio e o caminho que começa com "/"
// (no Windows, "/x" vira "\x", que não é local).
func caminhoLocal(c string) bool {
	return filepath.IsLocal(filepath.FromSlash(c))
}

// validarOrigem: a origem só existe na etapa composta e é um caminho relativo dentro do processo composto.
func (e Etapa) validarOrigem() error {
	switch {
	case e.Origem == "":
		return nil
	case e.Compoe == "":
		return invalido("etapa %q: a origem %q só vale na etapa que executa outro processo", e.ID, e.Origem)
	case !caminhoLocal(e.Origem):
		return invalido("etapa %q: a origem %q precisa de caminho relativo dentro do processo composto", e.ID, e.Origem)
	}
	return nil
}

// grafo recusa ciclos e etapas sem conexão (quando há mais de uma etapa, toda etapa precisa ligar-se a outra).
func grafo(es []Etapa) error {
	deps, usada := map[string][]string{}, map[string]bool{}
	for _, e := range es {
		deps[e.ID] = e.Depende
		for _, d := range e.Depende {
			usada[d] = true
		}
	}
	if len(es) > 1 {
		for _, e := range es {
			if len(e.Depende) == 0 && !usada[e.ID] {
				return invalido("etapa %q sem conexão com as outras", e.ID)
			}
		}
	}
	return semCiclo(deps)
}

func semCiclo(deps map[string][]string) error {
	estado := map[string]int{} // 1 = visitando, 2 = pronto
	var visita func(string) error
	visita = func(n string) error {
		switch estado[n] {
		case 1:
			return fmt.Errorf("%w: %w: a etapa %q volta a si mesma", ErrInvalido, ErrCiclo, n)
		case 2:
			return nil
		}
		estado[n] = 1
		for _, d := range deps[n] {
			if err := visita(d); err != nil {
				return err
			}
		}
		estado[n] = 2
		return nil
	}
	for n := range deps {
		if err := visita(n); err != nil {
			return err
		}
	}
	return nil
}
