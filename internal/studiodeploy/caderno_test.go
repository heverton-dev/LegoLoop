package studiodeploy

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studiocaderno"
)

// cenarioComCaderno monta o deploy com as duas travas ligadas e os três recibos de auditoria válidos.
func cenarioComCaderno(t *testing.T) (Config, string, string) {
	t.Helper()
	cfg, aud := cenarioDeploy(t)
	cfg.ExigirCaderno = true
	sha := mustSHA(t, cfg.ZipPath)
	gravarRecibos(t, aud, "sped", sha)
	return cfg, aud, sha
}

func gravarCaderno(t *testing.T, aud, sha, rodada string) {
	t.Helper()
	r := studiocaderno.Recibo{Slug: "sped", Resultado: studiocaderno.Resultado{Rodada: rodada, ZipSHA256: sha, Status: studiocaderno.StatusSemIteracao}}
	if err := studiocaderno.GravarRecibo(aud, r); err != nil {
		t.Fatal(err)
	}
}

// O caderno é auditoria de pré-produção: sem ele aprovado pelo operador, o deploy não toca a VPS.
func TestDeployRecusaSemCadernoAprovadoENaoTocaAVPS(t *testing.T) {
	cfg, aud, sha := cenarioComCaderno(t)
	var toques int
	if _, err := Executar(cfg, sshQueConta(t, &toques)); !errors.Is(err, studiocaderno.ErrCadernoAusente) || toques != 0 {
		t.Fatalf("sem caderno: %v toques=%d", err, toques)
	}
	gravarCaderno(t, aud, sha, "r1")
	if _, err := Executar(cfg, sshQueConta(t, &toques)); !errors.Is(err, studiocaderno.ErrCadernoSemAprovacao) || toques != 0 {
		t.Fatalf("caderno sem aprovação: %v toques=%d", err, toques)
	}
}

func TestDeployRecusaCadernoDeOutroZip(t *testing.T) {
	cfg, aud, _ := cenarioComCaderno(t)
	gravarCaderno(t, aud, "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc", "r1")
	var toques int
	if _, err := Executar(cfg, sshQueConta(t, &toques)); !errors.Is(err, studiocaderno.ErrCadernoDesatualizado) || toques != 0 {
		t.Fatalf("caderno de outro zip: %v toques=%d", err, toques)
	}
}

func TestDeploySegueComCadernoAprovadoDoMesmoZip(t *testing.T) {
	cfg, aud, sha := cenarioComCaderno(t)
	gravarCaderno(t, aud, sha, "r1")
	agora := func() time.Time { return time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC) }
	if _, err := studiocaderno.Aprovar(aud, filepath.Dir(cfg.ZipPath), "sped", "operador", agora); err != nil {
		t.Fatal(err)
	}
	var toques int
	_, err := Executar(cfg, sshQueConta(t, &toques))
	if errors.Is(err, studiocaderno.ErrCadernoAusente) || errors.Is(err, studiocaderno.ErrCadernoSemAprovacao) || errors.Is(err, studiocaderno.ErrCadernoDesatualizado) || toques == 0 {
		t.Fatalf("com o caderno aprovado o deploy segue até a VPS: %v toques=%d", err, toques)
	}
	// caderno gerado de novo depois da aprovação: o sim de r1 não vale para r2
	gravarCaderno(t, aud, sha, "r2")
	toques = 0
	if _, err := Executar(cfg, sshQueConta(t, &toques)); !errors.Is(err, studiocaderno.ErrCadernoSemAprovacao) || toques != 0 {
		t.Fatalf("aprovação de outra rodada: %v toques=%d", err, toques)
	}
}

// A trava do caderno vale mesmo quando a das três auditorias está dispensada com motivo, e vice-versa.
func TestTravaDoCadernoEIndependenteDaTravaDeAuditoria(t *testing.T) {
	cfg, _, _ := cenarioComCaderno(t)
	cfg.ExigirAuditoria = false
	var toques int
	if _, err := Executar(cfg, sshQueConta(t, &toques)); !errors.Is(err, studiocaderno.ErrCadernoAusente) || toques != 0 {
		t.Fatalf("só a trava do caderno: %v toques=%d", err, toques)
	}
	sem, _ := cenarioDeploy(t)
	sem.ExigirAuditoria, sem.ExigirCaderno = false, false
	toques = 0
	if _, err := Executar(sem, sshQueConta(t, &toques)); errors.Is(err, studiocaderno.ErrCadernoAusente) || toques == 0 {
		t.Fatalf("sem nenhuma trava o Processo antigo segue: %v toques=%d", err, toques)
	}
}

func TestDryRunNaoExigeCaderno(t *testing.T) {
	cfg, _, _ := cenarioComCaderno(t)
	cfg.DryRun = true
	if rec, err := Executar(cfg, Deps{}); err != nil || rec.Status != "dry-run" {
		t.Fatalf("dry-run não toca a VPS e não exige o caderno: %v %s", err, rec.Status)
	}
}

func TestTravaDoCadernoUsaAPastaPadraoDosRecibos(t *testing.T) {
	cfg, _, sha := cenarioComCaderno(t)
	cfg.DirAuditoria = ""
	padrao := filepath.Join(filepath.Dir(cfg.ZipPath), "auditoria", "sped")
	gravarRecibos(t, padrao, "sped", sha)
	gravarCaderno(t, padrao, sha, "r1")
	var toques int
	if _, err := Executar(cfg, sshQueConta(t, &toques)); !errors.Is(err, studiocaderno.ErrCadernoSemAprovacao) || toques != 0 {
		t.Fatalf("pasta padrão: %v toques=%d", err, toques)
	}
}
