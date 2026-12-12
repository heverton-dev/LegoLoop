package commit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ScriptGate é o caminho do gate do publisher, relativo à raiz do repositório.
const ScriptGate = "skills/legoloop-github-publisher/scripts/clean_publish_gate.py"

const limiteGate = 150 * time.Second

// ResultadoGate é o que o gate `audit` devolve em JSON.
type ResultadoGate struct {
	Status   string `json:"status"`
	Manifest string `json:"manifest_sha256"`
	Summary  struct {
		Blockers int `json:"blockers_count"`
		Warnings int `json:"warnings_count"`
	} `json:"summary"`
	Blockers []map[string]any `json:"blockers"`
}

// Aprovado diz se o gate liberou a publicação.
func (r ResultadoGate) Aprovado() bool { return r.Status == "PASS" }

// FuncaoGate roda a auditoria. Devolve ausente=true quando o gate não existe no repositório.
type FuncaoGate func(ctx context.Context, raiz string) (res ResultadoGate, ausente bool, err error)

// errGate marca reprovação ou falha do gate: o commit existe, o push não sai e o rebuild ainda roda.
type errGate struct{ err error }

func (e errGate) Error() string { return e.err.Error() }

// GateReal roda `clean_publish_gate.py audit` com limite de tempo e sem entrada padrão.
func GateReal(ctx context.Context, raiz string) (ResultadoGate, bool, error) {
	var res ResultadoGate
	script := filepath.Join(raiz, filepath.FromSlash(ScriptGate))
	if _, err := os.Stat(script); err != nil {
		return res, true, nil
	}
	py := ""
	for _, nome := range []string{"python", "python3", "py"} {
		if p, err := exec.LookPath(nome); err == nil {
			py = p
			break
		}
	}
	if py == "" {
		return res, false, errors.New("python não encontrado no PATH")
	}
	ctx, cancela := context.WithTimeout(ctx, limiteGate)
	defer cancela()
	cmd := exec.CommandContext(ctx, py, "-I", script, "audit", "--repo-dir", raiz)
	cmd.Dir = raiz
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	runErr := cmd.Run()
	if jerr := json.Unmarshal(out.Bytes(), &res); jerr != nil {
		if ctx.Err() != nil {
			return res, false, fmt.Errorf("o gate passou de %s", limiteGate)
		}
		return res, false, fmt.Errorf("saída do gate ilegível (%v): %s", runErr, strings.TrimSpace(errOut.String()))
	}
	return res, false, nil
}

// rodarGate aplica o gate e devolve errGate se o push deve ser barrado.
func rodarGate(ctx context.Context, stdout io.Writer, raiz string, gate FuncaoGate) error {
	if gate == nil {
		gate = GateReal
	}
	res, ausente, err := gate(ctx, raiz)
	if ausente {
		fmt.Fprintf(stdout, "Gate do publisher ausente (%s): push segue sem auditoria.\n", ScriptGate)
		return nil
	}
	if err != nil {
		return errGate{err: fmt.Errorf("gate do publisher falhou, push barrado: %w", err)}
	}
	if res.Aprovado() {
		fmt.Fprintf(stdout, "Gate do publisher aprovado (%d avisos, manifest %.12s).\n", res.Summary.Warnings, res.Manifest)
		return nil
	}
	fmt.Fprintf(stdout, "Gate do publisher reprovou: %d bloqueios, %d avisos.\n", res.Summary.Blockers, res.Summary.Warnings)
	for i, b := range res.Blockers {
		if i == 5 {
			fmt.Fprintf(stdout, "  ... mais %d bloqueios\n", len(res.Blockers)-5)
			break
		}
		fmt.Fprintf(stdout, "  %v: %v\n", b["type"], b["file"])
	}
	return errGate{err: fmt.Errorf("gate do publisher reprovou (%d bloqueios), push barrado; o commit local ficou", res.Summary.Blockers)}
}
