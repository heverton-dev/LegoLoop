package studiocatalogo

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioaudit"
)

func escrever(t *testing.T, caminho, conteudo string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caminho, []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
}

// appPronto cria um app auditado, com smoke aprovado e deploy concluído, e devolve a config do registro.
func appPronto(t *testing.T) Config {
	t.Helper()
	dest := t.TempDir()
	escrever(t, filepath.Join(dest, "studio-agenda.zip"), "conteudo do zip")
	escrever(t, filepath.Join(dest, "studio-app.json"), `{"slug":"agenda","name":"Studio Agenda","version":"1.2.0","category":"Produtividade"}`)
	escrever(t, filepath.Join(dest, "web", "tokens", "tokens.css"), ":root{ --kf-app-brand: #0E7490; }")
	escrever(t, filepath.Join(dest, "COMO_INSTALAR.md"), "# instalar")
	escrever(t, filepath.Join(dest, "MANUAL.md"), "# manual")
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
	escrever(t, filepath.Join(dest, "SMOKE_RECEIPT.json"), `{"schema_version":"smoke_receipt.v1","slug":"agenda","url":"https://agenda.exemplo.com/","status":"aprovado"}`)
	escrever(t, filepath.Join(dest, "DEPLOY_RECEIPT.json"), `{"app_slug":"studio-agenda","status":"sucesso"}`)
	return Config{Slug: "agenda", Dest: dest, Catalogo: filepath.Join(t.TempDir(), "pacotes", "CATALOGO_SUITE.json"), Agora: func() time.Time { return time.Unix(1000, 0) }}
}

