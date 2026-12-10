package relay

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	DefaultClientID     = os.Getenv("RELAY_CLIENT_ID")
	DefaultClientSecret = os.Getenv("RELAY_CLIENT_SECRET")
)

const (
	GoogleTokenURL      = "https://oauth2.googleapis.com/token"
	CloudCodeBaseURL    = "https://cloudcode-pa.googleapis.com"
	GenerateBaseURL     = "https://daily-cloudcode-pa.googleapis.com"
	DefaultProjectID    = "aicode-consumers"
	AntigravityUserAgent = "antigravity/2.24.0"
	ApiClientHeader     = "google-cloud-sdk vscode_cloudshelleditor/0.1"
	ClientNameHeader    = "antigravity"
	ClientVersionHeader = "2.24.0"
)

type AccountConfig struct {
	Kode             string   `json:"kode,omitempty"`
	Provider         string   `json:"provider"`
	Email            string   `json:"email,omitempty"`
	RefreshToken     string   `json:"refresh_token,omitempty"`
	AccessToken      string   `json:"access_token,omitempty"`
	ApiKey           string   `json:"api_key,omitempty"`
	BaseURL          string   `json:"base_url,omitempty"`
	Models           []string `json:"models,omitempty"`
	ProjectID        string   `json:"project_id,omitempty"`
	Region           string   `json:"region,omitempty"`
	SSOClientID      string   `json:"sso_client_id,omitempty"`
	SSOClientSecret  string   `json:"sso_client_secret,omitempty"`
	ChatGPTAccountID string   `json:"chatgpt_account_id,omitempty"`
	UserID           string   `json:"user_id,omitempty"`
	ProfileARN       string   `json:"profile_arn,omitempty"`
	SpaceID          string   `json:"space_id,omitempty"`
	SessionID        string   `json:"session_id,omitempty"`
	CSRFToken        string   `json:"csrf_token,omitempty"`
	VisitorID        string   `json:"visitor_id,omitempty"`
	IsActive         bool     `json:"is_active"`
}

func (a *AccountConfig) GetKode() string {
	if a.Kode != "" {
		return a.Kode
	}
	switch a.Provider {
	case "antigravity":
		return "ag"
	case "codex":
		return "cx"
	case "kiro":
		return "kr"
	case "groq":
		return "groq"
	case "openai", "openai_compatible", "aisubs":
		return "sub"
	case "rinsdev", "risdev":
		return "ris"
	default:
		return a.Provider
	}
}

type ConfigFile struct {
	DefaultAccount string                   `json:"default_account"`
	Accounts       map[string]AccountConfig `json:"accounts"`
}

type ConfigManager struct {
	mu             sync.RWMutex
	filePath       string
	defaultAccount string
	accounts       map[string]AccountConfig
	modelSynonyms  map[string]string
}

func NewConfigManager(filePath string) (*ConfigManager, error) {
	cm := &ConfigManager{
		filePath:      filePath,
		accounts:      make(map[string]AccountConfig),
		modelSynonyms: defaultModelSynonyms(),
	}

	if err := cm.Load(); err != nil {
		// Fallback to local token if credentials.json does not exist
		if fallbackErr := cm.loadFromLocalJetski(); fallbackErr != nil {
			return nil, fmt.Errorf("failed to load credentials (%v) and fallback failed (%v)", err, fallbackErr)
		}
	}

	return cm, nil
}

func defaultModelSynonyms() map[string]string {
	return map[string]string{
		"hydrogen":                 "gemini-4-hydrogen",
		"gemini-4-hydrogen":        "gemini-4-hydrogen",
		"gemini-3.8-flash":         "gemini-3.8-flash-high",
		"gemini-3.8-flash-high":    "gemini-3.8-flash-high",
		"gemini-3.8-flash-medium":  "gemini-3.8-flash-medium",
		"gemini-3.8-flash-low":     "gemini-3.8-flash-low",
		"gemini-3.5-flash":         "gemini-3.8-flash-medium",
		"gemini-3-flash":           "gemini-3-flash",
		"gemini-2.5-pro":           "gemini-2.5-pro",
		"claude-sonnet-4.6":        "claude-sonnet-4-6",
		"claude-sonnet-4-6":        "claude-sonnet-4-6",
		"claude-opus-4.6":          "claude-opus-4-6-thinking",
		"claude-opus-4-6-thinking": "claude-opus-4-6-thinking",
		"gpt-6-luna[1m]":           "gpt-6-luna",
		"gpt-5.6-luna[1m]":         "gpt-5.6-luna",
		"gpt-5.6-terra[1m]":        "gpt-5.6-terra",
		"deepseek-flash":           "deepseek-v4.1-flash",
		"deepseek-v4-flash":        "deepseek-v4-flash",
		"deepseek-v4.1-flash":      "deepseek-v4.1-flash",
		"deepseek-v4-pro":          "deepseek-v4-pro",
		"deepseek":                 "deepseek-v4.1-flash",
		"kimi-k3":                  "kimi-k3",
	}
}

