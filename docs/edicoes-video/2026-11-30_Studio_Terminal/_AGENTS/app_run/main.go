package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	appSlug           = "studio-terminal"
	sessionCookieName = "studio_terminal_session"
)

//go:embed web
var webFS embed.FS

type User struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	Active    bool   `json:"active"`
	Salt      string `json:"salt"`
	PassHash  string `json:"passHash"`
	CreatedAt string `json:"createdAt"`
}

type WatchlistItem struct {
	ID         string `json:"id"`
	OwnerID    string `json:"ownerId"`
	Ticker     string `json:"ticker"`
	Name       string `json:"name"`
	Class      string `json:"class"`
	PriceCents int64  `json:"priceCents"`
	CreatedAt  string `json:"createdAt"`
}

type ResearchNote struct {
	ID        string `json:"id"`
	OwnerID   string `json:"ownerId"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	UpdatedAt string `json:"updatedAt"`
}

type MacroPoint struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}

type MacroCacheEntry struct {
	Series    string       `json:"series"`
	Source    string       `json:"source"`
	FetchedAt int64        `json:"fetchedAt"`
	Points    []MacroPoint `json:"points"`
}

type AppStoreData struct {
	SessionSecret string                     `json:"sessionSecret"`
	Users         []User                     `json:"users"`
	Watchlist     []WatchlistItem            `json:"watchlist"`
	Notes         []ResearchNote             `json:"notes"`
	MacroCache    map[string]MacroCacheEntry `json:"macroCache"`
}

type Store struct {
	mu       sync.RWMutex
	filePath string
	data     AppStoreData
}

func newStore(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	fp := filepath.Join(dataDir, "terminal_data.json")
	s := &Store{
		filePath: fp,
		data: AppStoreData{
			MacroCache: make(map[string]MacroCacheEntry),
		},
	}
	if raw, err := os.ReadFile(fp); err == nil && len(raw) > 0 {
		_ = json.Unmarshal(raw, &s.data)
		if s.data.MacroCache == nil {
			s.data.MacroCache = make(map[string]MacroCacheEntry)
		}
	}
	if s.data.SessionSecret == "" {
		s.data.SessionSecret = randomHex(32)
	}
	s.seedAdmin()
	if err := s.saveLocked(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) saveLocked() error {
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.filePath), "terminal_tmp_*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, s.filePath)
}

func (s *Store) seedAdmin() {
	adminUser := strings.TrimSpace(os.Getenv("ADMIN_USER"))
	adminPass := strings.TrimSpace(os.Getenv("ADMIN_PASS"))
	if adminUser == "" {
		adminUser = "admin"
	}
	if adminPass == "" {
		adminPass = "admin123"
	}
	for _, u := range s.data.Users {
		if strings.EqualFold(u.Email, adminUser) || u.Role == "superadmin" {
			return
		}
	}
	salt := randomHex(16)
	s.data.Users = append(s.data.Users, User{
		ID:        "usr_admin",
		Email:     strings.ToLower(adminUser),
		Name:      "Administrador",
		Role:      "superadmin",
		Active:    true,
		Salt:      salt,
		PassHash:  hashPassword(adminPass, salt),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	})
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func hashPassword(password, salt string) string {
	sum := sha256.Sum256([]byte(salt + ":" + password))
	for i := 0; i < 10000; i++ {
		sum = sha256.Sum256(sum[:])
	}
	return hex.EncodeToString(sum[:])
}

func checkPassword(password, salt, expectedHex string) bool {
	got := hashPassword(password, salt)
	return subtle.ConstantTimeCompare([]byte(got), []byte(expectedHex)) == 1
}

func (s *Store) signSession(userID string, exp int64) string {
	payload := userID + "|" + strconv.FormatInt(exp, 10)
	mac := hmac.New(sha256.New, []byte(s.data.SessionSecret))
	mac.Write([]byte(payload))
	return payload + "|" + hex.EncodeToString(mac.Sum(nil))
}

func (s *Store) verifySession(cookieVal string) (string, bool) {
	parts := strings.Split(cookieVal, "|")
	if len(parts) != 3 {
		return "", false
	}
	exp, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return "", false
	}
	expected := s.signSession(parts[0], exp)
	if !hmac.Equal([]byte(cookieVal), []byte(expected)) {
		return "", false
	}
	return parts[0], true
}

func (s *Store) currentUser(r *http.Request) (*User, bool) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		return nil, false
	}
	uid, ok := s.verifySession(c.Value)
	if !ok {
		return nil, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i := range s.data.Users {
		if s.data.Users[i].ID == uid && s.data.Users[i].Active {
			u := s.data.Users[i]
			return &u, true
		}
	}
	return nil, false
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, val string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    val,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https"),
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

var bcbSeriesMap = map[string]int{
	"selic": 432,
	"cdi":   4389,
	"ipca":  13522,
	"igpm":  189,
	"ptax":  1,
	"eur":   21619,
}

func fetchMacroSeries(store *Store, seriesKey string) MacroCacheEntry {
	key := strings.ToLower(strings.TrimSpace(seriesKey))
	sgsID, ok := bcbSeriesMap[key]
	if !ok {
		key = "selic"
		sgsID = 432
	}

	store.mu.RLock()
	cached, exists := store.data.MacroCache[key]
	store.mu.RUnlock()
	if exists && time.Now().Unix()-cached.FetchedAt < 900 && len(cached.Points) > 0 {
		return cached
	}

	url := "https://api.bcb.gov.br/dados/serie/bcdata.sgs." + strconv.Itoa(sgsID) + "/dados/ultimos/24?formato=json"
	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Get(url)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			var raw []struct {
				Data  string `json:"data"`
				Valor string `json:"valor"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&raw); err == nil && len(raw) > 0 {
				pts := make([]MacroPoint, 0, len(raw))
				for _, item := range raw {
					val, err := strconv.ParseFloat(strings.ReplaceAll(item.Valor, ",", "."), 64)
					if err != nil {
						continue
					}
					parts := strings.Split(item.Data, "/")
					iso := item.Data
					if len(parts) == 3 {
						iso = parts[2] + "-" + parts[1] + "-" + parts[0]
					}
					pts = append(pts, MacroPoint{Date: iso, Value: val})
				}
				if len(pts) > 0 {
					entry := MacroCacheEntry{
						Series:    key,
						Source:    "BCB SGS " + strconv.Itoa(sgsID),
						FetchedAt: time.Now().Unix(),
						Points:    pts,
					}
					store.mu.Lock()
					store.data.MacroCache[key] = entry
					_ = store.saveLocked()
					store.mu.Unlock()
					return entry
				}
			}
		}
	}

	return MacroCacheEntry{
		Series:    key,
		Source:    "BCB SGS " + strconv.Itoa(sgsID) + " (Fallback)",
		FetchedAt: time.Now().Unix(),
		Points: []MacroPoint{
			{Date: "2026-10-01", Value: 11.50},
			{Date: "2026-11-01", Value: 11.25},
		},
	}
}

