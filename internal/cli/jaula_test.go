package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// foraDaRaiz devolve um caminho absoluto fora do diretório atual e da pasta temporária.
func foraDaRaiz(t *testing.T) string {
	t.Helper()
	raizDoDisco := filepath.VolumeName(os.TempDir()) + string(filepath.Separator)
	cam := filepath.Join(raizDoDisco, "jaula-fora-da-raiz-teste")
	t.Cleanup(func() {
		if err := os.RemoveAll(cam); err != nil {
			t.Errorf("limpar %s: %v", cam, err)
		}
	})
	return cam
}

// AC-NF.2: --dest e demais pastas dos comandos novos com .. ou caminho absoluto fora da raiz são recusados.
func TestJaulaComandosNovosRecusamPastaForaDaRaiz(t *testing.T) {
	fora := foraDaRaiz(t)
	ok := t.TempDir()
	casos := map[string][]string{
		"apps iniciar ..":      {"studio-apps", "iniciar", "--modo", "harness", "--dest", "../jaula-x"},
		"apps iniciar abs":     {"studio-apps", "iniciar", "--modo", "harness", "--dest", fora},
		"apps confirmar":       {"studio-apps", "confirmar", "--modo", "harness", "--dest", fora},
		"apps fechar":          {"studio-apps", "fechar", "--dest", fora},
		"apps harness":         {"studio-apps", "harness", "--bastao", "b.md", "--dest", fora},
		"audit dest":           {"studio-audit", "uiux", "--slug", "agenda", "--dest", fora},
		"audit recibos":        {"studio-audit", "uiux", "--slug", "agenda", "--dest", ok, "--recibos", fora},
		"catalogo dest":        {"studio-catalogo", "registrar", "--slug", "agenda", "--dest", fora},
		"catalogo arquivo":     {"studio-catalogo", "registrar", "--slug", "agenda", "--dest", ok, "--catalogo", filepath.Join(fora, "CATALOGO_SUITE.json")},
		"smoke saida":          {"studio-deploy", "smoke", "--slug", "agenda", "--url", "https://a.exemplo.com/", "--saida", fora, "--dry-run"},
		"reverter em-producao": {"studio-deploy", "reverter", "--slug", "agenda", "--zip", "a.zip", "--em-producao", fora, "--para-deploy", ok, "--dry-run"},
		"reverter para-deploy": {"studio-deploy", "reverter", "--slug", "agenda", "--zip", "a.zip", "--em-producao", ok, "--para-deploy", "../jaula-y", "--dry-run"},
	}
	for nome, args := range casos {
		var out, errBuf bytes.Buffer
		code := Run(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf, Home: t.TempDir()})
		if code != 2 || !strings.Contains(errBuf.String(), "fora da raiz") {
			t.Fatalf("%s: code=%d stderr=%q", nome, code, errBuf.String())
		}
	}
	if _, err := os.Stat(fora); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("nenhum arquivo pode nascer fora da raiz: %v", err)
	}
	if _, err := os.Stat(filepath.Join("..", "jaula-x")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("nenhum arquivo pode nascer acima da raiz: %v", err)
	}
}

// AC-NF.2: --id e --slug hostis não chegam ao disco.
func TestJaulaIDESlugHostisSaemComErro(t *testing.T) {
	home := t.TempDir()
	for _, id := range []string{"../x", `..\x`, "a/b", filepath.Join(os.TempDir(), "abs")} {
		for _, args := range [][]string{
			{"chat-perfil", "remover", "--id", id},
			{"chat-perfil", "testar", "--id", id, "--conta", "c"},
			{"studio-audit", "ciber", "--slug", id, "--dest", t.TempDir()},
			{"studio-catalogo", "registrar", "--slug", id, "--dest", t.TempDir()},
			{"studio-deploy", "smoke", "--slug", id, "--url", "https://a.exemplo.com/", "--dry-run"},
		} {
			var out, errBuf bytes.Buffer
			if code := Run(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf, Home: home}); code == 0 || errBuf.Len() == 0 {
				t.Fatalf("%v: code=%d stderr=%q", args, code, errBuf.String())
			}
		}
	}
}

func TestJaulaAceitaPastaNaRaizENaTemporaria(t *testing.T) {
	for _, alvo := range []string{"projetos/studio-apps/x/n00_confirmar_modo", t.TempDir()} {
		if _, err := destinoNaJaula(alvo); err != nil {
			t.Fatalf("%q deve valer: %v", alvo, err)
		}
	}
	for _, alvo := range []string{"", ".", "saida/sub", "..", "../x", "a/../../x", foraDaRaiz(t)} {
		if _, err := destinoNaJaula(alvo); err == nil {
			t.Fatalf("%q deve ser recusado", alvo)
		}
	}
}
