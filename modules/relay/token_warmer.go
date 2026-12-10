package relay

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type CachedToken struct {
	AccessToken string
	ExpiresAt   time.Time
	Email       string
	LastUpdated time.Time
}

type TokenWarmer struct {
	cm         *ConfigManager
	httpClient *http.Client
	mu         sync.RWMutex
	tokens     map[string]CachedToken
	refreshMu  sync.Map // per-account mutex to avoid thundering herd
}

func NewTokenWarmer(cm *ConfigManager, client *http.Client) *TokenWarmer {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	return &TokenWarmer{
		cm:         cm,
		httpClient: client,
		tokens:     make(map[string]CachedToken),
	}
}

func (tw *TokenWarmer) GetAccessToken(accountID string) (string, error) {
	if accountID == "" {
		accountID = tw.cm.GetDefaultAccountID()
	}

	tw.mu.RLock()
	cached, ok := tw.tokens[accountID]
	tw.mu.RUnlock()

	// Return cached token if valid for at least 3 more minutes
	if ok && time.Until(cached.ExpiresAt) > 3*time.Minute && cached.AccessToken != "" {
		return cached.AccessToken, nil
	}

	// Token expired or missing, refresh under lock
	actualMu, _ := tw.refreshMu.LoadOrStore(accountID, &sync.Mutex{})
	accMutex := actualMu.(*sync.Mutex)
	accMutex.Lock()
	defer accMutex.Unlock()

	// Double check
	tw.mu.RLock()
	cached, ok = tw.tokens[accountID]
	tw.mu.RUnlock()
	if ok && time.Until(cached.ExpiresAt) > 3*time.Minute && cached.AccessToken != "" {
		return cached.AccessToken, nil
	}

	return tw.refreshAccountToken(accountID)
}

func (tw *TokenWarmer) refreshAccountToken(accountID string) (string, error) {
	acc, ok := tw.cm.GetAccount(accountID)
	if !ok {
		return "", fmt.Errorf("account '%s' not found in configuration", accountID)
	}

	if !acc.IsActive {
		return "", fmt.Errorf("account '%s' is marked inactive", accountID)
	}

	// Provider: Groq / OpenAI Compatible
	if acc.Provider == "groq" || acc.Provider == "openai" || acc.Provider == "openai_compatible" || acc.Provider == "aisubs" || acc.ApiKey != "" {
		if acc.ApiKey == "" {
			return "", fmt.Errorf("account '%s' (%s) has no api_key", accountID, acc.Provider)
		}
		tw.mu.Lock()
		tw.tokens[accountID] = CachedToken{
			AccessToken: acc.ApiKey,
			ExpiresAt:   time.Now().Add(24 * 365 * time.Hour),
			Email:       acc.Email,
			LastUpdated: time.Now(),
		}
		tw.mu.Unlock()
		return acc.ApiKey, nil
	}

	// Provider: Kiro (AWS Builder ID)
	if acc.Provider == "kiro" {
		if acc.AccessToken == "" {
			return "", fmt.Errorf("kiro account '%s' has no access_token", accountID)
		}
		tw.mu.Lock()
		tw.tokens[accountID] = CachedToken{
			AccessToken: acc.AccessToken,
			ExpiresAt:   time.Now().Add(24 * time.Hour),
			Email:       acc.Email,
			LastUpdated: time.Now(),
		}
		tw.mu.Unlock()
		return acc.AccessToken, nil
	}

	// Provider: Codex (OpenAI ChatGPT backend)
	if acc.Provider == "codex" {
		if acc.AccessToken != "" {
			tw.mu.Lock()
			tw.tokens[accountID] = CachedToken{
				AccessToken: acc.AccessToken,
				ExpiresAt:   time.Now().Add(6 * time.Hour),
				Email:       acc.Email,
				LastUpdated: time.Now(),
			}
			tw.mu.Unlock()
			return acc.AccessToken, nil
		}

		if acc.RefreshToken != "" && !strings.HasPrefix(acc.RefreshToken, "PASTE_") {
			form := url.Values{}
			form.Set("client_id", "app_EMoamEEZ73f0CkXaXp7hrann")
			form.Set("grant_type", "refresh_token")
			form.Set("refresh_token", acc.RefreshToken)
			form.Set("scope", "openid profile email offline_access")

			req, err := http.NewRequest("POST", "https://auth.openai.com/oauth/token", strings.NewReader(form.Encode()))
			if err == nil {
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				resp, err := tw.httpClient.Do(req)
				if err == nil {
					defer resp.Body.Close()
					if resp.StatusCode == http.StatusOK {
						var res struct {
							AccessToken string `json:"access_token"`
							ExpiresIn   int    `json:"expires_in"`
						}
						if err := json.NewDecoder(resp.Body).Decode(&res); err == nil && res.AccessToken != "" {
							exp := time.Now().Add(time.Duration(res.ExpiresIn) * time.Second)
							tw.mu.Lock()
							tw.tokens[accountID] = CachedToken{
								AccessToken: res.AccessToken,
								ExpiresAt:   exp,
								Email:       acc.Email,
								LastUpdated: time.Now(),
							}
							tw.mu.Unlock()
							return res.AccessToken, nil
						}
					}
				}
			}
		}
		return "", fmt.Errorf("codex account '%s' has neither valid access_token nor refresh_token", accountID)
	}

	// Provider: Antigravity (Google CloudCode)
	if acc.RefreshToken == "" {
		return "", fmt.Errorf("account '%s' has no refresh token", accountID)
	}

	form := url.Values{}
	form.Set("client_id", DefaultClientID)
	form.Set("client_secret", DefaultClientSecret)
	form.Set("refresh_token", acc.RefreshToken)
	form.Set("grant_type", "refresh_token")

	req, err := http.NewRequest("POST", GoogleTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("failed to build refresh request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := tw.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("network error during token refresh: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token refresh failed HTTP %d: %s", resp.StatusCode, string(body))
	}

	var res struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		TokenType   string `json:"token_type"`
	}

	if err := json.Unmarshal(body, &res); err != nil {
		return "", fmt.Errorf("failed to parse token json: %w", err)
	}

	if res.AccessToken == "" {
		return "", fmt.Errorf("no access_token in response: %s", string(body))
	}

	// Buffer 60 seconds before actual expiration
	expiresInSec := res.ExpiresIn
	if expiresInSec <= 0 {
		expiresInSec = 3600
	}
	expiresAt := time.Now().Add(time.Duration(expiresInSec-60) * time.Second)

	tw.mu.Lock()
	tw.tokens[accountID] = CachedToken{
		AccessToken: res.AccessToken,
		ExpiresAt:   expiresAt,
		Email:       acc.Email,
		LastUpdated: time.Now(),
	}
	tw.mu.Unlock()

	log.Printf("[TOKEN WARMER] Refreshed access token for account '%s' (%s), expires in %ds", accountID, acc.Email, expiresInSec)
	return res.AccessToken, nil
}

