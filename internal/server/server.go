package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/lsdpls/TwitchPrediction/internal/auth"
	"github.com/lsdpls/TwitchPrediction/internal/twitch"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const userTemplatesFile = "templates.json"

type PredictionTemplate struct {
	Name            string   `json:"name"`
	Title           string   `json:"title"`
	Outcomes        []string `json:"outcomes"`
	DurationSeconds int      `json:"duration_seconds"`
}

type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Port         int
}

type Server struct {
	cfg           Config
	twitch        *twitch.Client
	userTemplates []PredictionTemplate
	tmplMu        sync.RWMutex
	wailsCtx      context.Context
	oauthMu       sync.Mutex
	oauthSrv      *http.Server
	quitting      bool
	quittingMu    sync.Mutex
}

func New(cfg Config) (*Server, error) {
	tc, err := twitch.NewClient(cfg.ClientID, cfg.ClientSecret, cfg.RedirectURI)
	if err != nil {
		return nil, err
	}
	s := &Server{cfg: cfg, twitch: tc}

	tokens, err := auth.LoadTokens()
	if err != nil {
		return nil, err
	}
	if tokens != nil {
		s.twitch.SetTokens(tokens)
		if err := s.twitch.FetchBroadcasterInfo(); err != nil {
			log.Printf("warn: could not fetch broadcaster info on startup: %v", err)
		}
	}

	s.userTemplates, _ = loadUserTemplates()
	return s, nil
}

func (s *Server) OnStartup(ctx context.Context) {
	s.wailsCtx = ctx
}

func (s *Server) OnShutdown(ctx context.Context) {}

// OnBeforeClose is called by Wails when the user tries to close the window.
// Returns false (allow close) if shutdown was already confirmed; otherwise
// emits an event so JS can show a confirmation dialog and returns true (prevent close).
func (s *Server) OnBeforeClose(ctx context.Context) bool {
	s.quittingMu.Lock()
	q := s.quitting
	s.quittingMu.Unlock()
	if q {
		return false
	}
	wailsRuntime.EventsEmit(ctx, "window:close-requested")
	return true
}

func loadUserTemplates() ([]PredictionTemplate, error) {
	data, err := os.ReadFile(userTemplatesFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var ts []PredictionTemplate
	return ts, json.Unmarshal(data, &ts)
}

func persistUserTemplates(ts []PredictionTemplate) error {
	data, err := json.MarshalIndent(ts, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(userTemplatesFile, data, 0644)
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/status", s.handleAPIStatus)
	mux.HandleFunc("/auth/start", s.handleAuthStart)
	mux.HandleFunc("/auth/logout", s.handleLogout)
	mux.HandleFunc("/shutdown", s.handleShutdown)
	mux.HandleFunc("/stream/status", s.handleStreamStatus)
	mux.HandleFunc("/templates", s.handleGetTemplates)
	mux.HandleFunc("/templates/save", s.handleSaveTemplate)
	mux.HandleFunc("/templates/delete", s.handleDeleteTemplate)
	mux.HandleFunc("/predictions/active", s.handleGetActive)
	mux.HandleFunc("/predictions/launch", s.handleLaunch)
	mux.HandleFunc("/predictions/start", s.handleStart)
	mux.HandleFunc("/predictions/lock", s.handleLock)
	mux.HandleFunc("/predictions/resolve", s.handleResolve)
	mux.HandleFunc("/predictions/cancel", s.handleCancel)
	return mux
}

// --- Auth ---

func (s *Server) handleAPIStatus(w http.ResponseWriter, r *http.Request) {
	login := s.twitch.BroadcasterLogin()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"authenticated": login != "",
		"login":         login,
	})
}

func (s *Server) handleAuthStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	state := auth.RandomState()
	url := s.twitch.AuthorizationURL(state)

	if err := s.startOAuthListener(state); err != nil {
		log.Printf("oauth listener start: %v", err)
		jsonError(w, "err:auth_start", http.StatusInternalServerError)
		return
	}

	wailsRuntime.BrowserOpenURL(s.wailsCtx, url)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"url": url})
}