func loadDotEnv(paths ...string) {
	for _, p := range paths {
		if p == "" {
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				val := strings.TrimSpace(parts[1])
				val = strings.Trim(val, `"'`)
				if key != "" && val != "" {
					// JANGAN menimpa env yang sudah di-set proses induk (Swarm/env_file).
					// Tanpa guard ini, APP_PORT dari .env relay menimpa port container
					// sehingga published port 8088 tidak pernah cocok.
					if _, exists := os.LookupEnv(key); !exists {
						_ = os.Setenv(key, val)
					}
				}
			}
		}
	}
}

func (cm *ConfigManager) Load() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	data, err := os.ReadFile(cm.filePath)
	if err != nil {
		return err
	}

	var cf ConfigFile
	if err := json.Unmarshal(data, &cf); err != nil {
		return err
	}

	cm.defaultAccount = cf.DefaultAccount
	cm.accounts = cf.Accounts

	// Auto-load environment from .env if present
	loadDotEnv(".env", filepath.Join(filepath.Dir(cm.filePath), ".env"))

	// Auto-inject or update AISubs from environment if provided
	aisubToken := os.Getenv("AISUB_TOKEN")
	aisubURL := os.Getenv("AISUB_URL")
	if aisubURL == "" {
		aisubURL = "https://api.aisubs.id/v1"
	}
	if aisubToken != "" {
		if cm.accounts == nil {
			cm.accounts = make(map[string]AccountConfig)
		}
		idx := 0
		for _, rawKey := range strings.Split(aisubToken, ",") {
			key := strings.TrimSpace(rawKey)
			if key == "" {
				continue
			}
			idx++
			accID := fmt.Sprintf("aisubs_%d", idx)
			acc, exists := cm.accounts[accID]
			if !exists {
				acc = AccountConfig{
					Kode:     "sub",
					Provider: "aisubs",
					Email:    accID,
				}
			}
			acc.ApiKey = key
			acc.BaseURL = aisubURL
			acc.IsActive = true
			if len(acc.Models) == 0 {
				acc.Models = []string{
					"deepseek-v4.1-flash",
					"deepseek-v4-flash",
					"deepseek-v4-pro",
					"glm-5.3",
					"glm-5.2",
					"kimi-k3-1",
					"kimi-k2.7",
					"kimi-k2.6",
					"minimax-m3",
				}
			}
			cm.accounts[accID] = acc
		}
	}

	// Auto-inject or update Rinsdev from environment if provided
	risdevToken := os.Getenv("RISDEV_TOKEN")
	if risdevToken == "" {
		risdevToken = os.Getenv("RINSDEV_TOKEN")
	}
	risdevURL := os.Getenv("RISDEV_URL")
	if risdevURL == "" {
		risdevURL = os.Getenv("RINSDEV_URL")
	}
	if risdevURL == "" {
		risdevURL = "https://api.rinsdev.cloud/v1"
	}
	if risdevToken != "" {
		if cm.accounts == nil {
			cm.accounts = make(map[string]AccountConfig)
		}
		idx := 0
		for _, rawKey := range strings.Split(risdevToken, ",") {
			key := strings.TrimSpace(rawKey)
			if key == "" {
				continue
			}
			idx++
			accID := fmt.Sprintf("rinsdev_%d", idx)
			acc, exists := cm.accounts[accID]
			if !exists {
				acc = AccountConfig{
					Kode:     "ris",
					Provider: "rinsdev",
					Email:    accID,
				}
			}
			acc.ApiKey = key
			acc.BaseURL = risdevURL
			acc.IsActive = true
			if len(acc.Models) == 0 {
				acc.Models = []string{"kimi-k3"}
			}
			cm.accounts[accID] = acc
		}
	}

	return nil
}

func (cm *ConfigManager) loadFromLocalJetski() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	jetskiPath := filepath.Join(home, ".gemini", "jetski-standalone-oauth-token")
	data, err := os.ReadFile(jetskiPath)
	if err != nil {
		return err
	}

	var raw struct {
		Token struct {
			RefreshToken string `json:"refresh_token"`
		} `json:"token"`
		Email string `json:"id_token_email"`
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	if raw.Token.RefreshToken == "" {
		return fmt.Errorf("no refresh token in %s", jetskiPath)
	}

	cm.mu.Lock()
	defer cm.mu.Unlock()

	email := raw.Email
	if email == "" {
		email = "local_jetski_user"
	}

	cm.defaultAccount = "default"
	cm.accounts["default"] = AccountConfig{
		Provider:     "antigravity",
		Email:        email,
		RefreshToken: raw.Token.RefreshToken,
		ProjectID:    DefaultProjectID,
		IsActive:     true,
	}

	return nil
}

