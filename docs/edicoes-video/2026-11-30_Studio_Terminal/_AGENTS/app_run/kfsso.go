package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type ssoVerifyReq struct {
	AppSlug  string `json:"appSlug"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ssoVerifyResp struct {
	OK    bool   `json:"ok"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

func deriveSSOLocalPassword(secret, slug, email string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(slug + ":local-pass:" + strings.ToLower(strings.TrimSpace(email))))
	sum := hex.EncodeToString(mac.Sum(nil))
	if len(sum) > 40 {
		return sum[:40]
	}
	return sum
}

func verifyWithLauncher(email, password, clientIP string) (*ssoVerifyResp, bool) {
	secret := getSSOSecret()
	if secret == "" {
		return nil, false
	}
	payload, _ := json.Marshal(ssoVerifyReq{
		AppSlug:  appSlug,
		Email:    email,
		Password: password,
	})
	client := &http.Client{Timeout: 4 * time.Second}
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(getLauncherURL(), "/")+"/api/sso/verify", bytes.NewReader(payload))
	if err != nil {
		return nil, false
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-KF-SSO-Secret", secret)
	if clientIP != "" {
		req.Header.Set("X-KF-Client-IP", clientIP)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, false
	}
	var out ssoVerifyResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || !out.OK {
		return nil, false
	}
	return &out, true
}
