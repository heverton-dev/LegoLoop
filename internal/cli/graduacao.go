package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/graduacao"
	"github.com/heverton-dev/LegoLoop/internal/jail"
)

const graduacaoUso = `uso: legoloop graduacao <avaliar|graduar|reverter|status> <slug> [gate-id] [opções]

Subcomandos:
  avaliar   <slug> <gate-id>  registra execução de Stop-Gate e gradua na 7ª limpa
  graduar   <slug> <gate-id>  gradua manualmente (exit 2 para Stop-Gate imune)
  reverter  <slug> <gate-id>  reverte Stop-Gate para humano e zera o contador
  status    <slug>            consulta graduacao.json sem criar arquivo ausente
`

type opcoesGraduacao struct {
	raiz, procDir, origem, categoria, contrato string
	aprovado, corrigiu, sombra, falha, asJSON  bool
}

func cmdGraduacao(ctx context.Context, args []string, d Deps) int {
	if len(args) == 0 || hasHelpArg(args) {
		fmt.Fprint(d.Stderr, graduacaoUso)
		if hasHelpArg(args) {
			return 0
		}
		return 2
	}
	sub := args[0]
	o, pos, code := parseFlagsGraduacao(sub, args[1:], d)
	if code != 0 {
		return code
	}
	return despacharGraduacao(ctx, sub, pos, o, d)
}

func parseFlagsGraduacao(sub string, args []string, d Deps) (opcoesGraduacao, []string, int) {
	var o opcoesGraduacao
	fs := flag.NewFlagSet("graduacao "+sub, flag.ContinueOnError)
	fs.SetOutput(d.Stderr)
	fs.StringVar(&o.raiz, "raiz", ".", "raiz do projeto contendo processos/")
	fs.StringVar(&o.procDir, "processos-dir", "", "pasta alternativa contendo <slug>")
	fs.StringVar(&o.origem, "origem", graduacao.OrigemCLI, "origem do pedido: cli, agente ou studio")
	fs.StringVar(&o.categoria, "categoria", "", "categoria: comum, instalacao_dependencias ou publicacao_externa")
	fs.StringVar(&o.contrato, "contrato", "", "hash do contrato de entrada e saída")
	fs.BoolVar(&o.aprovado, "aprovado", false, "aprovação humana na execução")
	fs.BoolVar(&o.corrigiu, "corrigiu", false, "humano precisou corrigir antes de aprovar")
	fs.BoolVar(&o.sombra, "sombra-concorda", false, "teste mecânico em sombra concordou")
	fs.BoolVar(&o.falha, "falha-mecanica", false, "falha mecânica em Stop-Gate graduado")
	fs.BoolVar(&o.asJSON, "json", false, "saída em JSON")
	pos, err := parseIntercalado(fs, args)
	if err != nil {
		return o, nil, 2
	}
	return o, pos, 0
}

func despacharGraduacao(ctx context.Context, sub string, pos []string, o opcoesGraduacao, d Deps) int {
	if len(pos) == 0 {
		fmt.Fprintf(d.Stderr, "erro: informe o slug do processo.\n\n%s", graduacaoUso)
		return 2
	}
	dir, err := resolverDirGraduacao(o, pos[0])
	if err != nil {
		fmt.Fprintln(d.Stderr, "erro:", err)
		return 2
	}
	switch sub {
	case "status":
		return executarGraduacaoStatus(dir, o.asJSON, d)
	case "avaliar":
		return executarGraduacaoAvaliar(ctx, dir, pos, o, d)
	case "graduar":
		return executarGraduacaoPedir(ctx, dir, pos, o, graduacao.AcaoGraduar, d)
	case "reverter":
		return executarGraduacaoPedir(ctx, dir, pos, o, graduacao.AcaoReverter, d)
	default:
		fmt.Fprintf(d.Stderr, "subcomando desconhecido: %s\n\n%s", sub, graduacaoUso)
		return 2
	}
}

func resolverDirGraduacao(o opcoesGraduacao, slug string) (string, error) {
	if err := jail.ValidarNomeProcesso(slug); err != nil {
		return "", err
	}
	if strings.TrimSpace(o.procDir) != "" {
		return jail.DentroDaRaiz(o.procDir, slug)
	}
	caminho, err := graduacao.CaminhoRegistro(o.raiz, slug)
	if err != nil {
		return "", err
	}
	return filepath.Dir(caminho), nil
}

func executarGraduacaoStatus(dir string, asJSON bool, d Deps) int {
	reg, existe, err := graduacao.CarregarRegistro(nil, dir)
	if err != nil {
		return fail(d, err)
	}
	if asJSON {
		return printJSON(d, map[string]any{
			"existe":         existe,
			"schema_version": reg.Schema,
			"processo":       reg.Processo,
			"gates":          reg.Gates,
			"recibos":        reg.Recibos,
		})
	}
	fmt.Fprintf(d.Stdout, "processo=%s existe=%v gates=%d recibos=%d\n", reg.Processo, existe, len(reg.Gates), len(reg.Recibos))
	return 0
}

func executarGraduacaoAvaliar(ctx context.Context, dir string, pos []string, o opcoesGraduacao, d Deps) int {
	if len(pos) < 2 {
		fmt.Fprintf(d.Stderr, "erro: informe o gate-id.\n\n%s", graduacaoUso)
		return 2
	}
	est, err := graduacao.Avaliar(ctx, dir, graduacao.Execucao{
		GateID:         pos[1],
		Categoria:      o.categoria,
		AprovadoHumano: o.aprovado,
		Corrigiu:       o.corrigiu,
		SombraConcorda: o.sombra,
		FalhaMecanica:  o.falha,
		ContratoHash:   o.contrato,
	})
	if err != nil {
		return codigoErroGraduacao(err, d)
	}
	return imprimirEstadoGraduacao(est, o.asJSON, d)
}

func executarGraduacaoPedir(ctx context.Context, dir string, pos []string, o opcoesGraduacao, acao graduacao.Acao, d Deps) int {
	if len(pos) < 2 {
		fmt.Fprintf(d.Stderr, "erro: informe o gate-id.\n\n%s", graduacaoUso)
		return 2
	}
	est, err := graduacao.PedirComCategoria(ctx, dir, pos[1], o.categoria, acao, graduacao.Origem(o.origem))
	if err != nil {
		return codigoErroGraduacao(err, d)
	}
	return imprimirEstadoGraduacao(est, o.asJSON, d)
}

func codigoErroGraduacao(err error, d Deps) int {
	if errors.Is(err, graduacao.ErrGateImune) {
		fmt.Fprintln(d.Stderr, "erro:", err)
		return 2
	}
	if errors.Is(err, graduacao.ErrGraduacaoInvalida) || errors.Is(err, jail.ErrEscapeRaiz) {
		fmt.Fprintln(d.Stderr, "erro:", err)
		return 2
	}
	return fail(d, err)
}

func imprimirEstadoGraduacao(est graduacao.Estado, asJSON bool, d Deps) int {
	if asJSON {
		return printJSON(d, est)
	}
	fmt.Fprintf(d.Stdout, "%s modo=%s consecutivas=%d aprovadas=%d execucoes=%d\n", est.GateID, est.Modo, est.Consecutivas, est.Aprovadas, est.Execucoes)
	return 0
}
