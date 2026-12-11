package cli

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/runtimev5"
)

const porteiroUso = `uso: legoloop dag executar iniciar|proximos|status --dag ARQ.json --run ID [--dir DIR]
     legoloop dag executar abrir|aprovar --dag ARQ.json --run ID --no ID [--dir DIR]
     legoloop dag executar concluir --dag ARQ.json --run ID --no ID [--dir DIR] [--raiz DIR] [--var NOME=valor ...] [ARGS...]

  O porteiro não chama agente: o agente faz o trabalho do nó e pede ao porteiro para abrir e para concluir.
  iniciar    cria o estado da execução em DIR/.legoloop (com o estado já criado, não muda nada)
  proximos   lista em JSON os nós prontos para abrir, por onda
  status     mostra em JSON o estado de cada nó
  abrir      libera o nó se as dependências estão concluídas, a aprovação vale e o disjuntor permite
  aprovar    grava o hash atual do nó hash_pinned em DIR/aprovacoes.json
  concluir   roda os linters do nó; só com todos aprovados o nó vira concluido, senão vira bloqueado
             sem ARGS, o linter confere o artifact_path do nó (relativo a --raiz); --var troca ${NOME} nesse caminho
  guardar    gancho Stop: sai com 2 se houver nó aberto sem conclusão (legoloop dag executar guardar --dir DIR)
  vigiar     gancho PreToolUse: sai com 2 se a escrita é o artefato de um nó não aberto (legoloop dag executar vigiar --dir DIR)
  código de saída: 0 liberado, 1 recusado ou bloqueado, 2 uso; a auditoria sai em JSON, um evento por linha
`

// cmdDagExecutar atende `legoloop dag executar <ação>`: cada pedido lê e grava o estado da execução em arquivo.
func cmdDagExecutar(ctx context.Context, args []string, d Deps) int {
	if code, ok := despacharGancho(args, d); ok {
		return code
	}
	pedido, ok := lerPedidoPorteiro(args, d)
	if !ok {
		fmt.Fprint(d.Stderr, porteiroUso)
		return 2
	}
	doc, err := lerDocumentoDag(pedido.arqDag)
	if err != nil {
		return fail(d, err)
	}
	extras, err := extrasDoLinter(pedido, doc)
	if err != nil {
		return fail(d, err)
	}
	p := &runtimev5.Porteiro{
		Dir: pedido.dir, Doc: *doc, RunID: pedido.run, Agora: time.Now,
		Aud:    runtimev5.NovaAuditoria(d.Stdout, pedido.run+":"+doc.DagID),
		Linter: runtimev5.ExecutorEm(pedido.raiz, extras),
	}
	return despacharPorteiro(ctx, d, p, pedido.acao, pedido.no)
}

// pedidoPorteiro reune a ação e as flags de `dag executar`.
type pedidoPorteiro struct {
	acao, arqDag, run, dir, no, raiz string
	vars                             varsDoNo
	posicionais                      []string
}

// varsDoNo recebe `--var NOME=valor`, repetível.
type varsDoNo map[string]string

func (v varsDoNo) String() string { return fmt.Sprint(map[string]string(v)) }

func (v varsDoNo) Set(s string) error {
	nome, valor, ok := strings.Cut(s, "=")
	if !ok || nome == "" {
		return fmt.Errorf("esperava NOME=valor, veio %q", s)
	}
	v[nome] = valor
	return nil
}

// lerPedidoPorteiro lê a ação e as flags. Devolve false quando o uso está errado, antes de ler o DAG.
func lerPedidoPorteiro(args []string, d Deps) (pedidoPorteiro, bool) {
	if len(args) == 0 {
		return pedidoPorteiro{}, false
	}
	p := pedidoPorteiro{acao: args[0], vars: varsDoNo{}}
	fs := newFlags("dag executar", d)
	fs.StringVar(&p.arqDag, "dag", "", "arquivo do DAG v5")
	fs.StringVar(&p.run, "run", "", "id da execução")
	fs.StringVar(&p.dir, "dir", ".", "pasta do estado, das aprovações e do banco de idempotência")
	fs.StringVar(&p.no, "no", "", "id do nó (abrir, aprovar e concluir)")
	fs.StringVar(&p.raiz, "raiz", ".", "pasta onde os linters rodam (concluir)")
	fs.Var(p.vars, "var", "NOME=valor para ${NOME} no caminho do artefato (concluir); repetível")
	if err := fs.Parse(args[1:]); err != nil {
		return p, false
	}
	p.posicionais = fs.Args()
	return p, p.arqDag != "" && p.run != "" && pedidoValido(p.acao, p.no)
}

// extrasDoLinter devolve os argumentos dos linters em `concluir`: os posicionais, se houver; senão o artefato
// do nó agêntico (runtime_binding.artifact_path) com as variáveis de --var trocadas. Nó que não roda linter fica sem argumento.
func extrasDoLinter(p pedidoPorteiro, doc *v5.Document) ([]string, error) {
	if p.acao != "concluir" || len(p.posicionais) > 0 {
		return p.posicionais, nil
	}
	for _, n := range doc.Nodes {
		if n.ID != p.no {
			continue
		}
		if !v5.NoAgenticoDecl(n) {
			return nil, nil
		}
		caminho, err := runtimev5.ArtefatoDoNo(n, p.vars)
		if err != nil || caminho == "" {
			return nil, err
		}
		return []string{caminho}, nil
	}
	return nil, nil
}

// lerDocumentoDag lê e valida o DAG v5.
func lerDocumentoDag(arquivo string) (*v5.Document, error) {
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return nil, err
	}
	doc, err := v5.Decodificar(dados)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", arquivo, err)
	}
	return doc, nil
}

// pedidoValido confere a ação e o --no antes de ler o DAG: erro de uso não depende do arquivo.
func pedidoValido(acao, no string) bool {
	switch acao {
	case "iniciar", "proximos", "status":
		return true
	case "abrir", "aprovar", "concluir":
		return no != ""
	}
	return false
}

func despacharPorteiro(ctx context.Context, d Deps, p *runtimev5.Porteiro, acao, no string) int {
	switch acao {
	case "proximos":
		ids, err := p.Proximos()
		return imprimirOuFalhar(d, ids, err)
	case "status":
		e, err := p.Status()
		return imprimirOuFalhar(d, e, err)
	case "iniciar":
		return resultadoPorteiro(d, p.Iniciar())
	}
	return resultadoPorteiro(d, operarNo(ctx, p, acao, no))
}

func operarNo(ctx context.Context, p *runtimev5.Porteiro, acao, no string) error {
	switch acao {
	case "abrir":
		return p.Abrir(no)
	case "aprovar":
		return p.Aprovar(no)
	}
	return p.Concluir(ctx, no)
}

func imprimirOuFalhar(d Deps, v any, err error) int {
	if err != nil {
		fmt.Fprintln(d.Stderr, err)
		return 1
	}
	return printJSON(d, v)
}

func resultadoPorteiro(d Deps, err error) int {
	if err != nil {
		fmt.Fprintln(d.Stderr, err)
		return 1
	}
	return 0
}
