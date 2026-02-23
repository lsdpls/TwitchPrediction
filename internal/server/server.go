package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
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

var errNotAuthenticated = errors.New("err:not_authenticated")

// PredictionTemplate is a reusable prediction preset stored on disk.
type PredictionTemplate struct {
	Name            string   `json:"name"`
	Title           string   `json:"title"`
	Outcomes        []string `json:"outcomes"`
	DurationSeconds int      `json:"duration_seconds"`
}

// Config holds parameters needed to initialize the server.
type Config struct {
	ClientID string
}

// Server ties the Twitch API client, templates, and Wails bindings together.
type Server struct {
	cfg           Config
	twitch        *twitch.Client
	userTemplates []PredictionTemplate
	tmplMu        sync.RWMutex
	wailsCtx      context.Context
	authMu        sync.Mutex
	authCancel    context.CancelFunc
	eventSub      *eventsub.Client
	eventSubMu    sync.Mutex
}

// New creates a Server, restores saved tokens and templates from disk.
// When credentials are empty (binding generation mode), returns a valid but inert server.
func New(cfg Config) (*Server, error) {
	if cfg.ClientID == "" {
		slog.Warn("CLIENT_ID not set — auth will be unavailable")
		return &Server{cfg: cfg}, nil
	}

	tc, err := twitch.NewClient(cfg.ClientID)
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

// OnShutdown stops EventSub and cancels any pending device code auth polling.
func (s *Server) OnShutdown(_ context.Context) {
	s.stopEventSub()
	s.cancelAuth()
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

// cancelAuth cancels any in-flight device code polling.
func (s *Server) cancelAuth() {
	s.authMu.Lock()
	if s.authCancel != nil {
		s.authCancel()
		s.authCancel = nil
	}
	s.authMu.Unlock()
}

// StartDeviceAuth begins the Device Code Grant flow: requests a user code from Twitch,
// opens the verification page in the browser, and starts background polling.
// Returns the user code and verification URI for the frontend to display.
func (s *Server) StartDeviceAuth() (map[string]any, error) {
	if s.twitch == nil {
		return nil, errors.New("err:auth_start")
	}

	// Cancel any previous auth attempt.
	s.cancelAuth()

	info, err := s.twitch.RequestDeviceCode()
	if err != nil {
		slog.Error("device code request", "error", err)
		return nil, errors.New("err:auth_start")
	}

	wailsRuntime.BrowserOpenURL(s.wailsCtx, info.VerificationURI)

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(info.ExpiresIn)*time.Second)
	s.authMu.Lock()
	s.authCancel = cancel
	s.authMu.Unlock()

	go s.pollDeviceAuth(ctx, info.DeviceCode, time.Duration(info.Interval)*time.Second)

	return map[string]any{
		"user_code":        info.UserCode,
		"verification_uri": info.VerificationURI,
		"expires_in":       info.ExpiresIn,
	}, nil
}

// pollDeviceAuth polls Twitch until the user completes authorization or the code expires.
func (s *Server) pollDeviceAuth(ctx context.Context, deviceCode string, interval time.Duration) {
	defer s.cancelAuth()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			if s.wailsCtx != nil {
				wailsRuntime.EventsEmit(s.wailsCtx, "auth:error")
			}
			return
		case <-ticker.C:
			tokens, err := s.twitch.PollDeviceToken(deviceCode)
			if err != nil {
				slog.Error("device auth poll", "error", err)
				if s.wailsCtx != nil {
					wailsRuntime.EventsEmit(s.wailsCtx, "auth:error")
				}
				return
			}
			if tokens == nil {
				continue // authorization pending
			}

			if err := auth.SaveTokens(tokens); err != nil {
				slog.Error("save tokens", "error", err)
				if s.wailsCtx != nil {
					wailsRuntime.EventsEmit(s.wailsCtx, "auth:error")
				}
				return
			}
			s.twitch.SetTokens(tokens)
			s.startEventSub()

			if s.wailsCtx != nil {
				login := s.twitch.BroadcasterLogin()
				wailsRuntime.EventsEmit(s.wailsCtx, "auth:complete", login)
			}
			return
		}
	}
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

// OnDisconnect notifies the frontend that the EventSub connection was lost.
func (s *Server) OnDisconnect() {
	if s.wailsCtx != nil {
		wailsRuntime.EventsEmit(s.wailsCtx, "eventsub:status", "disconnected")
	}
}

// OnReconnect resyncs state after an EventSub reconnection.
// Twitch does not replay events lost during downtime, so we poll the REST API
// to catch any prediction or stream status changes that were missed.
func (s *Server) OnReconnect() {
	if s.wailsCtx == nil {
		return
	}
	wailsRuntime.EventsEmit(s.wailsCtx, "eventsub:status", "connected")
	if pred, err := s.twitch.GetActivePrediction(); err != nil {
		slog.Warn("resync: get active prediction", "error", err)
	} else {
		wailsRuntime.EventsEmit(s.wailsCtx, "prediction:update", pred)
	}
	if st, err := s.twitch.GetStreamStatus(); err != nil {
		slog.Warn("resync: get stream status", "error", err)
	} else {
		wailsRuntime.EventsEmit(s.wailsCtx, "stream:update", st)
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

// --- Helpers ---

// requireAuth returns an error if the user is not authenticated.
func (s *Server) requireAuth() error {
	if s.twitch == nil || s.twitch.BroadcasterLogin() == "" {
		return errNotAuthenticated
	}
	return nil
}

// handleTwitchErr classifies a Twitch API or network error into a user-facing
// "err:*" code and logs the full technical detail for debugging.
func (s *Server) handleTwitchErr(err error) error {
	var apiErr *twitch.APIError
	if !errors.As(err, &apiErr) {
		slog.Warn("twitch network error", "error", err)
		return errors.New("err:network")
	}

	slog.Warn("twitch API error", "status", apiErr.StatusCode, "op", apiErr.Op, "msg", apiErr.Msg)

	switch {
	case apiErr.StatusCode == http.StatusUnauthorized:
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
	case apiErr.StatusCode == http.StatusForbidden:
		return errors.New("err:forbidden")
	case apiErr.StatusCode == http.StatusTooManyRequests:
		return errors.New("err:rate_limit")
	case apiErr.StatusCode >= 500:
		return errors.New("err:twitch_server")
	default:
		return errors.New("err:twitch_rejected")
	}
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
