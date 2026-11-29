package studio

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/graduacao"
	"github.com/heverton-dev/LegoLoop/internal/jail"
)

type graduacaoReq struct {
	Acao           string `json:"acao"`
	GateID         string `json:"gate_id"`
	Categoria      string `json:"categoria"`
	ContratoHash   string `json:"contrato_hash"`
	AprovadoHumano bool   `json:"aprovado_humano"`
	Corrigiu       bool   `json:"corrigiu"`
	SombraConcorda bool   `json:"sombra_concorda"`
	FalhaMecanica  bool   `json:"falha_mecanica"`
}

func (s *Server) resolveGraduacaoDir(id string) (string, error) {
	if err := jail.ValidarNomeProcesso(id); err != nil {
		return "", err
	}
	base := strings.TrimSpace(s.ProjectDir)
	if base == "" {
		base = "."
	}
	caminho, err := graduacao.CaminhoRegistro(base, id)
	if err != nil {
		return "", err
	}
	return filepath.Dir(caminho), nil
}

func (s *Server) handleProcessoGraduacaoGet(w http.ResponseWriter, r *http.Request) {
	dir, err := s.resolveGraduacaoDir(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	reg, existe, err := graduacao.CarregarRegistro(nil, dir)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"existe":         existe,
		"schema_version": reg.Schema,
		"processo":       reg.Processo,
		"gates":          reg.Gates,
		"recibos":        reg.Recibos,
	})
}

func (s *Server) handleProcessoGraduacaoPost(w http.ResponseWriter, r *http.Request) {
	dir, err := s.resolveGraduacaoDir(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var req graduacaoReq
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "json inválido", http.StatusBadRequest)
		return
	}
	s.executarGraduacaoStudio(w, r, dir, req)
}

func (s *Server) executarGraduacaoStudio(w http.ResponseWriter, r *http.Request, dir string, req graduacaoReq) {
	acao := strings.TrimSpace(req.Acao)
	var est graduacao.Estado
	var err error
	switch acao {
	case "avaliar":
		est, err = graduacao.Avaliar(r.Context(), dir, graduacao.Execucao{
			GateID: req.GateID, Categoria: req.Categoria, AprovadoHumano: req.AprovadoHumano,
			Corrigiu: req.Corrigiu, SombraConcorda: req.SombraConcorda, FalhaMecanica: req.FalhaMecanica, ContratoHash: req.ContratoHash,
		})
	case string(graduacao.AcaoGraduar), string(graduacao.AcaoReverter):
		est, err = graduacao.PedirComCategoria(r.Context(), dir, req.GateID, req.Categoria, graduacao.Acao(acao), graduacao.OrigemStudio)
	default:
		http.Error(w, "acao inválida: use avaliar, graduar ou reverter", http.StatusBadRequest)
		return
	}
	responderGraduacaoStudio(w, est, err)
}

func responderGraduacaoStudio(w http.ResponseWriter, est graduacao.Estado, err error) {
	if errors.Is(err, graduacao.ErrGateImune) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": err.Error(), "imune": true, "estado": est})
		return
	}
	if errors.Is(err, graduacao.ErrGraduacaoInvalida) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, est)
}
