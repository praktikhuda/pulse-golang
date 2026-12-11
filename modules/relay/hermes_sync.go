package relay

import (
	"fmt"
	"log"
	"os"
	"strings"
)

type hermesProviderMeta struct {
	Key         string
	DisplayName string
	Scope       string
}

var hermesProviderOrder = []hermesProviderMeta{
	{Key: "relay_cx", DisplayName: "AI Relay CX", Scope: "cx"},
	{Key: "relay_groq", DisplayName: "AI Relay Groq", Scope: "groq"},
	{Key: "relay_sub", DisplayName: "AI Relay AISubs", Scope: "sub"},
	{Key: "relay_ris", DisplayName: "AI Relay Rinsdev", Scope: "ris"},
	{Key: "relay_kr", DisplayName: "AI Relay Kiro", Scope: "kr"},
	{Key: "relay_ag", DisplayName: "AI Relay AG", Scope: "ag"},
}

// syncHermesConfig updates the providers: block in Hermes config.yaml so only
// scopes with at least one active account are listed. No-op if HERMES_CONFIG_PATH is unset.
func (s *RelayServer) syncHermesConfig() {
	cfgPath := strings.TrimSpace(os.Getenv("HERMES_CONFIG_PATH"))
	if cfgPath == "" || s.cm == nil {
		return
	}

	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		log.Printf("[HERMES-SYNC] gagal baca %s: %v", cfgPath, err)
		return
	}

	activeScopes := make(map[string]bool)
	for _, acc := range s.cm.GetAllAccounts() {
		if acc.IsActive && acc.Kode != "" {
			activeScopes[acc.Kode] = true
		}
	}

	baseHost := strings.TrimRight(strings.TrimSpace(os.Getenv("HERMES_RELAY_BASE_URL")), "/")
	if baseHost == "" {
		baseHost = "http://192.168.100.200:8088"
	}
	apiKey := strings.TrimSpace(os.Getenv("HERMES_RELAY_API_KEY"))
	if apiKey == "" {
		apiKey = "sk-9712230f3078567a-77jjbh-4d032bba"
	}

	var pb strings.Builder
	pb.WriteString("providers:\n")
	for _, meta := range hermesProviderOrder {
		if !activeScopes[meta.Scope] {
			continue
		}
		pb.WriteString(fmt.Sprintf("  %s:\n", meta.Key))
		pb.WriteString(fmt.Sprintf("    display_name: %s\n", meta.DisplayName))
		pb.WriteString(fmt.Sprintf("    base_url: %s/%s/v1\n", baseHost, meta.Scope))
		pb.WriteString(fmt.Sprintf("    api_key: %s\n", apiKey))
		pb.WriteString("    api_mode: chat_completions\n")
	}

	lines := strings.Split(string(raw), "\n")
	var out []string
	inProviders := false
	replaced := false

	for _, line := range lines {
		if !inProviders {
			if strings.TrimSpace(line) == "providers:" {
				inProviders = true
				replaced = true
				out = append(out, strings.TrimRight(pb.String(), "\n"))
				continue
			}
			out = append(out, line)
		} else {
			trimmed := strings.TrimSpace(line)
			// Top-level key (non-empty, non-comment, no leading space) ends providers:
			if trimmed != "" && !strings.HasPrefix(trimmed, "#") && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
				inProviders = false
				out = append(out, line)
			}
		}
	}

	if !replaced {
		out = append(out, strings.TrimRight(pb.String(), "\n"))
	}

	if err := os.WriteFile(cfgPath, []byte(strings.Join(out, "\n")), 0644); err != nil {
		log.Printf("[HERMES-SYNC] gagal tulis %s: %v", cfgPath, err)
		return
	}
	log.Printf("[HERMES-SYNC] %s diperbarui (active scopes: %d)", cfgPath, len(activeScopes))
}
