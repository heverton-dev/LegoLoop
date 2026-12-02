package chatperfil

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func sessaoDeEstado(estados ...string) *sessaoFalsa {
	i := 0
	return &sessaoFalsa{avaliar: func(string) (string, error) {
		e := estados[min(i, len(estados)-1)]
		i++
		return e, nil
	}}
}

func opcoesLogin() OpcoesLogin { return OpcoesLogin{Intervalo: time.Millisecond, Tentativas: 3} }

func TestVerificarLoginAprovaComSessaoAtiva(t *testing.T) {
	s := sessaoDeEstado("SEM_LOGADO", "LOGADO")
	if err := VerificarLogin(context.Background(), s, perfilValido(), "Claudia", opcoesLogin()); err != nil {
		t.Fatal(err)
	}
	if len(s.destinos) != 1 || s.destinos[0] != perfilValido().URL || len(s.expressoes) != 2 {
		t.Fatalf("navegação e 2 leituras esperadas: %v %d", s.destinos, len(s.expressoes))
	}
	for _, e := range s.expressoes {
		if !strings.HasPrefix(e, "/*estado-sessao*/") {
			t.Fatalf("a verificação não pode enviar nada: %.30s", e)
		}
	}
}

// AC-E05.4: sem sessão, ErrContaSemLogin com a instrução e nada enviado.
func TestVerificarLoginSemSessaoOrientaOOperador(t *testing.T) {
	for _, estados := range [][]string{{"BLOQUEADO"}, {"SEM_LOGADO"}} {
		s := sessaoDeEstado(estados...)
		err := VerificarLogin(context.Background(), s, perfilValido(), "Claudia", opcoesLogin())
		if !errors.Is(err, ErrContaSemLogin) || !strings.Contains(err.Error(), "browser-automation abrir --perfil Claudia") {
			t.Fatalf("%v: esperava ErrContaSemLogin com a instrução: %v", estados, err)
		}
	}
	bloqueado := sessaoDeEstado("BLOQUEADO")
	_ = VerificarLogin(context.Background(), bloqueado, perfilValido(), "c", opcoesLogin())
	if len(bloqueado.expressoes) != 1 {
		t.Fatalf("host de login não tenta de novo: %d leituras", len(bloqueado.expressoes))
	}
	sem := sessaoDeEstado("SEM_LOGADO")
	_ = VerificarLogin(context.Background(), sem, perfilValido(), "c", opcoesLogin())
	if len(sem.expressoes) != 3 {
		t.Fatalf("seletor ausente tenta 3 vezes: %d", len(sem.expressoes))
	}
}

func TestVerificarLoginFalhasDeEntradaESessao(t *testing.T) {
	p := perfilValido()
	p.URL = "http://x.org"
	if err := VerificarLogin(context.Background(), sessaoDeEstado("LOGADO"), p, "c", opcoesLogin()); !errors.Is(err, ErrURLInsegura) {
		t.Fatalf("perfil inválido: %v", err)
	}
	nav := sessaoDeEstado("LOGADO")
	nav.erroNavegar = errors.New("sem rede")
	if err := VerificarLogin(context.Background(), nav, perfilValido(), "c", opcoesLogin()); err == nil || !strings.Contains(err.Error(), "sem rede") {
		t.Fatalf("navegação: %v", err)
	}
	caiu := &sessaoFalsa{avaliar: func(string) (string, error) { return "", errors.New("cdp caiu") }}
	if err := VerificarLogin(context.Background(), caiu, perfilValido(), "c", opcoesLogin()); err == nil || !strings.Contains(err.Error(), "cdp caiu") {
		t.Fatalf("avaliação: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	op := OpcoesLogin{Intervalo: time.Hour, Tentativas: 3}
	if err := VerificarLogin(ctx, sessaoDeEstado("SEM_LOGADO"), perfilValido(), "c", op); !errors.Is(err, context.Canceled) {
		t.Fatalf("contexto cancelado: %v", err)
	}
}

func TestVerificarLoginUsaPadroes(t *testing.T) {
	if err := VerificarLogin(context.Background(), sessaoDeEstado("LOGADO"), perfilValido(), "c", OpcoesLogin{}); err != nil {
		t.Fatal(err)
	}
}

func TestDirDoHome(t *testing.T) {
	if got := DirDoHome("/h"); !strings.HasSuffix(got, "chats") || !strings.Contains(got, ".legoloop") {
		t.Fatalf("dir do home: %s", got)
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	if got := DirDoHome(""); !strings.HasSuffix(got, "chats") {
		t.Fatalf("dir padrão: %s", got)
	}
}
