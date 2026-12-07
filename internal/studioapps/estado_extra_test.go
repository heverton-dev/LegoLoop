package studioapps

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestComandosSugeridosParaCadaEtapaEPassoDoApp(t *testing.T) {
	casos := map[string]string{
		comandoDaEtapa("o", "modo", "", ""):                "studio-apps iniciar --onda o",
		comandoDaEtapa("o", "sessao-navegador", "", ""):    "browser-automation verificar --onda o",
		comandoDaEtapa("o", "discovery", "", ""):           "studio-discovery executar --onda o",
		comandoDaEtapa("o", "discovery", "", "processo"):   "studio-apps preparar-onda --onda o",
		comandoDaEtapa("o", "fabricacao", "harness", ""):   "studio-apps harness --onda o",
		comandoDaEtapa("o", "fabricacao", "automacao", ""): "studio-creator --onda o",
		comandoDoApp("o", "agenda", "faltam: uiux"):        "studio-audit uiux --onda o --slug agenda",
		comandoDoApp("o", "agenda", "faltam: estresse"):    "studio-audit estresse --onda o --slug agenda",
		comandoDoApp("o", "agenda", "faltam: deploy"):      "studio-deploy --onda o --zip studio-agenda.zip",
		comandoDoApp("o", "agenda", "faltam: smoke"):       "studio-deploy smoke --onda o --slug agenda",
		comandoDoApp("o", "agenda", "faltam: catalogo"):    "studio-catalogo registrar --onda o --slug agenda",
		comandoDoApp("o", "agenda", "faltam: caderno"):     "studio-caderno gerar --onda o --slug agenda",
		comandoDoApp("o", "agenda", "faltam: aprovacao"):   "studio-caderno aprovar --onda o --slug agenda --por OPERADOR",
	}
	for got, quer := range casos {
		if !strings.Contains(got, quer) {
			t.Fatalf("%q deve conter %q", got, quer)
		}
	}
}

// Arquivos ilegíveis ou pastas de nome estranho não quebram o estado.
func TestEstadoIgnoraModoECatalogoIlegiveisEPastasEstranhas(t *testing.T) {
	raiz := t.TempDir()
	dir := filepath.Join(raiz, "onda-x")
	gravarEm(t, dir, "n00_confirmar_modo", "MODO.json", "{ilegível")
	gravarEm(t, raiz, "CATALOGO_SUITE.json", "{ilegível")
	gravarEm(t, dir, "recibos", "Maiuscula", "x.json", "{}")
	gravarEm(t, dir, "recibos", "studio-", "x.json", "{}")
	gravarEm(t, dir, "recibos", "agenda", "DEPLOY_RECEIPT.json", "{}")
	e, err := EstadoDaOnda(dir, "onda-x")
	if err != nil || e.Modo != "" {
		t.Fatalf("e=%+v err=%v", e, err)
	}
	var apps []string
	for _, et := range e.Etapas {
		if strings.HasPrefix(et.ID, "app:") {
			apps = append(apps, et.ID)
		}
	}
	if len(apps) != 1 || apps[0] != "app:agenda" {
		t.Fatalf("só a pasta válida vira app: %v", apps)
	}
	if noCatalogo(dir, "agenda") {
		t.Fatal("catálogo ilegível não tem app")
	}
}

func TestLerMemoriaSemMapaDePassosEGravacaoImpossivel(t *testing.T) {
	dir := t.TempDir()
	gravarEm(t, dir, ArquivoMemoria, `{"schema_version":"studio_memoria.v1","onda":"o"}`)
	m, err := LerMemoria(dir)
	if err != nil || m.Passos == nil {
		t.Fatalf("mapa de passos nulo vira vazio: %+v %v", m, err)
	}
	gravarEm(t, dir, ArquivoMemoria+".tmp", "x")
	if err := gravarMemoria(filepath.Join(dir, ArquivoMemoria), m); err == nil {
		t.Fatal("dirOnda que é arquivo deve falhar")
	}
}

// Achado na onda real: recibo do harness que reprovou não conclui a fabricação.
func TestEstadoFabricacaoDoHarnessSoConcluiComTodosOsAppsAprovados(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "onda-x")
	gravarEm(t, dir, "n00_confirmar_modo", "MODO.json", `{"schema_version":"studio_modo.v1","modo":"harness"}`)
	gravarEm(t, dir, "n01_studio_discovery", "DISCOVERY_RECEIPT.json", `{}`)
	gravarEm(t, dir, "n02_studio_architect", "HARNESS_RECEIPT.json", `{"status":"reprovado","itens":[{"slug":"studio-alfa","status":"aprovado"},{"slug":"studio-beta","status":"reprovado"},{"slug":"studio-gama","status":"nao_executado"}]}`)
	e, err := EstadoDaOnda(dir, "onda-x")
	if err != nil {
		t.Fatal(err)
	}
	f := etapa(e, "fabricacao")
	if f.Status != EtapaParcial || !strings.Contains(f.Detalhe, "1 de 3") || !strings.Contains(f.Detalhe, "beta") {
		t.Fatalf("fabricação: %+v", f)
	}
	if !strings.Contains(e.Proximo, "studio-apps harness --onda onda-x") {
		t.Fatalf("o próximo é retomar o harness: %q", e.Proximo)
	}
	gravarEm(t, dir, "n02_studio_architect", "HARNESS_RECEIPT.json", `{"status":"reprovado","itens":[{"slug":"studio-alfa","status":"reprovado"}]}`)
	if e, _ = EstadoDaOnda(dir, "onda-x"); etapa(e, "fabricacao").Status != EtapaPendente {
		t.Fatalf("nenhum aprovado: pendente: %+v", etapa(e, "fabricacao"))
	}
	gravarEm(t, dir, "n02_studio_architect", "HARNESS_RECEIPT.json", "{ilegível")
	if e, _ = EstadoDaOnda(dir, "onda-x"); etapa(e, "fabricacao").Status != EtapaPendente {
		t.Fatalf("recibo ilegível: pendente: %+v", etapa(e, "fabricacao"))
	}
}
