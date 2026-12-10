package fakeapi

import "net/http"

const (
	unlimitedCredits = 1000
	secondsPerCredit = 5
)

func (s *Server) getAccount(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	remaining := s.CreditsLeft
	if remaining < 0 {
		remaining = unlimitedCredits
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"object":  "account",
		"user":    map[string]any{"email": "demo@transcript1.com"},
		"plan":    map[string]any{"name": "Monthly"},
		"credits": map[string]any{"remaining": remaining, "cycle": remaining, "topup": 0},
		"limits":  map[string]any{"max_active_jobs": s.ActiveLimit},
	})
}