func (s *Server) startOAuthListener(state string) error {
	s.oauthMu.Lock()
	defer s.oauthMu.Unlock()

	// Close previous listener if any
	if s.oauthSrv != nil {
		s.oauthSrv.Close()
		s.oauthSrv = nil
	}

	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", s.cfg.Port))
	if err != nil {
		return err
	}

	mux := http.NewServeMux()
	srv := &http.Server{Handler: mux}
	s.oauthSrv = srv

	mux.HandleFunc("/auth/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			http.Error(w, "invalid state", http.StatusBadRequest)
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "missing code", http.StatusBadRequest)
			return
		}
		tokens, err := s.twitch.ExchangeCode(code)
		if err != nil {
			http.Error(w, "auth failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if err := auth.SaveTokens(tokens); err != nil {
			http.Error(w, "save tokens: "+err.Error(), http.StatusInternalServerError)
			return
		}
		s.twitch.SetTokens(tokens)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!DOCTYPE html><html><body style="background:#0e0e10;color:#efeff1;font-family:system-ui;display:flex;align-items:center;justify-content:center;height:100vh"><div style="text-align:center"><h2 style="color:#bf94ff">&#10003; TwitchPredict</h2></div></body><script>window.close()</script></html>`)

		go func() {
			time.Sleep(300 * time.Millisecond)
			if s.wailsCtx != nil {
				wailsRuntime.WindowShow(s.wailsCtx)
				wailsRuntime.WindowSetAlwaysOnTop(s.wailsCtx, true)
				wailsRuntime.WindowSetAlwaysOnTop(s.wailsCtx, false)
			}
			s.oauthMu.Lock()
			srv.Close()
			s.oauthSrv = nil
			s.oauthMu.Unlock()
		}()
	})

	go func() {
		if err := srv.Serve(ln); err != http.ErrServerClosed {
			log.Printf("oauth listener: %v", err)
		}
	}()

	return nil
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := auth.DeleteTokens(); err != nil {
		log.Printf("warn: delete tokens: %v", err)
	}
	s.twitch.Reset()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func (s *Server) handleShutdown(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
	go func() {
		s.quittingMu.Lock()
		s.quitting = true
		s.quittingMu.Unlock()
		if s.wailsCtx != nil {
			wailsRuntime.Quit(s.wailsCtx)
		} else {
			os.Exit(0)
		}
	}()
}

// --- Stream ---

