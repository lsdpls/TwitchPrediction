package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lsdpls/TwitchPrediction/internal/auth"
	"github.com/lsdpls/TwitchPrediction/internal/eventsub"
	"github.com/lsdpls/TwitchPrediction/internal/twitch"
	helix "github.com/nicklaw5/helix/v2"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const userTemplatesFile = "templates.json"

// oauthSuccessHTML is the page shown after successful OAuth authorization.
const oauthSuccessHTML = `<!DOCTYPE html><html>` +
	`<body style="background:#0e0e10;color:#efeff1;font-family:system-ui;` +
	`display:flex;align-items:center;justify-content:center;height:100vh">` +
	`<div style="text-align:center"><h2 style="color:#bf94ff">` +
	`&#10003; TwitchPredict</h2></div></body>` +
	`<script>window.close()</script></html>`

var errNotAuthenticated = errors.New("err:not_authenticated")

// PredictionTemplate is a reusable prediction preset stored on disk.
type PredictionTemplate struct {
	Name            string   `json:"name"`
	Title           string   `json:"title"`
	Outcomes        []string `json:"outcomes"`
	DurationSeconds int      `json:"duration_seconds"`
}

// DefaultOAuthPorts are tried in order when starting the OAuth callback listener.
// Each port must be registered as a redirect URI in the Twitch developer console:
//
//	http://localhost:17384/auth/callback
//	http://localhost:27384/auth/callback
//	http://localhost:37384/auth/callback
var DefaultOAuthPorts = []int{17384, 27384, 37384}

// Config holds parameters needed to initialize the server.
type Config struct {
	ClientID     string
	ClientSecret string //nolint:gosec // config struct, not a hardcoded secret
	OAuthPorts   []int
}

// Server ties the Twitch API client, templates, and Wails bindings together.
type Server struct {
	cfg           Config
	twitch        *twitch.Client
	userTemplates []PredictionTemplate
	tmplMu        sync.RWMutex
	wailsCtx      context.Context
	oauthMu       sync.Mutex
	oauthSrv      *http.Server
	eventSub   *eventsub.Client
	eventSubMu sync.Mutex
}

// New creates a Server, restores saved tokens and templates from disk.
// When credentials are empty (binding generation mode), returns a valid but inert server.
func New(cfg Config) (*Server, error) {
	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		slog.Warn("credentials not set — auth will be unavailable")
		return &Server{cfg: cfg}, nil
	}

	tc, err := twitch.NewClient(cfg.ClientID, cfg.ClientSecret)
	if err != nil {
		return nil, fmt.Errorf("create twitch client: %w", err)
	}
	s := &Server{cfg: cfg, twitch: tc}

	tokens, err := auth.LoadTokens()
	if err != nil && !errors.Is(err, auth.ErrNoTokens) {
		return nil, fmt.Errorf("load tokens: %w", err)
	}
	if err == nil {
		s.twitch.SetTokens(tokens)
		if fetchErr := s.twitch.FetchBroadcasterInfo(); fetchErr != nil {
			slog.Warn("could not fetch broadcaster info on startup", "error", fetchErr)
		}
	}

	ts, loadErr := loadUserTemplates()
	if loadErr != nil {
		slog.Warn("could not load user templates", "error", loadErr)
	}
	s.userTemplates = ts
	return s, nil
}

// OnStartup stores the Wails context and starts EventSub if already authenticated.
func (s *Server) OnStartup(ctx context.Context) {
	s.wailsCtx = ctx
	if s.twitch != nil && s.twitch.BroadcasterLogin() != "" {
		s.startEventSub() //nolint:contextcheck // long-lived EventSub, not tied to startup context
	}
}

// OnShutdown stops EventSub, the stream ticker, and any pending OAuth listener.
func (s *Server) OnShutdown(_ context.Context) {
	s.stopEventSub()
	s.oauthMu.Lock()
	if s.oauthSrv != nil {
		if err := s.oauthSrv.Close(); err != nil {
			slog.Warn("close oauth server on shutdown", "error", err)
		}
		s.oauthSrv = nil
	}
	s.oauthMu.Unlock()
}

// OnBeforeClose allows the window to close immediately (cleanup happens in OnShutdown).
func (s *Server) OnBeforeClose(_ context.Context) bool {
	return false
}

// Handler returns a minimal HTTP handler (all API routes are now Wails bindings).
func (s *Server) Handler() http.Handler {
	return http.NotFoundHandler()
}

// --- Wails Binding Methods ---

// GetStatus returns the current authentication state for the frontend.
func (s *Server) GetStatus() map[string]any {
	var login string
	if s.twitch != nil {
		login = s.twitch.BroadcasterLogin()
	}
	return map[string]any{
		"authenticated": login != "",
		"login":         login,
	}
}

