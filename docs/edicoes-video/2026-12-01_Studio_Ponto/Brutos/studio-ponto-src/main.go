package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web
var webFS embed.FS

const (
	appVersion = "5.0.0"
	cookieName = "studio_ponto_session"
)

type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	DisplayName  string `json:"displayName"`
	Role         string `json:"role"` // "admin" | "user"
	Active       bool   `json:"active"`
	SaltHex      string `json:"saltHex"`
	PasswordHash string `json:"passwordHash"`
	CreatedAt    string `json:"createdAt"`
}

type PublicUser struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
	Active      bool   `json:"active"`
	CreatedAt   string `json:"createdAt"`
}

type WorkConfig struct {
	ID                    string  `json:"id"`
	OwnerID               string  `json:"ownerId"`
	WorkerName            string  `json:"workerName"`
	WorkerRole            string  `json:"workerRole"`
	EmployerName          string  `json:"employerName"`
	Regime                string  `json:"regime"`
	DailyMinutesTarget    int     `json:"dailyMinutesTarget"`
	HourlyRate            float64 `json:"hourlyRate"`
	OvertimeMultiplier50  float64 `json:"overtimeMultiplier50"`
	OvertimeMultiplier100 float64 `json:"overtimeMultiplier100"`
	NightBonusPct         float64 `json:"nightBonusPct"`
	NightReductionEnabled bool    `json:"nightReductionEnabled"`
	RoundingMode          string  `json:"roundingMode"`
	RoundingMinutes       int     `json:"roundingMinutes"`
	InitialBankMinutes    int     `json:"initialBankMinutes"`
	UpdatedAt             string  `json:"updatedAt"`
}

type Punch struct {
	ID            string `json:"id"`
	OwnerID       string `json:"ownerId"`
	Date          string `json:"date"`
	InTime        string `json:"inTime"`
	BreakStart    string `json:"breakStart"`
	BreakEnd      string `json:"breakEnd"`
	OutTime       string `json:"outTime"`
	DayType       string `json:"dayType"`
	Note          string `json:"note"`
	WorkedMinutes int    `json:"workedMinutes"`
	ExtraMinutes  int    `json:"extraMinutes"`
	UpdatedAt     string `json:"updatedAt"`
}

type SharedMirror struct {
	ID                     string     `json:"id"`
	OwnerID                string     `json:"ownerId"`
	Token                  string     `json:"token"`
	YM                     string     `json:"ym"`
	Title                  string     `json:"title"`
	MirrorHash             string     `json:"mirrorHash"`
	ConfigSnapshot         WorkConfig `json:"configSnapshot"`
	PunchesSnapshot        []Punch    `json:"punchesSnapshot"`
	TotalWorkedMinutes     int        `json:"totalWorkedMinutes"`
	TotalNightMinutes      int        `json:"totalNightMinutes"`
	AccumulatedBankMinutes int        `json:"accumulatedBankMinutes"`
	TotalEstimatedPay      float64    `json:"totalEstimatedPay"`
	CreatedAt              string     `json:"createdAt"`
}

type StoreData struct {
	SessionSecret string         `json:"sessionSecret"`
	Users         []User         `json:"users"`
	WorkConfigs   []WorkConfig   `json:"workConfigs"`
	Punches       []Punch        `json:"punches"`
	Shares        []SharedMirror `json:"shares"`
}

