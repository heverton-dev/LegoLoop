package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/studiodeploy"
)

// AC-REA-005: o deploy exige o caderno aprovado. Só --sem-caderno MOTIVO dispensa, e o motivo vai ao stderr.
func TestDeployExigeCadernoSalvoDispensaComMotivo(t *testing.T) {
	t.Chdir(t.TempDir())
	var errBuf bytes.Buffer
	cfg, _, _, _, ok := parseFlagsStudioDeploy([]string{"--zip", "studio-agenda.zip"}, Deps{Stderr: &errBuf})
	if !ok || !cfg.ExigirCaderno || !cfg.ExigirAuditoria || errBuf.Len() != 0 {
		t.Fatalf("padrão liga as duas travas: ok=%v cfg=%+v err=%s", ok, cfg, errBuf.String())
	}
	errBuf.Reset()
	cfg, _, _, _, ok = parseFlagsStudioDeploy([]string{"--zip", "studio-agenda.zip", "--sem-caderno", "app interno sem revisão"}, Deps{Stderr: &errBuf})
	if !ok || cfg.ExigirCaderno || !cfg.ExigirAuditoria || !strings.Contains(errBuf.String(), "trava do caderno dispensada: app interno sem revisão") {
		t.Fatalf("dispensa com motivo: ok=%v cfg=%+v err=%s", ok, cfg, errBuf.String())
	}
	errBuf.Reset()
	cfg, _, _, _, _ = parseFlagsStudioDeploy([]string{"--zip", "studio-agenda.zip", "--sem-caderno", "   "}, Deps{Stderr: &errBuf})
	if !cfg.ExigirCaderno {
		t.Fatal("motivo em branco não dispensa")
	}
}

// Com --onda, os recibos de auditoria e o caderno ficam em <onda>/recibos/<slug>, a mesma pasta de studio-audit e
// studio-caderno. A trava do deploy precisa olhar lá, e não em <pasta do zip>/auditoria/<slug>.
func TestDeployComOndaProcuraOsRecibosNaPastaDaOnda(t *testing.T) {
	t.Chdir(t.TempDir())
	var errBuf bytes.Buffer
	cfg := studiodeploy.Config{ZipPath: filepath.Join("pacotes", "studio-agenda.zip")}
	if !pastasDoDeploy(Deps{Stderr: &errBuf}, "onda-x", &cfg) {
		t.Fatalf("pastas: %s", errBuf.String())
	}
	quer := filepath.Join("projetos", "studio-apps", "onda-x", "recibos", "agenda")
	if cfg.DirAuditoria != quer || cfg.DirSaida != quer {
		t.Fatalf("auditoria=%q saída=%q, esperado %q", cfg.DirAuditoria, cfg.DirSaida, quer)
	}
	explicita := studiodeploy.Config{ZipPath: "studio-agenda.zip", DirAuditoria: filepath.Join("projetos", "studio-apps", "onda-x", "outra")}
	if !pastasDoDeploy(Deps{Stderr: &errBuf}, "onda-x", &explicita) || !strings.HasSuffix(filepath.ToSlash(explicita.DirAuditoria), "onda-x/outra") {
		t.Fatalf("--auditoria explícita vale mais que o padrão da onda: %q", explicita.DirAuditoria)
	}
	semOnda := studiodeploy.Config{ZipPath: "studio-agenda.zip"}
	if !pastasDoDeploy(Deps{Stderr: &errBuf}, "", &semOnda) || semOnda.DirAuditoria != "" {
		t.Fatalf("sem --onda o padrão continua na pasta do zip: %q", semOnda.DirAuditoria)
	}
}

func TestUsoDoDeployCitaASemCaderno(t *testing.T) {
	if !strings.Contains(usoStudioDeploy, "--sem-caderno MOTIVO") {
		t.Fatal("o uso do studio-deploy deve citar --sem-caderno")
	}
}