// StartAuth generates an OAuth URL, starts a callback listener, and opens the browser.
func (s *Server) StartAuth() (string, error) {
	if s.twitch == nil {
		return "", errors.New("err:auth_start")
	}
	state := auth.RandomState()

	port, err := s.startOAuthListener(state)
	if err != nil {
		slog.Error("oauth listener start", "error", err)
		return "", errors.New("err:auth_start")
	}

	redirectURI := fmt.Sprintf("http://localhost:%d/auth/callback", port)
	s.twitch.SetRedirectURI(redirectURI)
	authURL := s.twitch.AuthorizationURL(state)

	wailsRuntime.BrowserOpenURL(s.wailsCtx, authURL)

	return authURL, nil
}

// Logout clears tokens from disk, resets the Twitch client, and stops EventSub.
func (s *Server) Logout() error {
	s.stopEventSub()
	if err := auth.DeleteTokens(); err != nil {
		slog.Warn("delete tokens", "error", err)
	}
	if s.twitch != nil {
		s.twitch.Reset()
	}
	return nil
}

// GetStreamStatus returns whether the broadcaster is currently live.
func (s *Server) GetStreamStatus() (*twitch.StreamStatus, error) {
	if err := s.requireAuth(); err != nil {
		return nil, err
	}
	st, err := s.twitch.GetStreamStatus()
	if err != nil {
		return nil, s.handleTwitchErr(err)
	}
	return st, nil
}

// TemplateResp is the JSON shape returned by GetTemplates (includes the array index).
type TemplateResp struct {
	Index    int      `json:"index"`
	Name     string   `json:"name"`
	Title    string   `json:"title"`
	Outcomes []string `json:"outcomes"`
	Duration int      `json:"duration_seconds"`
}

// GetTemplates returns all saved prediction templates.
func (s *Server) GetTemplates() []TemplateResp {
	s.tmplMu.RLock()
	defer s.tmplMu.RUnlock()

	items := make([]TemplateResp, len(s.userTemplates))
	for i, t := range s.userTemplates {
		items[i] = TemplateResp{
			Index: i, Name: t.Name, Title: t.Title,
			Outcomes: t.Outcomes, Duration: t.DurationSeconds,
		}
	}
	return items
}

// SaveTemplate validates and appends a new template, then persists to disk.
func (s *Server) SaveTemplate(name, title string, outcomes []string, dur int) error {
	if name == "" {
		return errors.New("err:template_name")
	}
	if dur <= 0 {
		dur = 120
	}
	if err := validatePrediction(title, outcomes, dur); err != nil {
		return err
	}
	t := PredictionTemplate{
		Name: name, Title: title,
		Outcomes: outcomes, DurationSeconds: dur,
	}

	s.tmplMu.Lock()
	s.userTemplates = append(s.userTemplates, t)
	err := persistUserTemplates(s.userTemplates)
	s.tmplMu.Unlock()

	if err != nil {
		slog.Error("save templates", "error", err)
		return errors.New("err:save_failed")
	}
	return nil
}

// DeleteTemplate removes a template by index and persists the updated list.
func (s *Server) DeleteTemplate(index int) error {
	s.tmplMu.Lock()
	if index < 0 || index >= len(s.userTemplates) {
		s.tmplMu.Unlock()
		return errors.New("err:index_range")
	}
	s.userTemplates = append(s.userTemplates[:index], s.userTemplates[index+1:]...)
	err := persistUserTemplates(s.userTemplates)
	s.tmplMu.Unlock()

	if err != nil {
		slog.Error("save templates", "error", err)
		return errors.New("err:save_failed")
	}
	return nil
}

// GetActivePrediction returns the current ACTIVE/LOCKED prediction, or nil if none.
func (s *Server) GetActivePrediction() (*helix.Prediction, error) {
	if err := s.requireAuth(); err != nil {
		return nil, err
	}
	p, err := s.twitch.GetActivePrediction()
	if err != nil {
		return nil, s.handleTwitchErr(err)
	}
	return p, nil
}

// LaunchPrediction creates a prediction from custom parameters.
func (s *Server) LaunchPrediction(title string, outcomes []string, dur int) (*helix.Prediction, error) {
	if err := s.requireAuth(); err != nil {
		return nil, err
	}
	if err := validatePrediction(title, outcomes, dur); err != nil {
		return nil, err
	}
	p, err := s.twitch.CreatePrediction(title, outcomes, dur)
	if err != nil {
		return nil, s.handleTwitchErr(err)
	}
	return p, nil
}

