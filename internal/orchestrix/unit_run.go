package orchestrix

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/gate"
	"github.com/heverton-dev/LegoLoop/internal/provider"
	"github.com/heverton-dev/LegoLoop/internal/roteamento"
	"github.com/heverton-dev/LegoLoop/internal/runner"
)

// prefixoModeloNo precede o modelo no runner.Result de um nó de código.
const prefixoModeloNo = "unit_task/"

type unitReport struct {
	Node     string   `json:"node"`
	Model    string   `json:"model"`
	Changed  []string `json:"changed"`
	ExitCode int      `json:"exit_code"`
	Gate     string   `json:"gate"`
	Passed   bool     `json:"passed"`
	Status   string   `json:"status,omitempty"`
	Summary  string   `json:"summary,omitempty"`
}

type attemptResult struct {
	report       unitReport
	failure      string
	cmdOut       []byte
	code         int
	usage        runner.TokenUsage
	err          error
	notes        []string
	modelo       string
	harness, via string
}

type unitPlan struct {
	model  string
	expr   *gate.Expr
	prompt string
	// indisponivel guarda a causa quando o candidato declarado não existe nesta máquina e a classe degrada:
	// o despacho vai direto ao próximo candidato elegível.
	indisponivel error
}

// prepareUnit valida modelo, gate, raiz do repositório e monta o prompt.
func (o *Orchestrix) prepareUnit(ctx context.Context, n dag.Node, workdir string, main *os.Root) (unitPlan, error) {
	var p unitPlan
	model, err := o.unitModelFor(n)
	var indisponivel error
	if err != nil {
		// Candidato declarado ausente nesta máquina: nano e micro seguem para o próximo elegível (política do
		// despacho); as demais classes não trocam de harness e a mensagem cita o harness declarado.
		if roteamento.PoliticaDeFalha(n.Nature) != roteamento.PoliticaDegrada {
			return p, fmt.Errorf("harness %s/%s indisponível: a classe %q não troca de harness: %w", harnessDe(n), n.Routing.Via, n.Nature, err)
		}
		model, indisponivel = n.Routing.Model, err
	}
	expr, err := gate.Compile(n.Output.Gate)
	if err != nil {
		return p, err
	}
	if err := requireRepoRoot(ctx, workdir); err != nil {
		return p, err
	}
	prompt, err := buildUnitPrompt(n, main)
	return unitPlan{model: model, expr: expr, prompt: prompt, indisponivel: indisponivel}, err
}

// write_boundary, command, gate do nó e, só se o gate passar, aplicação no workdir principal.
func (o *Orchestrix) runUnitTask(ctx context.Context, n dag.Node, workdir string) (runner.Result, error) {
	fail := func(err error) (runner.Result, error) {
		return runner.Result{}, fmt.Errorf("orchestrix: nó %q: %w", n.ID, err)
	}
	if !o.AllowUnitNos {
		return runner.Result{}, fmt.Errorf("orchestrix: nó %q é unit_no; rode com --allow-unit-no se confia neste Processo", n.ID)
	}
	main, err := os.OpenRoot(workdir)
	if err != nil {
		return runner.Result{}, err
	}
	defer main.Close()
	plan, err := o.prepareUnit(ctx, n, workdir, main)
	if err != nil {
		return fail(err)
	}
	var res runner.Result
	var report unitReport
	err = RunInWorktree(ctx, workdir, func(w *Worktree) error {
		var err error
		if res, report, err = o.unitInWorktree(ctx, n, w, plan); err != nil {
			return err
		}
		return w.Apply(report.Changed)
	})
	if err != nil {
		return res, fmt.Errorf("orchestrix: nó %q: %w", n.ID, err)
	}
	return res, writeReportIfMissing(main, n.Output.Artifact, report, true)
}

