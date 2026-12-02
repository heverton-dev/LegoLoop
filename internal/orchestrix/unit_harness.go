package orchestrix

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/provider"
	"github.com/heverton-dev/LegoLoop/internal/runner"
)

const estadoHomologado = "homologado"

// GatewayRequest descreve uma chamada unificada ao adaptador de gateway para executores externos.
type GatewayRequest struct {
	Source provider.Source
	Estado string
	Via    string
	Model  string
	Prompt string
	Dir    string
	Effort dag.EffortLevel
	Notes  []string
}

// DespacharViaGateway roteia executores homologados pelo adaptador único de gateway,
// preenchendo Harness, Via e Notes em runner.Result.
func (o *Orchestrix) DespacharViaGateway(ctx context.Context, req GatewayRequest) (string, runner.Result, error) {
	spec, err := validarGatewayRequest(req)
	if err != nil {
		return "", runner.Result{Harness: string(req.Source), Via: req.Via, Notes: req.Notes}, err
	}
	via := o.viaEfetivaGateway(req.Via, req.Model)
	res := runner.Result{
		Model:   harnessModel(req.Model),
		Harness: string(req.Source),
		Via:     via,
		Notes:   append([]string(nil), req.Notes...),
	}
	text, usage, code, err := o.executarGatewaySpawn(ctx, req, spec, via)
	res.ExitCode = code
	res.Tokens = usage
	res.Notes = append(res.Notes, fmt.Sprintf("gateway: harness=%s via=%s model=%s", req.Source, via, res.Model))
	if err != nil {
		return "", res, err
	}
	return text, res, nil
}

func validarGatewayRequest(req GatewayRequest) (harnessSpec, error) {
	if req.Dir == "" {
		return harnessSpec{}, errors.New("callHarnessInDir: pasta de trabalho vazia")
	}
	if req.Estado != estadoHomologado {
		return harnessSpec{}, fmt.Errorf("harness %q recusado: estado %q, exige %q", req.Source, req.Estado, estadoHomologado)
	}
	spec, ok := harnessSpecs()[req.Source]
	if !ok {
		return harnessSpec{}, fmt.Errorf("executor desconhecido %q", req.Source)
	}
	return spec, nil
}

func (o *Orchestrix) executarGatewaySpawn(ctx context.Context, req GatewayRequest, spec harnessSpec, via string) (string, runner.TokenUsage, int, error) {
	args, withFile, err := spec.args(harnessModel(req.Model), req.Prompt, req.Effort)
	if err != nil {
		return "", runner.TokenUsage{}, 1, err
	}
	if withFile {
		path := filepath.Join(req.Dir, promptFile)
		if err := os.WriteFile(path, []byte(req.Prompt), 0o600); err != nil {
			return "", runner.TokenUsage{}, 1, err
		}
		defer os.Remove(path)
	}
	extra, gwErr := o.gatewayEnvParaVia(req.Source, via, req.Model)
	if gwErr != nil {
		return "", runner.TokenUsage{}, 1, o.semChave(gwErr)
	}
	out, stderrOut, code, err := o.spawnEnvCaptured(ctx, o.Inventory.CLIPath(string(req.Source)), args, req.Dir, nil, extra)
	if err != nil {
		return "", runner.TokenUsage{}, code, o.semChave(appendStderr(err, stderrOut))
	}
	text, usage, perr := parseHarnessExecResult(string(req.Source), spec, out, stderrOut, code)
	return text, usage, code, perr
}

func (o *Orchestrix) callHarnessInDir(ctx context.Context, src provider.Source, estado, model, prompt, dir string, effort dag.EffortLevel) (string, runner.TokenUsage, error) {
	text, res, err := o.DespacharViaGateway(ctx, GatewayRequest{
		Source: src,
		Estado: estado,
		Model:  model,
		Prompt: prompt,
		Dir:    dir,
		Effort: effort,
	})
	return text, res.Tokens, err
}

func (o *Orchestrix) viaEfetivaGateway(via, model string) string {
	if via != "" {
		return via
	}
	if strings.HasPrefix(model, "9router/") || o.RouterKey != "" || o.Inventory.RouterURL != "" {
		return viaRouter
	}
	return "oficial"
}

func (o *Orchestrix) harnessGatewayEnv(src provider.Source, model string) ([]string, error) {
	via := o.viaEfetivaGateway("", model)
	return o.gatewayEnvParaVia(src, via, model)
}

func (o *Orchestrix) gatewayEnvParaVia(src provider.Source, via, model string) ([]string, error) {
	wantsRouter := via == viaRouter || strings.HasPrefix(model, "9router/") || o.RouterKey != "" || o.Inventory.RouterURL != ""
	if !wantsRouter {
		return nil, nil
	}
	env, err := o.envGateway(dag.Node{ID: string(src), Routing: dag.RoutingConfig{Via: viaRouter}})
	if err != nil {
		return nil, err
	}
	if src != provider.SourceClaudeCLI {
		env = append(env, "OPENAI_BASE_URL="+o.Inventory.RouterURL, "OPENAI_API_KEY="+o.routerCredential())
	}
	return env, nil
}

func parseHarnessExecResult(src string, spec harnessSpec, out, stderrOut []byte, code int) (string, runner.TokenUsage, error) {
	text, in, outTok, perr := spec.parse(out)
	if perr == nil && code != 0 {
		perr = errors.New("resposta recebida, mas o processo falhou")
	}
	if perr != nil {
		return "", runner.TokenUsage{}, appendStderr(fmt.Errorf("%s saiu com código %d: %w", src, code, perr), stderrOut)
	}
	return text, runner.TokenUsage{Input: in, Output: outTok}, nil
}
