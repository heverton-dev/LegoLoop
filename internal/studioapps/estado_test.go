package studioapps

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func gravarEm(t *testing.T, partes ...string) {
	t.Helper()
	conteudo := partes[len(partes)-1]
	cam := filepath.Join(partes[:len(partes)-1]...)
	if err := os.MkdirAll(filepath.Dir(cam), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cam, []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
}

func etapa(e Estado, id string) EtapaEstado {
	for _, x := range e.Etapas {
		if x.ID == id {
			return x
		}
	}
	return EtapaEstado{ID: id, Status: "ausente"}
}

// Onda vazia: tudo pendente, o próximo passo é iniciar.
func TestEstadoDeOndaVaziaApontaOIniciar(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "onda-x")
	e, err := EstadoDaOnda(dir, "onda-x")
	if err != nil || etapa(e, "modo").Status != EtapaPendente || !strings.Contains(e.Proximo, "studio-apps iniciar --onda onda-x") {
		t.Fatalf("e=%+v err=%v", e, err)
	}
	if e.Memoria != nil {
		t.Fatal("sem memória ainda")
	}
}

// Harness com modo, descoberta e fabricação prontos e um app com só a UI/UX feita: o próximo é a auditoria ciber desse app.
func TestEstadoDoHarnessApontaOProximoPassoDoAppIncompleto(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "onda-x")
	gravarEm(t, dir, "n00_confirmar_modo", "MODO.json", `{"schema_version":"studio_modo.v1","modo":"harness","via":"agente"}`)
	gravarEm(t, dir, "n01_studio_discovery", "DISCOVERY_RECEIPT.json", `{}`)
	gravarEm(t, dir, "n02_studio_architect", "HARNESS_RECEIPT.json", `{"status":"aprovado","itens":[{"slug":"studio-agenda","status":"aprovado"}]}`)
	gravarEm(t, dir, "n02_studio_architect", "studio-agenda", "porte.json", `{}`)
	gravarEm(t, dir, "recibos", "agenda", "AUDITORIA_UIUX.json", `{}`)
	if _, _, err := IniciarMemoria(dir, "onda-x", relogio()); err != nil {
		t.Fatal(err)
	}
	e, err := EstadoDaOnda(dir, "onda-x")
	if err != nil || e.Modo != "harness" || e.Memoria == nil {
		t.Fatalf("e=%+v err=%v", e, err)
	}
	for _, id := range []string{"modo", "discovery", "fabricacao"} {
		if etapa(e, id).Status != EtapaConcluida {
			t.Fatalf("%s deve estar concluída: %+v", id, e.Etapas)
		}
	}
	app := etapa(e, "app:agenda")
	if app.Status != EtapaParcial || !strings.Contains(app.Detalhe, "faltam: ciber, estresse, caderno, aprovacao, deploy, smoke, catalogo") {
		t.Fatalf("app: %+v", app)
	}
	if !strings.Contains(e.Proximo, "studio-audit ciber --onda onda-x --slug agenda") {
		t.Fatalf("próximo: %q", e.Proximo)
	}
	if etapa(e, "sessao-navegador").Status != "ausente" {
		t.Fatal("o harness não tem sessão de navegador")
	}
}

// Automação: a sessão do navegador conta, e a fabricação é o recibo do creator.
func TestEstadoDaAutomacaoUsaSessaoECreator(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "onda-y")
	gravarEm(t, dir, "n00_confirmar_modo", "MODO.json", `{"schema_version":"studio_modo.v1","modo":"automacao"}`)
	e, err := EstadoDaOnda(dir, "onda-y")
	if err != nil || etapa(e, "sessao-navegador").Status != EtapaPendente || !strings.Contains(e.Proximo, "browser-automation verificar --onda onda-y") {
		t.Fatalf("e=%+v err=%v", e, err)
	}
	gravarEm(t, dir, "n01_browser_automation", "BROWSER_SESSION.json", `{}`)
	gravarEm(t, dir, "n01_studio_discovery", "DISCOVERY_RECEIPT.json", `{}`)
	e, err = EstadoDaOnda(dir, "onda-y")
	if err != nil || etapa(e, "fabricacao").Status != EtapaPendente || !strings.Contains(e.Proximo, "studio-creator --onda onda-y") {
		t.Fatalf("e=%+v err=%v", e, err)
	}
}

