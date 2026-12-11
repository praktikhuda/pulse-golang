package relay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	kiroOIDCEndpoint = "https://oidc.us-east-1.amazonaws.com"
	kiroStartURL     = "https://view.awsapps.com/start"
)

type kiroDeviceSession struct {
	ClientID     string
	ClientSecret string
	DeviceCode   string
	UserCode     string
	CreatedAt    time.Time
}

var (
	kiroMu       sync.Mutex
	kiroSessions = make(map[string]kiroDeviceSession)
)

func postJSON(url string, payload any) (int, []byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return 0, nil, err
	}
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	return resp.StatusCode, data, err
}

func (s *RelayServer) handleKiroOAuthStart(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	regStatus, regBody, err := postJSON(kiroOIDCEndpoint+"/client/register", map[string]any{
		"clientName": "Kiro Relay",
		"clientType": "public",
		"scopes":     []string{"codewhisperer:completions", "codewhisperer:analysis", "codewhisperer:conversations"},
	})
	if err != nil || regStatus != http.StatusOK {
		http.Error(w, fmt.Sprintf(`{"error":"failed to register Kiro OIDC client (status %d): %v"}`, regStatus, err), http.StatusBadGateway)
		return
	}

	var regResp struct {
		ClientID     string `json:"clientId"`
		ClientSecret string `json:"clientSecret"`
	}
	if err := json.Unmarshal(regBody, &regResp); err != nil || regResp.ClientID == "" {
		http.Error(w, `{"error":"invalid client register response"}`, http.StatusBadGateway)
		return
	}

	devStatus, devBody, err := postJSON(kiroOIDCEndpoint+"/device_authorization", map[string]any{
		"clientId":     regResp.ClientID,
		"clientSecret": regResp.ClientSecret,
		"startUrl":     kiroStartURL,
	})
	if err != nil || devStatus != http.StatusOK {
		http.Error(w, fmt.Sprintf(`{"error":"failed to start device authorization (status %d): %v"}`, devStatus, err), http.StatusBadGateway)
		return
	}

	var devResp struct {
		DeviceCode              string `json:"deviceCode"`
		UserCode                string `json:"userCode"`
		VerificationURI         string `json:"verificationUri"`
		VerificationURIComplete string `json:"verificationUriComplete"`
		Interval                int    `json:"interval"`
	}
	if err := json.Unmarshal(devBody, &devResp); err != nil || devResp.DeviceCode == "" {
		http.Error(w, `{"error":"invalid device authorization response"}`, http.StatusBadGateway)
		return
	}

	sessionID, err := generateRandomBase64URL(16)
	if err != nil {
		http.Error(w, `{"error":"failed to generate session"}`, http.StatusInternalServerError)
		return
	}

	kiroMu.Lock()
	now := time.Now()
	for k, v := range kiroSessions {
		if now.Sub(v.CreatedAt) > 10*time.Minute {
			delete(kiroSessions, k)
		}
	}
	kiroSessions[sessionID] = kiroDeviceSession{
		ClientID:     regResp.ClientID,
		ClientSecret: regResp.ClientSecret,
		DeviceCode:   devResp.DeviceCode,
		UserCode:     devResp.UserCode,
		CreatedAt:    now,
	}
	kiroMu.Unlock()

	verifyURL := devResp.VerificationURIComplete
	if verifyURL == "" {
		verifyURL = devResp.VerificationURI
	}

	_ = json.NewEncoder(w).Encode(map[string]any{
		"session_id":       sessionID,
		"user_code":        devResp.UserCode,
		"verification_url": verifyURL,
		"interval":         devResp.Interval,
	})
}

func (s *RelayServer) handleKiroOAuthPoll(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var body struct {
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.SessionID == "" {
		http.Error(w, `{"error":"missing session_id"}`, http.StatusBadRequest)
		return
	}

	kiroMu.Lock()
	sess, ok := kiroSessions[body.SessionID]
	kiroMu.Unlock()

	if !ok || time.Since(sess.CreatedAt) > 10*time.Minute {
		http.Error(w, `{"error":"invalid or expired session"}`, http.StatusBadRequest)
		return
	}

	tokStatus, tokBody, err := postJSON(kiroOIDCEndpoint+"/token", map[string]any{
		"clientId":     sess.ClientID,
		"clientSecret": sess.ClientSecret,
		"deviceCode":   sess.DeviceCode,
		"grantType":    "urn:ietf:params:oauth:grant-type:device_code",
	})
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"token poll failed: %v"}`, err), http.StatusBadGateway)
		return
	}

	if tokStatus != http.StatusOK {
		var errResp struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(tokBody, &errResp)
		if errResp.Error == "authorization_pending" || errResp.Error == "slow_down" {
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "pending"})
			return
		}
		w.WriteHeader(tokStatus)
		_, _ = w.Write(tokBody)
		return
	}

	var tokResp struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
	}
	if err := json.Unmarshal(tokBody, &tokResp); err != nil || tokResp.AccessToken == "" {
		http.Error(w, `{"error":"invalid token response"}`, http.StatusBadGateway)
		return
	}

	kiroMu.Lock()
	delete(kiroSessions, body.SessionID)
	kiroMu.Unlock()

	accID := "kiro_1"
	acc, _ := s.cm.GetAccount(accID)
	acc.Kode = "kr"
	acc.Provider = "kiro"
	acc.Email = "kiro-oauth"
	acc.AccessToken = tokResp.AccessToken
	if tokResp.RefreshToken != "" {
		acc.RefreshToken = tokResp.RefreshToken
	}
	acc.IsActive = true
	s.cm.AddAccount(accID, acc)
	s.syncHermesConfig()

	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":  "connected",
		"account": accID,
	})
}
