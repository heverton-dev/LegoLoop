package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioaudit"
	"github.com/heverton-dev/LegoLoop/internal/studiocatalogo"
)

func gravarArqCatalogo(t *testing.T, caminho, conteudo string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caminho, []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
}

// appParaCatalogo monta um app auditado, publicado e com smoke aprovado.
func appParaCatalogo(t *testing.T) string {
	t.Helper()
	dest := t.TempDir()
	gravarArqCatalogo(t, filepath.Join(dest, "studio-agenda.zip"), "zip")
	gravarArqCatalogo(t, filepath.Join(dest, "studio-app.json"), `{"name":"Studio Agenda","version":"1.0.0","category":"Produtividade"}`)
	gravarArqCatalogo(t, filepath.Join(dest, "web", "tokens", "tokens.css"), ":root{ --kf-app-brand: #0E7490; }")
	gravarArqCatalogo(t, filepath.Join(dest, "COMO_INSTALAR.md"), "# i")
	gravarArqCatalogo(t, filepath.Join(dest, "MANUAL.md"), "# m")
	sha, err := studioaudit.SHA256Arquivo(filepath.Join(dest, "studio-agenda.zip"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tp := range studioaudit.Tipos() {
		rec, errRec := studioaudit.NovoRecibo(tp, "agenda", sha, []studioaudit.Check{{ID: "c", Status: studioaudit.StatusAprovado}}, time.Unix(0, 0))
		if errRec != nil {
			t.Fatal(errRec)
		}
		if err := studioaudit.GravarRecibo(dest, rec); err != nil {
			t.Fatal(err)
		}
	}
	gravarArqCatalogo(t, filepath.Join(dest, "SMOKE_RECEIPT.json"), `{"slug":"agenda","url":"https://agenda.exemplo.com/","status":"aprovado"}`)
	gravarArqCatalogo(t, filepath.Join(dest, "DEPLOY_RECEIPT.json"), `{"app_slug":"studio-agenda","status":"sucesso"}`)
	return dest
}

// AC-E06.12: registrar grava o item e, rodado de novo, atualiza sem duplicar.
func TestStudioCatalogoRegistrarEAtualiza(t *testing.T) {
	dest := appParaCatalogo(t)
	cat := filepath.Join(t.TempDir(), "pacotes", "CATALOGO_SUITE.json")
	args := []string{"registrar", "--slug", "agenda", "--dest", dest, "--catalogo", cat}
	var out, errBuf bytes.Buffer
	if code := cmdStudioCatalogo(context.Background(), args, Deps{Stdout: &out, Stderr: &errBuf}); code != 0 || !strings.Contains(out.String(), "registrado") {
		t.Fatalf("1ª vez: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
	out.Reset()
	if code := cmdStudioCatalogo(context.Background(), append(args, "--json"), Deps{Stdout: &out, Stderr: &errBuf}); code != 0 {
		t.Fatalf("2ª vez: code=%d %q", code, errBuf.String())
	}
	var saida struct {
		Atualizado bool                `json:"atualizado"`
		Item       studiocatalogo.Item `json:"item"`
	}
	if err := json.Unmarshal(out.Bytes(), &saida); err != nil || !saida.Atualizado || saida.Item.Slug != "agenda" {
		t.Fatalf("json: %s %v", out.String(), err)
	}
	raw, _ := os.ReadFile(cat)
	if strings.Count(string(raw), `"slug": "agenda"`) != 1 {
		t.Fatalf("não deve duplicar: %s", raw)
	}
}

func TestStudioCatalogoSaidaDeErroEUso(t *testing.T) {
	dest := appParaCatalogo(t)
	if err := os.Remove(filepath.Join(dest, "SMOKE_RECEIPT.json")); err != nil {
		t.Fatal(err)
	}
	casos := map[string]struct {
		args []string
		code int
	}{
		"sem subcomando":   {nil, 2},
		"subcomando falso": {[]string{"apagar"}, 2},
		"sem slug":         {[]string{"registrar", "--dest", dest}, 2},
		"sem dest":         {[]string{"registrar", "--slug", "agenda"}, 2},
		"flag falsa":       {[]string{"registrar", "--xx"}, 2},
		"smoke ausente":    {[]string{"registrar", "--slug", "agenda", "--dest", dest, "--catalogo", filepath.Join(t.TempDir(), "c.json")}, 1},
	}
	for nome, c := range casos {
		var out, errBuf bytes.Buffer
		if code := cmdStudioCatalogo(context.Background(), c.args, Deps{Stdout: &out, Stderr: &errBuf}); code != c.code || errBuf.Len() == 0 {
			t.Fatalf("%s: code=%d (esperado %d) err=%q", nome, code, c.code, errBuf.String())
		}
	}
}

func TestStudioCatalogoRegistradoNoRoteadorEnoUso(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run(context.Background(), []string{"studio-catalogo"}, Deps{Stdout: &out, Stderr: &errBuf}); code != 2 {
		t.Fatalf("o verbo deve existir e pedir o subcomando: code=%d %s", code, errBuf.String())
	}
	if !strings.Contains(usoStudioCatalogo, "studio-catalogo registrar") {
		t.Fatal("uso deve citar o subcomando")
	}
}
