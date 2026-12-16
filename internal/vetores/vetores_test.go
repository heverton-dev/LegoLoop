package vetores

import (
	"path/filepath"
	"testing"
)

func TestVetorSemanticoDeterminismoEMorfologia(t *testing.T) {
	v1 := GerarVetorSemantico("animacao diagramatica estilo bytebytego svg", DimensaoPadrao)
	v2 := GerarVetorSemantico("animacao diagramatica estilo bytebytego svg", DimensaoPadrao)
	if Cosseno(v1, v2) < 0.9999 {
		t.Fatalf("esperado cosseno ~1.0 para textos identicos, obtido %.4f", Cosseno(v1, v2))
	}

	vAproximado := GerarVetorSemantico("animacoes diagramas estilos vetoriais svg", DimensaoPadrao)
	vDistante := GerarVetorSemantico("receita culinaria chocolate fermento bolo", DimensaoPadrao)
	cosProx := Cosseno(v1, vAproximado)
	cosDist := Cosseno(v1, vDistante)
	if cosProx <= cosDist {
		t.Fatalf("esperado similaridade semantica/morfologica maior (%0.4f) que assunto nao relacionado (%0.4f)", cosProx, cosDist)
	}

	blob := CodificarFloat32(v1)
	dec := DecodificarFloat32(blob)
	if Cosseno(v1, dec) < 0.99999 {
		t.Fatalf("roundtrip Float32 degradou vetor: %.6f", Cosseno(v1, dec))
	}
}

func TestStoreBuscaHibridaClusterETelemetria(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "vetores.db")
	st, err := Abrir(dbPath)
	if err != nil {
		t.Fatalf("Abrir falhou: %v", err)
	}
	defer st.Close()

	docs := []Documento{
		{
			ID:              "skill:animacao-svg",
			SourceRepo:      "legoloop",
			Kind:            "skill",
			Title:           "Motor SVG Diagrama Vetorial",
			Text:            "Gera scene_ir id-indexed svg camadas vetoriais animadas sem sobreposicao",
			Tags:            []string{"svg", "scene_ir", "gsap"},
			ReputationScore: 0.75,
			QCPassRate:      0.75,
		},
		{
			ID:              "processo:legoloop-pagina-viva",
			SourceRepo:      "legoloop",
			Kind:            "processo",
			Title:           "Pagina Viva DAG Video",
			Text:            "Orquestra roteiro voz narracao ducking lufs render ffmpeg timeline",
			Tags:            []string{"video", "audio", "ffmpeg"},
			ReputationScore: 0.85,
			QCPassRate:      0.85,
		},
		{
			ID:              "anticorpo:overlap-legenda",
			SourceRepo:      "legoloop",
			Kind:            "anticorpo",
			Title:           "Bloqueio Sobreposicao Legenda",
			Text:            "Detecta colisao bbox texto dentro da zona segura inferior y>=1460",
			Tags:            []string{"qc", "bbox", "legenda"},
			ReputationScore: 0.70,
			QCPassRate:      0.70,
		},
	}
	for _, d := range docs {
		if err := st.UpsertDocumento(d); err != nil {
			t.Fatalf("UpsertDocumento %s falhou: %v", d.ID, err)
		}
	}

	// Consulta com variação morfológica sem termo idêntico literal ("sobreposicoes vetores")
	hits, err := st.BuscarHibrido("diagramas vetores camadas sem sobreposicoes", BuscaOpcoes{TopK: 3})
	if err != nil {
		t.Fatalf("BuscarHibrido falhou: %v", err)
	}
	if len(hits) != 3 {
		t.Fatalf("esperado 3 hits, obtido %d", len(hits))
	}
	if hits[0].ID != "skill:animacao-svg" {
		t.Fatalf("esperado skill:animacao-svg em #1, obtido %s (score=%.4f)", hits[0].ID, hits[0].Score)
	}

	clusters, err := st.ClusterizarSemantico(2)
	if err != nil {
		t.Fatalf("ClusterizarSemantico falhou: %v", err)
	}
	if len(clusters) != 2 {
		t.Fatalf("esperado 2 clusters, obtido %d", len(clusters))
	}

	// Fecha loop com telemetria real positiva em "anticorpo:overlap-legenda"
	for i := 0; i < 4; i++ {
		if err := st.RegistrarTelemetria(EventoTelemetria{
			TargetID:   "anticorpo:overlap-legenda",
			TargetKind: "anticorpo",
			Repo:       "legoloop",
			Success:    true,
			QCScore:    0.96,
			DurationS:  1.2,
		}); err != nil {
			t.Fatalf("RegistrarTelemetria falhou: %v", err)
		}
	}
	taxas, err := st.TaxasReais("anticorpo:overlap-legenda")
	if err != nil {
		t.Fatalf("TaxasReais falhou: %v", err)
	}
	if taxas.Total != 4 || taxas.Sucessos != 4 || taxas.PassRate < 0.99 {
		t.Fatalf("taxas inesperadas apos telemetria: %+v", taxas)
	}

	env, err := st.ExportarEnvelopeV1()
	if err != nil {
		t.Fatalf("ExportarEnvelopeV1 falhou: %v", err)
	}
	if env.SchemaVersion != SchemaVersion || len(env.Documents) != 3 || len(env.TelemetryEvents) != 4 {
		t.Fatalf("envelope v1 inconsistente: schema=%s docs=%d evts=%d", env.SchemaVersion, len(env.Documents), len(env.TelemetryEvents))
	}
}