type App struct {
	mu       sync.RWMutex
	dataPath string
	data     StoreData
	loc      *time.Location
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

func hashPassword(password, saltHex string) string {
	sum := sha256.Sum256([]byte(saltHex + ":" + password))
	for i := 0; i < 12000; i++ {
		next := make([]byte, 0, len(sum)+len(saltHex)+1)
		next = append(next, sum[:]...)
		next = append(next, ':')
		next = append(next, []byte(saltHex)...)
		sum = sha256.Sum256(next)
	}
	return hex.EncodeToString(sum[:])
}

func defaultWorkConfig(ownerID string) WorkConfig {
	return WorkConfig{
		ID:                    "cfg_" + ownerID,
		OwnerID:               ownerID,
		WorkerName:            "",
		WorkerRole:            "",
		EmployerName:          "",
		Regime:                "5x2",
		DailyMinutesTarget:    528,
		HourlyRate:            35.0,
		OvertimeMultiplier50:  1.5,
		OvertimeMultiplier100: 2.0,
		NightBonusPct:         20.0,
		NightReductionEnabled: true,
		RoundingMode:          "clt_art58",
		RoundingMinutes:       5,
		InitialBankMinutes:    0,
		UpdatedAt:             time.Now().UTC().Format(time.RFC3339),
	}
}

func newApp(dataDir string) (*App, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		loc = time.FixedZone("BRT", -3*3600)
	}
	app := &App{
		dataPath: filepath.Join(dataDir, "ponto_data.json"),
		loc:      loc,
	}
	if err := app.load(); err != nil {
		return nil, err
	}
	if app.data.SessionSecret == "" {
		app.data.SessionSecret = randomHex(32)
	}
	app.ensureAdminUser()
	if err := app.saveLocked(); err != nil {
		return nil, err
	}
	return app, nil
}

func (a *App) load() error {
	raw, err := os.ReadFile(a.dataPath)
	if errors.Is(err, os.ErrNotExist) {
		a.data = StoreData{
			SessionSecret: randomHex(32),
			Users:         []User{},
			WorkConfigs:   []WorkConfig{},
			Punches:       []Punch{},
			Shares:        []SharedMirror{},
		}
		return nil
	}
	if err != nil {
		return err
	}
	if len(raw) == 0 {
		return nil
	}
	return json.Unmarshal(raw, &a.data)
}

func (a *App) saveLocked() error {
	payload, err := json.MarshalIndent(a.data, "", "  ")
	if err != nil {
		return err
	}
	tmpPath := a.dataPath + ".tmp"
	if err := os.WriteFile(tmpPath, payload, 0o600); err != nil {
		return err
	}
	return os.Rename(tmpPath, a.dataPath)
}

func (a *App) ensureAdminUser() {
	adminUser := strings.TrimSpace(os.Getenv("ADMIN_USER"))
	if adminUser == "" {
		adminUser = "admin"
	}
	adminPass := os.Getenv("ADMIN_PASS")
	if adminPass == "" {
		adminPass = "admin123"
	}
	for i := range a.data.Users {
		if strings.EqualFold(a.data.Users[i].Username, adminUser) {
			a.data.Users[i].Role = "admin"
			a.data.Users[i].Active = true
			return
		}
	}
	salt := randomHex(16)
	u := User{
		ID:           "usr_" + randomHex(8),
		Username:     adminUser,
		DisplayName:  "Administrador",
		Role:         "admin",
		Active:       true,
		SaltHex:      salt,
		PasswordHash: hashPassword(adminPass, salt),
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	a.data.Users = append(a.data.Users, u)
}

func (a *App) signSession(userID string) string {
	exp := time.Now().Add(30 * 24 * time.Hour).Unix()
	payload := userID + "|" + strconv.FormatInt(exp, 10)
	mac := hmac.New(sha256.New, []byte(a.data.SessionSecret))
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))
	return base64.RawURLEncoding.EncodeToString([]byte(payload + "|" + sig))
}

func (a *App) verifySession(token string) (string, bool) {
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return "", false
	}
	parts := strings.Split(string(decoded), "|")
	if len(parts) != 3 {
		return "", false
	}
	userID, expStr, sigHex := parts[0], parts[1], parts[2]
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return "", false
	}
	mac := hmac.New(sha256.New, []byte(a.data.SessionSecret))
	mac.Write([]byte(userID + "|" + expStr))
	expected := hex.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(sigHex), []byte(expected)) != 1 {
		return "", false
	}
	return userID, true
}

