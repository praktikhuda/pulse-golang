package relay

import (
	"net/http"
)

func (s *RelayServer) handlePublicSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		s.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}

	accounts := s.cm.GetAllAccounts()
	providers := map[string]int{
		"codex":       0,
		"kiro":        0,
		"antigravity": 0,
		"groq":        0,
		"openai":      0,
	}

	activeCount := 0
	for _, acc := range accounts {
		if !acc.IsActive {
			continue
		}
		activeCount++
		switch acc.Provider {
		case "codex":
			providers["codex"]++
		case "kiro":
			providers["kiro"]++
		case "antigravity":
			providers["antigravity"]++
		case "groq":
			providers["groq"]++
		default:
			providers["openai"]++
		}
	}

	s.writeJSON(w, http.StatusOK, map[string]any{
		"status":          "operational",
		"active_accounts": activeCount,
		"providers":       providers,
	})
}
