package twitch

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"

	"github.com/lsdpls/TwitchPrediction/internal/auth"
	helix "github.com/nicklaw5/helix/v2"
)

const (
	statusActive = "ACTIVE"
	statusLocked = "LOCKED"
)

// APIError represents an HTTP error returned by the Twitch API.
type APIError struct {
	Op         string
	StatusCode int
	Msg        string
}

func (e *APIError) Error() string {
	if e.Msg != "" {
		return fmt.Sprintf("%s: HTTP %d — %s", e.Op, e.StatusCode, e.Msg)
	}
	return fmt.Sprintf("%s: HTTP %d", e.Op, e.StatusCode)
}

// Client wraps the helix SDK and caches broadcaster identity.
type Client struct {
	mu               sync.RWMutex
	helix            *helix.Client
	broadcasterID    string
	broadcasterLogin string
	onTokens         func(tokens *auth.Tokens)
}

// DeviceCodeInfo holds device verification data returned by Twitch.
type DeviceCodeInfo struct {
	DeviceCode      string
	UserCode        string
	VerificationURI string
	ExpiresIn       int
	Interval        int
}

// NewClient creates a Twitch API client and registers a token-refresh callback
// so that refreshed tokens are automatically persisted.
func NewClient(clientID string) (*Client, error) {
	h, err := helix.NewClient(&helix.Options{
		ClientID: clientID,
	})
	if err != nil {
		return nil, fmt.Errorf("create helix client: %w", err)
	}

	c := &Client{helix: h}

	h.OnUserAccessTokenRefreshed(func(newAccessToken, newRefreshToken string) {
		c.mu.RLock()
		fn := c.onTokens
		c.mu.RUnlock()
		if fn != nil {
			fn(&auth.Tokens{AccessToken: newAccessToken, RefreshToken: newRefreshToken})
		}
	})

	return c, nil
}

// SetTokens configures the client with stored OAuth tokens and enables
// automatic persistence on token refresh.
// Both DeviceAccessToken (for canRefreshToken) and UserAccessToken (for Bearer header)
// must be set for the helix library to work correctly with Device Code Grant.
func (c *Client) SetTokens(tokens *auth.Tokens) {
	c.helix.SetDeviceAccessToken(tokens.AccessToken)
	c.helix.SetUserAccessToken(tokens.AccessToken)
	c.helix.SetRefreshToken(tokens.RefreshToken)
	c.mu.Lock()
	c.onTokens = func(t *auth.Tokens) {
		if err := auth.SaveTokens(t); err != nil {
			slog.Warn("persist refreshed tokens", "error", err)
		}
	}
	c.mu.Unlock()
}

// FetchBroadcasterInfo calls GET /helix/users (no params = authenticated user)
// and caches the broadcaster's ID and login.
func (c *Client) FetchBroadcasterInfo() error {
	resp, err := c.helix.GetUsers(&helix.UsersParams{})
	if err != nil {
		return fmt.Errorf("fetch broadcaster info: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return &APIError{Op: "fetch broadcaster info", StatusCode: resp.StatusCode, Msg: resp.ErrorMessage}
	}
	if len(resp.Data.Users) == 0 {
		return errors.New("fetch broadcaster info: empty response")
	}
	user := resp.Data.Users[0]
	c.mu.Lock()
	c.broadcasterID = user.ID
	c.broadcasterLogin = user.Login
	c.mu.Unlock()
	return nil
}

// BroadcasterLogin returns the cached login name, or "" if not yet fetched.
func (c *Client) BroadcasterLogin() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.broadcasterLogin
}

// Reset clears tokens and cached broadcaster info (used on logout or 401).
func (c *Client) Reset() {
	c.helix.SetDeviceAccessToken("")
	c.helix.SetUserAccessToken("")
	c.helix.SetRefreshToken("")
	c.mu.Lock()
	c.broadcasterID = ""
	c.broadcasterLogin = ""
	c.onTokens = nil
	c.mu.Unlock()
}