// StartTemplate creates a prediction from a saved template by index.
func (s *Server) StartTemplate(index int) (*helix.Prediction, error) {
	if err := s.requireAuth(); err != nil {
		return nil, err
	}
	s.tmplMu.RLock()
	if index < 0 || index >= len(s.userTemplates) {
		s.tmplMu.RUnlock()
		return nil, errors.New("err:index_range")
	}
	t := s.userTemplates[index]
	s.tmplMu.RUnlock()

	p, err := s.twitch.CreatePrediction(t.Title, t.Outcomes, t.DurationSeconds)
	if err != nil {
		return nil, s.handleTwitchErr(err)
	}
	return p, nil
}

// LockPrediction stops accepting bets on the given prediction.
func (s *Server) LockPrediction(id string) (*helix.Prediction, error) {
	if err := s.requireAuth(); err != nil {
		return nil, err
	}
	p, err := s.twitch.LockPrediction(id)
	if err != nil {
		return nil, s.handleTwitchErr(err)
	}
	return p, nil
}

// ResolvePrediction declares the winning outcome for a prediction.
func (s *Server) ResolvePrediction(id, outcomeID string) (*helix.Prediction, error) {
	if err := s.requireAuth(); err != nil {
		return nil, err
	}
	p, err := s.twitch.ResolvePrediction(id, outcomeID)
	if err != nil {
		return nil, s.handleTwitchErr(err)
	}
	return p, nil
}

// CancelPrediction cancels the prediction and refunds all points.
func (s *Server) CancelPrediction(id string) (*helix.Prediction, error) {
	if err := s.requireAuth(); err != nil {
		return nil, err
	}
	p, err := s.twitch.CancelPrediction(id)
	if err != nil {
		return nil, s.handleTwitchErr(err)
	}
	return p, nil
}

// --- EventSub Handler Interface ---

// OnPredictionEvent handles EventSub prediction notifications.
func (s *Server) OnPredictionEvent(eventType string, data json.RawMessage) {
	pred, err := mapEventSubToPrediction(eventType, data)
	if err != nil {
		slog.Warn("eventsub: map prediction event", "type", eventType, "error", err)
		return
	}
	if s.wailsCtx != nil {
		wailsRuntime.EventsEmit(s.wailsCtx, "prediction:update", pred)
	}
}

// OnStreamOnline handles EventSub stream.online notifications.
func (s *Server) OnStreamOnline() {
	if s.wailsCtx != nil {
		wailsRuntime.EventsEmit(s.wailsCtx, "stream:update", &twitch.StreamStatus{Live: true})
	}
}

// OnStreamOffline handles EventSub stream.offline notifications.
func (s *Server) OnStreamOffline() {
	if s.wailsCtx != nil {
		wailsRuntime.EventsEmit(s.wailsCtx, "stream:update", &twitch.StreamStatus{Live: false})
	}
}

// OnAuthRevoked handles EventSub authorization revocation.
// Runs cleanup in a goroutine to avoid deadlocking the EventSub read loop
// (stopEventSub waits for the read loop to exit, but we're called from it).
func (s *Server) OnAuthRevoked() {
	go func() {
		s.stopEventSub()
		if s.twitch != nil {
			s.twitch.Reset()
		}
		if err := auth.DeleteTokens(); err != nil {
			slog.Warn("delete tokens on revocation", "error", err)
		}
		if s.wailsCtx != nil {
			wailsRuntime.EventsEmit(s.wailsCtx, "auth:expired")
		}
	}()
}

// --- EventSub Lifecycle ---

const mockEventSubURL = "ws://127.0.0.1:8084/ws"

// ToggleDevEventSub switches between real Twitch EventSub and a local mock server.
// Called from the frontend dev panel.
// Start the mock server: twitch-cli event websocket start-server --port 8084
func (s *Server) ToggleDevEventSub(enable bool) {
	s.stopEventSub()
	if enable {
		s.eventSubMu.Lock()
		es := eventsub.NewMock(s, mockEventSubURL)
		es.Connect(context.Background())
		s.eventSub = es
		s.eventSubMu.Unlock()
		slog.Info("eventsub: mock mode", "url", mockEventSubURL)
	} else if s.twitch != nil && s.twitch.BroadcasterLogin() != "" {
		s.startEventSub()
	}
}

func (s *Server) startEventSub() {
	s.eventSubMu.Lock()
	defer s.eventSubMu.Unlock()

	if s.eventSub != nil {
		return
	}

	es := eventsub.New(s, s.twitch.SubscribeAll)
	es.Connect(context.Background())
	s.eventSub = es
	slog.Info("eventsub: started")
}

