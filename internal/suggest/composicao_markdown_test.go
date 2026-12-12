package suggest

import (
	"os"
	"strings"
	"testing"
)

func TestMarkdownComposicao(t *testing.T) {
	res := ResultadoComposicao{
		Modo: ModoTema,
		Tema: "videos animados",
		Sugestoes: []SugestaoComposicao{
			{
				Indice:          1,
				NomeSugerido:    "legoloop-blender-motion-video",
				Pecas:           []string{"blender-motion-state-inspection", "ai-motion-graphics"},
				ResumoParagrafo: "Encadeia inspeção de cena Blender com geração de motion graphics para produzir vídeo animado.",
				ResultadoFinal:  "Artifact:Code",
				Nota:            8.5,
				ComboEstimado:   "t-agente-128k",
				LatenciaEstS:    4.8,
			},
		},
	}

	md := FormatarMarkdownComposicao(res)
	for _, trecho := range []string{
		"# Sugestões de Composição — videos animados",
		"## [1] legoloop-blender-motion-video",
		"**Nome sugerido:** `legoloop-blender-motion-video`",
		"**Peças e processos:** `blender-motion-state-inspection`, `ai-motion-graphics`",
		"**O que faz:** Encadeia inspeção de cena Blender com geração de motion graphics para produzir vídeo animado.",
		"**Entrega:** Artifact:Code",
		"**Nota:** 8.5/10",
	} {
		if !strings.Contains(md, trecho) {
			t.Fatalf("markdown sem trecho esperado %q:\n%s", trecho, md)
		}
	}

	caminho, err := GravarMarkdownTemporario(res)
	if err != nil {
		t.Fatalf("GravarMarkdownTemporario erro: %v", err)
	}
	defer os.Remove(caminho)

	lido, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatalf("erro ao ler arquivo temporário %s: %v", caminho, err)
	}
	if string(lido) != md {
		t.Fatalf("conteúdo do arquivo temporário difere do markdown gerado")
	}
}