func (s *Server) handleStreamStatus(w http.ResponseWriter, r *http.Request) {
	if !s.requireAuth(w) {
		return
	}
	st, err := s.twitch.GetStreamStatus()
	if err != nil {
		s.handleTwitchErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(st)
}

// --- Templates ---

type tmplResp struct {
	Index    int      `json:"index"`
	Name     string   `json:"name"`
	Title    string   `json:"title"`
	Outcomes []string `json:"outcomes"`
	Duration int      `json:"duration_seconds"`
}

func (s *Server) handleGetTemplates(w http.ResponseWriter, r *http.Request) {
	s.tmplMu.RLock()
	defer s.tmplMu.RUnlock()

	items := make([]tmplResp, len(s.userTemplates))
	for i, t := range s.userTemplates {
		items[i] = tmplResp{Index: i, Name: t.Name, Title: t.Title, Outcomes: t.Outcomes, Duration: t.DurationSeconds}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func (s *Server) handleSaveTemplate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Name     string   `json:"name"`
		Title    string   `json:"title"`
		Outcomes []string `json:"outcomes"`
		Duration int      `json:"duration_seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid body: "+err.Error(), http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		jsonError(w, "err:template_name", http.StatusBadRequest)
		return
	}
	if req.Duration <= 0 {
		req.Duration = 120
	}
	if err := validatePrediction(req.Title, req.Outcomes, req.Duration); err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}
	t := PredictionTemplate{Name: req.Name, Title: req.Title, Outcomes: req.Outcomes, DurationSeconds: req.Duration}

	s.tmplMu.Lock()
	s.userTemplates = append(s.userTemplates, t)
	err := persistUserTemplates(s.userTemplates)
	s.tmplMu.Unlock()

	if err != nil {
		log.Printf("save templates: %v", err)
		jsonError(w, "err:save_failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func (s *Server) handleDeleteTemplate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		UserIndex int `json:"user_index"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid body", http.StatusBadRequest)
		return
	}
	s.tmplMu.Lock()
	if req.UserIndex < 0 || req.UserIndex >= len(s.userTemplates) {
		s.tmplMu.Unlock()
		jsonError(w, "err:index_range", http.StatusBadRequest)
		return
	}
	s.userTemplates = append(s.userTemplates[:req.UserIndex], s.userTemplates[req.UserIndex+1:]...)
	err := persistUserTemplates(s.userTemplates)
	s.tmplMu.Unlock()

	if err != nil {
		log.Printf("save templates: %v", err)
		jsonError(w, "err:save_failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

// --- Predictions ---

func (s *Server) handleGetActive(w http.ResponseWriter, r *http.Request) {
	if !s.requireAuth(w) {
		return
	}
	p, err := s.twitch.GetActivePrediction()
	if err != nil {
		s.handleTwitchErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (s *Server) handleLaunch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireAuth(w) {
		return
	}
	var req struct {
		Title    string   `json:"title"`
		Outcomes []string `json:"outcomes"`
		Duration int      `json:"duration_seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid body: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err := validatePrediction(req.Title, req.Outcomes, req.Duration); err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}
	p, err := s.twitch.CreatePrediction(req.Title, req.Outcomes, req.Duration)
	if err != nil {
		s.handleTwitchErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (s *Server) handleStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireAuth(w) {
		return
	}
	var req struct {
		Index int `json:"index"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid body: "+err.Error(), http.StatusBadRequest)
		return
	}
	s.tmplMu.RLock()
	if req.Index < 0 || req.Index >= len(s.userTemplates) {
		s.tmplMu.RUnlock()
		jsonError(w, "err:index_range", http.StatusBadRequest)
		return
	}
	t := s.userTemplates[req.Index]
	s.tmplMu.RUnlock()
	p, err := s.twitch.CreatePrediction(t.Title, t.Outcomes, t.DurationSeconds)
	if err != nil {
		s.handleTwitchErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (s *Server) handleLock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireAuth(w) {
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" {
		jsonError(w, "missing id", http.StatusBadRequest)
		return
	}
	p, err := s.twitch.LockPrediction(req.ID)
	if err != nil {
		s.handleTwitchErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (s *Server) handleResolve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireAuth(w) {
		return
	}
	var req struct {
		ID        string `json:"id"`
		OutcomeID string `json:"outcome_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" || req.OutcomeID == "" {
		jsonError(w, "missing id or outcome_id", http.StatusBadRequest)
		return
	}
	p, err := s.twitch.ResolvePrediction(req.ID, req.OutcomeID)
	if err != nil {
		s.handleTwitchErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (s *Server) handleCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireAuth(w) {
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" {
		jsonError(w, "missing id", http.StatusBadRequest)
		return
	}
	p, err := s.twitch.CancelPrediction(req.ID)
	if err != nil {
		s.handleTwitchErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

// --- Helpers ---

func (s *Server) requireAuth(w http.ResponseWriter) bool {
	if s.twitch.BroadcasterLogin() == "" {
		jsonError(w, "err:not_authenticated", http.StatusUnauthorized)
		return false
	}
	return true
}

func (s *Server) handleTwitchErr(w http.ResponseWriter, err error) {
	var apiErr *twitch.APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == 401 {
		s.twitch.Reset()
		_ = auth.DeleteTokens()
		jsonError(w, "err:not_authenticated", http.StatusUnauthorized)
		return
	}
	jsonError(w, err.Error(), http.StatusInternalServerError)
}

func validatePrediction(title string, outcomes []string, durationSecs int) error {
	if len(title) == 0 {
		return fmt.Errorf("err:question_empty")
	}
	if len([]rune(title)) > 45 {
		return fmt.Errorf("err:question_long")
	}
	if len(outcomes) < 2 {
		return fmt.Errorf("err:min_outcomes")
	}
	if len(outcomes) > 10 {
		return fmt.Errorf("err:max_outcomes")
	}
	for _, o := range outcomes {
		if o == "" {
			return fmt.Errorf("err:outcome_empty")
		}
		if len([]rune(o)) > 25 {
			return fmt.Errorf("err:outcome_long")
		}
	}
	if durationSecs < 30 || durationSecs > 1800 {
		return fmt.Errorf("err:duration_range")
	}
	return nil
}

func jsonError(w http.ResponseWriter, msg string, code int) {
	log.Printf("ERR %d: %s", code, msg)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	data, _ := json.Marshal(msg)
	fmt.Fprintf(w, `{"error":%s}`, data)
}