func (s *Server) stopEventSub() {
	s.eventSubMu.Lock()
	defer s.eventSubMu.Unlock()

	if s.eventSub == nil {
		return
	}
	s.eventSub.Close()
	s.eventSub = nil
	slog.Info("eventsub: stopped")
}

// --- OAuth ---

// startOAuthListener tries each configured OAuth port in order and starts a
// temporary HTTP server on the first available one. Returns the bound port.
func (s *Server) startOAuthListener(state string) (int, error) {
	s.oauthMu.Lock()
	defer s.oauthMu.Unlock()

	if s.oauthSrv != nil {
		if err := s.oauthSrv.Close(); err != nil {
			slog.Warn("close previous oauth listener", "error", err)
		}
		s.oauthSrv = nil
	}

	var ln net.Listener
	var boundPort int
	for _, port := range s.cfg.OAuthPorts {
		var err error
		ln, err = (&net.ListenConfig{}).Listen(context.Background(), "tcp", ":"+strconv.Itoa(port))
		if err == nil {
			boundPort = port
			break
		}
		slog.Debug("oauth port busy, trying next", "port", port, "error", err)
	}
	if ln == nil {
		return 0, fmt.Errorf("all OAuth ports busy: %v", s.cfg.OAuthPorts)
	}

	mux := http.NewServeMux()
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	s.oauthSrv = srv

	mux.HandleFunc("/auth/callback", s.oauthCallbackHandler(srv, state))

	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("oauth listener", "error", err)
		}
	}()

	slog.Info("oauth listener started", "port", boundPort)
	return boundPort, nil
}

// oauthCallbackHandler returns the handler for the OAuth redirect from Twitch.
func (s *Server) oauthCallbackHandler(srv *http.Server, state string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			http.Error(w, "invalid state", http.StatusBadRequest)
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "missing code", http.StatusBadRequest)
			return
		}
		if err := s.completeOAuth(w, srv, code); err != nil { //nolint:contextcheck // EventSub uses background ctx
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

// completeOAuth exchanges the auth code, persists tokens, starts EventSub,
// and emits auth:complete event.
func (s *Server) completeOAuth(w http.ResponseWriter, srv *http.Server, code string) error {
	tokens, err := s.twitch.ExchangeCode(code)
	if err != nil {
		return fmt.Errorf("auth failed: %w", err)
	}
	if err := auth.SaveTokens(tokens); err != nil {
		return fmt.Errorf("save tokens: %w", err)
	}
	s.twitch.SetTokens(tokens)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := fmt.Fprint(w, oauthSuccessHTML); err != nil {
		slog.Error("write oauth success page", "error", err)
	}

	go func() {
		s.shutdownOAuthServer(srv)
		s.startEventSub()
		if s.wailsCtx != nil {
			login := s.twitch.BroadcasterLogin()
			wailsRuntime.EventsEmit(s.wailsCtx, "auth:complete", login)
		}
	}()
	return nil
}

// shutdownOAuthServer brings the window to front and closes the temporary OAuth listener.
func (s *Server) shutdownOAuthServer(srv *http.Server) {
	time.Sleep(300 * time.Millisecond)
	if s.wailsCtx != nil {
		wailsRuntime.WindowShow(s.wailsCtx)
		wailsRuntime.WindowSetAlwaysOnTop(s.wailsCtx, true)
		wailsRuntime.WindowSetAlwaysOnTop(s.wailsCtx, false)
	}
	s.oauthMu.Lock()
	if err := srv.Close(); err != nil {
		slog.Warn("close oauth server", "error", err)
	}
	s.oauthSrv = nil
	s.oauthMu.Unlock()
}

// --- Helpers ---

// requireAuth returns an error if the user is not authenticated.
func (s *Server) requireAuth() error {
	if s.twitch == nil || s.twitch.BroadcasterLogin() == "" {
		return errNotAuthenticated
	}
	return nil
}

// handleTwitchErr checks for 401 and resets session; returns the error for the binding caller.
func (s *Server) handleTwitchErr(err error) error {
	var apiErr *twitch.APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusUnauthorized {
		s.stopEventSub()
		if s.twitch != nil {
			s.twitch.Reset()
		}
		if delErr := auth.DeleteTokens(); delErr != nil {
			slog.Warn("delete tokens on 401", "error", delErr)
		}
		if s.wailsCtx != nil {
			wailsRuntime.EventsEmit(s.wailsCtx, "auth:expired")
		}
		return errNotAuthenticated
	}
	return err
}

// validatePrediction checks title, outcomes, and duration against Twitch API limits.
func validatePrediction(title string, outcomes []string, durationSecs int) error {
	if title == "" {
		return errors.New("err:question_empty")
	}
	if len([]rune(title)) > 45 {
		return errors.New("err:question_long")
	}
	if len(outcomes) < 2 {
		return errors.New("err:min_outcomes")
	}
	if len(outcomes) > 10 {
		return errors.New("err:max_outcomes")
	}
	for _, o := range outcomes {
		if o == "" {
			return errors.New("err:outcome_empty")
		}
		if len([]rune(o)) > 25 {
			return errors.New("err:outcome_long")
		}
	}
	if durationSecs < 30 || durationSecs > 1800 {
		return errors.New("err:duration_range")
	}
	return nil
}

// loadUserTemplates reads templates.json from disk. Returns empty slice if file is absent.
func loadUserTemplates() ([]PredictionTemplate, error) {
	data, err := os.ReadFile(userTemplatesFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []PredictionTemplate{}, nil
		}
		return nil, fmt.Errorf("read templates: %w", err)
	}
	var ts []PredictionTemplate
	if err := json.Unmarshal(data, &ts); err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}
	return ts, nil
}