func (cm *ConfigManager) GetAccount(accountID string) (AccountConfig, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if accountID == "" {
		accountID = cm.defaultAccount
	}

	acc, ok := cm.accounts[accountID]
	return acc, ok
}

func (cm *ConfigManager) SetAccountActive(accountID string, active bool) bool {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	acc, ok := cm.accounts[accountID]
	if !ok {
		return false
	}
	acc.IsActive = active
	cm.accounts[accountID] = acc
	return true
}

func (cm *ConfigManager) saveLocked() {
	if cm.filePath == "" {
		return
	}
	raw := struct {
		DefaultAccount string                   `json:"default_account"`
		Accounts       map[string]AccountConfig `json:"accounts"`
	}{
		DefaultAccount: cm.defaultAccount,
		Accounts:       cm.accounts,
	}
	if data, err := json.MarshalIndent(raw, "", "  "); err == nil {
		_ = os.WriteFile(cm.filePath, data, 0600)
	}
}

func (cm *ConfigManager) AddAccount(accountID string, acc AccountConfig) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	if cm.accounts == nil {
		cm.accounts = make(map[string]AccountConfig)
	}
	cm.accounts[accountID] = acc
	cm.saveLocked()
}

func (cm *ConfigManager) GetAllAccounts() map[string]AccountConfig {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	res := make(map[string]AccountConfig, len(cm.accounts))
	for k, v := range cm.accounts {
		res[k] = v
	}
	return res
}

func (cm *ConfigManager) GetDefaultAccountID() string {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.defaultAccount
}

func (cm *ConfigManager) DeleteAccount(accountID string) bool {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	if _, ok := cm.accounts[accountID]; !ok {
		return false
	}
	delete(cm.accounts, accountID)
	cm.saveLocked()
	return true
}

func (cm *ConfigManager) GetAccountByProvider(provider string) (string, AccountConfig, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if defAcc, ok := cm.accounts[cm.defaultAccount]; ok && defAcc.IsActive && defAcc.Provider == provider {
		return cm.defaultAccount, defAcc, true
	}

	for id, acc := range cm.accounts {
		if acc.IsActive && acc.Provider == provider {
			return id, acc, true
		}
	}
	return "", AccountConfig{}, false
}

