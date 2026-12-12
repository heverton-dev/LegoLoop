package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/suggest"
)

func TestCLISugerirComposicaoEscolhaECanonizacao(t *testing.T) {
	deps := suggest.DepsComposicao{
		Pecas: []suggest.PecaInventariada{
			{ID: "roteiro-video", Nome: "Roteiro Video", Descricao: "Cria roteiro para videos animados", Tags: []string{"video", "animado"}, Entrada: "tema", Saida: "roteiro", Reputacao: 0.9, TemGate: true},
			{ID: "render-animado", Nome: "Render Animado", Descricao: "Renderiza cenas de videos animados", Tags: []string{"video", "animado"}, Entrada: "roteiro", Saida: "video_mp4", Reputacao: 0.95, TemGate: true},
			{ID: "voz-narracao", Nome: "Voz Narracao", Descricao: "Gera audio narrado", Tags: []string{"video", "audio"}, Entrada: "roteiro", Saida: "audio_wav", Reputacao: 0.85, TemGate: true},
		},
	}

	var out, errBuf bytes.Buffer
	code := executarSugerirComposicao(context.Background(), []string{"--tema", "videos animados", "--json"}, Deps{
		Stdout: &out,
		Stderr: &errBuf,
		Stdin:  strings.NewReader(""),
	}, sugerirComposicaoDeps{
		carregar: func(_, _ string) (suggest.DepsComposicao, error) { return deps, nil },
	})
	if code != 0 {
		t.Fatalf("esperado exit 0, veio %d: %s", code, errBuf.String())
	}
	var res suggest.ResultadoComposicao
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("JSON inválido: %v\nsaída:\n%s", err, out.String())
	}
	if len(res.Sugestoes) == 0 {
		t.Fatalf("esperado ao menos 1 sugestão")
	}

	// Escolha válida dispara fabricar -> canonizar -> espinha verificar
	var chamadas []string
	out.Reset()
	errBuf.Reset()
	code = executarSugerirComposicao(context.Background(), []string{"--tema", "videos animados", "--escolher", "1", "--yes"}, Deps{
		Stdout: &out,
		Stderr: &errBuf,
		Stdin:  strings.NewReader(""),
	}, sugerirComposicaoDeps{
		carregar: func(_, _ string) (suggest.DepsComposicao, error) { return deps, nil },
		executarEtapa: func(_ context.Context, etapa string, _ suggest.SugestaoComposicao) error {
			chamadas = append(chamadas, etapa)
			return nil
		},
	})
	if code != 0 {
		t.Fatalf("escolha válida falhou (%d): %s", code, errBuf.String())
	}
	want := "fabricar,canonizar,espinha-verificar"
	if got := strings.Join(chamadas, ","); got != want {
		t.Fatalf("ordem de execução = %q, esperado %q", got, want)
	}
	if !strings.Contains(out.String(), "**Nome sugerido:**") || !strings.Contains(out.String(), "Markdown temporário:") {
		t.Fatalf("esperava saída em Markdown estruturado com arquivo temporário, obteve:\n%s", out.String())
	}

	// Escolha fora do intervalo não dispara nada
	chamadas = nil
	errBuf.Reset()
	code = executarSugerirComposicao(context.Background(), []string{"--tema", "videos animados", "--escolher", "99", "--yes"}, Deps{
		Stdout: &out,
		Stderr: &errBuf,
		Stdin:  strings.NewReader(""),
	}, sugerirComposicaoDeps{
		carregar: func(_, _ string) (suggest.DepsComposicao, error) { return deps, nil },
		executarEtapa: func(_ context.Context, etapa string, _ suggest.SugestaoComposicao) error {
			chamadas = append(chamadas, etapa)
			return nil
		},
	})
	if code == 0 || len(chamadas) != 0 {
		t.Fatalf("escolha inválida deveria falhar sem efeitos: code=%d chamadas=%v", code, chamadas)
	}
}