// persistUserTemplates writes the full template list to disk as formatted JSON.
func persistUserTemplates(ts []PredictionTemplate) error {
	data, err := json.MarshalIndent(ts, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal templates: %w", err)
	}
	if err := os.WriteFile(userTemplatesFile, data, 0o600); err != nil {
		return fmt.Errorf("write templates: %w", err)
	}
	return nil
}

// --- EventSub → helix.Prediction Mapping ---

// mapEventSubToPrediction converts an EventSub prediction event into a helix.Prediction
// so the frontend can use a single unified shape.
func mapEventSubToPrediction(eventType string, data json.RawMessage) (*helix.Prediction, error) {
	switch eventType {
	case "channel.prediction.begin", "channel.prediction.progress":
		return mapBeginEvent(data)

	case "channel.prediction.lock":
		return mapLockEvent(data)

	case "channel.prediction.end":
		return mapEndEvent(data)

	default:
		return nil, fmt.Errorf("unknown prediction event type: %s", eventType)
	}
}

func mapBeginEvent(data json.RawMessage) (*helix.Prediction, error) {
	var ev helix.EventSubChannelPredictionBeginEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return nil, fmt.Errorf("unmarshal begin event: %w", err)
	}

	window := 0
	if !ev.LocksAt.IsZero() && !ev.StartedAt.IsZero() {
		window = int(ev.LocksAt.Sub(ev.StartedAt.Time).Seconds())
	}

	return &helix.Prediction{
		ID:                ev.ID,
		BroadcasterUserID: ev.BroadcasterUserID,
		Title:             ev.Title,
		Outcomes:          mapOutcomes(ev.Outcomes),
		PredictionWindow:  window,
		Status:            "ACTIVE",
		CreatedAt:         ev.StartedAt,
	}, nil
}

func mapLockEvent(data json.RawMessage) (*helix.Prediction, error) {
	var ev helix.EventSubChannelPredictionLockEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return nil, fmt.Errorf("unmarshal lock event: %w", err)
	}

	return &helix.Prediction{
		ID:                ev.ID,
		BroadcasterUserID: ev.BroadcasterUserID,
		Title:             ev.Title,
		Outcomes:          mapOutcomes(ev.Outcomes),
		Status:            "LOCKED",
		CreatedAt:         ev.StartedAt,
		LockedAt:          ev.LockedAt,
	}, nil
}

func mapEndEvent(data json.RawMessage) (*helix.Prediction, error) {
	var ev helix.EventSubChannelPredictionEndEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return nil, fmt.Errorf("unmarshal end event: %w", err)
	}

	return &helix.Prediction{
		ID:                ev.ID,
		BroadcasterUserID: ev.BroadcasterUserID,
		Title:             ev.Title,
		WinningOutcomeID:  ev.WinningOutcomeID,
		Outcomes:          mapOutcomes(ev.Outcomes),
		Status:            strings.ToUpper(ev.Status),
		CreatedAt:         ev.StartedAt,
		EndedAt:           ev.EndedAt,
	}, nil
}

// mapOutcomes converts EventSub outcomes to REST API outcomes format.
func mapOutcomes(esOutcomes []helix.EventSubOutcome) []helix.Outcomes {
	out := make([]helix.Outcomes, len(esOutcomes))
	for i, o := range esOutcomes {
		out[i] = helix.Outcomes{
			ID:            o.ID,
			Title:         o.Title,
			Users:         o.Users,
			ChannelPoints: o.ChannelPoints,
			Color:         strings.ToUpper(o.Color),
		}
	}
	return out
}
