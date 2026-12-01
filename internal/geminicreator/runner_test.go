package geminicreator

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type driverFalso struct {
	chamadas []Solicitacao
	aoRodar  func(sol Solicitacao) (ResultadoItem, error)
}

func (f *driverFalso) Executar(_ context.Context, sol Solicitacao) (ResultadoItem, error) {
	f.chamadas = append(f.chamadas, sol)
	if f.aoRodar != nil {
		return f.aoRodar(sol)
	}
	return ResultadoItem{
		Slug:     sol.Bastao.Slug,
		Nome:     sol.Bastao.Nome,
		Status:   "sucesso",
		Arquivos: sol.Arquivos,
	}, nil
}

func TestExecutarDryRunGravaRecibo(t *testing.T) {
	dir := t.TempDir()
	bastaoArq := filepath.Join(dir, "roadmap_handoff_05_terminal.md")
	specArq := filepath.Join(dir, "spec_05_studio_terminal.md")
	mestreArq := filepath.Join(dir, "spec_suite_studio_apps-v2.md")
	_ = os.WriteFile(bastaoArq, []byte(bastaoExemplo), 0o600)
	_ = os.WriteFile(specArq, []byte("# spec terminal"), 0o600)
	_ = os.WriteFile(mestreArq, []byte("# spec mestre"), 0o600)

	saida := filepath.Join(dir, "out")
	drv := &driverFalso{}
	cfg := Config{
		Alvo:     AlvoChrome,
		Bastao:   bastaoArq,
		Spec:     specArq,
		Mestre:   mestreArq,
		DirSaida: saida,
		DryRun:   true,
		Timeout:  time.Minute,
	}
	rec, err := Executar(context.Background(), cfg, drv)
	if err != nil {
		t.Fatalf("dry-run falhou: %v", err)
	}
	if len(drv.chamadas) != 0 {
		t.Fatalf("dry-run nao deveria chamar driver, chamou %d vezes", len(drv.chamadas))
	}
	if len(rec.Itens) != 1 || rec.Itens[0].Status != "dry-run" {
		t.Fatalf("recibo inesperado: %+v", rec)
	}
	raw, err := os.ReadFile(filepath.Join(saida, "CREATOR_RECEIPT.json"))
	if err != nil {
		t.Fatalf("recibo nao gravado: %v", err)
	}
	var lido Recibo
	if err := json.Unmarshal(raw, &lido); err != nil || lido.Alvo != AlvoChrome {
		t.Fatalf("recibo JSON invalido: err=%v lido=%+v", err, lido)
	}
}

func TestExecutarModoLoteEncadeiaProximoBastao(t *testing.T) {
	dir := t.TempDir()
	bastao1 := filepath.Join(dir, "roadmap_handoff_05_terminal.md")
	spec1 := filepath.Join(dir, "spec_05_studio_terminal.md")
	spec2 := filepath.Join(dir, "spec_06_studio_valuation.md")
	mestre := filepath.Join(dir, "spec_suite_studio_apps-v2.md")
	_ = os.WriteFile(bastao1, []byte(bastaoExemplo), 0o600)
	_ = os.WriteFile(spec1, []byte("# spec 05"), 0o600)
	_ = os.WriteFile(spec2, []byte("# spec 06"), 0o600)
	_ = os.WriteFile(mestre, []byte("# mestre"), 0o600)

	saida := filepath.Join(dir, "out")
	_ = os.MkdirAll(saida, 0o755)
	bastao2Conteudo := "# Bastão 06\n## 0.2 Prompt\n```\n- Nome visível: Studio Valuation\n- Slug: studio-valuation\n```\n"

	drv := &driverFalso{
		aoRodar: func(sol Solicitacao) (ResultadoItem, error) {
			if sol.Bastao.Slug == "studio-terminal" {
				_ = os.WriteFile(filepath.Join(saida, "roadmap_suite_studio_financas_handoff_06_valuation.md"), []byte(bastao2Conteudo), 0o600)
			}
			return ResultadoItem{Slug: sol.Bastao.Slug, Status: "sucesso", Arquivos: sol.Arquivos}, nil
		},
	}
	cfg := Config{
		Alvo:     AlvoGeminiApp,
		Bastao:   bastao1,
		Spec:     spec1,
		Mestre:   mestre,
		DirSpecs: dir,
		DirSaida: saida,
		Lote:     true,
		Limite:   5,
	}
	rec, err := Executar(context.Background(), cfg, drv)
	if err != nil {
		t.Fatalf("lote falhou: %v", err)
	}
	if len(rec.Itens) != 2 || rec.Itens[0].Slug != "studio-terminal" || rec.Itens[1].Slug != "studio-valuation" {
		t.Fatalf("itens do lote incorretos: %+v", rec.Itens)
	}
}

func TestExecutarApp1Com2ArquivosEEncadeiaApp2Com3Arquivos(t *testing.T) {
	dir := t.TempDir()
	spec1 := filepath.Join(dir, "spec_01_studio_fpa.md")
	spec2 := filepath.Join(dir, "spec_02_studio_close.md")
	mestre := filepath.Join(dir, "spec_suite_studio_apps-v2.md")
	_ = os.WriteFile(spec1, []byte("# Especificação Técnica #01 — Studio FPA (`studio-fpa`)\n"), 0o600)
	_ = os.WriteFile(spec2, []byte("# Especificação Técnica #02 — Studio Close (`studio-close`)\n"), 0o600)
	_ = os.WriteFile(mestre, []byte("# Spec Mestre v6.4\n"), 0o600)

	saida := filepath.Join(dir, "out")
	_ = os.MkdirAll(saida, 0o755)
	handoff02 := "# Bastão 02\n## 0.2 Prompt\n```\n- Nome visível: Studio Close\n- Slug: studio-close\n```\n"

	drv := &driverFalso{
		aoRodar: func(sol Solicitacao) (ResultadoItem, error) {
			if sol.Bastao.Slug == "studio-fpa" {
				if len(sol.Arquivos) != 2 {
					t.Errorf("app 1 deveria enviar 2 arquivos, enviou %d", len(sol.Arquivos))
				}
				_ = os.WriteFile(filepath.Join(saida, "roadmap_suite_studio_handoff_02_close.md"), []byte(handoff02), 0o600)
			}
			if sol.Bastao.Slug == "studio-close" && len(sol.Arquivos) != 3 {
				t.Errorf("app 2 deveria enviar 3 arquivos, enviou %d", len(sol.Arquivos))
			}
			return ResultadoItem{Slug: sol.Bastao.Slug, Status: "sucesso", Arquivos: sol.Arquivos}, nil
		},
	}
	rec, err := Executar(context.Background(), Config{
		Alvo:     AlvoChrome,
		Spec:     spec1,
		Mestre:   mestre,
		DirSpecs: dir,
		DirSaida: saida,
		Lote:     true,
		Limite:   5,
	}, drv)
	if err != nil {
		t.Fatalf("execucao 2->3 arquivos falhou: %v", err)
	}
	if len(rec.Itens) != 2 || len(rec.Itens[0].Arquivos) != 2 || len(rec.Itens[1].Arquivos) != 3 {
		t.Fatalf("transicao 2->3 arquivos incorreta: %+v", rec.Itens)
	}
}