// unitInWorktree roda claude e command na worktree e decide o gate. Não escreve no principal.
func (o *Orchestrix) unitInWorktree(ctx context.Context, n dag.Node, w *Worktree, plan unitPlan) (runner.Result, unitReport, error) {
	seeded, err := seedContext(w, n)
	if err != nil {
		return runner.Result{}, unitReport{}, err
	}
	prompt, initialScore, err := o.prepareInitialPrompt(ctx, n, w.Dir, plan.prompt)
	if err != nil {
		return runner.Result{}, unitReport{}, err
	}
	res := runner.Result{Model: prefixoModeloNo + plan.model, Harness: harnessDe(n), Via: n.Routing.Via}
	base := prompt
	var last attemptResult
	for attempt := 0; ; attempt++ {
		att := o.unitAttempt(ctx, n, w, plan, prompt, seeded)
		res.Tokens = addUsage(res.Tokens, att.usage)
		res.Notes = append(res.Notes, att.notes...)
		if att.modelo != "" {
			res.Model, res.Harness, res.Via = prefixoModeloNo+att.modelo, att.harness, att.via
		}
		res.Notes = append(res.Notes, fmt.Sprintf("tentativa %d: US$ %.2f, %d tokens de saída", attempt+1, att.usage.CostUSD, att.usage.Output))
		res.ExitCode = att.code
		last = att
		if att.err != nil {
			return res, unitReport{}, att.err
		}
		if att.failure == "" {
			return res, att.report, nil
		}
		if attempt >= unitRetries(n) {
			return o.handleExhaustedRetries(ctx, n, w, res, last, initialScore)
		}
		dropProvisionalArtifact(w, n)
		prompt = retryPrompt(base, att.failure)
	}
}

func (o *Orchestrix) handleExhaustedRetries(ctx context.Context, n dag.Node, w *Worktree, res runner.Result, last attemptResult, initial gateScore) (runner.Result, unitReport, error) {
	final := extractGateScore(last.cmdOut, last.code)
	if isGateImprovement(initial, final) {
		if err := checkBoundary(last.report.Changed, allowedWrites(n)); err == nil {
			if err := checkBuild(ctx, w.Dir); err == nil {
				rep := last.report
				rep.Passed = false
				rep.Status = "parcial"
				res.Status = runner.StatusPartial
				res.ExitCode = 1
				res.Notes = append(res.Notes, fmt.Sprintf("retenção parcial: violações reduzidas (%+v -> %+v)", initial, final))
				return res, rep, nil
			}
		}
	}
	saveFailedPatch(w, n)
	return res, unitReport{}, runner.Permanent(fmt.Errorf("%s (após %d tentativa(s))", last.failure, 1+unitRetries(n)))
}

// dropProvisionalArtifact remove da worktree o artefato provisório que o gate gravou.
// Sem isso a próxima tentativa o enxergaria como alteração fora do write_boundary.
func dropProvisionalArtifact(w *Worktree, n dag.Node) {
	if n.Output.Artifact == "" {
		return
	}
	if root, err := os.OpenRoot(w.Dir); err == nil {
		defer root.Close()
		_ = root.Remove(filepath.FromSlash(n.Output.Artifact))
	}
}

// maxUnitRetries é o número de novas tentativas do claude, na mesma worktree, após falha do gate.
const maxUnitRetries = dag.MaxUnitRetries

// unitRetries devolve as retentativas do nó: retry_policy.max_retries, limitado ao teto, ou o teto.
func unitRetries(n dag.Node) int {
	if n.RetryPolicy == nil {
		return maxUnitRetries
	}
	return min(max(n.RetryPolicy.MaxRetries, 0), maxUnitRetries)
}

// addUsage soma o consumo de tokens de duas chamadas.
func addUsage(a, b runner.TokenUsage) runner.TokenUsage {
	return runner.TokenUsage{Input: a.Input + b.Input, Output: a.Output + b.Output, ReportedInput: a.ReportedInput + b.ReportedInput, CostUSD: a.CostUSD + b.CostUSD}
}

