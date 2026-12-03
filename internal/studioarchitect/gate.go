package studioarchitect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	arquivoGate   = "gate.json"
	arquivoVisual = "visual.json"
)

// OpcoesGate traz as dispensas declaradas pelo operador. Texto vazio não dispensa.
type OpcoesGate struct {
	// SemVuln dispensa o govulncheck só quando a ferramenta está ausente.
	SemVuln string
	// SemVisual dispensa a validação visual em 1280 e 390 px.
	SemVisual string
	// ComVisual executa `legoloop web-qa run` antes do gate quando visual.json falta.
	ComVisual bool
}

// RodarGate executa o Quality Gate do nó n05 em cfg.Dest, grava gate.json e devolve
// ErrGateReprovado se algum check reprovar. Check dispensado conta como válido e
// guarda o motivo no detalhe.
func RodarGate(ctx context.Context, cfg Config, op OpcoesGate, deps Deps) (ResultadoGate, error) {
	if !slugValido(cfg.Slug) {
		return ResultadoGate{}, fmt.Errorf("%w: %q", ErrSlugInvalido, cfg.Slug)
	}
	var errVisual error
	if op.ComVisual && op.SemVisual == "" && problemaVisual(cfg.Dest) != "" {
		errVisual = ExecutarVisual(ctx, cfg.Dest, deps)
	}
	res := ResultadoGate{Slug: cfg.Slug, Status: statusAprovado, Timestamp: deps.agora().UTC().Format(time.RFC3339)}
	res.Checks = coletarChecks(ctx, cfg, op, deps, errVisual)
	for _, c := range res.Checks {
		if c.Status == statusReprovado {
			res.Status = statusReprovado
		}
	}
	if err := gravarJSON(cfg.Dest, arquivoGate, res); err != nil {
		return ResultadoGate{}, err
	}
	if res.Status == statusReprovado {
		return res, fmt.Errorf("%w: %s", ErrGateReprovado, cfg.Slug)
	}
	return res, nil
}

// coletarChecks roda todos os checks, sem parar no primeiro que reprova.
func coletarChecks(ctx context.Context, cfg Config, op OpcoesGate, deps Deps, errVisual error) []Check {
	d := cfg.Dest
	var cs []Check
	for _, c := range comandosDaFatia() {
		cs = append(cs, rodarCheck(ctx, deps, d, c.id, c.args))
	}
	return append(cs,
		checarArch(ctx, deps, d),
		checarModais(d), checarEmojis(d), checarHex(d),
		checarManifesto(d, cfg.Slug), checarStack(d, cfg.Slug),
		checarDockerfile(d), checarProibidos(d),
		checarRaiz(ctx, deps, d),
		checarVuln(ctx, deps, d, op.SemVuln),
		checarVisualComErro(d, op.SemVisual, errVisual),
		checarGoVersao(d),
		checarCabecalho(d), checarRodape(d), checarBotnav(d),
		checarScrollbar(d), checarBorderLeft(d), checarAriaLive(d),
		checarTituloMarcador(d), checar100dvh(d),
		checarRotasManifesto(d), checarSaudePronto(ctx, deps, d), checarSegurancaHTTP(ctx, deps, d), checarPdfCinza(d),
	)
}

// checarGoVersao exige go 1.24 ou maior em go.mod por causa do os.Root (AC-E01.3).
func checarGoVersao(dest string) Check {
	const id = "go-versao"
	raw, err := lerDentro(dest, "go.mod")
	if err != nil {
		return checkErro(id, "go.mod ausente")
	}
	m := regexp.MustCompile(`(?m)^go\s+(\d+)\.(\d+)`).FindStringSubmatch(string(raw))
	if m == nil {
		return checkErro(id, "go.mod sem a diretiva go")
	}
	maior, _ := strconv.Atoi(m[1])
	menor, _ := strconv.Atoi(m[2])
	if maior > 1 || menor >= 24 {
		return checkOK(id)
	}
	return checkErro(id, fmt.Sprintf("go %d.%d abaixo do mínimo 1.24 (os.Root)", maior, menor))
}

