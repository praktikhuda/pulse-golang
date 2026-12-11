package relay

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	codexOAuthClientID = "app_EMoamEEZ73f0CkXaXp7hrann"
	codexAuthURL       = "https://auth.openai.com/oauth/authorize"
	codexTokenURL      = "https://auth.openai.com/oauth/token"
)

type pkceSession struct {
	Verifier    string
	RedirectURI string
	CreatedAt   time.Time
}

var (
	pkceMu       sync.Mutex
	pkceSessions = make(map[string]pkceSession)
)

func generateRandomBase64URL(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func codexRedirectURI(_ *http.Request) string {
	if envURI := os.Getenv("CODEX_OAUTH_REDIRECT_URI"); envURI != "" {
		return envURI
	}
	return "http://localhost:1455/auth/callback"
}

func (s *RelayServer) handleCodexOAuthStart(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	verifier, err := generateRandomBase64URL(32)
	if err != nil {
		http.Error(w, `{"error":"failed to generate verifier"}`, http.StatusInternalServerError)
		return
	}
	state, err := generateRandomBase64URL(16)
	if err != nil {
		http.Error(w, `{"error":"failed to generate state"}`, http.StatusInternalServerError)
		return
	}

	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	redirectURI := codexRedirectURI(r)

	pkceMu.Lock()
	now := time.Now()
	for k, v := range pkceSessions {
		if now.Sub(v.CreatedAt) > 10*time.Minute {
			delete(pkceSessions, k)
		}
	}
	pkceSessions[state] = pkceSession{
		Verifier:    verifier,
		RedirectURI: redirectURI,
		CreatedAt:   now,
	}
	pkceMu.Unlock()

	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("client_id", codexOAuthClientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("scope", "openid profile email offline_access")
	params.Set("code_challenge", challenge)
	params.Set("code_challenge_method", "S256")
	params.Set("state", state)
	params.Set("id_token_add_organizations", "true")
	params.Set("codex_cli_simplified_flow", "true")

	authURL := codexAuthURL + "?" + params.Encode()
	_ = json.NewEncoder(w).Encode(map[string]string{
		"auth_url":     authURL,
		"state":        state,
		"redirect_uri": redirectURI,
	})
}

func (s *RelayServer) handleCodexOAuthCallback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var code, state string
	if r.Method == http.MethodGet {
		code = r.URL.Query().Get("code")
		state = r.URL.Query().Get("state")
	} else {
		var body struct {
			CallbackURL string `json:"callback_url"`
			Code        string `json:"code"`
			State       string `json:"state"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, `{"error":"invalid JSON body"}`, http.StatusBadRequest)
			return
		}
		if body.CallbackURL != "" {
			parsed, err := url.Parse(strings.TrimSpace(body.CallbackURL))
			if err != nil {
				http.Error(w, `{"error":"invalid callback_url"}`, http.StatusBadRequest)
				return
			}
			code = parsed.Query().Get("code")
			state = parsed.Query().Get("state")
		} else {
			code = body.Code
			state = body.State
		}
	}

	if code == "" || state == "" {
		http.Error(w, `{"error":"missing code or state"}`, http.StatusBadRequest)
		return
	}

	pkceMu.Lock()
	sess, ok := pkceSessions[state]
	if ok {
		delete(pkceSessions, state)
	}
	pkceMu.Unlock()

	if !ok || time.Since(sess.CreatedAt) > 10*time.Minute {
		http.Error(w, `{"error":"invalid or expired state"}`, http.StatusBadRequest)
		return
	}

	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("client_id", codexOAuthClientID)
	form.Set("code", code)
	form.Set("code_verifier", sess.Verifier)
	form.Set("redirect_uri", sess.RedirectURI)

	resp, err := http.PostForm(codexTokenURL, form)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"token exchange failed: %v"}`, err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(respBytes)
		return
	}

	var tok struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		IDToken      string `json:"id_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(respBytes, &tok); err != nil || tok.AccessToken == "" {
		http.Error(w, `{"error":"failed to parse token response"}`, http.StatusBadGateway)
		return
	}

	email := extractEmailFromJWT(tok.IDToken)
	if email == "" {
		email = "codex-oauth"
	}

	allAccs := s.cm.GetAllAccounts()
	accID := ""
	for id, existing := range allAccs {
		if existing.Provider == "codex" && existing.Email == email {
			accID = id
			break
		}
	}
	if accID == "" {
		for i := 1; ; i++ {
			candidate := fmt.Sprintf("codex_%d", i)
			if _, exists := allAccs[candidate]; !exists {
				accID = candidate
				break
			}
		}
	}
	acc, _ := s.cm.GetAccount(accID)
	acc.Kode = "cx"
	acc.Provider = "codex"
	acc.Email = email
	acc.AccessToken = tok.AccessToken
	if tok.RefreshToken != "" {
		acc.RefreshToken = tok.RefreshToken
	}
	acc.IsActive = true
	s.cm.AddAccount(accID, acc)
	s.syncHermesConfig()

	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":  "connected",
		"account": accID,
		"email":   email,
	})
}

func extractEmailFromJWT(jwtToken string) string {
	parts := strings.Split(jwtToken, ".")
	if len(parts) < 2 {
		return ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var claims struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return ""
	}
	return claims.Email
}