// retryPrompt repete o prompt base e anexa a falha da tentativa anterior.
func retryPrompt(base, failure string) string {
	return base + "\n## Tentativa anterior falhou\n\n" + failure +
		"\n\nCorrija todas as violações listadas, inclusive em comentários e em arquivos _test.go, e releia a lista no fim. As suas edições anteriores continuam na pasta de trabalho.\n"
}

// unitAttempt roda o claude, o command e o gate uma vez. A falha do gate volta em failure
// (texto vazio = gate aprovado). Erro de boundary, link ou execução volta em err e não retenta.
func (o *Orchestrix) unitAttempt(ctx context.Context, n dag.Node, w *Worktree, plan unitPlan, prompt string, seeded map[string][]byte) attemptResult {
	call, err := o.despachar(ctx, n, plan, prompt, w.Dir)
	usage, text := call.usage, call.text
	if err != nil {
		return attemptResult{usage: usage, notes: call.notas, modelo: call.modelo, harness: call.harness, via: call.via, err: err}
	}
	changed, err := unitChanged(ctx, n, w, seeded)
	if err != nil {
		return attemptResult{usage: usage, notes: call.notas, modelo: call.modelo, harness: call.harness, via: call.via, err: err}
	}
	if err := o.applyHygiene(ctx, w.Dir, changed); err != nil {
		return attemptResult{usage: usage, notes: call.notas, modelo: call.modelo, harness: call.harness, via: call.via, err: err}
	}
	cmdOut, code, err := o.unitCommand(ctx, n, w.Dir)
	if err != nil {
		return attemptResult{usage: usage, notes: call.notas, modelo: call.modelo, harness: call.harness, via: call.via, err: err}
	}
	modelo := plan.model
	if call.modelo != "" {
		modelo = call.modelo
	}
	report := unitReport{Node: n.ID, Model: modelo, Changed: changed, ExitCode: code,
		Gate: n.Output.Gate, Passed: true, Status: "ok", Summary: firstLine(text)}
	ok, err := o.unitGate(w, n, plan.expr, report)
	if err != nil {
		return attemptResult{report: report, usage: usage, notes: call.notas, modelo: call.modelo, harness: call.harness, via: call.via, err: fmt.Errorf("gate %q: %w", n.Output.Gate, err)}
	}
	if !ok {
		gateDetail := formatGateOutput(cmdOut, maxGateOutputBytes)
		msg := fmt.Sprintf("gate %q reprovou (exit_code=%d); claude respondeu: %s\nSaída do gate:\n%s",
			n.Output.Gate, code, firstLine(text), gateDetail)
		return attemptResult{report: report, failure: msg, cmdOut: cmdOut, code: code, usage: usage, notes: call.notas, modelo: call.modelo, harness: call.harness, via: call.via}
	}
	return attemptResult{report: report, usage: usage, notes: call.notas, modelo: call.modelo, harness: call.harness, via: call.via}
}

// unitGate avalia o gate com a worktree como raiz. O relatório provisório entra na worktree
// só para o gate poder exigir o artefato; a lista de alterados já está fechada e não o inclui.
func (o *Orchestrix) unitGate(w *Worktree, n dag.Node, expr *gate.Expr, report unitReport) (bool, error) {
	root, err := os.OpenRoot(w.Dir)
	if err != nil {
		return false, err
	}
	defer root.Close()
	if err := writeReportIfMissing(root, n.Output.Artifact, report, false); err != nil {
		return false, err
	}
	return expr.Eval(gate.Env{Root: root, ExitCode: report.ExitCode, Vars: o.Vars})
}

// writeReportIfMissing grava unitReport no artefato apenas quando o nó ou comando não o produziu.
func writeReportIfMissing(root *os.Root, rel string, report unitReport, indent bool) error {
	if rel == "" {
		return nil
	}
	if _, err := root.Stat(filepath.FromSlash(rel)); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var data []byte
	var err error
	if indent {
		data, err = json.MarshalIndent(report, "", "  ")
	} else {
		data, err = json.Marshal(report)
	}
	if err != nil {
		return err
	}
	return writeArtifact(root, rel, data)
}