// checarVuln roda govulncheck ./... (AC-SUPPLY-001). Ferramenta ausente falha fechado:
// só um motivo declarado a dispensa.
func checarVuln(ctx context.Context, deps Deps, dest, motivo string) Check {
	const id = "govulncheck"
	ctx, cancel := context.WithTimeout(ctx, timeoutComando)
	defer cancel()
	s, err := deps.exec()(ctx, dest, "govulncheck", "./...")
	switch {
	case errors.Is(err, exec.ErrNotFound) && motivo != "":
		return Check{ID: id, Status: statusDispensado, Detalhe: "govulncheck ausente; motivo: " + motivo}
	case errors.Is(err, exec.ErrNotFound):
		return checkErro(id, "govulncheck ausente: instale a ferramenta ou declare o motivo da dispensa")
	case err != nil:
		return checkErro(id, err.Error())
	case s.Codigo != 0 && s.Codigo != 3 && motivo != "" && GovulncheckErroRedeTLS(s.Texto):
		return Check{ID: id, Status: statusDispensado, Detalhe: "govulncheck sem acesso à base; motivo: " + motivo}
	case s.Codigo != 0:
		return checkErro(id, fmt.Sprintf("exit %d: %s", s.Codigo, s.Texto))
	}
	return checkOK(id)
}

// GovulncheckErroRedeTLS informa se a saída de erro do govulncheck indica falha de rede ou TLS ao consultar a base.
func GovulncheckErroRedeTLS(texto string) bool {
	baixo := strings.ToLower(texto)
	for _, pista := range []string{
		"x509:", "tls:", "fetching vulnerabilities:", "dial tcp", "no such host", "i/o timeout", "connection refused",
	} {
		if strings.Contains(baixo, pista) {
			return true
		}
	}
	return false
}

// visualRegistro é o conteúdo de visual.json, gravado após a validação do web-qa.
type visualRegistro struct {
	Aprovado bool            `json:"aprovado"`
	Larguras []int           `json:"larguras"`
	Data     string          `json:"data"`
	A11y     *int            `json:"a11y_violacoes,omitempty"`
	Rolagem  map[string]bool `json:"rolagem,omitempty"`
}

func checarVisualComErro(dest, motivo string, errVisual error) Check {
	c := checarVisual(dest, motivo)
	if c.Status == statusReprovado && errVisual != nil {
		c.Detalhe = errVisual.Error()
	}
	return c
}

// checarVisual exige visual.json aprovado em 1280 e 390 px. Sem ele, só um motivo
// declarado dispensa o check.
func checarVisual(dest, motivo string) Check {
	const id = "visual-1280-390"
	problema := problemaVisual(dest)
	switch {
	case problema == "":
		return checkOK(id)
	case motivo != "":
		return Check{ID: id, Status: statusDispensado, Detalhe: "motivo: " + motivo + " (" + problema + ")"}
	}
	return checkErro(id, problema+"; registre visual.json depois do web-qa ou declare o motivo da dispensa")
}

// problemaVisual devolve o defeito de visual.json ou texto vazio se ele vale.
func problemaVisual(dest string) string {
	raw, err := lerDentro(dest, arquivoVisual)
	if err != nil {
		return "visual.json ausente"
	}
	var v visualRegistro
	if err := json.Unmarshal(raw, &v); err != nil {
		return "visual.json inválido: " + err.Error()
	}
	switch {
	case !v.Aprovado:
		return "visual.json não aprovado"
	case !temLargura(v.Larguras, 1280) || !temLargura(v.Larguras, 390):
		return "visual.json sem as larguras 1280 e 390"
	}
	if _, err := time.Parse(time.RFC3339, v.Data); err != nil {
		return "visual.json com data fora de RFC 3339"
	}
	return ""
}

func temLargura(larguras []int, quer int) bool {
	for _, l := range larguras {
		if l == quer {
			return true
		}
	}
	return false
}
