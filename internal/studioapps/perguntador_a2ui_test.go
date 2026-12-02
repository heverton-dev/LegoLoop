package studioapps

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/a2ui"
)

// aguardarSuperficie espera a superfície da pergunta aparecer no hub.
func aguardarSuperficie(t *testing.T, hub *a2ui.Hub, sessao, id string) a2ui.Envelope {
	t.Helper()
	fim := time.Now().Add(3 * time.Second)
	for time.Now().Before(fim) {
		if env, ok := hub.Surface(sessao, "studio-apps:"+id); ok {
			return env
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("superfície %s não apareceu", id)
	return a2ui.Envelope{}
}

func enviarAcao(t *testing.T, hub *a2ui.Hub, sessao, id, nome string, payload map[string]any) {
	t.Helper()
	if err := hub.SubmitAction(a2ui.Action{SessionID: sessao, SurfaceID: "studio-apps:" + id, Origin: "ui", Name: nome, Payload: payload}); err != nil {
		t.Fatal(err)
	}
}

// AC-E02.4: a Pergunta chega ao hub no formato do contrato e a ação de resposta devolve o valor.
func TestPerguntadorA2UIPublicaAPerguntaEDevolveOValorDaAcao(t *testing.T) {
	hub := a2ui.NewHub(a2ui.DefaultCatalog())
	p := PerguntadorA2UI{Hub: hub, SessaoID: "sess_apps"}
	q := Pergunta{ID: "modo", Texto: "Como executar?", Sugestao: "automacao", Opcoes: []Opcao{{Valor: "automacao", Rotulo: "automação"}, {Valor: "harness", Rotulo: "harness"}}}
	go func() {
		env := aguardarSuperficie(t, hub, "sess_apps", "modo")
		botoes := 0
		for _, c := range env.Components {
			if c.Kind == "Button" && c.Props["action"] == "escolher" {
				botoes++
			}
		}
		pergunta, _ := env.DataModel["pergunta"].(map[string]any)
		if botoes != 2 || pergunta["id"] != "modo" || pergunta["texto"] != "Como executar?" || pergunta["sugestao"] != "automacao" || !env.RequiresAttention || env.MessageType != "createSurface" {
			t.Errorf("formato do contrato: %d botões, %+v", botoes, env)
		}
		enviarAcao(t, hub, "sess_apps", "modo", "escolher", map[string]any{"valor": "harness"})
	}()
	v, err := p.Perguntar(context.Background(), q)
	if err != nil || v != "harness" {
		t.Fatalf("valor: %q %v", v, err)
	}
}

func TestPerguntadorA2UICancelarIgnoraAcoesAlheiasEAceitaTextoLivre(t *testing.T) {
	hub := a2ui.NewHub(a2ui.DefaultCatalog())
	p := PerguntadorA2UI{Hub: hub, SessaoID: "sess_apps"}
	go func() {
		aguardarSuperficie(t, hub, "sess_apps", "modo")
		enviarAcao(t, hub, "sess_apps", "outra", "escolher", map[string]any{"valor": "x"})
		enviarAcao(t, hub, "sess_apps", "modo", "ruido", nil)
		enviarAcao(t, hub, "sess_apps", "modo", "cancelar", nil)
	}()
	if _, err := p.Perguntar(context.Background(), Pergunta{ID: "modo", Texto: "?", Opcoes: []Opcao{{Valor: "a", Rotulo: "a"}}}); !errors.Is(err, ErrCancelado) {
		t.Fatalf("cancelar: %v", err)
	}
	go func() {
		env := aguardarSuperficie(t, hub, "sess_apps", "url")
		temCampo := false
		for _, c := range env.Components {
			temCampo = temCampo || c.Kind == "TextField"
		}
		if !temCampo {
			t.Error("pergunta sem opções deve ter um campo de texto")
		}
		enviarAcao(t, hub, "sess_apps", "url", "escolher", map[string]any{"value": "https://chat.org/"})
	}()
	v, err := p.Perguntar(context.Background(), Pergunta{ID: "url", Texto: "Qual a URL?"})
	if err != nil || v != "https://chat.org/" {
		t.Fatalf("texto livre: %q %v", v, err)
	}
}

func TestPerguntadorA2UIRespeitaContextoEEntradasInvalidas(t *testing.T) {
	hub := a2ui.NewHub(a2ui.DefaultCatalog())
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if _, err := (PerguntadorA2UI{Hub: hub, SessaoID: "sess_apps"}).Perguntar(ctx, Pergunta{ID: "modo", Texto: "?"}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("sem resposta até o prazo: %v", err)
	}
	if _, err := (PerguntadorA2UI{SessaoID: "x"}).Perguntar(context.Background(), Pergunta{ID: "modo"}); err == nil {
		t.Fatal("sem hub deve falhar")
	}
	if _, err := (PerguntadorA2UI{Hub: hub, SessaoID: "sess_apps"}).Perguntar(context.Background(), Pergunta{ID: "id inválido com espaço"}); err == nil {
		t.Fatal("id de pergunta fora do padrão de superfície deve falhar")
	}
	if _, err := (PerguntadorA2UI{Hub: hub, SessaoID: "sess_apps"}).Perguntar(context.Background(), Pergunta{ID: "x", Texto: "<script>alert(1)</script>"}); err == nil {
		t.Fatal("texto hostil deve ser recusado pelo hub")
	}
}

// AC-E02.4: as mesmas respostas dadas pelas três vias geram a mesma Escolha.
func TestIniciarGeraAMesmaEscolhaNasTresVias(t *testing.T) {
	base := func(via Via) Config {
		cfg := configDeTeste(t, "", "", "")
		cfg.Via = via
		return cfg
	}
	vias := map[string]func() (Resultado, error){
		"cli": func() (Resultado, error) {
			d := depsDeTeste(t, NovoPerguntadorTTY(strings.NewReader("1\n1\n2\n"), &strings.Builder{}))
			return Iniciar(context.Background(), base(ViaCLI), d)
		},
		"agente": func() (Resultado, error) {
			cfg := base(ViaAgente)
			cfg.Modo, cfg.Chat, cfg.Conta = "automacao", "chatgpt", "Profile 1"
			return Iniciar(context.Background(), cfg, depsDeTeste(t, PerguntadorPendente{}))
		},
		"studio": func() (Resultado, error) {
			hub := a2ui.NewHub(a2ui.DefaultCatalog())
			go func() {
				for _, passo := range [][2]string{{"modo", "automacao"}, {"chat", "chatgpt"}, {"conta", "Profile 1"}} {
					aguardarSuperficie(t, hub, "sess_apps", passo[0])
					enviarAcao(t, hub, "sess_apps", passo[0], "escolher", map[string]any{"valor": passo[1]})
				}
			}()
			return Iniciar(context.Background(), base(ViaStudio), depsDeTeste(t, PerguntadorA2UI{Hub: hub, SessaoID: "sess_apps"}))
		},
	}
	var quer *Escolha
	for nome, rodar := range vias {
		res, err := rodar()
		if err != nil || res.Escolha == nil {
			t.Fatalf("%s: %+v %v", nome, res, err)
		}
		e := *res.Escolha
		e.Via, e.Mestre.Caminho = "", ""
		if quer == nil {
			quer = &e
			continue
		}
		if e != *quer {
			t.Fatalf("%s difere das outras vias: %+v contra %+v", nome, e, *quer)
		}
	}
	if quer.Modo != ModoAutomacao || quer.ChatID != "chatgpt" || quer.ContaDir != "Profile 1" || quer.ContaNome != "Claudia" {
		t.Fatalf("escolha esperada: %+v", quer)
	}
}

func TestValorDaAcaoAceitaAsChavesDoContrato(t *testing.T) {
	for _, k := range []string{"valor", "value", "answer", "text"} {
		if got := valorDaAcao(map[string]any{k: "x"}); got != "x" {
			t.Fatalf("chave %s: %q", k, got)
		}
	}
	if got := valorDaAcao(map[string]any{"valor": "  ", "outro": "y"}); got != "" {
		t.Fatalf("sem valor: %q", got)
	}
}