func (a *App) currentUser(r *http.Request) (*User, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil || c.Value == "" {
		return nil, false
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	uid, ok := a.verifySession(c.Value)
	if !ok {
		return nil, false
	}
	for i := range a.data.Users {
		if a.data.Users[i].ID == uid && a.data.Users[i].Active {
			u := a.data.Users[i]
			return &u, true
		}
	}
	return nil, false
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, token string) {
	isHTTPS := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   2592000,
		HttpOnly: true,
		Secure:   isHTTPS,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	isHTTPS := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   isHTTPS,
		SameSite: http.SameSiteLaxMode,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func toPublicUser(u User) PublicUser {
	return PublicUser{
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Role:        u.Role,
		Active:      u.Active,
		CreatedAt:   u.CreatedAt,
	}
}

func parseTimeMinutes(hhmm string) (int, bool) {
	s := strings.TrimSpace(hhmm)
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return 0, false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

func computePunchMetrics(p Punch, cfg WorkConfig) (int, int) {
	if p.DayType == "absence" {
		if cfg.Regime == "autonomo_hora" {
			return 0, 0
		}
		return 0, -cfg.DailyMinutesTarget
	}
	if p.DayType == "off" {
		return 0, 0
	}
	inMin, okIn := parseTimeMinutes(p.InTime)
	outMin, okOut := parseTimeMinutes(p.OutTime)
	if !okIn || !okOut {
		return 0, 0
	}
	if outMin <= inMin {
		outMin += 1440
	}
	rawWorked := outMin - inMin
	bsMin, okBs := parseTimeMinutes(p.BreakStart)
	beMin, okBe := parseTimeMinutes(p.BreakEnd)
	if okBs && okBe {
		if bsMin < inMin {
			bsMin += 1440
		}
		if beMin <= bsMin {
			beMin += 1440
		}
		if bsMin >= inMin && beMin <= outMin {
			rawWorked -= (beMin - bsMin)
		}
	}
	if rawWorked < 0 {
		rawWorked = 0
	}
	if cfg.Regime == "autonomo_hora" || p.DayType == "sunday_holiday" {
		return rawWorked, rawWorked
	}
	target := cfg.DailyMinutesTarget
	if cfg.RoundingMode == "clt_art58" && target > 0 && int(math.Abs(float64(rawWorked-target))) <= 10 {
		return rawWorked, 0
	}
	return rawWorked, rawWorked - target
}

func formatMinHHMM(min int, signed bool) string {
	neg := min < 0
	abs := min
	if neg {
		abs = -abs
	}
	prefix := ""
	if neg {
		prefix = "-"
	} else if signed && min > 0 {
		prefix = "+"
	}
	return fmt.Sprintf("%s%02d:%02d", prefix, abs/60, abs%60)
}

func (a *App) getConfigForOwnerLocked(ownerID string) WorkConfig {
	for i := range a.data.WorkConfigs {
		if a.data.WorkConfigs[i].OwnerID == ownerID {
			return a.data.WorkConfigs[i]
		}
	}
	cfg := defaultWorkConfig(ownerID)
	a.data.WorkConfigs = append(a.data.WorkConfigs, cfg)
	return cfg
}

func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"app":     "studio-ponto",
		"version": appVersion,
		"time":    time.Now().In(a.loc).Format(time.RFC3339),
	})
}

func (a *App) handleAuthMe(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"authenticated": false, "user": nil})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": true, "user": toPublicUser(*u)})
}

