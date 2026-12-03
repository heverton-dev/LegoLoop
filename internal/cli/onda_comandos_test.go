package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/geminicreator"
	"github.com/heverton-dev/LegoLoop/internal/studiocatalogo"
	"github.com/heverton-dev/LegoLoop/internal/studiodeploy"
)

func arquivoNaOnda(t *testing.T, partes ...string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(partes...)); err != nil {
		t.Fatalf("esperava %s: %v", filepath.Join(partes...), err)
	}
}

func rodarOnda(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	code := Run(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf, Home: t.TempDir()})
	return code, out.String(), errBuf.String()
}

// studio-architect com --onda e --slug grava em <onda>/n02_studio_architect/studio-<slug>; a raiz fica limpa.
func TestArchitectComOndaGravaNoProjetoDaOnda(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	code, out, errOut := rodarOnda(t, "studio-architect", "classificar", "--onda", "onda-x", "--slug", "agenda", "--porte", "micro")
	if code != 0 {
		t.Fatalf("code=%d out=%s err=%s", code, out, errOut)
	}
	arquivoNaOnda(t, raiz, "projetos", "studio-apps", "onda-x", "n02_studio_architect", "studio-agenda", "porte.json")
	semArquivosNaRaiz(t, raiz)
}

// studio-discovery executar com --onda grava em <onda>/n01_studio_discovery.
func TestDiscoveryComOndaGravaNaPastaDoNo(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	code, out, errOut := rodarOnda(t, "studio-discovery", "executar", "--onda", "onda-x", "--categoria", "Saude", "--alvo", "local", "--json")
	if code != 0 {
		t.Fatalf("code=%d out=%s err=%s", code, out, errOut)
	}
	arquivoNaOnda(t, raiz, "projetos", "studio-apps", "onda-x", "n01_studio_discovery")
	semArquivosNaRaiz(t, raiz)
}

