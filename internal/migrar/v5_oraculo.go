package migrar

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const limiteOraculo = 30 * time.Second

// ResultadoPython é a resposta do oráculo Python (campos status e errors do script).
type ResultadoPython struct {
	Status string   `json:"status"`
	Erros  []string `json:"errors"`
}

// ValidarComPython roda o oráculo Python sobre o documento v5 e devolve o resultado.
// Python ausente, tempo esgotado ou saída ilegível voltam como erro.
func ValidarComPython(script string, doc []byte) (ResultadoPython, error) {
	for _, bin := range []string{"python", "python3"} {
		if _, err := exec.LookPath(bin); err == nil {
			return validarComBinario(bin, script, doc)
		}
	}
	return ResultadoPython{}, fmt.Errorf("python ausente: o oráculo v5 exige python no PATH")
}

func validarComBinario(bin, script string, doc []byte) (ResultadoPython, error) {
	if _, err := exec.LookPath(bin); err != nil {
		return ResultadoPython{}, fmt.Errorf("python ausente (%s): %w", bin, err)
	}
	pasta, err := os.MkdirTemp("", "oraculo-v5-")
	if err != nil {
		return ResultadoPython{}, err
	}
	defer os.RemoveAll(pasta)
	arquivo := filepath.Join(pasta, "dag.json")
	if err := os.WriteFile(arquivo, doc, 0o644); err != nil {
		return ResultadoPython{}, err
	}
	return executarOraculo(bin, script, arquivo)
}

func executarOraculo(bin, script, arquivo string) (ResultadoPython, error) {
	ctx, cancela := context.WithTimeout(context.Background(), limiteOraculo)
	defer cancela()
	cmd := exec.CommandContext(ctx, bin, "-I", script, arquivo)
	var saida bytes.Buffer
	cmd.Stdout = &saida
	cmd.Stdin = nil
	err := cmd.Run()
	if ctx.Err() != nil {
		return ResultadoPython{}, fmt.Errorf("o oráculo python passou de %s", limiteOraculo)
	}
	var r ResultadoPython
	if jerr := json.Unmarshal(saida.Bytes(), &r); jerr != nil {
		return ResultadoPython{}, fmt.Errorf("saída do oráculo ilegível (%v, erro de execução %v)", jerr, err)
	}
	return r, nil
}
