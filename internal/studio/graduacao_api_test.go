package studio

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/caminhos"
	"github.com/heverton-dev/LegoLoop/internal/graduacao"
)

func TestStudioGraduacaoAPI_AC_E02_1_E02_4(t *testing.T) {
	s, _, proj := newAssetsServer(t)
	s.ProjectDir = proj
	rec := do(t, s.Handler(), "GET", "/api/processos/meu-proc/graduacao", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET inicial esperava 200, obtive %d: %s", rec.Code, rec.Body.String())
	}
	var st struct {
		Existe bool `json:"existe"`
	}
	decode(t, rec, &st)
	if st.Existe {
		t.Fatal("graduacao.json não deveria existir inicialmente")
	}
	rec = do(t, s.Handler(), "POST", "/api/processos/meu-proc/graduacao", `{"acao":"graduar","gate_id":"sg-01"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST graduar esperava 200, obtive %d: %s", rec.Code, rec.Body.String())
	}
	reg, _, err := graduacao.CarregarRegistro(nil, filepath.Join(proj, caminhos.DirProcessos, "meu-proc"))
	if err != nil || reg.Gates["sg-01"].Modo != graduacao.ModoMecanico || reg.Recibos[0].Origem != graduacao.OrigemStudio {
		t.Fatalf("estado/origem studio inesperado: reg=%+v err=%v", reg, err)
	}
	rec = do(t, s.Handler(), "POST", "/api/processos/meu-proc/graduacao", `{"acao":"reverter","gate_id":"sg-01"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST reverter esperava 200, obtive %d: %s", rec.Code, rec.Body.String())
	}
	reg2, _, _ := graduacao.CarregarRegistro(nil, filepath.Join(proj, caminhos.DirProcessos, "meu-proc"))
	if reg2.Gates["sg-01"].Modo != graduacao.ModoHumano || reg2.Gates["sg-01"].Consecutivas != 0 {
		t.Fatalf("esperava modo humano e consecutivas 0 após reverter, obtive %+v", reg2.Gates["sg-01"])
	}
}

func TestStudioGraduacaoAvaliarImuneEHostil_AC_NF_1(t *testing.T) {
	s, _, proj := newAssetsServer(t)
	s.ProjectDir = proj
	rec := do(t, s.Handler(), "POST", "/api/processos/meu-proc/graduacao", `{"acao":"avaliar","gate_id":"sg-01","aprovado_humano":true,"sombra_concorda":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST avaliar esperava 200, obtive %d: %s", rec.Code, rec.Body.String())
	}
	rec = do(t, s.Handler(), "POST", "/api/processos/meu-proc/graduacao", `{"acao":"graduar","gate_id":"sg-dep","categoria":"instalacao_dependencias"}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("gate imune esperava 422, obtive %d: %s", rec.Code, rec.Body.String())
	}
	recHostil := do(t, s.Handler(), "GET", "/api/processos/a..b/graduacao", "")
	if recHostil.Code != http.StatusBadRequest {
		t.Fatalf("slug hostil esperava 400, obtive %d", recHostil.Code)
	}
}