func (a *App) handleAuthRegister(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username    string `json:"username"`
		Password    string `json:"password"`
		DisplayName string `json:"displayName"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload inválido."})
		return
	}
	username := strings.TrimSpace(strings.ToLower(body.Username))
	if len(username) < 3 || len(body.Password) < 6 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Usuário (mín. 3) e senha (mín. 6) são obrigatórios."})
		return
	}
	displayName := strings.TrimSpace(body.DisplayName)
	if displayName == "" {
		displayName = username
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, existing := range a.data.Users {
		if strings.EqualFold(existing.Username, username) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "Este usuário já existe."})
			return
		}
	}
	salt := randomHex(16)
	u := User{
		ID:           "usr_" + randomHex(8),
		Username:     username,
		DisplayName:  displayName,
		Role:         "user",
		Active:       true,
		SaltHex:      salt,
		PasswordHash: hashPassword(body.Password, salt),
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	a.data.Users = append(a.data.Users, u)
	cfg := defaultWorkConfig(u.ID)
	cfg.WorkerName = displayName
	a.data.WorkConfigs = append(a.data.WorkConfigs, cfg)
	if err := a.saveLocked(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Falha ao salvar conta."})
		return
	}
	setSessionCookie(w, r, a.signSession(u.ID))
	writeJSON(w, http.StatusCreated, map[string]any{"authenticated": true, "user": toPublicUser(u)})
}

func (a *App) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload inválido."})
		return
	}
	username := strings.TrimSpace(body.Username)
	a.mu.RLock()
	var found *User
	for i := range a.data.Users {
		if strings.EqualFold(a.data.Users[i].Username, username) {
			u := a.data.Users[i]
			found = &u
			break
		}
	}
	a.mu.RUnlock()
	if found == nil || !found.Active {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Credenciais inválidas ou conta bloqueada."})
		return
	}
	calcHash := hashPassword(body.Password, found.SaltHex)
	if subtle.ConstantTimeCompare([]byte(calcHash), []byte(found.PasswordHash)) != 1 {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Credenciais inválidas."})
		return
	}
	setSessionCookie(w, r, a.signSession(found.ID))
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": true, "user": toPublicUser(*found)})
}

func (a *App) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	clearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok || u.Role != "admin" {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Acesso restrito ao Superadmin."})
		return
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	list := make([]PublicUser, 0, len(a.data.Users))
	for _, usr := range a.data.Users {
		list = append(list, toPublicUser(usr))
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": list})
}

func (a *App) handleAdminUserUpdate(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok || u.Role != "admin" {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Acesso restrito ao Superadmin."})
		return
	}
	id := r.PathValue("id")
	var body struct {
		Active      *bool  `json:"active"`
		NewPassword string `json:"newPassword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload inválido."})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for i := range a.data.Users {
		if a.data.Users[i].ID == id {
			if body.Active != nil && a.data.Users[i].ID != u.ID {
				a.data.Users[i].Active = *body.Active
			}
			if len(body.NewPassword) >= 6 {
				salt := randomHex(16)
				a.data.Users[i].SaltHex = salt
				a.data.Users[i].PasswordHash = hashPassword(body.NewPassword, salt)
			}
			_ = a.saveLocked()
			writeJSON(w, http.StatusOK, map[string]any{"user": toPublicUser(a.data.Users[i])})
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "Usuário não encontrado."})
}

func (a *App) handleAdminUserDelete(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok || u.Role != "admin" {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Acesso restrito ao Superadmin."})
		return
	}
	id := r.PathValue("id")
	if id == u.ID {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Não é possível excluir a própria conta."})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	newUsers := make([]User, 0, len(a.data.Users))
	removed := false
	for _, usr := range a.data.Users {
		if usr.ID == id {
			removed = true
			continue
		}
		newUsers = append(newUsers, usr)
	}
	if !removed {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Usuário não encontrado."})
		return
	}
	a.data.Users = newUsers
	// Purge associado (CRUD limpo sem lixo órfão)
	cfgs := make([]WorkConfig, 0, len(a.data.WorkConfigs))
	for _, c := range a.data.WorkConfigs {
		if c.OwnerID != id {
			cfgs = append(cfgs, c)
		}
	}
	a.data.WorkConfigs = cfgs
	punches := make([]Punch, 0, len(a.data.Punches))
	for _, p := range a.data.Punches {
		if p.OwnerID != id {
			punches = append(punches, p)
		}
	}
	a.data.Punches = punches
	shares := make([]SharedMirror, 0, len(a.data.Shares))
	for _, s := range a.data.Shares {
		if s.OwnerID != id {
			shares = append(shares, s)
		}
	}
	a.data.Shares = shares
	_ = a.saveLocked()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Não autenticado."})
		return
	}
	a.mu.Lock()
	cfg := a.getConfigForOwnerLocked(u.ID)
	_ = a.saveLocked()
	a.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"config": cfg})
}

func (a *App) handlePutConfig(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Não autenticado."})
		return
	}
	var body WorkConfig
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload inválido."})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	body.ID = "cfg_" + u.ID
	body.OwnerID = u.ID
	if body.Regime == "" {
		body.Regime = "5x2"
	}
	if body.OvertimeMultiplier50 <= 0 {
		body.OvertimeMultiplier50 = 1.5
	}
	if body.OvertimeMultiplier100 <= 0 {
		body.OvertimeMultiplier100 = 2.0
	}
	if body.RoundingMode == "" {
		body.RoundingMode = "clt_art58"
	}
	body.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	replaced := false
	for i := range a.data.WorkConfigs {
		if a.data.WorkConfigs[i].OwnerID == u.ID {
			a.data.WorkConfigs[i] = body
			replaced = true
			break
		}
	}
	if !replaced {
		a.data.WorkConfigs = append(a.data.WorkConfigs, body)
	}
	_ = a.saveLocked()
	writeJSON(w, http.StatusOK, map[string]any{"config": body})
}