// RouteModel maps incoming model request to target accountID, model name, and provider.
func (cm *ConfigManager) RouteModel(rawModel string) (accountID string, targetModel string, provider string) {
	cm.mu.RLock()
	defaultAcc := cm.defaultAccount
	synonyms := cm.modelSynonyms
	accounts := cm.accounts
	cm.mu.RUnlock()

	cleaned := strings.TrimSpace(rawModel)

	// 1. Explicit format: [kode]/[email]/[model]
	// e.g. "ag/samsulgin365@gmail.com/gemini-3.8-flash-high" or "groq/kerincigin@gmail.com/qwen/qwen3.8-27b"
	slashParts := strings.Split(cleaned, "/")
	if len(slashParts) >= 3 {
		candidateKode := strings.ToLower(slashParts[0])
		candidateEmail := slashParts[1]
		candidateModel := strings.Join(slashParts[2:], "/")

		for id, acc := range accounts {
			if !acc.IsActive {
				continue
			}
			accKode := strings.ToLower(acc.GetKode())
			kodeMatch := candidateKode == accKode ||
				candidateKode == strings.ToLower(acc.Provider) ||
				(candidateKode == "agy" && acc.Provider == "antigravity")

			emailMatch := strings.EqualFold(acc.Email, candidateEmail) || strings.EqualFold(id, candidateEmail)

			if kodeMatch && emailMatch {
				target := candidateModel
				if strings.HasSuffix(target, "[1m]") {
					target = strings.TrimSuffix(target, "[1m]")
				}
				if mapped, exists := synonyms[target]; exists {
					target = mapped
				}
				return id, target, acc.Provider
			}
		}
	}

	// Check provider prefix: groq:, groq/, codex:, codex/, kiro:, kiro/, agy:, agy/, cx:, cx/, kr:, kr/, sub:, sub/, openai:, openai/, aisubs:, aisubs/, ris:, ris/, rinsdev:, rinsdev/, risdev:, risdev/
	for _, p := range []string{"groq", "codex", "kiro", "antigravity", "agy", "cx", "kr", "sub", "openai", "aisubs", "ris", "rinsdev", "risdev"} {
		prefixColon := p + ":"
		prefixSlash := p + "/"
		if strings.HasPrefix(strings.ToLower(cleaned), prefixColon) || strings.HasPrefix(strings.ToLower(cleaned), prefixSlash) {
			normProvider := p
			if normProvider == "agy" {
				normProvider = "antigravity"
			} else if normProvider == "cx" {
				normProvider = "codex"
			} else if normProvider == "kr" {
				normProvider = "kiro"
			} else if normProvider == "sub" {
				normProvider = "aisubs"
			} else if normProvider == "ris" || normProvider == "risdev" {
				normProvider = "rinsdev"
			}
			rem := cleaned[len(p)+1:]
			target := rem
			if strings.HasSuffix(target, "[1m]") {
				target = strings.TrimSuffix(target, "[1m]")
			}
			accID := ""
			parts := strings.SplitN(rem, "/", 2)
			if len(parts) == 2 {
				if acc, ok := accounts[parts[0]]; ok && acc.IsActive {
					accID = parts[0]
					target = parts[1]
					if strings.HasSuffix(target, "[1m]") {
						target = strings.TrimSuffix(target, "[1m]")
					}
				}
			}
			if accID == "" {
				// 1. Exact provider match
				for id, acc := range accounts {
					if acc.IsActive && acc.Provider == normProvider {
						accID = id
						break
					}
				}
				// 2. Compatible fallback for openai/aisubs
				if accID == "" {
					for id, acc := range accounts {
						if acc.IsActive && (normProvider == "aisubs" || normProvider == "openai") && (acc.Provider == "aisubs" || acc.Provider == "openai" || acc.Provider == "openai_compatible") {
							accID = id
							break
						}
					}
				}
			}
			if accID == "" {
				accID = defaultAcc
			}
			if mapped, exists := synonyms[target]; exists {
				target = mapped
			}
			acc, _ := accounts[accID]
			prov := acc.Provider
			if prov == "" {
				prov = normProvider
			}
			return accID, target, prov
		}
	}

	// Check ag/ prefix (special shorthand for antigravity)
	if strings.HasPrefix(cleaned, "ag/") {
		rem := strings.TrimPrefix(cleaned, "ag/")
		targetModel = rem
		if mapped, exists := synonyms[rem]; exists {
			targetModel = mapped
		}
		if defaultAcc != "" {
			if acc, ok := accounts[defaultAcc]; ok && acc.IsActive && acc.Provider == "antigravity" {
				return defaultAcc, targetModel, "antigravity"
			}
		}
		for id, acc := range accounts {
			if acc.IsActive && acc.Provider == "antigravity" {
				return id, targetModel, "antigravity"
			}
		}
		return defaultAcc, targetModel, "antigravity"
	}

	// Check direct account name or email prefix: e.g. "samsul/gemini-3.8-flash" or "samsulgin365@gmail.com/gemini-3.8-flash"
	for id, acc := range accounts {
		if acc.IsActive {
			prefixes := []string{id + "/", id + ":"}
			if acc.Email != "" {
				prefixes = append(prefixes, acc.Email+"/", acc.Email+":")
			}
			for _, pfx := range prefixes {
				if strings.HasPrefix(cleaned, pfx) {
					rem := cleaned[len(pfx):]
					target := rem
					if strings.HasSuffix(target, "[1m]") {
						target = strings.TrimSuffix(target, "[1m]")
					}
					if mapped, exists := synonyms[target]; exists {
						target = mapped
					}
					return id, target, acc.Provider
				}
			}
		}
	}

	// Heuristics based on model name prefix
	lowerCleaned := strings.ToLower(cleaned)
	if strings.HasPrefix(lowerCleaned, "qwen/") || strings.HasPrefix(lowerCleaned, "llama") || strings.HasPrefix(lowerCleaned, "mixtral") || strings.HasPrefix(lowerCleaned, "gemma") || strings.HasPrefix(lowerCleaned, "allam") {
		for id, acc := range accounts {
			if acc.IsActive && acc.Provider == "groq" {
				return id, cleaned, "groq"
			}
		}
	} else if strings.HasPrefix(lowerCleaned, "gemini-") || lowerCleaned == "hydrogen" || strings.HasPrefix(lowerCleaned, "hydrogen") {
		target := cleaned
		if mapped, exists := synonyms[cleaned]; exists {
			target = mapped
		}
		if defaultAcc != "" {
			if acc, ok := accounts[defaultAcc]; ok && acc.IsActive && acc.Provider == "antigravity" {
				return defaultAcc, target, "antigravity"
			}
		}
		for id, acc := range accounts {
			if acc.IsActive && acc.Provider == "antigravity" {
				return id, target, "antigravity"
			}
		}
	} else if strings.HasPrefix(lowerCleaned, "gpt-") || strings.HasPrefix(lowerCleaned, "codex-") {
		target := cleaned
		if strings.HasSuffix(target, "[1m]") {
			target = strings.TrimSuffix(target, "[1m]")
		}
		if mapped, exists := synonyms[target]; exists {
			target = mapped
		}
		for id, acc := range accounts {
			if acc.IsActive && acc.Provider == "codex" {
				return id, target, "codex"
			}
		}
	} else if strings.HasPrefix(lowerCleaned, "deepseek-") || lowerCleaned == "deepseek" || strings.HasPrefix(lowerCleaned, "glm-") || strings.HasPrefix(lowerCleaned, "minimax-") {
		target := cleaned
		if mapped, exists := synonyms[target]; exists {
			target = mapped
		}
		// Prefer AISubs / OpenAI compatible provider for DeepSeek Flash & partners
		for id, acc := range accounts {
			if acc.IsActive && (acc.Provider == "aisubs" || acc.Provider == "openai" || acc.Provider == "openai_compatible") {
				return id, target, acc.Provider
			}
		}
		for id, acc := range accounts {
			if acc.IsActive && acc.Provider == "kiro" {
				return id, cleaned, "kiro"
			}
		}
	} else if strings.HasPrefix(lowerCleaned, "kimi-") {
		target := cleaned
		if mapped, exists := synonyms[target]; exists {
			target = mapped
		}
		// Prefer rinsdev for kimi-k3
		for id, acc := range accounts {
			if acc.IsActive && (acc.Provider == "rinsdev" || acc.Provider == "risdev") {
				return id, target, acc.Provider
			}
		}
		for id, acc := range accounts {
			if acc.IsActive && (acc.Provider == "aisubs" || acc.Provider == "openai") {
				return id, target, acc.Provider
			}
		}
		for id, acc := range accounts {
			if acc.IsActive && acc.Provider == "kiro" {
				return id, cleaned, "kiro"
			}
		}
	} else if strings.HasPrefix(lowerCleaned, "claude-haiku-") || strings.HasPrefix(lowerCleaned, "claude-opus-5") || strings.HasPrefix(lowerCleaned, "claude-sonnet-5") || strings.HasPrefix(lowerCleaned, "grok-") {
		for id, acc := range accounts {
			if acc.IsActive && acc.Provider == "kiro" {
				return id, cleaned, "kiro"
			}
		}
	}

	// Default fallback to configured default account
	targetModel = cleaned
	if mapped, exists := synonyms[cleaned]; exists {
		targetModel = mapped
	}
	acc, ok := accounts[defaultAcc]
	if ok && acc.Provider != "" {
		return defaultAcc, targetModel, acc.Provider
	}
	return defaultAcc, targetModel, "antigravity"
}