// unitCommand roda o command do nó na worktree, sem shell. Sem command o código de saída é 0.
func (o *Orchestrix) unitCommand(ctx context.Context, n dag.Node, dir string) ([]byte, int, error) {
	if len(n.Command) == 0 {
		return nil, 0, nil
	}
	bin, err := resolveExecutable(n.Command[0])
	if err != nil {
		return nil, 0, err
	}
	out, stderrOut, code, err := o.spawnEnvCaptured(ctx, bin, o.expandArgs(n.Command[1:]), dir, nil, nil)
	if err != nil {
		return nil, code, appendStderr(err, stderrOut)
	}
	return append(out, stderrOut...), code, nil
}

// maxRedBytes limita a saída vermelha do command que entra no prompt.
const maxRedBytes = 20000

func (o *Orchestrix) prepareInitialPrompt(ctx context.Context, n dag.Node, dir, prompt string) (string, gateScore, error) {
	diagCmd := diagnosticCommand(n)
	if len(diagCmd) > 0 {
		bin, err := resolveExecutable(diagCmd[0])
		if err != nil {
			return "", gateScore{}, err
		}
		out, code, err := o.spawn(ctx, bin, o.expandArgs(diagCmd[1:]), dir, nil)
		if err != nil {
			return "", gateScore{}, err
		}
		score := extractGateScore(out, code)
		return withDiagOutput(prompt, out), score, nil
	}
	out, code, err := o.unitCommand(ctx, n, dir)
	if err != nil {
		return "", gateScore{}, err
	}
	score := extractGateScore(out, code)
	return withRedOutput(prompt, out, code), score, nil
}

func withDiagOutput(prompt string, out []byte) string {
	text := formatGateOutput(out, maxRedBytes)
	if text == "" {
		return prompt
	}
	return prompt + "\n## Diagnóstico do Gate (violações encontradas)\n\n" +
		"Corrija todas as violações listadas, inclusive em comentários e em arquivos _test.go, e releia a lista no fim.\n\n" +
		"```\n" + text + "\n```\n"
}

// promptWithRed roda o command na worktree antes do claude (Red do TDD) e anexa a falha ao prompt.
func (o *Orchestrix) promptWithRed(ctx context.Context, n dag.Node, dir, prompt string) (string, error) {
	out, code, err := o.unitCommand(ctx, n, dir)
	if err != nil {
		return "", err
	}
	return withRedOutput(prompt, out, code), nil
}

// withRedOutput anexa a saída do command ao prompt só quando ele falhou e imprimiu algo.
func withRedOutput(prompt string, out []byte, code int) string {
	text := formatGateOutput(out, maxRedBytes)
	if code == 0 || text == "" {
		return prompt
	}
	return prompt + "\n## Saída da verificação (falha atual)\n\n" +
		"Corrija todas as violações listadas, inclusive em comentários e em arquivos _test.go, e releia a lista no fim.\n\n" +
		"```\n" + text + "\n```\n"
}

// maxCmdTail limita a saída do command que entra na mensagem de erro do gate.
const maxCmdTail = 1500

// tailText devolve os últimos max bytes do texto, sem espaços nas pontas.
func tailText(b []byte, max int) string {
	s := strings.TrimSpace(string(b))
	if len(s) > max {
		s = "..." + s[len(s)-max:]
	}
	return s
}

// unitOutroHarness informa se o nó pede um harness que não seja o claude CLI.
func unitOutroHarness(n dag.Node) bool {
	h := n.Routing.Harness
	return h != "" && h != "claude"
}

// unitModelFor devolve o modelo do plano: o do roteamento para outro harness, o do claude CLI nos demais.
func (o *Orchestrix) unitModelFor(n dag.Node) (string, error) {
	if unitOutroHarness(n) || noViaRouter(n) {
		return n.Routing.Model, nil
	}
	return o.unitModel(n)
}

