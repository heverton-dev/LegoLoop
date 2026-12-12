package studio

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/suggest"
)

type sugerirComposicaoReq struct {
	Tema    string `json:"tema"`
	Limite  int    `json:"limite"`
	Formato string `json:"formato"`
}

// handleSuggestComposicoes expõe GET /api/suggest/composicoes?tema=...&limite=5&formato=md.
func (s *Server) handleSuggestComposicoes(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limite, _ := strconv.Atoi(q.Get("limite"))
	s.responderSugestoesComposicao(w, q.Get("tema"), limite, q.Get("formato"))
}

// handleProcessosSugerirComposicao expõe POST /api/processos/sugerir-composicao.
func (s *Server) handleProcessosSugerirComposicao(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "método não permitido")
		return
	}
	var req sugerirComposicaoReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "corpo inválido")
		return
	}
	s.responderSugestoesComposicao(w, req.Tema, req.Limite, req.Formato)
}

func (s *Server) responderSugestoesComposicao(w http.ResponseWriter, tema string, limite int, formato string) {
	vault, err := s.vault()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	deps, err := suggest.CarregarDepsComposicao(vault)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	modo := suggest.ModoGeral
	tema = strings.TrimSpace(tema)
	if tema != "" {
		modo = suggest.ModoTema
	}
	res, err := suggest.SugerirComposicoes(suggest.PedidoComposicao{
		Modo:   modo,
		Tema:   tema,
		Limite: limite,
	}, deps)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.EqualFold(strings.TrimSpace(formato), "md") {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		if _, err := w.Write([]byte(suggest.FormatarMarkdownComposicao(res))); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, res)
}
