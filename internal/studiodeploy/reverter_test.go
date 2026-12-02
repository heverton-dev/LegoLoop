package studiodeploy

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func configReverter(t *testing.T) ConfigReverter {
	t.Helper()
	raiz := t.TempDir()
	em, para := filepath.Join(raiz, "em-producao"), filepath.Join(raiz, "para-deploy")
	if err := os.MkdirAll(em, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(em, "agenda.zip"), []byte("zip"), 0o600); err != nil {
		t.Fatal(err)
	}
	return ConfigReverter{Slug: "agenda", Servico: "agenda_agenda", Zip: "agenda.zip", EmProducao: em, ParaDeploy: para, DirSaida: filepath.Join(raiz, "saida")}
}

// AC-E06.11: docker service rollback, zip de volta a para-deploy e SMOKE_RECEIPT.json revertido.
func TestReverterFazRollbackMoveOZipEGravaRevertido(t *testing.T) {
	cfg := configReverter(t)
	ssh := &sshGravador{}
	rec, err := Reverter(context.Background(), cfg, DepsSmoke{SSH: ssh.runner(), Destino: "root@vps"})
	if err != nil || rec.Status != StatusSmokeRevertido {
		t.Fatalf("rec=%+v err=%v", rec, err)
	}
	if len(ssh.comandos) != 1 || !strings.Contains(ssh.comandos[0], "docker service rollback agenda_agenda") {
		t.Fatalf("comando: %v", ssh.comandos)
	}
	if _, err := os.Stat(filepath.Join(cfg.ParaDeploy, "agenda.zip")); err != nil {
		t.Fatalf("zip deve voltar a para-deploy: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cfg.EmProducao, "agenda.zip")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("zip não pode ficar em em-producao: %v", err)
	}
	raw, _ := os.ReadFile(filepath.Join(cfg.DirSaida, "SMOKE_RECEIPT.json"))
	var lido ReciboSmoke
	if err := json.Unmarshal(raw, &lido); err != nil || lido.Status != StatusSmokeRevertido {
		t.Fatalf("recibo: %s %v", raw, err)
	}
}

func TestReverterDryRunListaAsDuasAcoesSemExecutar(t *testing.T) {
	cfg := configReverter(t)
	cfg.DryRun = true
	ssh := &sshGravador{}
	rec, err := Reverter(context.Background(), cfg, DepsSmoke{SSH: ssh.runner(), Destino: "root@vps"})
	if err != nil || rec.Status != StatusSmokeDryRun || len(rec.Acoes) != 2 {
		t.Fatalf("dry-run: %+v %v", rec, err)
	}
	if len(ssh.comandos) != 0 {
		t.Fatalf("dry-run não executa: %v", ssh.comandos)
	}
	if _, err := os.Stat(filepath.Join(cfg.EmProducao, "agenda.zip")); err != nil {
		t.Fatalf("dry-run não move: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cfg.DirSaida, "SMOKE_RECEIPT.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dry-run não grava recibo: %v", err)
	}
}

func TestReverterComRollbackFalhoNaoMoveOZip(t *testing.T) {
	cfg := configReverter(t)
	ssh := &sshGravador{err: errors.New("sem permissão"), saida: "erro do docker"}
	_, err := Reverter(context.Background(), cfg, DepsSmoke{SSH: ssh.runner(), Destino: "root@vps"})
	if !errors.Is(err, ErrReverterFalhou) || !strings.Contains(err.Error(), "erro do docker") {
		t.Fatalf("err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(cfg.EmProducao, "agenda.zip")); err != nil {
		t.Fatalf("o zip deve ficar: %v", err)
	}
}

func TestReverterRecusaEntradasInvalidasEZipAusente(t *testing.T) {
	base := configReverter(t)
	invalidos := map[string]func(*ConfigReverter){
		"slug":            func(c *ConfigReverter) { c.Slug = "A/B" },
		"serviço":         func(c *ConfigReverter) { c.Servico = "x y" },
		"zip com caminho": func(c *ConfigReverter) { c.Zip = "../agenda.zip" },
		"zip vazio":       func(c *ConfigReverter) { c.Zip = "" },
		"zip ausente":     func(c *ConfigReverter) { c.Zip = "outro.zip" },
		"sem pastas":      func(c *ConfigReverter) { c.EmProducao = "" },
	}
	for nome, mut := range invalidos {
		cfg := base
		mut(&cfg)
		ssh := &sshGravador{}
		_, err := Reverter(context.Background(), cfg, DepsSmoke{SSH: ssh.runner(), Destino: "root@vps"})
		if !errors.Is(err, ErrSmokeEntrada) || len(ssh.comandos) != 0 {
			t.Fatalf("%s: err=%v ssh=%v", nome, err, ssh.comandos)
		}
	}
}

func TestReverterZipJaEmParaDeployDevolveErroSemSobrescrever(t *testing.T) {
	cfg := configReverter(t)
	if err := os.MkdirAll(cfg.ParaDeploy, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.ParaDeploy, "agenda.zip"), []byte("novo"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Reverter(context.Background(), cfg, DepsSmoke{SSH: (&sshGravador{}).runner(), Destino: "root@vps"}); !errors.Is(err, ErrSmokeEntrada) {
		t.Fatalf("deve recusar sobrescrever: %v", err)
	}
}
