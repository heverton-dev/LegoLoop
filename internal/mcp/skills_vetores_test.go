package mcp

import (
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/vetores"
)

func TestSkillSearchHibridoComVetoresETelemetria(t *testing.T) {
	skills := map[string]string{
		"scene-ir-vetorial": fmSkill("scene-ir-vetorial", "Compilador de grafos diagramaticos com camadas SVG identificadas e linter geometrico."),
		"audio-ffmpeg":      fmSkill("audio-ffmpeg", "Normalizacao LUFS e mixagem multipista."),
	}
	e := indexarRank(t, skills)

	// Consulta sem palavra exata do título/resumo no token exato ("vetores diagramas")
	got := e.SearchModo("diagramas grafos camadas vetoriais", 2, "vetorial")
	if len(got) == 0 || got[0].ID != "scene-ir-vetorial" {
		t.Fatalf("busca vetorial falhou: %+v", got)
	}

	st, err := vetores.Abrir(filepath.Join(t.TempDir(), "mcp_vet.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.RegistrarTelemetria(vetores.EventoTelemetria{
		TargetID:   "skill:scene-ir-vetorial",
		TargetKind: "skill",
		Success:    true,
		QCScore:    0.99,
	}); err != nil {
		t.Fatal(err)
	}
	e.ConectarVetores(st)

	hib := e.Search("diagramas grafos", 2)
	if len(hib) == 0 || hib[0].ID != "scene-ir-vetorial" {
		t.Fatalf("busca hibrida com telemetria conectada falhou: %+v", hib)
	}
}