func (a *App) handleListPunches(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Não autenticado."})
		return
	}
	ym := strings.TrimSpace(r.URL.Query().Get("ym"))
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make([]Punch, 0)
	for _, p := range a.data.Punches {
		if p.OwnerID != u.ID {
			continue
		}
		if ym != "" && !strings.HasPrefix(p.Date, ym) {
			continue
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	writeJSON(w, http.StatusOK, map[string]any{"punches": out})
}

func (a *App) handleCreatePunch(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Não autenticado."})
		return
	}
	var body Punch
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload inválido."})
		return
	}
	if strings.TrimSpace(body.Date) == "" {
		body.Date = time.Now().In(a.loc).Format("2006-01-02")
	}
	if body.DayType == "" {
		body.DayType = "normal"
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	cfg := a.getConfigForOwnerLocked(u.ID)
	worked, extra := computePunchMetrics(body, cfg)
	body.WorkedMinutes = worked
	body.ExtraMinutes = extra
	body.OwnerID = u.ID
	body.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	// Se já existe batida para esta data e owner, atualiza deterministicamente
	for i := range a.data.Punches {
		if a.data.Punches[i].OwnerID == u.ID && a.data.Punches[i].Date == body.Date {
			body.ID = a.data.Punches[i].ID
			a.data.Punches[i] = body
			_ = a.saveLocked()
			writeJSON(w, http.StatusOK, map[string]any{"punch": body})
			return
		}
	}
	body.ID = "pnt_" + randomHex(8)
	a.data.Punches = append(a.data.Punches, body)
	_ = a.saveLocked()
	writeJSON(w, http.StatusCreated, map[string]any{"punch": body})
}

func (a *App) handleUpdatePunch(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Não autenticado."})
		return
	}
	id := r.PathValue("id")
	var body Punch
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload inválido."})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	cfg := a.getConfigForOwnerLocked(u.ID)
	for i := range a.data.Punches {
		if a.data.Punches[i].ID == id && a.data.Punches[i].OwnerID == u.ID {
			if body.Date == "" {
				body.Date = a.data.Punches[i].Date
			}
			if body.DayType == "" {
				body.DayType = "normal"
			}
			worked, extra := computePunchMetrics(body, cfg)
			body.ID = id
			body.OwnerID = u.ID
			body.WorkedMinutes = worked
			body.ExtraMinutes = extra
			body.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			a.data.Punches[i] = body
			_ = a.saveLocked()
			writeJSON(w, http.StatusOK, map[string]any{"punch": body})
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "Registro de ponto não encontrado."})
}

