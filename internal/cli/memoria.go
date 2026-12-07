package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioapps"
)

// verbosComMemoria são os comandos do macroprocesso: com --onda válida, cada execução entra na memória da onda.
func verbosComMemoria() map[string]bool {
	return map[string]bool{"studio-apps": true, "studio-discovery": true, "studio-creator": true, "studio-architect": true,
		"studio-audit": true, "studio-deploy": true, "studio-catalogo": true, "studio-caderno": true, "browser-automation": true}
}

// passoDaMemoria devolve a onda e o id do passo ("verbo sub:slug") de uma chamada. ok=false: não grava memória.
// estado e encerrar nunca entram: um lê e o outro apaga a memória.
func passoDaMemoria(args []string) (onda, passo string, ok bool) {
	if len(args) == 0 || !verbosComMemoria()[args[0]] {
		return "", "", false
	}
	resto := args[1:]
	onda, slug := valorDaFlag(resto, "onda"), valorDaFlag(resto, "slug")
	if !ondaValida(onda) {
		return "", "", false
	}
	sub := ""
	if len(resto) > 0 && !strings.HasPrefix(resto[0], "-") {
		sub = resto[0]
	}
	if args[0] == "studio-apps" && (sub == "estado" || sub == "encerrar") {
		return "", "", false
	}
	if args[0] == "studio-deploy" && sub != "smoke" && sub != "reverter" {
		sub = ""
	}
	passo = strings.TrimSpace(args[0] + " " + sub)
	if slug != "" {
		passo += ":" + slug
	}
	return onda, passo, true
}

// valorDaFlag acha o valor de --nome VALOR ou --nome=VALOR (um ou dois traços) em args.
func valorDaFlag(args []string, nome string) string {
	for i, a := range args {
		a = strings.TrimLeft(a, "-")
		if a == nome && i+1 < len(args) {
			return args[i+1]
		}
		if v, ok := strings.CutPrefix(a, nome+"="); ok && strings.HasPrefix(args[i], "-") {
			return v
		}
	}
	return ""
}

// comMemoria registra o início do passo, roda o comando e registra o fim. O primeiro comando da onda cria a
// memória. Falha ao gravar a memória vira aviso e não impede o comando.
func comMemoria(ctx context.Context, cmd func(context.Context, []string, Deps) int, args []string, d Deps) int {
	onda, passo, ok := passoDaMemoria(args)
	if !ok {
		return cmd(ctx, args[1:], d)
	}
	dir := filepath.Join(raizArtefatos, onda)
	avisar := func(err error) {
		if err != nil {
			fmt.Fprintf(d.Stderr, "aviso: memória da onda %s: %v\n", onda, err)
		}
	}
	avisar(studioapps.MarcarPasso(dir, onda, passo, studioapps.PassoIniciado, "", time.Now))
	code := cmd(ctx, args[1:], d)
	status, detalhe := studioapps.PassoConcluido, ""
	switch code {
	case 0:
	case 3:
		status, detalhe = studioapps.PassoIniciado, "aguardando resposta do operador"
	default:
		status, detalhe = studioapps.PassoFalhou, "exit "+strconv.Itoa(code)
	}
	avisar(studioapps.MarcarPasso(dir, onda, passo, status, detalhe, time.Now))
	return code
}

// studioAppsEstado mostra a memória e as etapas da onda e aponta o próximo comando. Só lê.
func studioAppsEstado(args []string, d Deps) int {
	fs := newFlags("studio-apps estado", d)
	onda := fs.String("onda", "", "nome da onda")
	comoJSON := fs.Bool("json", false, "saída em JSON")
	if fs.Parse(args) != nil {
		return 2
	}
	if !ondaValida(*onda) {
		fmt.Fprintln(d.Stderr, "studio-apps estado: informe --onda NOME (minúsculas, números e hífen)")
		return 2
	}
	e, err := studioapps.EstadoDaOnda(filepath.Join(raizArtefatos, *onda), *onda)
	if err != nil {
		fmt.Fprintf(d.Stderr, "studio-apps estado: %v\n", err)
		return 1
	}
	if *comoJSON {
		return escreverJSONEstado(d, e)
	}
	imprimirEstado(d, e)
	return 0
}

func escreverJSONEstado(d Deps, e studioapps.Estado) int {
	enc := json.NewEncoder(d.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(e); err != nil {
		fmt.Fprintf(d.Stderr, "studio-apps estado: %v\n", err)
		return 1
	}
	return 0
}

func imprimirEstado(d Deps, e studioapps.Estado) {
	if e.Origem != "" {
		fmt.Fprintf(d.Stdout, "onda %s (modo %s, origem %s, processo %s)\n", e.Onda, ouTraco(e.Modo), e.Origem, ouTraco(e.Processo))
	} else {
		fmt.Fprintf(d.Stdout, "onda %s (modo %s)\n", e.Onda, ouTraco(e.Modo))
	}
	if e.Memoria == nil {
		fmt.Fprintln(d.Stdout, "memória: ainda não existe (nasce no primeiro comando com --onda)")
	} else {
		fmt.Fprintf(d.Stdout, "memória: criada em %s, %d passo(s)\n", e.Memoria.CriadaEm, len(e.Memoria.Passos))
	}
	for _, et := range e.Etapas {
		fmt.Fprintf(d.Stdout, "  %-22s %s %s\n", et.ID, et.Status, et.Detalhe)
	}
	fmt.Fprintf(d.Stdout, "Próximo: %s\n", e.Proximo)
}

// studioAppsEncerrar apaga a memória da onda. Só com --confirmar: o agente chama isso apenas quando o
// operador disser que a demanda terminou. Os artefatos da onda ficam.
func studioAppsEncerrar(args []string, d Deps) int {
	fs := flag.NewFlagSet("studio-apps encerrar", flag.ContinueOnError)
	fs.SetOutput(d.Stderr)
	onda := fs.String("onda", "", "nome da onda")
	confirmar := fs.Bool("confirmar", false, "confirma que o operador encerrou a demanda")
	if fs.Parse(args) != nil {
		return 2
	}
	if !ondaValida(*onda) {
		fmt.Fprintln(d.Stderr, "studio-apps encerrar: informe --onda NOME (minúsculas, números e hífen)")
		return 2
	}
	if !*confirmar {
		fmt.Fprintln(d.Stderr, "studio-apps encerrar: só com --confirmar, depois que o operador disser que a demanda terminou. A memória apagada não volta.")
		return 2
	}
	if err := studioapps.EncerrarMemoria(filepath.Join(raizArtefatos, *onda)); err != nil {
		fmt.Fprintf(d.Stderr, "studio-apps encerrar: %v\n", err)
		return 1
	}
	fmt.Fprintf(d.Stdout, "onda %s encerrada: a memória foi apagada e os artefatos ficaram em %s\n", *onda, filepath.ToSlash(filepath.Join(raizArtefatos, *onda)))
	return 0
}