// RequestDeviceCode starts the Device Code Grant flow by requesting a user code
// that the broadcaster enters at the Twitch verification page.
func (c *Client) RequestDeviceCode() (*DeviceCodeInfo, error) {
	resp, err := c.helix.RequestDeviceVerificationURI([]string{"channel:manage:predictions"})
	if err != nil {
		return nil, fmt.Errorf("request device code: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &APIError{Op: "request device code", StatusCode: resp.StatusCode, Msg: resp.ErrorMessage}
	}
	return &DeviceCodeInfo{
		DeviceCode:      resp.Data.DeviceCode,
		UserCode:        resp.Data.UserCode,
		VerificationURI: resp.Data.VerificationURI,
		ExpiresIn:       resp.Data.ExpiresIn,
		Interval:        resp.Data.Interval,
	}, nil
}

// PollDeviceToken attempts to exchange the device code for access tokens.
// Returns (nil, nil) if the user hasn't authorized yet (authorization pending).
// Returns tokens on success, or a non-nil error on failure.
func (c *Client) PollDeviceToken(deviceCode string) (*auth.Tokens, error) {
	resp, err := c.helix.RequestDeviceAccessToken(deviceCode, []string{"channel:manage:predictions"})
	if err != nil {
		return nil, fmt.Errorf("poll device token: %w", err)
	}
	if resp.StatusCode == http.StatusBadRequest {
		return nil, nil // authorization pending or slow_down — try again later
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &APIError{Op: "poll device token", StatusCode: resp.StatusCode, Msg: resp.ErrorMessage}
	}

	c.helix.SetDeviceAccessToken(resp.Data.AccessToken)
	c.helix.SetUserAccessToken(resp.Data.AccessToken)
	c.helix.SetRefreshToken(resp.Data.RefreshToken)

	if err := c.FetchBroadcasterInfo(); err != nil {
		return nil, err
	}

	return &auth.Tokens{
		AccessToken:  resp.Data.AccessToken,
		RefreshToken: resp.Data.RefreshToken,
	}, nil
}

// CreatePrediction starts a new Channel Points Prediction on the broadcaster's channel.
func (c *Client) CreatePrediction(title string, outcomes []string, durationSecs int) (*helix.Prediction, error) {
	choices := make([]helix.PredictionChoiceParam, len(outcomes))
	for i, o := range outcomes {
		choices[i] = helix.PredictionChoiceParam{Title: o}
	}

	c.mu.RLock()
	id := c.broadcasterID
	c.mu.RUnlock()

	resp, err := c.helix.CreatePrediction(&helix.CreatePredictionParams{
		BroadcasterID:    id,
		Title:            title,
		Outcomes:         choices,
		PredictionWindow: durationSecs,
	})
	if err != nil {
		return nil, fmt.Errorf("create prediction: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &APIError{Op: "create prediction", StatusCode: resp.StatusCode, Msg: resp.ErrorMessage}
	}
	if len(resp.Data.Predictions) == 0 {
		return nil, errors.New("create prediction: empty response")
	}
	p := resp.Data.Predictions[0]
	return &p, nil
}

// GetActivePrediction returns the most recent ACTIVE or LOCKED prediction, or nil if none exists.
func (c *Client) GetActivePrediction() (*helix.Prediction, error) {
	c.mu.RLock()
	id := c.broadcasterID
	c.mu.RUnlock()

	resp, err := c.helix.GetPredictions(&helix.PredictionsParams{
		BroadcasterID: id,
		First:         "1",
	})
	if err != nil {
		return nil, fmt.Errorf("get predictions: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &APIError{Op: "get predictions", StatusCode: resp.StatusCode, Msg: resp.ErrorMessage}
	}
	for i := range resp.Data.Predictions {
		if resp.Data.Predictions[i].Status == statusActive || resp.Data.Predictions[i].Status == statusLocked {
			return &resp.Data.Predictions[i], nil
		}
	}
	return nil, nil //nolint:nilnil // nil means no active prediction found
}

// LockPrediction stops accepting new bets without resolving.
func (c *Client) LockPrediction(predictionID string) (*helix.Prediction, error) {
	return c.endPrediction(predictionID, "LOCKED", "")
}

// ResolvePrediction declares the winning outcome and distributes points.
func (c *Client) ResolvePrediction(predictionID, winningOutcomeID string) (*helix.Prediction, error) {
	return c.endPrediction(predictionID, "RESOLVED", winningOutcomeID)
}

// CancelPrediction cancels the prediction and refunds all channel points.
func (c *Client) CancelPrediction(predictionID string) (*helix.Prediction, error) {
	return c.endPrediction(predictionID, "CANCELED", "")
}

// BroadcasterID returns the cached broadcaster ID for EventSub subscriptions.
func (c *Client) BroadcasterID() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.broadcasterID
}

// SubscribeAll creates all EventSub subscriptions for the given WebSocket session.
func (c *Client) SubscribeAll(sessionID string) error {
	subs := []struct {
		subType string
		version string
	}{
		{helix.EventSubTypeChannelPredictionBegin, "1"},
		{helix.EventSubTypeChannelPredictionProgress, "1"},
		{helix.EventSubTypeChannelPredictionLock, "1"},
		{helix.EventSubTypeChannelPredictionEnd, "1"},
		{helix.EventSubTypeStreamOnline, "1"},
		{helix.EventSubTypeStreamOffline, "1"},
	}

	c.mu.RLock()
	bid := c.broadcasterID
	c.mu.RUnlock()

	for _, s := range subs {
		resp, err := c.helix.CreateEventSubSubscription(&helix.EventSubSubscription{
			Type:    s.subType,
			Version: s.version,
			Condition: helix.EventSubCondition{
				BroadcasterUserID: bid,
			},
			Transport: helix.EventSubTransport{
				Method:    "websocket",
				SessionID: sessionID,
			},
		})
		if err != nil {
			return fmt.Errorf("subscribe %s: %w", s.subType, err)
		}
		if resp.StatusCode != http.StatusAccepted {
			return &APIError{
				Op:         "subscribe " + s.subType,
				StatusCode: resp.StatusCode,
				Msg:        resp.ErrorMessage,
			}
		}
	}
	return nil
}

// StreamStatus holds live stream info for the broadcaster.
type StreamStatus struct {
	Live bool
}

// GetStreamStatus checks whether the broadcaster is currently live.
func (c *Client) GetStreamStatus() (*StreamStatus, error) {
	c.mu.RLock()
	id := c.broadcasterID
	c.mu.RUnlock()

	resp, err := c.helix.GetStreams(&helix.StreamsParams{
		UserIDs: []string{id},
		First:   1,
	})
	if err != nil {
		return nil, fmt.Errorf("get streams: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &APIError{Op: "get streams", StatusCode: resp.StatusCode, Msg: resp.ErrorMessage}
	}
	if len(resp.Data.Streams) == 0 {
		return &StreamStatus{Live: false}, nil
	}
	return &StreamStatus{
		Live: resp.Data.Streams[0].Type == "live",
	}, nil
}

// endPrediction calls PATCH /helix/predictions to lock, resolve, or cancel a prediction.
func (c *Client) endPrediction(predictionID, status, winningOutcomeID string) (*helix.Prediction, error) {
	c.mu.RLock()
	id := c.broadcasterID
	c.mu.RUnlock()

	resp, err := c.helix.EndPrediction(&helix.EndPredictionParams{
		BroadcasterID:    id,
		ID:               predictionID,
		Status:           status,
		WinningOutcomeID: winningOutcomeID,
	})
	if err != nil {
		return nil, fmt.Errorf("end prediction (%s): %w", status, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &APIError{
			Op: "end prediction (" + status + ")", StatusCode: resp.StatusCode, Msg: resp.ErrorMessage,
		}
	}
	if len(resp.Data.Predictions) == 0 {
		return nil, fmt.Errorf("end prediction (%s): empty response", status)
	}
	p := resp.Data.Predictions[0]
	return &p, nil
}
