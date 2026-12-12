package suggest

import (
	"errors"
	"strings"
	"testing"
)

func TestPedidoValidacaoENota(t *testing.T) {
	casos := []struct {
		nome string
		ped  PedidoComposicao
		err  error
	}{
		{"geral valido", PedidoComposicao{Modo: ModoGeral}, nil},
		{"tema valido", PedidoComposicao{Modo: ModoTema, Tema: "videos animados"}, nil},
		{"tema vazio", PedidoComposicao{Modo: ModoTema, Tema: "   "}, ErrTemaVazio},
		{"modo invalido", PedidoComposicao{Modo: "desconhecido"}, ErrModoInvalido},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			err := tc.ped.Validate()
			if !errors.Is(err, tc.err) {
				t.Fatalf("Validate() = %v, esperado %v", err, tc.err)
			}
		})
	}

	nomeHostil := SanitizarNomeComposicao("../etc/passwd Vídeo Animado!!")
	if !strings.HasPrefix(nomeHostil, "legoloop-") {
		t.Fatalf("nome sem prefixo legoloop-: %q", nomeHostil)
	}
	if strings.ContainsAny(nomeHostil, "./\\ !") {
		t.Fatalf("nome contém caracteres inseguros: %q", nomeHostil)
	}

	notaAlta := CalcularNotaComposicao(EntradaNota{
		MediaReputacao: 0.95,
		AderenciaTema:  0.90,
		TemGates:       true,
		QtdPecas:       3,
	})
	notaBaixa := CalcularNotaComposicao(EntradaNota{
		MediaReputacao: 0.20,
		AderenciaTema:  0.10,
		TemGates:       false,
		QtdPecas:       1,
	})
	if notaAlta < 0 || notaAlta > 10 || notaBaixa < 0 || notaBaixa > 10 {
		t.Fatalf("nota fora do intervalo [0,10]: alta=%v baixa=%v", notaAlta, notaBaixa)
	}
	if notaAlta <= notaBaixa {
		t.Fatalf("esperado notaAlta (%v) > notaBaixa (%v)", notaAlta, notaBaixa)
	}

	nomeCombo, lat := EstimarComboComposicao(3, false)
	if nomeCombo == "" || lat <= 0 {
		t.Fatalf("combo inválido: nome=%q lat=%v", nomeCombo, lat)
	}
}

func TestSugerirComposicoesModosEDeduplicacao(t *testing.T) {
	deps := DepsComposicao{
		Pecas: []PecaInventariada{
			{ID: "roteiro-video", Nome: "Roteiro Video", Descricao: "Cria roteiro para videos animados", Tags: []string{"video", "animado", "roteiro"}, Entrada: "tema", Saida: "roteiro", Reputacao: 0.9, TemGate: true},
			{ID: "render-animado", Nome: "Render Animado", Descricao: "Renderiza cenas de videos animados", Tags: []string{"video", "animado", "render"}, Entrada: "roteiro", Saida: "video_mp4", Reputacao: 0.95, TemGate: true, ExigeImagem: true},
			{ID: "voz-narracao", Nome: "Voz Narracao", Descricao: "Gera audio narrado para roteiro", Tags: []string{"video", "audio"}, Entrada: "roteiro", Saida: "audio_wav", Reputacao: 0.85, TemGate: true},
			{ID: "deploy-web", Nome: "Deploy Web", Descricao: "Publica site estatico na nuvem", Tags: []string{"web", "deploy"}, Entrada: "html", Saida: "url", Reputacao: 0.8, TemGate: true},
		},
		Existentes: []ProcessoExistente{
			{Nome: "legoloop-video-ja-existe", Pecas: []string{"roteiro-video", "voz-narracao"}},
		},
	}

	resGeral, err := SugerirComposicoes(PedidoComposicao{Modo: ModoGeral, Limite: 3}, deps)
	if err != nil {
		t.Fatalf("SugerirComposicoes geral erro: %v", err)
	}
	if len(resGeral.Sugestoes) == 0 || len(resGeral.Sugestoes) > 3 {
		t.Fatalf("esperado 1..3 sugestões, veio %d", len(resGeral.Sugestoes))
	}
	for i, s := range resGeral.Sugestoes {
		if s.Indice != i+1 || !strings.HasPrefix(s.NomeSugerido, "legoloop-") {
			t.Fatalf("sugestão %d inválida: %+v", i, s)
		}
		if len(s.Pecas) < 2 || strings.Contains(s.ResumoParagrafo, "\n") || s.ResultadoFinal == "" {
			t.Fatalf("campos obrigatórios inválidos em %+v", s)
		}
		if len(s.Pecas) == 2 && s.Pecas[0] == "roteiro-video" && s.Pecas[1] == "voz-narracao" {
			t.Fatalf("composição já existente deveria ter sido deduplicada: %+v", s)
		}
	}

	resTema, err := SugerirComposicoes(PedidoComposicao{Modo: ModoTema, Tema: "videos animados", Limite: 3}, deps)
	if err != nil {
		t.Fatalf("SugerirComposicoes tema erro: %v", err)
	}
	if len(resTema.Sugestoes) == 0 {
		t.Fatalf("esperado sugestões para tema videos animados")
	}
	for _, s := range resTema.Sugestoes {
		for _, p := range s.Pecas {
			if p == "deploy-web" {
				t.Fatalf("peça fora do tema incluída indevidamente: %+v", s)
			}
		}
	}

	// Deduplicação de cópias da mesma skill em harnesses distintos e nome curto legível
	depsDup := DepsComposicao{
		Pecas: []PecaInventariada{
			{ID: "/home/a/.agents/skills/legoloop-video-roteiro/SKILL.md", Nome: "legoloop-video-roteiro", Descricao: "Roteiro para videos animados", Tags: []string{"video", "animado"}, Entrada: "tema", Saida: "roteiro", Reputacao: 0.9, TemGate: true},
			{ID: "/home/a/.aidd/canonical/skills/legoloop-video-roteiro/SKILL.md", Nome: "legoloop-video-roteiro", Descricao: "Roteiro para videos animados", Tags: []string{"video", "animado"}, Entrada: "tema", Saida: "roteiro", Reputacao: 0.95, TemGate: true},
			{ID: "/home/a/.aidd/canonical/skills/legoloop-video-animado/SKILL.md", Nome: "legoloop-video-animado", Descricao: "Gera videos animados", Tags: []string{"video", "animado"}, Entrada: "roteiro", Saida: "video_mp4", Reputacao: 0.92, TemGate: true},
		},
	}
	resDup, err := SugerirComposicoes(PedidoComposicao{Modo: ModoTema, Tema: "videos animados", Limite: 5}, depsDup)
	if err != nil {
		t.Fatalf("SugerirComposicoes dup erro: %v", err)
	}
	if len(resDup.Sugestoes) != 1 {
		t.Fatalf("esperado exatamente 1 composição única após deduplicar harnesses, veio %d: %+v", len(resDup.Sugestoes), resDup.Sugestoes)
	}
	if strings.Contains(resDup.Sugestoes[0].NomeSugerido, "home") || strings.Contains(resDup.Sugestoes[0].NomeSugerido, "skills") {
		t.Fatalf("NomeSugerido não deveria conter caminho de arquivo: %q", resDup.Sugestoes[0].NomeSugerido)
	}
}
