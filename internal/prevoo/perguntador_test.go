package prevoo_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
	"github.com/heverton-dev/LegoLoop/internal/prevoo"
)

func TestPerguntadorChat_FormatoEInteracao(t *testing.T) {
	req := dag.Requisito{Nome: "ffmpeg"}
	prompt := prevoo.FormatarPromptStopGate(req)

	if !strings.Contains(prompt, "[1] eu instalo") ||
		!strings.Contains(prompt, "[2] autorizo o pré-voo a instalar") ||
		!strings.Contains(prompt, "[0] cancelar") {
		t.Fatalf("prompt não contém as 3 opções canônicas: %s", prompt)
	}

	opcoes := prevoo.OpcoesStopGateInstalacao()
	if len(opcoes) != 3 {
		t.Fatalf("esperado 3 opções canônicas, obteve %d", len(opcoes))
	}

	var bufOut bytes.Buffer
	bufIn := strings.NewReader("2\n")

	p := &prevoo.PerguntadorChat{
		Leitor: bufIn,
		Saida:  &bufOut,
	}

	resp, err := p.Perguntar(context.Background(), prompt)
	if err != nil {
		t.Fatalf("erro ao perguntar: %v", err)
	}
	if resp != "2" {
		t.Errorf("esperado resposta '2', obteve %q", resp)
	}
	if !strings.Contains(bufOut.String(), "ffmpeg") {
		t.Errorf("saída não contém o nome do requisito: %s", bufOut.String())
	}
}