func TestEstadoComTudoProntoIncluiOCatalogo(t *testing.T) {
	raiz := t.TempDir()
	dir := filepath.Join(raiz, "onda-z")
	gravarEm(t, dir, "n00_confirmar_modo", "MODO.json", `{"schema_version":"studio_modo.v1","modo":"harness"}`)
	gravarEm(t, dir, "n01_studio_discovery", "DISCOVERY_RECEIPT.json", `{}`)
	gravarEm(t, dir, "n02_studio_architect", "HARNESS_RECEIPT.json", `{"status":"aprovado","itens":[{"slug":"studio-agenda","status":"aprovado"}]}`)
	for _, r := range []string{"AUDITORIA_UIUX", "AUDITORIA_CIBER", "AUDITORIA_ESTRESSE"} {
		gravarEm(t, dir, "recibos", "agenda", r+".json", `{}`)
	}
	// AC-REA-005: o caderno é auditoria de pré-produção. Vem logo depois das três auditorias e antes do deploy.
	e, err := EstadoDaOnda(dir, "onda-z")
	if err != nil || etapa(e, "app:agenda").Status != EtapaParcial || !strings.Contains(e.Proximo, "studio-caderno gerar --onda onda-z --slug agenda") {
		t.Fatalf("depois das auditorias vem o caderno: %+v %v", e, err)
	}
	gravarEm(t, dir, "recibos", "agenda", "CADERNO_RECEIPT.json", `{}`)
	e, err = EstadoDaOnda(dir, "onda-z")
	if err != nil || !strings.Contains(e.Proximo, "studio-caderno aprovar --onda onda-z --slug agenda --por OPERADOR") || !strings.Contains(e.Proximo, "sim do operador") {
		t.Fatalf("com o caderno gerado vem a aprovação do operador, e só com o sim dele: %+v %v", e, err)
	}
	gravarEm(t, dir, "recibos", "agenda", "CADERNO_APROVACAO.json", `{}`)
	e, err = EstadoDaOnda(dir, "onda-z")
	if err != nil || !strings.Contains(e.Proximo, "studio-deploy --onda onda-z --zip studio-agenda.zip") {
		t.Fatalf("com o caderno aprovado vem o deploy: %+v %v", e, err)
	}
	for _, r := range []string{"DEPLOY_RECEIPT", "SMOKE_RECEIPT"} {
		gravarEm(t, dir, "recibos", "agenda", r+".json", `{}`)
	}
	e, err = EstadoDaOnda(dir, "onda-z")
	if err != nil || etapa(e, "app:agenda").Status != EtapaParcial || !strings.Contains(e.Proximo, "studio-catalogo registrar --onda onda-z --slug agenda") {
		t.Fatalf("falta só o catálogo: %+v %v", e, err)
	}
	gravarEm(t, raiz, "CATALOGO_SUITE.json", `{"schema_version":"studio_catalogo.v1","itens":[{"slug":"agenda"}]}`)
	e, err = EstadoDaOnda(dir, "onda-z")
	if err != nil || etapa(e, "app:agenda").Status != EtapaConcluida || !strings.Contains(e.Proximo, "encerrar") {
		t.Fatalf("tudo pronto sugere encerrar: %+v %v", e, err)
	}
}

func TestEstadoComMemoriaCorrompidaDevolveErro(t *testing.T) {
	dir := t.TempDir()
	gravarEm(t, dir, ArquivoMemoria, "{corrompido")
	if _, err := EstadoDaOnda(dir, "o"); err == nil {
		t.Fatal("memória corrompida não some em silêncio")
	}
}
