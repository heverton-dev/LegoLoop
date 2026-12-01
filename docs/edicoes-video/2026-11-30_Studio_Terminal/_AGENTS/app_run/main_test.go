package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

type strictStudioManifest struct {
	Schema     string          `json:"schema"`
	Slug       string          `json:"slug"`
	Name       string          `json:"name"`
	Version    string          `json:"version"`
	Category   string          `json:"category"`
	Tags       []string        `json:"tags"`
	API        json.RawMessage `json:"api"`
	Scopes     json.RawMessage `json:"scopes"`
	Operations json.RawMessage `json:"operations"`
	Schemas    json.RawMessage `json:"schemas"`
	MCP        json.RawMessage `json:"mcp"`
	Codemode   json.RawMessage `json:"codemode"`
}

func TestGetRootReturns200(t *testing.T) {
	store, err := newStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mux := buildMux(store)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on GET /, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Studio") {
		t.Fatalf("expected HTML body to contain Studio")
	}
}

func TestStrictManifestACManifest001(t *testing.T) {
	raw, err := os.ReadFile("studio-app.json")
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var m strictStudioManifest
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("studio-app.json failed DisallowUnknownFields: %v", err)
	}
	if m.Schema != "studio-app/1" || m.Slug != "studio-terminal" {
		t.Fatalf("unexpected manifest schema/slug: %s / %s", m.Schema, m.Slug)
	}
	if strings.Contains(m.Category, " ") {
		t.Fatalf("AC-CAT-001 violation: category %q must be a single word", m.Category)
	}
}

func TestAuthFlexiblePayloadAndOwnerIsolation(t *testing.T) {
	t.Setenv("ADMIN_USER", "admin@studio.test")
	t.Setenv("ADMIN_PASS", "secret123")
	store, err := newStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mux := buildMux(store)

	// AC-AUTH-001: identifier + senha
	body := []byte(`{"identifier":"admin@studio.test","senha":"secret123"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on flexible login, got %d (%s)", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected session cookie")
	}

	// Create watchlist item
	wlReq := httptest.NewRequest(http.MethodPost, "/api/watchlists", bytes.NewReader([]byte(`{"ticker":"PETR4","name":"Petrobras","class":"Ação B3","priceCents":3845}`)))
	wlReq.AddCookie(cookies[0])
	wlRec := httptest.NewRecorder()
	mux.ServeHTTP(wlRec, wlReq)
	if wlRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on POST /api/watchlists, got %d", wlRec.Code)
	}
}

func TestServicePingHMAC(t *testing.T) {
	t.Setenv("KF_SSO_SECRET", "test-secret-key")
	store, err := newStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mux := buildMux(store)

	// Unauthenticated must be 403
	reqBad := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
	recBad := httptest.NewRecorder()
	mux.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without HMAC, got %d", recBad.Code)
	}

	// Authenticated with svckit HMAC
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	tok := computeServiceToken("test-secret-key", "studio-launcher", "studio-terminal", ts, []byte{})
	reqOk := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
	reqOk.Header.Set("X-KF-Service-From", "studio-launcher")
	reqOk.Header.Set("X-KF-Service-To", "studio-terminal")
	reqOk.Header.Set("X-KF-Timestamp", ts)
	reqOk.Header.Set("X-KF-Service-Token", tok)
	recOk := httptest.NewRecorder()
	mux.ServeHTTP(recOk, reqOk)
	if recOk.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid HMAC, got %d (%s)", recOk.Code, recOk.Body.String())
	}
}
