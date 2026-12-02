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

func entradasDryRun(t *testing.T) Config {
	t.Helper()
	dir := t.TempDir()
	spec, mestre := filepath.Join(dir, "spec_05_studio_terminal.md"), filepath.Join(dir, "mestre.md")
	if err := os.WriteFile(spec, []byte("# spec"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mestre, []byte("# mestre"), 0o600); err != nil {
		t.Fatal(err)
	}
	return Config{Spec: spec, Mestre: mestre, DirSaida: filepath.Join(dir, "out"), DryRun: true, Timeout: time.Minute}
}

// AC-E04.14: rodadas efetivas no alvo gemini-app viram aviso no recibo; sem rodadas, nenhum aviso.
func TestExecutarAvisaQueRodadasSaoIgnoradasNoGeminiApp(t *testing.T) {
	um, zero := 1, 0
	casos := []struct {
		nome   string
		alvo   Alvo
		rodada int
		grupos []GrupoPrompt
		avisa  bool
	}{
		{"gemini-app com 2 rodadas", AlvoGeminiApp, 2, nil, true},
		{"gemini-app com 0 rodadas", AlvoGeminiApp, 0, nil, false},
		{"gemini-app com rodadas negativas", AlvoGeminiApp, -1, nil, false},
		{"gemini-app com grupo de 1 rodada", AlvoGeminiApp, 0, []GrupoPrompt{{Prompt: "x", Rodadas: &um}}, true},
		{"gemini-app com grupo de 0 rodadas", AlvoGeminiApp, 0, []GrupoPrompt{{Prompt: "x", Rodadas: &zero}}, false},
		{"chrome com 2 rodadas", AlvoChrome, 2, nil, false},
	}
	for _, c := range casos {
		cfg := entradasDryRun(t)
		cfg.Alvo, cfg.RodadasAprimoramento, cfg.GruposPrompts = c.alvo, c.rodada, c.grupos
		rec, err := Executar(context.Background(), cfg, nil)
		if err != nil {
			t.Fatalf("%s: %v", c.nome, err)
		}
		if temAviso := len(rec.Avisos) == 1 && rec.Avisos[0] == AvisoRodadasIgnoradas; temAviso != c.avisa || (!c.avisa && len(rec.Avisos) != 0) {
			t.Fatalf("%s: avisos=%v, avisa=%v", c.nome, rec.Avisos, c.avisa)
		}
	}
}

func TestReciboGravaOsAvisosNoJSON(t *testing.T) {
	cfg := entradasDryRun(t)
	cfg.Alvo, cfg.RodadasAprimoramento = AlvoGeminiApp, 2
	if _, err := Executar(context.Background(), cfg, nil); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(cfg.DirSaida, "CREATOR_RECEIPT.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rec Recibo
	if err := json.Unmarshal(raw, &rec); err != nil || len(rec.Avisos) != 1 || rec.Avisos[0] != "rodadas ignoradas no alvo gemini-app" {
		t.Fatalf("o recibo em disco deve trazer o aviso: %+v %v", rec, err)
	}
}