func catalogoGravado(t *testing.T, caminho string) Catalogo {
	t.Helper()
	raw, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	var c Catalogo
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// AC-E06.12: o item traz slug, nome, categoria, versão, cor, subdomínio, SHA-256, manual, COMO_INSTALAR e os 5 recibos.
func TestRegistrarGravaOItemCompleto(t *testing.T) {
	cfg := appPronto(t)
	item, atualizado, err := Registrar(cfg)
	if err != nil || atualizado {
		t.Fatalf("item=%+v atualizado=%v err=%v", item, atualizado, err)
	}
	cat := catalogoGravado(t, cfg.Catalogo)
	if cat.SchemaVersion != SchemaCatalogo || len(cat.Itens) != 1 {
		t.Fatalf("catálogo: %+v", cat)
	}
	it := cat.Itens[0]
	sha, _ := studioaudit.SHA256Arquivo(filepath.Join(cfg.Dest, "studio-agenda.zip"))
	quer := map[string]string{"slug": it.Slug, "nome": it.Nome, "categoria": it.Categoria, "versao": it.Versao, "cor": it.Cor, "subdominio": it.Subdominio, "sha": it.SHA256Zip}
	for campo, esperado := range map[string]string{"slug": "agenda", "nome": "Studio Agenda", "categoria": "Produtividade", "versao": "1.2.0", "cor": "#0E7490", "subdominio": "agenda", "sha": sha} {
		if quer[campo] != esperado {
			t.Fatalf("%s = %q, esperado %q", campo, quer[campo], esperado)
		}
	}
	for nome, caminho := range map[string]string{"manual": it.Manual, "como_instalar": it.ComoInstalar, "uiux": it.Recibos.UIUX, "ciber": it.Recibos.Ciber, "estresse": it.Recibos.Estresse, "smoke": it.Recibos.Smoke, "deploy": it.Recibos.Deploy} {
		if caminho == "" {
			t.Fatalf("campo %s vazio", nome)
		}
		if _, err := os.Stat(filepath.FromSlash(caminho)); err != nil {
			t.Fatalf("%s aponta para arquivo inexistente %q: %v", nome, caminho, err)
		}
	}
}

// AC-E06.12: duas vezes com o mesmo slug atualiza o item e não duplica.
func TestRegistrarDuasVezesAtualizaSemDuplicar(t *testing.T) {
	cfg := appPronto(t)
	if _, _, err := Registrar(cfg); err != nil {
		t.Fatal(err)
	}
	escrever(t, filepath.Join(cfg.Dest, "studio-app.json"), `{"name":"Studio Agenda 2","version":"1.3.0","category":"Produtividade"}`)
	_, atualizado, err := Registrar(cfg)
	if err != nil || !atualizado {
		t.Fatalf("segunda vez: atualizado=%v err=%v", atualizado, err)
	}
	cat := catalogoGravado(t, cfg.Catalogo)
	if len(cat.Itens) != 1 || cat.Itens[0].Versao != "1.3.0" || cat.Itens[0].Nome != "Studio Agenda 2" {
		t.Fatalf("deve atualizar o mesmo item: %+v", cat.Itens)
	}
}

func TestRegistrarMantemOutrosAppsEOrdemPorSlug(t *testing.T) {
	cfg := appPronto(t)
	escrever(t, cfg.Catalogo, `{"schema_version":"studio_catalogo.v1","itens":[{"slug":"zeta","nome":"Z"},{"slug":"alfa","nome":"A"}]}`)
	if _, _, err := Registrar(cfg); err != nil {
		t.Fatal(err)
	}
	cat := catalogoGravado(t, cfg.Catalogo)
	var slugs []string
	for _, it := range cat.Itens {
		slugs = append(slugs, it.Slug)
	}
	if strings.Join(slugs, ",") != "agenda,alfa,zeta" {
		t.Fatalf("ordem/preservação: %v", slugs)
	}
}

func TestRegistrarRecusaSmokeNaoAprovadoOuDeOutroApp(t *testing.T) {
	casos := map[string]string{
		"reprovado": `{"slug":"agenda","url":"https://a.exemplo.com/","status":"reprovado"}`,
		"revertido": `{"slug":"agenda","url":"https://a.exemplo.com/","status":"revertido"}`,
		"outro app": `{"slug":"outro","url":"https://a.exemplo.com/","status":"aprovado"}`,
		"sem url":   `{"slug":"agenda","status":"aprovado"}`,
		"quebrado":  `nao json`,
	}
	for nome, smoke := range casos {
		cfg := appPronto(t)
		escrever(t, filepath.Join(cfg.Dest, "SMOKE_RECEIPT.json"), smoke)
		if _, _, err := Registrar(cfg); !errors.Is(err, ErrSmokeNaoAprovado) {
			t.Fatalf("%s: %v", nome, err)
		}
		if _, err := os.Stat(cfg.Catalogo); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s: não pode gravar o catálogo: %v", nome, err)
		}
	}
}

