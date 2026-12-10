package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	v5 "github.com/heverton-dev/LegoLoop/internal/dag/v5"
	"github.com/heverton-dev/LegoLoop/internal/plangen"
	"github.com/heverton-dev/LegoLoop/internal/processo"
	"github.com/heverton-dev/LegoLoop/internal/progresso"
	"github.com/heverton-dev/LegoLoop/internal/routedag"
)

// Dialetos aceitos por --dialeto.
const (
	dialetoLegado = "legado"
	dialetoV5     = "v5"
)

// usoInvalido devolve a mensagem de uso errado das flags, ou vazio quando as flags combinam.
func (o opcoesFabricarPlano) usoInvalido() string {
	switch o.dialeto {
	case dialetoLegado:
		if o.spec == "" || o.tickets == "" {
			return "informe --spec e --tickets"
		}
		if o.processo != "" {
			return "--processo só vale com --dialeto v5"
		}
	case dialetoV5:
		if o.spec == "" || o.processo == "" {
			return "--dialeto v5 exige --spec e --processo"
		}
		if o.tickets != "" {
			return "--tickets não vale com --dialeto v5: os Tickets nascem do processo"
		}
	default:
		return fmt.Sprintf("--dialeto %q desconhecido: use %s ou %s", o.dialeto, dialetoLegado, dialetoV5)
	}
	return ""
}

// executarFabricarPlanoV5 grava PLAN, ROUTE v3, DAG legado e DAG v5.3 a partir do processo.
// Os Tickets e o DAG v5 saem de processo.GerarCadeiaV5; a ROUTE v3 leva o campo V5 de cada Ticket.
func executarFabricarPlanoV5(o opcoesFabricarPlano, d Deps) int {
	quando, err := dataDoPlano(o.data)
	if err != nil {
		return fail(d, err)
	}
	cadeia, err := cadeiaV5DoArquivo(o.processo, quando)
	if err != nil {
		return fail(d, err)
	}
	res, err := plangen.Render(o.raiz, o.spec, cadeia.Tickets, plangen.SupervisionLevel(o.nivel), quando, plangen.ComV5(cadeia.Raiz))
	if err != nil {
		limparArtefatosPlano(o.raiz, o.spec, nil, "")
		return fail(d, err)
	}
	if !o.permissivo && len(res.Warnings) > 0 {
		return abortarPlanoEstrito(d, o, res)
	}
	return gravarCadeiaV5(o, d, cadeia, res, quando)
}

// cadeiaV5DoArquivo lê o processo e gera a cadeia v5.
func cadeiaV5DoArquivo(arquivo string, quando time.Time) (*processo.CadeiaV5, error) {
	b, err := os.ReadFile(arquivo)
	if err != nil {
		return nil, err
	}
	var p processo.Processo
	if err := json.Unmarshal(b, &p); err != nil {
		return nil, fmt.Errorf("processo %s: %w", arquivo, err)
	}
	return processo.GerarCadeiaV5(p, quando)
}

// gravarCadeiaV5 grava progresso, DAG legado e DAG v5. Falha em qualquer passo remove o que o comando gravou.
func gravarCadeiaV5(o opcoesFabricarPlano, d Deps, cadeia *processo.CadeiaV5, res *plangen.PlanResult, quando time.Time) int {
	if err := gravarProgressoDoPlano(o.raiz, entradasDosTickets(cadeia.Tickets), res.PlanMarkdownPath, quando); err != nil {
		limparArtefatosPlano(o.raiz, o.spec, res, "")
		return fail(d, err)
	}
	caminhoDAG, err := projetarEGravasDAG(o.raiz, res.RouteJSONPath, derivarCaminhoProgressoPlano(o.raiz, res.PlanMarkdownPath))
	if err != nil {
		limparArtefatosPlano(o.raiz, o.spec, res, caminhoDAG)
		return fail(d, err)
	}
	caminhoV5, err := gravarDAGV5Irmao(res.RouteJSONPath, caminhoDAG, cadeia.DAGV5)
	if err != nil {
		limparArtefatosPlano(o.raiz, o.spec, res, caminhoDAG)
		removerArquivoSeExistir(caminhoV5)
		return fail(d, err)
	}
	return concluirFabricarPlano(o, d, res, caminhoDAG, caminhoV5)
}

// entradasDosTickets copia os campos que o progresso usa de cada Ticket.
func entradasDosTickets(tickets []plangen.Ticket) []progresso.EntradaTicket {
	saida := make([]progresso.EntradaTicket, len(tickets))
	for i, t := range tickets {
		saida[i] = progresso.EntradaTicket{
			ID: t.ID, Title: t.Title, EpicID: t.EpicID, InitiativeID: t.InitiativeID,
			TargetFiles: t.TargetFiles, SpecCriteria: t.SpecCriteria, ValidationCmd: t.ValidationCmd,
		}
	}
	return saida
}

// gravarDAGV5Irmao converte a ROUTE v3 gravada em DAG v5, confere com o DAG da cadeia, valida com v5.Validar e
// grava ao lado do DAG legado (mesmo nome, com .v5.json). O caminho só volta preenchido depois da tentativa de gravar.
func gravarDAGV5Irmao(caminhoRoute, caminhoDAG string, esperado []byte) (string, error) {
	raw, err := os.ReadFile(caminhoRoute)
	if err != nil {
		return "", err
	}
	dagV5, _, err := routedag.ConverterV5(raw)
	if err != nil {
		return "", err
	}
	if !bytes.Equal(dagV5, esperado) {
		return "", errors.New("o DAG v5 da ROUTE v3 difere do DAG v5 do processo")
	}
	if r := v5.Validar(dagV5, v5.Opcoes{}); !r.Aprovado {
		return "", fmt.Errorf("DAG v5 inválido: %w", errors.Join(erroDeLista(r.Erros)...))
	}
	caminho := strings.TrimSuffix(caminhoDAG, ".json") + ".v5.json"
	return caminho, os.WriteFile(caminho, dagV5, 0o644)
}

func erroDeLista(erros []v5.Erro) []error {
	saida := make([]error, len(erros))
	for i, e := range erros {
		saida[i] = e
	}
	return saida
}