func (a *App) handleDeletePunch(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Não autenticado."})
		return
	}
	id := r.PathValue("id")
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]Punch, 0, len(a.data.Punches))
	removed := false
	for _, p := range a.data.Punches {
		if p.ID == id && p.OwnerID == u.ID {
			removed = true
			continue
		}
		out = append(out, p)
	}
	if !removed {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Registro não encontrado."})
		return
	}
	a.data.Punches = out
	_ = a.saveLocked()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleTapPunch(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Não autenticado."})
		return
	}
	var body struct {
		SkipBreak bool   `json:"skipBreak"`
		Note      string `json:"note"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	now := time.Now().In(a.loc)
	today := now.Format("2006-01-02")
	hhmm := now.Format("15:04")

	a.mu.Lock()
	defer a.mu.Unlock()
	cfg := a.getConfigForOwnerLocked(u.ID)
	idx := -1
	for i := range a.data.Punches {
		if a.data.Punches[i].OwnerID == u.ID && a.data.Punches[i].Date == today {
			idx = i
			break
		}
	}
	var p Punch
	if idx == -1 {
		p = Punch{
			ID:      "pnt_" + randomHex(8),
			OwnerID: u.ID,
			Date:    today,
			DayType: "normal",
			InTime:  hhmm,
			Note:    strings.TrimSpace(body.Note),
		}
	} else {
		p = a.data.Punches[idx]
		if body.Note != "" {
			p.Note = strings.TrimSpace(body.Note)
		}
		if p.InTime == "" {
			p.InTime = hhmm
		} else if body.SkipBreak && p.OutTime == "" {
			p.OutTime = hhmm
		} else if p.BreakStart == "" && p.OutTime == "" {
			p.BreakStart = hhmm
		} else if p.BreakEnd == "" && p.OutTime == "" {
			p.BreakEnd = hhmm
		} else if p.OutTime == "" {
			p.OutTime = hhmm
		}
	}
	worked, extra := computePunchMetrics(p, cfg)
	p.WorkedMinutes = worked
	p.ExtraMinutes = extra
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	if idx == -1 {
		a.data.Punches = append(a.data.Punches, p)
	} else {
		a.data.Punches[idx] = p
	}
	_ = a.saveLocked()
	writeJSON(w, http.StatusOK, map[string]any{"punch": p, "time": hhmm})
}

func (a *App) handleExportCSV(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Não autenticado."})
		return
	}
	ym := strings.TrimSpace(r.PathValue("ym"))
	if len(ym) != 7 {
		ym = time.Now().In(a.loc).Format("2006-01")
	}
	a.mu.RLock()
	cfg := defaultWorkConfig(u.ID)
	for _, c := range a.data.WorkConfigs {
		if c.OwnerID == u.ID {
			cfg = c
			break
		}
	}
	rows := make([]Punch, 0)
	for _, p := range a.data.Punches {
		if p.OwnerID == u.ID && strings.HasPrefix(p.Date, ym) {
			rows = append(rows, p)
		}
	}
	a.mu.RUnlock()
	sort.Slice(rows, func(i, j int) bool { return rows[i].Date < rows[j].Date })

	var sb strings.Builder
	sb.WriteString("\uFEFFData;Tipo;Entrada;Inicio Intervalo;Fim Intervalo;Saida;Trabalhado (HH:MM);Trabalhado (Decimal);Saldo (HH:MM);Observacao\r\n")
	for _, p := range rows {
		worked, extra := computePunchMetrics(p, cfg)
		dec := strings.ReplaceAll(fmt.Sprintf("%.2f", float64(worked)/60.0), ".", ",")
		note := strings.ReplaceAll(p.Note, ";", ",")
		sb.WriteString(fmt.Sprintf("%s;%s;%s;%s;%s;%s;%s;%s;%s;%s\r\n",
			p.Date, p.DayType, p.InTime, p.BreakStart, p.BreakEnd, p.OutTime,
			formatMinHHMM(worked, false), dec, formatMinHHMM(extra, true), note,
		))
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"studio-ponto-%s.csv\"", ym))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(sb.String()))
}

func (a *App) handleListShares(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Não autenticado."})
		return
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	list := make([]SharedMirror, 0)
	for _, s := range a.data.Shares {
		if s.OwnerID == u.ID {
			list = append(list, s)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].CreatedAt > list[j].CreatedAt })
	writeJSON(w, http.StatusOK, map[string]any{"shares": list})
}

func (a *App) handleCreateShare(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Não autenticado."})
		return
	}
	var body SharedMirror
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload inválido."})
		return
	}
	if body.YM == "" {
		body.YM = time.Now().In(a.loc).Format("2006-01")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	body.ID = "shr_" + randomHex(8)
	body.OwnerID = u.ID
	body.Token = randomHex(12)
	body.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	if body.Title == "" {
		body.Title = "Espelho de Ponto " + body.YM
	}
	if body.MirrorHash == "" {
		raw, _ := json.Marshal(body.PunchesSnapshot)
		sum := sha256.Sum256(raw)
		body.MirrorHash = hex.EncodeToString(sum[:])
	}
	a.data.Shares = append(a.data.Shares, body)
	_ = a.saveLocked()
	writeJSON(w, http.StatusCreated, map[string]any{"share": body})
}

func (a *App) handleDeleteShare(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Não autenticado."})
		return
	}
	id := r.PathValue("id")
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]SharedMirror, 0, len(a.data.Shares))
	removed := false
	for _, s := range a.data.Shares {
		if s.ID == id && s.OwnerID == u.ID {
			removed = true
			continue
		}
		out = append(out, s)
	}
	if !removed {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Link compartilhado não encontrado."})
		return
	}
	a.data.Shares = out
	_ = a.saveLocked()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handlePublicShareAPI(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(r.PathValue("token"))
	a.mu.RLock()
	defer a.mu.RUnlock()
	for _, s := range a.data.Shares {
		if s.Token == token {
			writeJSON(w, http.StatusOK, map[string]any{"share": s})
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "Espelho de ponto não encontrado ou revogado."})
}

func (a *App) handleBackupExport(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Não autenticado."})
		return
	}
	a.mu.RLock()
	cfg := defaultWorkConfig(u.ID)
	for _, c := range a.data.WorkConfigs {
		if c.OwnerID == u.ID {
			cfg = c
			break
		}
	}
	punches := make([]Punch, 0)
	for _, p := range a.data.Punches {
		if p.OwnerID == u.ID {
			punches = append(punches, p)
		}
	}
	shares := make([]SharedMirror, 0)
	for _, s := range a.data.Shares {
		if s.OwnerID == u.ID {
			shares = append(shares, s)
		}
	}
	a.mu.RUnlock()
	w.Header().Set("Content-Disposition", "attachment; filename=\"studio-ponto-backup.json\"")
	writeJSON(w, http.StatusOK, map[string]any{
		"app":        "studio-ponto",
		"version":    appVersion,
		"exportedAt": time.Now().UTC().Format(time.RFC3339),
		"config":     cfg,
		"punches":    punches,
		"shares":     shares,
	})
}

func (a *App) handleBackupImport(w http.ResponseWriter, r *http.Request) {
	u, ok := a.currentUser(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Não autenticado."})
		return
	}
	var body struct {
		Config  *WorkConfig    `json:"config"`
		Punches []Punch        `json:"punches"`
		Shares  []SharedMirror `json:"shares"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Backup JSON inválido."})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if body.Config != nil {
		cfg := *body.Config
		cfg.ID = "cfg_" + u.ID
		cfg.OwnerID = u.ID
		cfg.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		replaced := false
		for i := range a.data.WorkConfigs {
			if a.data.WorkConfigs[i].OwnerID == u.ID {
				a.data.WorkConfigs[i] = cfg
				replaced = true
				break
			}
		}
		if !replaced {
			a.data.WorkConfigs = append(a.data.WorkConfigs, cfg)
		}
	}
	if body.Punches != nil {
		kept := make([]Punch, 0, len(a.data.Punches))
		for _, p := range a.data.Punches {
			if p.OwnerID != u.ID {
				kept = append(kept, p)
			}
		}
		for _, p := range body.Punches {
			if p.ID == "" {
				p.ID = "pnt_" + randomHex(8)
			}
			p.OwnerID = u.ID
			kept = append(kept, p)
		}
		a.data.Punches = kept
	}
	if body.Shares != nil {
		keptS := make([]SharedMirror, 0, len(a.data.Shares))
		for _, s := range a.data.Shares {
			if s.OwnerID != u.ID {
				keptS = append(keptS, s)
			}
		}
		for _, s := range body.Shares {
			if s.ID == "" {
				s.ID = "shr_" + randomHex(8)
			}
			if s.Token == "" {
				s.Token = randomHex(12)
			}
			s.OwnerID = u.ID
			keptS = append(keptS, s)
		}
		a.data.Shares = keptS
	}
	_ = a.saveLocked()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func serveEmbeddedFile(w http.ResponseWriter, subFS fs.FS, filePath, contentType string) {
	data, err := fs.ReadFile(subFS, filePath)
	if err != nil {
		http.NotFound(w, nil)
		return
	}
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	// AC-CACHE-001: no-cache para arquivos embutidos atualizáveis
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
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

	app, err := newApp(dataDir)
	if err != nil {
		log.Fatalf("erro ao inicializar Studio Ponto: %v", err)
	}

	webSub, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatalf("erro ao carregar assets web: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", app.handleHealth)

	// Assets PWA e Vendor (AC-CACHE-001: Cache-Control: no-cache)
	mux.HandleFunc("GET /manifest.webmanifest", func(w http.ResponseWriter, r *http.Request) {
		serveEmbeddedFile(w, webSub, "manifest.webmanifest", "application/manifest+json; charset=utf-8")
	})
	mux.HandleFunc("GET /manifest.json", func(w http.ResponseWriter, r *http.Request) {
		serveEmbeddedFile(w, webSub, "manifest.webmanifest", "application/manifest+json; charset=utf-8")
	})
	mux.HandleFunc("GET /sw.js", func(w http.ResponseWriter, r *http.Request) {
		serveEmbeddedFile(w, webSub, "sw.js", "application/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /favicon.svg", func(w http.ResponseWriter, r *http.Request) {
		serveEmbeddedFile(w, webSub, "favicon.svg", "image/svg+xml")
	})
	mux.HandleFunc("GET /icon.svg", func(w http.ResponseWriter, r *http.Request) {
		serveEmbeddedFile(w, webSub, "icon.svg", "image/svg+xml")
	})
	mux.HandleFunc("GET /icon-192.png", func(w http.ResponseWriter, r *http.Request) {
		serveEmbeddedFile(w, webSub, "icon-192.png", "image/png")
	})
	mux.HandleFunc("GET /icon-512.png", func(w http.ResponseWriter, r *http.Request) {
		serveEmbeddedFile(w, webSub, "icon-512.png", "image/png")
	})
	mux.HandleFunc("GET /apple-touch-icon.png", func(w http.ResponseWriter, r *http.Request) {
		serveEmbeddedFile(w, webSub, "apple-touch-icon.png", "image/png")
	})
	mux.HandleFunc("GET /vendor/ponto-engine.js", func(w http.ResponseWriter, r *http.Request) {
		serveEmbeddedFile(w, webSub, "vendor/ponto-engine.js", "application/javascript; charset=utf-8")
	})

	// Auth & Admin
	kfSSORoutes(mux)
	kfSvcPingRoute(mux, "ponto") // login único Studio Apps (kfsso.go)
	mux.HandleFunc("GET /api/auth/me", app.handleAuthMe)
	kfInternal.HandleFunc("POST /api/auth/register", app.handleAuthRegister)
	kfInternal.HandleFunc("POST /api/auth/login", app.handleAuthLogin)
	mux.HandleFunc("POST /api/auth/logout", app.handleAuthLogout)
	mux.HandleFunc("GET /api/admin/users", app.handleAdminUsers)
	mux.HandleFunc("PUT /api/admin/users/{id}", app.handleAdminUserUpdate)
	mux.HandleFunc("DELETE /api/admin/users/{id}", app.handleAdminUserDelete)

	// Backup
	mux.HandleFunc("GET /api/backup/export", app.handleBackupExport)
	mux.HandleFunc("POST /api/backup/import", app.handleBackupImport)

	// Domínio Studio Ponto
	mux.HandleFunc("GET /api/config", app.handleGetConfig)
	mux.HandleFunc("PUT /api/config", app.handlePutConfig)
	mux.HandleFunc("GET /api/punches", app.handleListPunches)
	mux.HandleFunc("POST /api/punches", app.handleCreatePunch)
	mux.HandleFunc("PUT /api/punches/{id}", app.handleUpdatePunch)
	mux.HandleFunc("DELETE /api/punches/{id}", app.handleDeletePunch)
	mux.HandleFunc("POST /api/punches/tap", app.handleTapPunch)
	mux.HandleFunc("GET /api/reports/{ym}/csv", app.handleExportCSV)

	// Compartilhamento Público Hasheado (AC-PUBLIC-ROUTE-001)
	mux.HandleFunc("GET /api/shares", app.handleListShares)
	mux.HandleFunc("POST /api/shares", app.handleCreateShare)
	mux.HandleFunc("DELETE /api/shares/{id}", app.handleDeleteShare)
	mux.HandleFunc("GET /api/public/p/{token}", app.handlePublicShareAPI)
	mux.HandleFunc("GET /p/{token}", func(w http.ResponseWriter, r *http.Request) {
		serveEmbeddedFile(w, webSub, "index.html", "text/html; charset=utf-8")
	})

	// Raiz SPA
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		serveEmbeddedFile(w, webSub, "index.html", "text/html; charset=utf-8")
	})

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("Studio Ponto v%s rodando em http://0.0.0.0:%s (DATA_DIR=%s)", appVersion, port, dataDir)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("erro no servidor HTTP: %v", err)
	}
}
