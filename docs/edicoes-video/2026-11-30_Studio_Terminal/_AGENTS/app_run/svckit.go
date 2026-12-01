package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type apiErrorBody struct {
	Error apiErrorDetail `json:"error"`
}

type apiErrorDetail struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Details []string `json:"details"`
}

func writeJSONError(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(apiErrorBody{
		Error: apiErrorDetail{
			Code:    code,
			Message: msg,
			Details: []string{},
		},
	})
}

func computeServiceToken(secret, from, to, ts string, body []byte) string {
	bodySum := sha256.Sum256(body)
	payload := "svc:" + from + ":" + to + ":" + ts + ":" + hex.EncodeToString(bodySum[:])
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func requireServiceAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		secret := strings.TrimSpace(os.Getenv("KF_SSO_SECRET"))
		if secret == "" {
			writeJSONError(w, http.StatusForbidden, "svc_disabled", "Autenticação serviço-a-serviço não configurada.")
			return
		}
		from := strings.TrimSpace(r.Header.Get("X-KF-Service-From"))
		to := strings.TrimSpace(r.Header.Get("X-KF-Service-To"))
		tsStr := strings.TrimSpace(r.Header.Get("X-KF-Timestamp"))
		token := strings.TrimSpace(r.Header.Get("X-KF-Service-Token"))

		if from == "" || to != appSlug || tsStr == "" || token == "" {
			writeJSONError(w, http.StatusForbidden, "invalid_service_headers", "Cabeçalhos de serviço ausentes ou destino inválido.")
			return
		}
		ts, err := strconv.ParseInt(tsStr, 10, 64)
		if err != nil {
			writeJSONError(w, http.StatusForbidden, "invalid_timestamp", "Timestamp de serviço inválido.")
			return
		}
		now := time.Now().Unix()
		diff := now - ts
		if diff < 0 {
			diff = -diff
		}
		if diff > 60 {
			writeJSONError(w, http.StatusForbidden, "expired_timestamp", "Timestamp de serviço expirado.")
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "Falha ao ler corpo da requisição.")
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))

		expected := computeServiceToken(secret, from, to, tsStr, body)
		if !hmac.Equal([]byte(strings.ToLower(token)), []byte(expected)) {
			writeJSONError(w, http.StatusForbidden, "invalid_service_token", "Assinatura HMAC-SHA256 de serviço inválida.")
			return
		}
		next(w, r)
	}
}
