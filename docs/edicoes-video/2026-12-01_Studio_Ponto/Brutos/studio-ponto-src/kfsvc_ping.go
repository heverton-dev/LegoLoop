package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func kfSvcPingRoute(mux *http.ServeMux, selfSlug string) {
	mux.HandleFunc("GET /api/v1/ping", func(w http.ResponseWriter, r *http.Request) {
		secret := strings.TrimSpace(os.Getenv("KF_SSO_SECRET"))
		if secret == "" {
			kfSvcPingErr(w, http.StatusForbidden, "forbidden", "autenticação de serviço não configurada")
			return
		}
		var body []byte
		if r.Body != nil {
			body, _ = io.ReadAll(io.LimitReader(r.Body, 64<<10))
			r.Body = io.NopCloser(bytes.NewReader(body))
		}
		from := strings.ToLower(strings.TrimSpace(r.Header.Get("X-KF-Service-From")))
		to := strings.ToLower(strings.TrimSpace(r.Header.Get("X-KF-Service-To")))
		tsStr := strings.TrimSpace(r.Header.Get("X-KF-Timestamp"))
		tok := strings.ToLower(strings.TrimSpace(r.Header.Get("X-KF-Service-Token")))
		if from == "" || to == "" || tsStr == "" || tok == "" || to != strings.ToLower(selfSlug) {
			kfSvcPingErr(w, http.StatusForbidden, "forbidden", "cabeçalhos de serviço inválidos")
			return
		}
		ts, err := strconv.ParseInt(tsStr, 10, 64)
		if err != nil || math.Abs(float64(time.Now().UTC().Unix()-ts)) > 60 {
			kfSvcPingErr(w, http.StatusForbidden, "forbidden", "token de serviço expirado")
			return
		}
		sum := sha256.Sum256(body)
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte("svc:" + from + ":" + to + ":" + tsStr + ":" + hex.EncodeToString(sum[:])))
		expected := hex.EncodeToString(mac.Sum(nil))
		if len(tok) != len(expected) || subtle.ConstantTimeCompare([]byte(tok), []byte(expected)) != 1 {
			kfSvcPingErr(w, http.StatusForbidden, "forbidden", "token de serviço inválido")
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "app": selfSlug})
	})
}

func kfSvcPingErr(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"code": code, "message": msg}})
}
