package roteiro_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/video/roteiro"
)

func TestSondarFontes_AtivasEFalhas(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	p := roteiro.Projeto{
		Nicho:       "ia",
		PerfisFonte: []string{"tech"},
	}

	cat := roteiro.CatalogoFontes{
		SchemaVersion: 1,
		Perfis:        []string{"tech"},
		Conectores: []roteiro.ConectorFonte{
			{
				ID:          "fonte_ativa",
				Nome:        "Fonte Ativa",
				URL:         ts.URL + "/ok?q={{QUERY}}",
				Perfis:      []string{"tech"},
				Tipo:        "rss",
				NivelPadrao: "A",
			},
			{
				ID:          "fonte_falha",
				Nome:        "Fonte Falha",
				URL:         ts.URL + "/falha?q={{QUERY}}",
				Perfis:      []string{"tech"},
				Tipo:        "rss",
				NivelPadrao: "B",
			},
		},
	}

	rel := roteiro.SondarFontes(context.Background(), p, cat, ts.Client())

	if rel.TotalOk != 1 {
		t.Fatalf("total de ativas esperado 1, obteve %d", rel.TotalOk)
	}
	if len(rel.Ativas) != 1 || rel.Ativas[0].ID != "fonte_ativa" {
		t.Errorf("fonte ativa esperada 'fonte_ativa', obteve %+v", rel.Ativas)
	}
	if len(rel.Falhas) != 1 || rel.Falhas[0] != "fonte_falha" {
		t.Errorf("fonte com falha esperada 'fonte_falha', obteve %v", rel.Falhas)
	}
}