// studio-creator com --onda grava o recibo em <onda>/n03_studio_creator.
func TestCreatorComOndaGravaNaPastaDoNo(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	insumos := t.TempDir()
	spec, mestre := filepath.Join(insumos, "spec_01_app.md"), filepath.Join(insumos, "mestre.md")
	for _, a := range []string{spec, mestre} {
		if err := os.WriteFile(a, []byte("# x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	code, out, errOut := rodarOnda(t, "studio-creator", "--onda", "onda-x", "--spec", spec, "--mestre", mestre, "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("code=%d out=%s err=%s", code, out, errOut)
	}
	arquivoNaOnda(t, raiz, "projetos", "studio-apps", "onda-x", "n03_studio_creator", "CREATOR_RECEIPT.json")
	semArquivosNaRaiz(t, raiz)
}

// studio-audit e studio-catalogo montam projeto e recibos pela onda.
func TestAuditoriaECatalogoComOndaUsamAsPastasDaOnda(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	projeto := filepath.Join(raiz, "projetos", "studio-apps", "onda-x", "n02_studio_architect", "studio-agenda")
	gravarArqCatalogo(t, filepath.Join(projeto, "studio-agenda.zip"), "zip")
	f := &auditoriaFalsa{}
	var out, errBuf bytes.Buffer
	code := Run(context.Background(), []string{"studio-audit", "uiux", "--onda", "onda-x", "--slug", "agenda"}, Deps{Stdout: &out, Stderr: &errBuf, Audit: f.deps()})
	if code != 0 || filepath.ToSlash(f.uiux.Dest) != "projetos/studio-apps/onda-x/n02_studio_architect/studio-agenda" {
		t.Fatalf("code=%d dest=%q err=%s", code, f.uiux.Dest, errBuf.String())
	}
	if filepath.ToSlash(f.uiux.DirRecibos) != "projetos/studio-apps/onda-x/recibos/agenda" {
		t.Fatalf("recibos=%q", f.uiux.DirRecibos)
	}
	code, _, errOut := rodarOnda(t, "studio-catalogo", "registrar", "--onda", "onda-x", "--slug", "agenda")
	if code != 1 || !strings.Contains(filepath.ToSlash(errOut), "projetos/studio-apps/onda-x/recibos/agenda") {
		t.Fatalf("catalogo deve olhar a pasta da onda: code=%d err=%s", code, errOut)
	}
}

func TestAuditoriaECatalogoComOndaAceitamPastaSemPrefixo(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	if err := os.MkdirAll(filepath.Join(raiz, "projetos", "studio-apps", "onda-x", "n02_studio_architect", "studio-concur"), 0o755); err != nil {
		t.Fatal(err)
	}
	projeto := filepath.Join(raiz, "projetos", "studio-apps", "onda-x", "n02_studio_architect", "concur")
	gravarArqCatalogo(t, filepath.Join(projeto, "studio-concur.zip"), "zip")
	f := &auditoriaFalsa{}
	var out, errBuf bytes.Buffer
	code := Run(context.Background(), []string{"studio-audit", "uiux", "--onda", "onda-x", "--slug", "concur"}, Deps{Stdout: &out, Stderr: &errBuf, Audit: f.deps()})
	if code != 0 || filepath.ToSlash(f.uiux.Dest) != "projetos/studio-apps/onda-x/n02_studio_architect/concur" {
		t.Fatalf("code=%d dest=%q err=%s", code, f.uiux.Dest, errBuf.String())
	}
}

func TestPastasDoDeployESmokeComOnda(t *testing.T) {
	d := Deps{Stderr: &bytes.Buffer{}}
	cfg := studiodeploy.Config{ZipPath: filepath.Join("qualquer", "studio-agenda.zip")}
	if !pastasDoDeploy(d, "onda-x", &cfg) {
		t.Fatal("deve aceitar")
	}
	if filepath.ToSlash(cfg.DirSaida) != "projetos/studio-apps/onda-x/recibos/agenda" || filepath.ToSlash(cfg.EmProducao) != "projetos/studio-apps/onda-x/n08_studio_deploy/em-producao" {
		t.Fatalf("deploy: %+v", cfg)
	}
	var saida, em, para string
	if !pastasDoSmoke(d, "reverter", "onda-x", "agenda", &saida, &em, &para) {
		t.Fatal("deve aceitar")
	}
	if filepath.ToSlash(saida) != "projetos/studio-apps/onda-x/recibos/agenda" || filepath.ToSlash(para) != "projetos/studio-apps/onda-x/n03_studio_creator" {
		t.Fatalf("smoke: %q %q %q", saida, em, para)
	}
	fora := studiodeploy.Config{DirSaida: "harness_out"}
	if pastasDoDeploy(d, "", &fora) {
		t.Fatal("pasta fora da pasta única deve ser recusada")
	}
}

func TestPastasDoCreatorECatalogoRecusamForaDaPastaUnica(t *testing.T) {
	d := Deps{Stderr: &bytes.Buffer{}}
	cfg := geminicreator.Config{DirSaida: "saida-gemini"}
	if pastasDoCreator(d, "", &cfg) {
		t.Fatal("saida-gemini na raiz deve ser recusada")
	}
	cat := studiocatalogo.Config{Slug: "agenda", Dest: "pacotes/x", Catalogo: "pacotes/CATALOGO_SUITE.json"}
	if destinosDoCatalogo(d, "", &cat) {
		t.Fatal("pacotes/ na raiz deve ser recusado")
	}
}

func TestBrowserVerificarComOndaGravaNoNo(t *testing.T) {
	raiz := t.TempDir()
	t.Chdir(raiz)
	d := Deps{Stderr: &bytes.Buffer{}}
	opts, _, ok := parseFlagsBrowserVerificar([]string{"--onda", "onda-x"}, d)
	if !ok || filepath.ToSlash(opts.DirSaida) != "projetos/studio-apps/onda-x/n01_browser_automation" {
		t.Fatalf("opts=%+v ok=%v", opts, ok)
	}
	if _, _, ok := parseFlagsBrowserVerificar([]string{"--saida", "qualquer-pasta"}, d); ok {
		t.Fatal("pasta fora da pasta única deve ser recusada")
	}
}
