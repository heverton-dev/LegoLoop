package studio

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"

	"github.com/heverton-dev/LegoLoop/internal/browser"
	"github.com/heverton-dev/LegoLoop/internal/studioapps"
)

const (
	// studioAppsSessao é a sessão A2UI das perguntas do macroprocesso legoloop-studio-apps.
	studioAppsSessao = "sess_studioapps"
	// studioAppsMestre é a spec v8, relativa ao projeto.
	studioAppsMestre = "docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md"
)

type studioAppsIniciarReq struct {
	Origem            string `json:"origem"`
	Processo          string `json:"processo"`
	AlvoReversa       string `json:"alvo_reversa"`
	TipoAlvoReversa   string `json:"tipo_alvo_reversa"`
	BaseLegalReversa  string `json:"base_legal_reversa"`
	QuebrarVendorLock bool   `json:"quebrar_vendor_lock"`
	Modo              string `json:"modo"`
	Chat              string `json:"chat"`
	Conta             string `json:"conta"`
}

func (s *Server) registerStudioAppsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /studio-apps", s.handleStudioAppsPagina)
	mux.HandleFunc("POST /api/studio-apps/iniciar", s.handleStudioAppsIniciar)
}

func (s *Server) handleStudioAppsPagina(w http.ResponseWriter, r *http.Request) {
	s.A2UIHub().EnsureSession(studioAppsSessao, "legoloop-studio-apps")
	http.Redirect(w, r, "/sessao/"+studioAppsSessao, http.StatusSeeOther)
}

// handleStudioAppsIniciar roda studioapps.Iniciar com o PerguntadorA2UI: as perguntas aparecem na sessão
// e a resposta volta pelas ações. O cliente nunca envia caminhos: o destino é ProjectDir.
func (s *Server) handleStudioAppsIniciar(w http.ResponseWriter, r *http.Request) {
	var req studioAppsIniciarReq
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}
	cfg := studioapps.Config{
		Origem: req.Origem, Processo: req.Processo, AlvoReversa: req.AlvoReversa,
		TipoAlvoReversa: req.TipoAlvoReversa, BaseLegalReversa: req.BaseLegalReversa,
		QuebrarVendorLock: req.QuebrarVendorLock, Modo: req.Modo, Chat: req.Chat,
		Conta: req.Conta, Via: studioapps.ViaStudio, Dest: s.ProjectDir,
		Mestre: filepath.Join(s.ProjectDir, filepath.FromSlash(studioAppsMestre)),
	}
	deps := studioapps.Deps{
		Perguntador: studioapps.PerguntadorA2UI{Hub: s.A2UIHub(), SessaoID: studioAppsSessao},
		Cardapio:    func() (browser.Cardapio, error) { return browser.CarregarCardapio(s.Home) },
		Processos: func() ([]studioapps.ProcessoCanonico, error) {
			return studioapps.ListarProcessosCanonicos(s.ProjectDir, "")
		},
	}
	res, err := studioapps.Iniciar(r.Context(), cfg, deps)
	switch {
	case erroValidacaoStudioApps(err):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, err.Error())
	default:
		writeJSON(w, http.StatusOK, res)
	}
}

func erroValidacaoStudioApps(err error) bool {
	return errors.Is(err, studioapps.ErrModoInvalido) ||
		errors.Is(err, studioapps.ErrOrigemInvalida) ||
		errors.Is(err, studioapps.ErrProcessoDesconhecido) ||
		errors.Is(err, studioapps.ErrAlvoReversaInvalido) ||
		errors.Is(err, studioapps.ErrChatDesconhecido) ||
		errors.Is(err, studioapps.ErrContaSemLogin)
}
