package studio

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/matriz"
	"github.com/heverton-dev/LegoLoop/internal/reputation"
	"github.com/heverton-dev/LegoLoop/internal/suggest"
)

func TestStudioSugerirComposicao(t *testing.T) {
	s, _ := newServer(t)
	s.Host = "127.0.0.1:8080"
	vault := t.TempDir()
	s.Vault = vault

	reg := matriz.Registro{
		Versao: "1",
		Entradas: []matriz.Entrada{
			{
				Ref:    "skill:roteiro-video",
				Nome:   "roteiro-video",
				Tipo:   "skill",
				Rating: reputation.PieceRating{TotalScore: 0.9},
				Perfil: &matriz.PerfilDeUso{
					CasosDeUso: []string{"videos animados"},
					Consome:    []string{"tema"},
					Produz:     []string{"roteiro"},
				},
			},
			{
				Ref:    "skill:gerador-animacao",
				Nome:   "gerador-animacao",
				Tipo:   "skill",
				Rating: reputation.PieceRating{TotalScore: 0.9},
				Perfil: &matriz.PerfilDeUso{
					CasosDeUso: []string{"videos animados"},
					Consome:    []string{"roteiro"},
					Produz:     []string{"video.mp4"},
				},
			},
		},
	}
	raw, err := json.Marshal(reg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vault, "registry_matrix.json"), raw, 0644); err != nil {
		t.Fatal(err)
	}

	h := s.Handler()
	req := httptest.NewRequest(http.MethodGet, "/api/suggest/composicoes?tema=videos+animados", nil)
	req.Host = "127.0.0.1:8080"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var res suggest.ResultadoComposicao
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Modo != suggest.ModoTema || len(res.Sugestoes) == 0 {
		t.Fatalf("resultado inesperado: %+v", res)
	}

	body := bytes.NewBufferString(`{"tema":"videos animados","limite":2}`)
	postReq := httptest.NewRequest(http.MethodPost, "/api/processos/sugerir-composicao", body)
	postReq.Host = "127.0.0.1:8080"
	postReq.Header.Set("Content-Type", "application/json")
	postReq.Header.Set("Origin", "http://127.0.0.1:8080")
	postRec := httptest.NewRecorder()
	h.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusOK {
		t.Fatalf("POST status = %d, body = %s", postRec.Code, postRec.Body.String())
	}

	mdReq := httptest.NewRequest(http.MethodGet, "/api/suggest/composicoes?tema=videos+animados&formato=md", nil)
	mdReq.Host = "127.0.0.1:8080"
	mdRec := httptest.NewRecorder()
	h.ServeHTTP(mdRec, mdReq)
	if mdRec.Code != http.StatusOK || !strings.Contains(mdRec.Body.String(), "**Nome sugerido:**") {
		t.Fatalf("GET formato=md falhou: code=%d body=%s", mdRec.Code, mdRec.Body.String())
	}
}
