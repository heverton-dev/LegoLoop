package migrar

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/dagbruto"
)

// ValidoPython indica o resultado do oráculo Python no relatório.
const (
	PythonNaoExecutado = "nao_executado"
)

// RelatorioV5 é o relatório do dry-run de um Processo (SPEC seção 5.C).
type RelatorioV5 struct {
	Slug         string    `json:"slug"`
	Aceito       bool      `json:"aceito"`
	Motivo       string    `json:"motivo,omitempty"`
	IDs          []ParID   `json:"ids"`
	ValidoGo     bool      `json:"valido_go"`
	ValidoPython string    `json:"valido_python"`
	Cobertura    Cobertura `json:"cobertura"`
	Bloqueios    []string  `json:"bloqueios"`
}

// SimularV5 lê o DAG legado de dir/<slug> e propõe o v5 sem gravar nada. Devolve o relatório e os bytes
// do v5 proposto (nil quando o DAG não monta). Erro só para falha de leitura ou de formato do legado.
func SimularV5(dir, slug string) (RelatorioV5, []byte, error) {
	b, err := os.ReadFile(filepath.Join(dir, slug, nomeDagProcesso))
	if err != nil {
		return RelatorioV5{}, nil, err
	}
	if b, err = dagbruto.DoLegado(b); err != nil {
		return RelatorioV5{}, nil, err
	}
	var d dag.DAG
	if err := json.Unmarshal(b, &d); err != nil {
		return RelatorioV5{}, nil, fmt.Errorf("DAG legado de %s ilegível: %w", slug, err)
	}
	rel := RelatorioV5{Slug: slug, IDs: []ParID{}, ValidoPython: PythonNaoExecutado, Cobertura: Cobertura{Faltando: []string{}}}
	l := Linha{Tipos: map[string]int{}}
	descreverNos(&l, d)
	rel.Bloqueios = bloqueiosDe(l, d)
	doc, pares, err := MontarDocumentoV5(d)
	if err != nil {
		rel.Motivo = err.Error()
		return rel, nil, nil
	}
	rel.IDs, rel.ValidoGo = pares, true
	if rel.Cobertura, err = ConferirCobertura(d, doc); err != nil {
		rel.Motivo = err.Error()
		return rel, doc, nil
	}
	rel.Aceito = rel.Cobertura.Completa()
	if !rel.Aceito {
		rel.Motivo = "cobertura incompleta"
	}
	conferirPython(&rel, dir, doc)
	return rel, doc, nil
}

// conferirPython roda o oráculo Python quando o script existe ao lado de dir (raiz do repositório).
// Script ausente deixa o resultado como oraculo_ausente. Python ausente ou FAIL reprova o relatório.
func conferirPython(rel *RelatorioV5, dir string, doc []byte) {
	script := filepath.Join(filepath.Dir(dir), "internal", "dag", "v5", "oraculo54", "validate_dag_ir_v5.4.py")
	if _, err := os.Stat(script); err != nil {
		rel.ValidoPython = "oraculo_ausente"
		return
	}
	r, err := ValidarComPython(script, doc)
	if err != nil {
		rel.ValidoPython, rel.Aceito, rel.Motivo = "erro", false, err.Error()
		return
	}
	rel.ValidoPython = r.Status
	if r.Status != "PASS" {
		rel.Aceito, rel.Motivo = false, "o oráculo Python reprovou: "+strings.Join(r.Erros, "; ")
	}
}
