package studiodiscovery

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestGerarManifestoOndaSublotesEAtomicidade(t *testing.T) {
	nomes := []string{
		"Studio FPA", "Studio Close", "Studio Caixa", "Studio Concilia", "Studio Terminal",
		"Studio Extrato", "Studio Valuation", "Studio Custo", "Studio Audit", "Studio Sped",
	}
	ranqueados := make([]CandidatoRanqueado, 0, len(nomes))
	for i, n := range nomes {
		ranqueados = append(ranqueados, CandidatoRanqueado{
			Ordem: i + 1, Nome: n, Score: 95.0 - float64(i),
		})
	}
	dir := t.TempDir()
	manifest, err := GerarManifestoOnda(ranqueados, OpcoesManifesto{
		VerticalAlvo:    "Analistas Financeiros",
		AppAncora:       "Studio BI",
		Categoria:       "Financas",
		PaletaBloqueada: []string{"#38BDF8"},
		DirSaida:        dir,
	})
	if err != nil {
		t.Fatalf("erro inesperado em GerarManifestoOnda: %v", err)
	}
	if manifest.SchemaVersion != SchemaWaveManifest {
		t.Fatalf("schema inesperado: %s", manifest.SchemaVersion)
	}
	if len(manifest.Apps) != 10 || manifest.SelecaoFinal != 10 {
		t.Fatalf("esperava 10 apps, obteve %d", len(manifest.Apps))
	}
	if len(manifest.Sublotes) != 3 || len(manifest.Sublotes[0]) != 5 || len(manifest.Sublotes[1]) != 5 || len(manifest.Sublotes[2]) != 1 {
		t.Fatalf("sublotes inesperados: %+v", manifest.Sublotes)
	}
	if manifest.ArquivoHandoff != "roadmap_suite_studio_financas_handoff_01_fpa.md" {
		t.Fatalf("arquivo handoff inesperado: %s", manifest.ArquivoHandoff)
	}
	if manifest.Sublotes[2][0] != manifest.ArquivoHandoff {
		t.Fatalf("ultimo sublote deve conter apenas o handoff: %+v", manifest.Sublotes[2])
	}
	coresVistas := map[string]bool{"#38BDF8": true}
	for _, a := range manifest.Apps {
		if coresVistas[a.CorHex] || coresVistas[a.BrandTextHex] {
			t.Fatalf("colisao de cor detectada no app %s: %s/%s", a.Slug, a.CorHex, a.BrandTextHex)
		}
		coresVistas[a.CorHex] = true
		coresVistas[a.BrandTextHex] = true
		if a.ContrasteDarkMin < 7.0 || a.ContrasteLightMin < 7.0 {
			t.Fatalf("app %s fora de AAA: %+v", a.Slug, a)
		}
	}

	caminho := filepath.Join(dir, NomeArquivoWaveManifest)
	dados, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatalf("wave_manifest.json nao gravado: %v", err)
	}
	var lido WaveManifest
	if err := json.Unmarshal(dados, &lido); err != nil {
		t.Fatalf("json invalido em wave_manifest.json: %v", err)
	}
	if lido.ArquivoHandoff != manifest.ArquivoHandoff {
		t.Fatalf("conteudo gravado difere do retornado")
	}
	carregado, err := CarregarManifestoOnda(caminho)
	if err != nil || len(carregado.Apps) != 10 {
		t.Fatalf("CarregarManifestoOnda falhou: err=%v apps=%d", err, len(carregado.Apps))
	}
}

func TestGerarManifestoOndaErros(t *testing.T) {
	if _, err := GerarManifestoOnda(nil, OpcoesManifesto{Categoria: "Financas"}); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para lista vazia, obteve %v", err)
	}
	itens := []CandidatoRanqueado{{Ordem: 1, Nome: "Studio FPA", Score: 90}}
	if _, err := GerarManifestoOnda(itens, OpcoesManifesto{Categoria: "Financas", TamanhoSublote: 6}); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para sublote > 5, obteve %v", err)
	}
	dups := []CandidatoRanqueado{
		{Ordem: 1, Nome: "Studio FPA", Score: 90},
		{Ordem: 2, Nome: "studio-fpa", Score: 85},
	}
	if _, err := GerarManifestoOnda(dups, OpcoesManifesto{Categoria: "Financas"}); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para slug duplicado, obteve %v", err)
	}
	comCor := []CandidatoRanqueado{{Ordem: 1, Nome: "Studio FPA", Score: 90, CorHex: "#38BDF8", BrandTextHex: "#034E7B"}}
	m, err := GerarManifestoOnda(comCor, OpcoesManifesto{Categoria: "Financas"})
	if err != nil || m.Apps[0].CorHex != "#38BDF8" {
		t.Fatalf("cor explicita valida falhou: err=%v m=%+v", err, m)
	}
	if _, err := CarregarManifestoOnda(filepath.Join(t.TempDir(), "nao-existe.json")); err == nil {
		t.Fatalf("esperava erro ao carregar manifesto inexistente")
	}
	invalido := filepath.Join(t.TempDir(), "quebrado.json")
	if err := os.WriteFile(invalido, []byte("{invalido"), 0o644); err != nil {
		t.Fatalf("gravar json quebrado: %v", err)
	}
	if _, err := CarregarManifestoOnda(invalido); !errors.Is(err, ErrEntradaInvalida) {
		t.Fatalf("esperava ErrEntradaInvalida para json quebrado, obteve %v", err)
	}
}
