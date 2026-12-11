package studioapps

import (
	"context"
	"errors"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/reversa"
)

// falhaNaSegunda responde a primeira pergunta e devolve err na segunda.
type falhaNaSegunda struct {
	primeira string
	err      error
	n        int
}

func (f *falhaNaSegunda) Perguntar(_ context.Context, _ Pergunta) (string, error) {
	f.n++
	if f.n == 1 {
		return f.primeira, nil
	}
	return "", f.err
}

func dadosReversa(t *testing.T, cfg Config, p Perguntador) (*Escolha, *Resultado, error) {
	t.Helper()
	e := &Escolha{}
	fim, err := obterDadosReversa(context.Background(), cfg, Deps{Perguntador: p}, e)
	return e, fim, err
}

func TestObterDadosReversaComTudoInformadoNaoPergunta(t *testing.T) {
	r := &roteiro{}
	cfg := Config{AlvoReversa: "  C:/proj/app  ", BaseLegalReversa: reversa.BaseInteroperabilidade, TipoAlvoReversa: " tauri ", QuebrarVendorLock: true}
	e, fim, err := dadosReversa(t, cfg, r)
	if err != nil || fim != nil {
		t.Fatalf("esperava seguir, obteve fim=%v err=%v", fim, err)
	}
	if len(r.perguntas) != 0 {
		t.Fatalf("nao devia perguntar: %+v", r.perguntas)
	}
	if e.AlvoReversa != "C:/proj/app" || e.TipoAlvoReversa != "tauri" || e.BaseLegalReversa != reversa.BaseInteroperabilidade || !e.QuebrarVendorLock {
		t.Fatalf("escolha inesperada: %+v", e)
	}
}

func TestObterDadosReversaPerguntaOAlvoVazio(t *testing.T) {
	r := &roteiro{respostas: []string{" https://exemplo.com/app "}}
	e, fim, err := dadosReversa(t, Config{BaseLegalReversa: reversa.BaseSoftwareProprio}, r)
	if err != nil || fim != nil {
		t.Fatalf("esperava seguir, obteve fim=%v err=%v", fim, err)
	}
	if len(r.perguntas) != 1 || r.perguntas[0].ID != "alvo_reversa" || len(r.perguntas[0].Opcoes) != 0 {
		t.Fatalf("perguntas inesperadas: %+v", r.perguntas)
	}
	if e.AlvoReversa != "https://exemplo.com/app" || e.TipoAlvoReversa != reversa.OrigemURL {
		t.Fatalf("escolha inesperada: %+v", e)
	}
}

func TestObterDadosReversaPerguntaABaseLegalVazia(t *testing.T) {
	r := &roteiro{respostas: []string{reversa.BasePesquisaAutorizada}}
	e, fim, err := dadosReversa(t, Config{AlvoReversa: "x.zip"}, r)
	if err != nil || fim != nil {
		t.Fatalf("esperava seguir, obteve fim=%v err=%v", fim, err)
	}
	if len(r.perguntas) != 1 || r.perguntas[0].ID != "base_legal_reversa" || len(r.perguntas[0].Opcoes) != 3 || r.perguntas[0].Sugestao != reversa.BaseSoftwareProprio {
		t.Fatalf("pergunta inesperada: %+v", r.perguntas)
	}
	if e.BaseLegalReversa != reversa.BasePesquisaAutorizada || e.TipoAlvoReversa != reversa.OrigemZip {
		t.Fatalf("escolha inesperada: %+v", e)
	}
}

func TestObterDadosReversaInfereOTipoPeloAlvo(t *testing.T) {
	casos := map[string]string{
		"github.com/a/b": reversa.OrigemGitHub,
		"http://x.com/a": reversa.OrigemURL,
		"app.apk":        reversa.OrigemAndroid,
		"app.ipa":        reversa.OrigemIOS,
		"app.asar":       reversa.OrigemElectron,
		"app.exe":        reversa.OrigemBinario,
		"pasta/qualquer": reversa.OrigemPasta,
	}
	for alvo, esperado := range casos {
		e, fim, err := dadosReversa(t, Config{AlvoReversa: alvo, BaseLegalReversa: reversa.BaseSoftwareProprio}, &roteiro{})
		if err != nil || fim != nil || e.TipoAlvoReversa != esperado {
			t.Fatalf("alvo %q: tipo %q (esperado %q) fim=%v err=%v", alvo, e.TipoAlvoReversa, esperado, fim, err)
		}
	}
}

func TestObterDadosReversaCancelaNoAlvo(t *testing.T) {
	e, fim, err := dadosReversa(t, Config{}, &roteiro{err: ErrCancelado})
	if err != nil || fim == nil || !fim.Cancelado {
		t.Fatalf("esperava cancelado, obteve fim=%+v err=%v", fim, err)
	}
	if e.AlvoReversa != "" || e.BaseLegalReversa != "" {
		t.Fatalf("escolha devia ficar vazia: %+v", e)
	}
}

func TestObterDadosReversaPendenteNaBase(t *testing.T) {
	p := &falhaNaSegunda{primeira: "x.asar", err: ErrPerguntaPendente}
	e, fim, err := dadosReversa(t, Config{}, p)
	if err != nil || fim == nil || fim.Pendente == nil || fim.Pendente.ID != "base_legal_reversa" {
		t.Fatalf("esperava pendente na base, obteve fim=%+v err=%v", fim, err)
	}
	if e.AlvoReversa != "" {
		t.Fatalf("escolha devia ficar vazia: %+v", e)
	}
}

func TestObterDadosReversaCancelaNaBase(t *testing.T) {
	p := &falhaNaSegunda{primeira: "x.asar", err: ErrCancelado}
	_, fim, err := dadosReversa(t, Config{}, p)
	if err != nil || fim == nil || !fim.Cancelado {
		t.Fatalf("esperava cancelado na base, obteve fim=%+v err=%v", fim, err)
	}
}

func TestObterDadosReversaRecusaBaseForaDasOpcoes(t *testing.T) {
	r := &roteiro{respostas: []string{"qualquer"}}
	_, fim, err := dadosReversa(t, Config{AlvoReversa: "x.zip"}, r)
	if fim != nil || !errors.Is(err, ErrRespostaInvalida) {
		t.Fatalf("esperava ErrRespostaInvalida, obteve fim=%v err=%v", fim, err)
	}
}

func TestObterDadosReversaFalhaDeInfraNoAlvo(t *testing.T) {
	_, fim, err := dadosReversa(t, Config{}, &roteiro{err: errors.New("boom")})
	if fim != nil || err == nil {
		t.Fatalf("esperava erro, obteve fim=%v err=%v", fim, err)
	}
}
