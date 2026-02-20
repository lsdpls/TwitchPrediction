package twitch

import (
	"fmt"
	"github.com/lsdpls/TwitchPrediction/internal/auth"

	helix "github.com/nicklaw5/helix/v2"
)

type Client struct {
	helix            *helix.Client
	broadcasterID    string
	broadcasterLogin string
	onTokens         func(tokens *auth.Tokens)
}

func NewClient(clientID, clientSecret, redirectURI string) (*Client, error) {
	h, err := helix.NewClient(&helix.Options{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURI:  redirectURI,
	})
	if err != nil {
		return nil, fmt.Errorf("create helix client: %w", err)
	}

	c := &Client{helix: h}

	h.OnUserAccessTokenRefreshed(func(newAccessToken, newRefreshToken string) {
		if c.onTokens != nil {
			c.onTokens(&auth.Tokens{AccessToken: newAccessToken, RefreshToken: newRefreshToken})
		}
	})

	return c, nil
}

// SetTokens configures the client with stored OAuth tokens.
func (c *Client) SetTokens(tokens *auth.Tokens) {
	c.helix.SetUserAccessToken(tokens.AccessToken)
	c.helix.SetRefreshToken(tokens.RefreshToken)
	c.onTokens = func(t *auth.Tokens) {
		_ = auth.SaveTokens(t)
	}
}

// FetchBroadcasterInfo fetches and caches the broadcaster ID and login from Twitch.
func (c *Client) FetchBroadcasterInfo() error {
	resp, err := c.helix.GetUsers(&helix.UsersParams{})
	if err != nil {
		return fmt.Errorf("fetch broadcaster info: %w", err)
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("fetch broadcaster info: HTTP %d — %s", resp.StatusCode, resp.ErrorMessage)
	}
	if len(resp.Data.Users) == 0 {
		return fmt.Errorf("fetch broadcaster info: empty response")
	}
	user := resp.Data.Users[0]
	c.broadcasterID = user.ID
	c.broadcasterLogin = user.Login
	return nil
}

// BroadcasterLogin returns the cached broadcaster login name (empty if not yet fetched).
func (c *Client) BroadcasterLogin() string {
	return c.broadcasterLogin
}

// Reset clears all session state (tokens + broadcaster info).
func (c *Client) Reset() {
	c.helix.SetUserAccessToken("")
	c.helix.SetRefreshToken("")
	c.broadcasterID = ""
	c.broadcasterLogin = ""
	c.onTokens = nil
}

// AuthorizationURL returns the Twitch OAuth URL the user must visit.
func (c *Client) AuthorizationURL(state string) string {
	return c.helix.GetAuthorizationURL(&helix.AuthorizationURLParams{
		ResponseType: "code",
		Scopes:       []string{"channel:manage:predictions"},
		State:        state,
	})
}

// ExchangeCode exchanges an authorization code for tokens and fetches broadcaster info.
func (c *Client) ExchangeCode(code string) (*auth.Tokens, error) {
	resp, err := c.helix.RequestUserAccessToken(code)
	if err != nil {
		return nil, fmt.Errorf("exchange code: %w", err)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("exchange code: HTTP %d", resp.StatusCode)
	}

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

// CreatePrediction starts a new prediction on the channel.
func (c *Client) CreatePrediction(title string, outcomes []string, durationSecs int) (*helix.Prediction, error) {
	choices := make([]helix.PredictionChoiceParam, len(outcomes))
	for i, o := range outcomes {
		choices[i] = helix.PredictionChoiceParam{Title: o}
	}

	resp, err := c.helix.CreatePrediction(&helix.CreatePredictionParams{
		BroadcasterID:    c.broadcasterID,
		Title:            title,
		Outcomes:         choices,
		PredictionWindow: durationSecs,
	})
	if err != nil {
		return nil, fmt.Errorf("create prediction: %w", err)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("create prediction: HTTP %d — %s", resp.StatusCode, resp.ErrorMessage)
	}
	if len(resp.Data.Predictions) == 0 {
		return nil, fmt.Errorf("create prediction: empty response")
	}
	p := resp.Data.Predictions[0]
	return &p, nil
}

// GetActivePrediction returns the currently ACTIVE or LOCKED prediction, or nil if none.
func (c *Client) GetActivePrediction() (*helix.Prediction, error) {
	resp, err := c.helix.GetPredictions(&helix.PredictionsParams{
		BroadcasterID: c.broadcasterID,
		First:         "1",
	})
	if err != nil {
		return nil, fmt.Errorf("get predictions: %w", err)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("get predictions: HTTP %d — %s", resp.StatusCode, resp.ErrorMessage)
	}
	for _, p := range resp.Data.Predictions {
		if p.Status == "ACTIVE" || p.Status == "LOCKED" {
			return &p, nil
		}
	}
	return nil, nil
}

// LockPrediction stops accepting new bets but does not resolve it.
func (c *Client) LockPrediction(predictionID string) (*helix.Prediction, error) {
	return c.endPrediction(predictionID, "LOCKED", "")
}

// ResolvePrediction declares the winning outcome.
func (c *Client) ResolvePrediction(predictionID, winningOutcomeID string) (*helix.Prediction, error) {
	return c.endPrediction(predictionID, "RESOLVED", winningOutcomeID)
}

// CancelPrediction cancels and refunds all channel points.
func (c *Client) CancelPrediction(predictionID string) (*helix.Prediction, error) {
	return c.endPrediction(predictionID, "CANCELED", "")
}

type StreamStatus struct {
	Live        bool
	Title       string
	ViewerCount int
	GameName    string
}

// GetStreamStatus returns whether the broadcaster is currently live.
func (c *Client) GetStreamStatus() (*StreamStatus, error) {
	resp, err := c.helix.GetStreams(&helix.StreamsParams{
		UserIDs: []string{c.broadcasterID},
		First:   1,
	})
	if err != nil {
		return nil, fmt.Errorf("get streams: %w", err)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("get streams: HTTP %d — %s", resp.StatusCode, resp.ErrorMessage)
	}
	if len(resp.Data.Streams) == 0 {
		return &StreamStatus{Live: false}, nil
	}
	s := resp.Data.Streams[0]
	return &StreamStatus{
		Live:        s.Type == "live",
		Title:       s.Title,
		ViewerCount: s.ViewerCount,
		GameName:    s.GameName,
	}, nil
}

func (c *Client) endPrediction(predictionID, status, winningOutcomeID string) (*helix.Prediction, error) {
	resp, err := c.helix.EndPrediction(&helix.EndPredictionParams{
		BroadcasterID:    c.broadcasterID,
		ID:               predictionID,
		Status:           status,
		WinningOutcomeID: winningOutcomeID,
	})
	if err != nil {
		return nil, fmt.Errorf("end prediction (%s): %w", status, err)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("end prediction (%s): HTTP %d — %s", status, resp.StatusCode, resp.ErrorMessage)
	}
	if len(resp.Data.Predictions) == 0 {
		return nil, fmt.Errorf("end prediction (%s): empty response", status)
	}
	p := resp.Data.Predictions[0]
	return &p, nil
}