func buildMux(store *Store) http.Handler {
	mux := http.NewServeMux()

	serveEmbed := func(path, contentType string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			b, err := fs.ReadFile(webFS, path)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", contentType)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(b)
		}
	}

	// AC-HTTP-001: never redirect / to /index.html via http.FileServer
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		serveEmbed("web/index.html", "text/html; charset=utf-8")(w, r)
	})
	mux.HandleFunc("GET /tokens/tokens.css", serveEmbed("web/tokens/tokens.css", "text/css; charset=utf-8"))
	mux.HandleFunc("GET /vendor/terminal-engine.js", serveEmbed("web/vendor/terminal-engine.js", "application/javascript; charset=utf-8"))
	mux.HandleFunc("GET /manifest.webmanifest", serveEmbed("web/manifest.webmanifest", "application/manifest+json; charset=utf-8"))
	mux.HandleFunc("GET /sw.js", serveEmbed("web/sw.js", "application/javascript; charset=utf-8"))
	mux.HandleFunc("GET /icon.svg", serveEmbed("web/icon.svg", "image/svg+xml"))
	mux.HandleFunc("GET /favicon.svg", serveEmbed("web/favicon.svg", "image/svg+xml"))
	mux.HandleFunc("GET /icon-192.png", serveEmbed("web/icon-192.png", "image/png"))
	mux.HandleFunc("GET /icon-512.png", serveEmbed("web/icon-512.png", "image/png"))
	mux.HandleFunc("GET /apple-touch-icon.png", serveEmbed("web/apple-touch-icon.png", "image/png"))

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "app": appSlug})
	})

	// Auth & SSO
	mux.HandleFunc("GET /api/auth/sso-config", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"ssoActive":   isSSOActive(),
			"registerUrl": strings.TrimRight(getLauncherURL(), "/") + "/?register=1",
		})
	})

	mux.HandleFunc("GET /api/auth/me", func(w http.ResponseWriter, r *http.Request) {
		u, ok := store.currentUser(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"id": u.ID, "email": u.Email, "name": u.Name, "role": u.Role,
		})
	})

	// AC-AUTH-001: accept email, username or identifier, and password or senha
	mux.HandleFunc("POST /api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Email      string `json:"email"`
			Username   string `json:"username"`
			Identifier string `json:"identifier"`
			Password   string `json:"password"`
			Senha      string `json:"senha"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return
		}
		ident := strings.ToLower(strings.TrimSpace(req.Email))
		if ident == "" {
			ident = strings.ToLower(strings.TrimSpace(req.Username))
		}
		if ident == "" {
			ident = strings.ToLower(strings.TrimSpace(req.Identifier))
		}
		pw := req.Password
		if pw == "" {
			pw = req.Senha
		}
		if ident == "" || pw == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing_credentials"})
			return
		}

		// Try Launcher SSO first if configured
		if ssoUser, ok := verifyWithLauncher(ident, pw, r.RemoteAddr); ok {
			store.mu.Lock()
			var matched *User
			for i := range store.data.Users {
				if strings.EqualFold(store.data.Users[i].Email, ssoUser.Email) {
					matched = &store.data.Users[i]
					break
				}
			}
			derived := deriveSSOLocalPassword(getSSOSecret(), appSlug, ssoUser.Email)
			if matched == nil {
				salt := randomHex(16)
				u := User{
					ID:        "usr_" + randomHex(6),
					Email:     strings.ToLower(ssoUser.Email),
					Name:      ssoUser.Name,
					Role:      "user",
					Active:    true,
					Salt:      salt,
					PassHash:  hashPassword(derived, salt),
					CreatedAt: time.Now().UTC().Format(time.RFC3339),
				}
				store.data.Users = append(store.data.Users, u)
				matched = &u
				_ = store.saveLocked()
			} else if !checkPassword(derived, matched.Salt, matched.PassHash) && !checkPassword(pw, matched.Salt, matched.PassHash) {
				store.mu.Unlock()
				writeJSON(w, http.StatusConflict, map[string]string{"error": "local_account_conflict"})
				return
			}
			exp := time.Now().Add(30 * 24 * time.Hour).Unix()
			tok := store.signSession(matched.ID, exp)
			store.mu.Unlock()
			setSessionCookie(w, r, tok, 2592000)
			writeJSON(w, http.StatusOK, map[string]any{"id": matched.ID, "email": matched.Email, "name": matched.Name, "role": matched.Role})
			return
		}

		// Local fallback
		store.mu.RLock()
		var found *User
		for i := range store.data.Users {
			if strings.EqualFold(store.data.Users[i].Email, ident) {
				u := store.data.Users[i]
				found = &u
				break
			}
		}
		store.mu.RUnlock()

		if found == nil || !found.Active || !checkPassword(pw, found.Salt, found.PassHash) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_credentials"})
			return
		}
		exp := time.Now().Add(30 * 24 * time.Hour).Unix()
		setSessionCookie(w, r, store.signSession(found.ID, exp), 2592000)
		writeJSON(w, http.StatusOK, map[string]any{"id": found.ID, "email": found.Email, "name": found.Name, "role": found.Role})
	})

	mux.HandleFunc("POST /api/auth/register", func(w http.ResponseWriter, r *http.Request) {
		if isSSOActive() {
			writeJSON(w, http.StatusForbidden, map[string]any{
				"error":       "sso_only",
				"registerUrl": strings.TrimRight(getLauncherURL(), "/") + "/?register=1",
			})
			return
		}
		var req struct {
			Name     string `json:"name"`
			Email    string `json:"email"`
			Password string `json:"password"`
			Senha    string `json:"senha"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return
		}
		email := strings.ToLower(strings.TrimSpace(req.Email))
		pw := req.Password
		if pw == "" {
			pw = req.Senha
		}
		if email == "" || len(pw) < 4 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_input"})
			return
		}
		store.mu.Lock()
		for _, u := range store.data.Users {
			if strings.EqualFold(u.Email, email) {
				store.mu.Unlock()
				writeJSON(w, http.StatusConflict, map[string]string{"error": "email_exists"})
				return
			}
		}
		salt := randomHex(16)
		u := User{
			ID:        "usr_" + randomHex(6),
			Email:     email,
			Name:      strings.TrimSpace(req.Name),
			Role:      "user",
			Active:    true,
			Salt:      salt,
			PassHash:  hashPassword(pw, salt),
			CreatedAt: time.Now().UTC().Format(time.RFC3339),
		}
		store.data.Users = append(store.data.Users, u)
		_ = store.saveLocked()
		exp := time.Now().Add(30 * 24 * time.Hour).Unix()
		tok := store.signSession(u.ID, exp)
		store.mu.Unlock()
		setSessionCookie(w, r, tok, 2592000)
		writeJSON(w, http.StatusCreated, map[string]any{"id": u.ID, "email": u.Email, "name": u.Name, "role": u.Role})
	})

	mux.HandleFunc("POST /api/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		setSessionCookie(w, r, "", -1)
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})

	// Admin users
	mux.HandleFunc("GET /api/admin/users", func(w http.ResponseWriter, r *http.Request) {
		u, ok := store.currentUser(r)
		if !ok || u.Role != "superadmin" {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
			return
		}
		store.mu.RLock()
		defer store.mu.RUnlock()
		out := make([]map[string]any, 0, len(store.data.Users))
		for _, usr := range store.data.Users {
			out = append(out, map[string]any{
				"id": usr.ID, "email": usr.Email, "name": usr.Name, "role": usr.Role, "active": usr.Active,
			})
		}
		writeJSON(w, http.StatusOK, map[string]any{"users": out})
	})

	// Macro proxy
	mux.HandleFunc("GET /api/macro/{series}", func(w http.ResponseWriter, r *http.Request) {
		entry := fetchMacroSeries(store, r.PathValue("series"))
		writeJSON(w, http.StatusOK, entry)
	})

	// Watchlist CRUD with ownerId isolation
	mux.HandleFunc("GET /api/watchlists", func(w http.ResponseWriter, r *http.Request) {
		u, ok := store.currentUser(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		store.mu.RLock()
		defer store.mu.RUnlock()
		items := make([]WatchlistItem, 0)
		for _, it := range store.data.Watchlist {
			if u.Role == "superadmin" || it.OwnerID == u.ID {
				items = append(items, it)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	})

	mux.HandleFunc("POST /api/watchlists", func(w http.ResponseWriter, r *http.Request) {
		u, ok := store.currentUser(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		var req struct {
			Ticker     string `json:"ticker"`
			Name       string `json:"name"`
			Class      string `json:"class"`
			PriceCents int64  `json:"priceCents"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Ticker) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_input"})
			return
		}
		item := WatchlistItem{
			ID:         "wl_" + randomHex(6),
			OwnerID:    u.ID,
			Ticker:     strings.ToUpper(strings.TrimSpace(req.Ticker)),
			Name:       strings.TrimSpace(req.Name),
			Class:      strings.TrimSpace(req.Class),
			PriceCents: req.PriceCents,
			CreatedAt:  time.Now().UTC().Format(time.RFC3339),
		}
		store.mu.Lock()
		store.data.Watchlist = append(store.data.Watchlist, item)
		_ = store.saveLocked()
		store.mu.Unlock()
		writeJSON(w, http.StatusCreated, item)
	})

	mux.HandleFunc("DELETE /api/watchlists/{id}", func(w http.ResponseWriter, r *http.Request) {
		u, ok := store.currentUser(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		id := r.PathValue("id")
		store.mu.Lock()
		defer store.mu.Unlock()
		for i, it := range store.data.Watchlist {
			if it.ID == id && (u.Role == "superadmin" || it.OwnerID == u.ID) {
				store.data.Watchlist = append(store.data.Watchlist[:i], store.data.Watchlist[i+1:]...)
				_ = store.saveLocked()
				writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
				return
			}
		}
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
	})

	// Notes CRUD
	mux.HandleFunc("GET /api/notes", func(w http.ResponseWriter, r *http.Request) {
		u, ok := store.currentUser(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		store.mu.RLock()
		defer store.mu.RUnlock()
		notes := make([]ResearchNote, 0)
		for _, n := range store.data.Notes {
			if u.Role == "superadmin" || n.OwnerID == u.ID {
				notes = append(notes, n)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"notes": notes})
	})

	mux.HandleFunc("POST /api/notes", func(w http.ResponseWriter, r *http.Request) {
		u, ok := store.currentUser(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		var req struct {
			Title string `json:"title"`
			Body  string `json:"body"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Title) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_input"})
			return
		}
		note := ResearchNote{
			ID:        "note_" + randomHex(6),
			OwnerID:   u.ID,
			Title:     strings.TrimSpace(req.Title),
			Body:      req.Body,
			UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		}
		store.mu.Lock()
		store.data.Notes = append(store.data.Notes, note)
		_ = store.saveLocked()
		store.mu.Unlock()
		writeJSON(w, http.StatusCreated, note)
	})

	// Service-to-service API v1 (AC-MANIFEST-001 + svckit)
	mux.HandleFunc("GET /api/v1/ping", requireServiceAuth(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "app": appSlug, "schema": "studio-app/1"})
	}))

	mux.HandleFunc("GET /api/v1/macro/{series}", requireServiceAuth(func(w http.ResponseWriter, r *http.Request) {
		entry := fetchMacroSeries(store, r.PathValue("series"))
		writeJSON(w, http.StatusOK, entry)
	}))

	mux.HandleFunc("GET /api/v1/watchlists", requireServiceAuth(func(w http.ResponseWriter, r *http.Request) {
		email := strings.ToLower(strings.TrimSpace(r.Header.Get("X-KF-User-Email")))
		store.mu.RLock()
		defer store.mu.RUnlock()
		var ownerID string
		for _, u := range store.data.Users {
			if strings.EqualFold(u.Email, email) {
				ownerID = u.ID
				break
			}
		}
		items := make([]WatchlistItem, 0)
		for _, it := range store.data.Watchlist {
			if ownerID == "" || it.OwnerID == ownerID {
				items = append(items, it)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	}))

	return mux
}

func main() {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}
	dataDir := strings.TrimSpace(os.Getenv("DATA_DIR"))
	if dataDir == "" {
		dataDir = "./data"
	}
	store, err := newStore(dataDir)
	if err != nil {
		log.Fatalf("store init failed: %v", err)
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           buildMux(store),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("Studio Terminal listening on :%s", port)
	log.Fatal(srv.ListenAndServe())
}
