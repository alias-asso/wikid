package main

import (
	"crypto/rand"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"golang.org/x/oauth2"
)

type sessions struct {
	mu            sync.RWMutex
	validSessions map[string]struct{}
	// set by [oauth2.GenerateVerifier]
	verifier string
}

func (s *sessions) HandleAuth(cfg oauth2.Config, w http.ResponseWriter, r *http.Request) {
	url := cfg.AuthCodeURL(
		"state",
		oauth2.AccessTypeOnline,
		oauth2.S256ChallengeOption(s.verifier),
	)
	http.Redirect(w, r, url, http.StatusSeeOther)
}

func (s *sessions) HandleAuthCallback(cfg oauth2.Config, w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	_, err := cfg.Exchange(
		r.Context(),
		code,
		oauth2.VerifierOption(s.verifier),
	)
	if err != nil {
		slog.Info("invalid auth", "error", err)
		http.Error(w, "Invalid auth. Retry later.", http.StatusUnauthorized)
		return
	}
	var ses [16]byte
	rand.Read(ses[:])
	http.SetCookie(w, &http.Cookie{
		Name:     "X-Session",
		Value:    string(ses[:]),
		Secure:   true,
		HttpOnly: true,
		Expires:  time.Now().Add(24 * time.Hour),
		SameSite: http.SameSiteStrictMode,
	})
	s.Register(string(ses[:]))
	slog.Info("auth succeed")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *sessions) IsValid(session string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.validSessions[session]
	return ok
}

func (s *sessions) Register(session string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.validSessions[session] = struct{}{}
	go func(s *sessions) {
		time.Sleep(24 * time.Hour)
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.validSessions, session)
	}(s)
}