func TestRegistrarRecusaAuditoriaAusenteOuDesatualizada(t *testing.T) {
	cfg := appPronto(t)
	if err := os.Remove(filepath.Join(cfg.Dest, "AUDITORIA_CIBER.json")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Registrar(cfg); !errors.Is(err, studioaudit.ErrAuditoriaAusente) {
		t.Fatalf("recibo ausente: %v", err)
	}
	cfg = appPronto(t)
	escrever(t, filepath.Join(cfg.Dest, "studio-agenda.zip"), "zip alterado depois da auditoria")
	if _, _, err := Registrar(cfg); !errors.Is(err, studioaudit.ErrAuditoriaDesatualizada) {
		t.Fatalf("zip alterado: %v", err)
	}
}

func TestRegistrarRecusaDeploySemSucesso(t *testing.T) {
	for nome, conteudo := range map[string]string{"falhou": `{"app_slug":"studio-agenda","status":"falha"}`, "outro app": `{"app_slug":"studio-outro","status":"sucesso"}`, "quebrado": "x"} {
		cfg := appPronto(t)
		escrever(t, filepath.Join(cfg.Dest, "DEPLOY_RECEIPT.json"), conteudo)
		if _, _, err := Registrar(cfg); !errors.Is(err, ErrDeployNaoConcluido) {
			t.Fatalf("%s: %v", nome, err)
		}
	}
	cfg := appPronto(t)
	if err := os.Remove(filepath.Join(cfg.Dest, "DEPLOY_RECEIPT.json")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Registrar(cfg); !errors.Is(err, ErrDeployNaoConcluido) {
		t.Fatalf("sem recibo de deploy: %v", err)
	}
}

func TestRegistrarRecusaEntradasInvalidas(t *testing.T) {
	muta := map[string]func(Config) Config{
		"slug":          func(c Config) Config { c.Slug = "../x"; return c },
		"sem catálogo":  func(c Config) Config { c.Catalogo = ""; return c },
		"sem dest":      func(c Config) Config { c.Dest = ""; return c },
		"zip ausente":   func(c Config) Config { _ = os.Remove(filepath.Join(c.Dest, "studio-agenda.zip")); return c },
		"sem manifesto": func(c Config) Config { _ = os.Remove(filepath.Join(c.Dest, "studio-app.json")); return c },
		"sem instalar":  func(c Config) Config { _ = os.Remove(filepath.Join(c.Dest, "COMO_INSTALAR.md")); return c },
		"sem manual":    func(c Config) Config { _ = os.Remove(filepath.Join(c.Dest, "MANUAL.md")); return c },
		"sem tokens":    func(c Config) Config { _ = os.Remove(filepath.Join(c.Dest, "web", "tokens", "tokens.css")); return c },
		"manual falso":  func(c Config) Config { c.Manual = filepath.Join(c.Dest, "nao-existe.md"); return c },
	}
	for nome, f := range muta {
		if _, _, err := Registrar(f(appPronto(t))); !errors.Is(err, ErrEntrada) {
			t.Fatalf("%s: %v", nome, err)
		}
	}
}

func TestRegistrarManualPorFlagECatalogoCorrompidoNaoSobrescreve(t *testing.T) {
	cfg := appPronto(t)
	manual := filepath.Join(t.TempDir(), "meu-manual.md")
	escrever(t, manual, "# m")
	cfg.Manual = manual
	item, _, err := Registrar(cfg)
	if err != nil || item.Manual != filepath.ToSlash(manual) {
		t.Fatalf("manual por flag: %+v %v", item, err)
	}
	escrever(t, cfg.Catalogo, "{corrompido")
	if _, _, err := Registrar(cfg); !errors.Is(err, ErrCatalogoInvalido) {
		t.Fatalf("catálogo corrompido: %v", err)
	}
	raw, _ := os.ReadFile(cfg.Catalogo)
	if string(raw) != "{corrompido" {
		t.Fatalf("não pode sobrescrever o catálogo corrompido: %s", raw)
	}
}

func TestRegistrarSchemaDesconhecidoEPastaImpossivel(t *testing.T) {
	cfg := appPronto(t)
	escrever(t, cfg.Catalogo, `{"schema_version":"outro.v9","itens":[]}`)
	if _, _, err := Registrar(cfg); !errors.Is(err, ErrCatalogoInvalido) {
		t.Fatalf("schema: %v", err)
	}
	cfg = appPronto(t)
	arq := filepath.Join(t.TempDir(), "arquivo")
	escrever(t, arq, "x")
	cfg.Catalogo = filepath.Join(arq, "sub", "CATALOGO_SUITE.json")
	if _, _, err := Registrar(cfg); err == nil {
		t.Fatal("pasta impossível deve falhar")
	}
}

func TestRegistrarSemRelogioUsaAHoraAtual(t *testing.T) {
	cfg := appPronto(t)
	cfg.Agora = nil
	item, _, err := Registrar(cfg)
	if err != nil || item.RegistradoEm == "" {
		t.Fatalf("item=%+v err=%v", item, err)
	}
}