// RouteModelScoped maps model request within an optional endpoint scope (e.g. "ag", "cx", "groq", "kr")
func (cm *ConfigManager) RouteModelScoped(scope string, rawModel string) (accountID string, targetModel string, provider string) {
	scope = strings.TrimSpace(scope)
	if scope != "" {
		// If rawModel already has explicit prefix/slash like "ag/samsul...", let RouteModel handle it
		if strings.Contains(rawModel, "/") || strings.Contains(rawModel, ":") {
			accID, target, prov := cm.RouteModel(rawModel)
			if accID != "" {
				return accID, target, prov
			}
		}

		// Try routing rawModel scoped as "{scope}/{rawModel}"
		accID, target, prov := cm.RouteModel(scope + "/" + rawModel)
		if accID != "" {
			return accID, target, prov
		}

		// Check if scope matches a specific accountID or email
		cm.mu.RLock()
		accounts := cm.accounts
		cm.mu.RUnlock()
		for id, acc := range accounts {
			if acc.IsActive && (strings.EqualFold(id, scope) || strings.EqualFold(acc.Email, scope)) {
				return id, rawModel, acc.Provider
			}
		}
	}
	return cm.RouteModel(rawModel)
}

// ParseModelRoute maintains backwards compatibility for callers expecting (accountID, targetModel)
func (cm *ConfigManager) ParseModelRoute(rawModel string) (accountID string, targetModel string) {
	accID, model, _ := cm.RouteModel(rawModel)
	return accID, model
}