func (tw *TokenWarmer) WarmAll() {
	if tw.cm == nil {
		// Tanpa ConfigManager tidak ada akun untuk dihangatkan.
		return
	}
	accounts := tw.cm.GetAllAccounts()
	for id, acc := range accounts {
		if !acc.IsActive {
			continue
		}
		if _, err := tw.refreshAccountToken(id); err != nil {
			log.Printf("[TOKEN WARMER WARN] Failed to warm account '%s': %v", id, err)
		}
	}
}

func (tw *TokenWarmer) StartBackgroundWarmer(ctx context.Context, checkInterval time.Duration) {
	// Immediate first warm
	tw.WarmAll()

	ticker := time.NewTicker(checkInterval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				log.Println("[TOKEN WARMER] Background warmer stopped.")
				return
			case <-ticker.C:
				accounts := tw.cm.GetAllAccounts()
				for id, acc := range accounts {
					if !acc.IsActive {
						continue
					}

					tw.mu.RLock()
					cached, exists := tw.tokens[id]
					tw.mu.RUnlock()

					// Proactively refresh if expires within 15 minutes or missing
					if !exists || time.Until(cached.ExpiresAt) < 15*time.Minute {
						if _, err := tw.refreshAccountToken(id); err != nil {
							log.Printf("[TOKEN WARMER WARN] Background refresh failed for '%s': %v", id, err)
						}
					}
				}
			}
		}
	}()
}

func (tw *TokenWarmer) GetStatus() map[string]any {
	tw.mu.RLock()
	defer tw.mu.RUnlock()

	status := make(map[string]any)
	for id, t := range tw.tokens {
		status[id] = map[string]any{
			"email":             t.Email,
			"valid":             time.Now().Before(t.ExpiresAt),
			"expires_in_sec":    int(time.Until(t.ExpiresAt).Seconds()),
			"last_updated":      t.LastUpdated.Format(time.RFC3339),
			"has_access_token":  t.AccessToken != "",
		}
	}
	return status
}