// chamarNo executa o nó no harness do roteamento. Outro harness só roda se estiver homologado.
func (o *Orchestrix) chamarNo(ctx context.Context, n dag.Node, model, prompt, dir string) (string, runner.TokenUsage, error) {
	if n.Routing.Harness == harnessDireto {
		return "", runner.TokenUsage{}, fmt.Errorf("nó %q: harness direto não edita arquivos; use um nó skill", n.ID)
	}
	if !unitOutroHarness(n) {
		env, err := o.envGateway(n)
		if err != nil {
			return "", runner.TokenUsage{}, err
		}
		text, usage, err := o.callClaudeToolsEnv(ctx, model, prompt, dir, nil, unitLimitsFor(n), env)
		return text, usage, o.semChave(err)
	}
	estado := o.estadoEfetivo(n.Routing.Harness, n.Routing.Via)
	text, usage, err := o.callHarnessInDir(ctx, provider.Source(n.Routing.Harness), estado, model, prompt, dir, n.Routing.Effort)
	if estado == estadoHomologado {
		o.vigiarBanimento(n.Routing.Harness, n.Routing.Via, text, err)
		if m := motivoBanimento(text, err); m != "" && err == nil {
			err = errors.New(m)
		}
	}
	return text, usage, err
}

// unitModel escolhe o primeiro modelo do roteamento que o claude CLI executa.
func (o *Orchestrix) unitModel(n dag.Node) (string, error) {
	r := n.Routing
	r.Model, r.Fallback = unitAlias(r.Model), unitAlias(r.Fallback)
	routes, err := o.routes(r)
	if err != nil {
		return "", err
	}
	for _, rt := range routes {
		if rt.src == provider.SourceClaudeCLI {
			return rt.model, nil
		}
	}
	return "", errors.New("unit_task exige um modelo do claude CLI no roteamento")
}

// unitModelAliases traduz os combos do 9Router usados nos DAGs para modelos do claude CLI.
var unitModelAliases = map[string]string{"code-fast": "sonnet", "code-pro": "sonnet", "flash": "haiku"}

// unitAlias devolve o modelo do claude CLI para um alias; nome sem alias volta igual.
func unitAlias(m string) string {
	if a, ok := unitModelAliases[m]; ok {
		return a
	}
	return m
}

// requireRepoRoot exige que workdir seja a raiz do repositório git: a worktree espelha a raiz.
func requireRepoRoot(ctx context.Context, workdir string) error {
	out, err := gitRun(ctx, workdir, "rev-parse", "--show-toplevel")
	if err != nil {
		return fmt.Errorf("workdir não é repositório git: %w", err)
	}
	top := strings.TrimSpace(string(out))
	a, errA := os.Stat(filepath.FromSlash(top))
	b, errB := os.Stat(workdir)
	if errA != nil || errB != nil || !os.SameFile(a, b) {
		return fmt.Errorf("workdir %q não é a raiz do repositório git (%s)", workdir, top)
	}
	return nil
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	if len(line) > 200 {
		line = line[:200]
	}
	return line
}

// saveFailedPatch salva o patch das alterações parciais quando todas as tentativas esgotam.
func saveFailedPatch(w *Worktree, n dag.Node) {
	if w == nil || n.ID == "" {
		return
	}
	ctx := context.Background()
	_, _ = gitRun(ctx, w.Dir, "add", "-N", ".")
	out, err := gitRun(ctx, w.Dir, "diff", "HEAD")
	if err != nil || len(strings.TrimSpace(string(out))) == 0 {
		return
	}
	dest := filepath.Join(w.Repo, "scratch", "gates", n.ID+".failed.patch")
	_ = os.MkdirAll(filepath.Dir(dest), 0o755)
	_ = os.WriteFile(dest, out, 0o644)
}
