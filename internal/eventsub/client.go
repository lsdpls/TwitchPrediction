package eventsub

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	twitchEventSubURL = "wss://eventsub.wss.twitch.tv/ws"
	keepaliveBuffer   = 10 * time.Second
	maxBackoff        = 30 * time.Second
	initialBackoff    = 1 * time.Second
)

// Handler receives dispatched EventSub events.
type Handler interface {
	OnPredictionEvent(eventType string, data json.RawMessage)
	OnStreamOnline()
	OnStreamOffline()
	OnAuthRevoked()
	OnDisconnect()
	OnReconnect()
}

// Client manages a persistent WebSocket connection to Twitch EventSub.
type Client struct {
	handler     Handler
	subscribeFn func(sessionID string) error
	wsURL       string // override for testing; empty uses twitchEventSubURL

	mu         sync.Mutex
	conn       *websocket.Conn
	cancel     context.CancelFunc
	done       chan struct{}
	hadSession bool // true after first successful session; used to detect reconnects
}

// New creates an EventSub client. subscribeFn is called with the session ID
// after receiving the welcome message so the caller can create subscriptions.
func New(handler Handler, subscribeFn func(sessionID string) error) *Client {
	return &Client{
		handler:     handler,
		subscribeFn: subscribeFn,
	}
}

// NewMock creates a client that connects to a local mock server.
// No API subscriptions are made — the mock server sends events via CLI triggers.
func NewMock(handler Handler, url string) *Client {
	return &Client{
		handler:     handler,
		subscribeFn: func(string) error { return nil },
		wsURL:       url,
	}
}

// Connect starts the WebSocket connection loop in a background goroutine.
// It automatically reconnects on failure with exponential backoff.
func (c *Client) Connect(ctx context.Context) {
	c.mu.Lock()
	if c.cancel != nil {
		c.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(ctx)
	c.cancel = cancel
	c.done = make(chan struct{})
	c.mu.Unlock()

	go c.connectLoop(ctx)
}

// Close shuts down the EventSub connection and waits for the read loop to exit.
func (c *Client) Close() {
	c.mu.Lock()
	if c.cancel == nil {
		c.mu.Unlock()
		return
	}
	c.cancel()
	conn := c.conn
	done := c.done
	c.mu.Unlock()

	if conn != nil {
		if err := conn.Close(); err != nil {
			slog.Debug("eventsub: close conn on shutdown", "error", err)
		}
	}

	if done != nil {
		<-done
	}

	c.mu.Lock()
	c.cancel = nil
	c.done = nil
	c.mu.Unlock()
}

func (c *Client) connectLoop(ctx context.Context) {
	defer close(c.done)

	backoff := initialBackoff

	for {
		if ctx.Err() != nil {
			return
		}

		connected, err := c.runSession(ctx)
		if ctx.Err() != nil {
			return
		}

		// Reset backoff after a session that reached the "connected" state
		// (server sent welcome message). This follows the gRPC pattern:
		// reset on server-confirmed connection, not on clean session end.
		// Without this, backoff grows monotonically because runSession
		// always returns an error on disconnect (even after hours of work).
		if connected {
			backoff = initialBackoff
		}

		if err != nil {
			slog.Warn("eventsub: session error", "error", err)
		}

		// Notify handler that connection was lost (only after we had a working session).
		if connected {
			c.handler.OnDisconnect()
		}

		slog.Info("eventsub: reconnecting", "backoff", backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = time.Duration(math.Min(float64(backoff)*2, float64(maxBackoff)))
	}
}

// wsMessage is the top-level Twitch EventSub WebSocket message structure.
type wsMessage struct {
	Metadata wsMetadata      `json:"metadata"`
	Payload  json.RawMessage `json:"payload"`
}

type wsMetadata struct {
	MessageType      string `json:"message_type"`
	SubscriptionType string `json:"subscription_type"`
}

type welcomePayload struct {
	Session struct {
		ID                      string `json:"id"`
		KeepaliveTimeoutSeconds int    `json:"keepalive_timeout_seconds"`
	} `json:"session"`
}

type reconnectPayload struct {
	Session struct {
		ReconnectURL string `json:"reconnect_url"`
	} `json:"session"`
}

type notificationPayload struct {
	Subscription struct {
		Type string `json:"type"`
	} `json:"subscription"`
	Event json.RawMessage `json:"event"`
}

type revocationPayload struct {
	Subscription struct {
		Type   string `json:"type"`
		Status string `json:"status"`
	} `json:"subscription"`
}

// runSession manages the full lifecycle of one EventSub session, including
// Twitch-initiated reconnects. Returns (connected, err) where connected is
// true if the server confirmed the session (welcome message received).
func (c *Client) runSession(ctx context.Context) (bool, error) {
	wsURL := twitchEventSubURL
	if c.wsURL != "" {
		wsURL = c.wsURL
	}
	subscribed := false
	connected := false
	var conn *websocket.Conn

	defer func() {
		if conn != nil {
			if err := conn.Close(); err != nil {
				slog.Debug("eventsub: close connection", "error", err)
			}
			c.mu.Lock()
			if c.conn == conn {
				c.conn = nil
			}
			c.mu.Unlock()
		}
	}()

	for {
		newConn, resp, err := websocket.DefaultDialer.DialContext(ctx, wsURL, nil)
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		if err != nil {
			return connected, fmt.Errorf("dial eventsub: %w", err)
		}

		// Expose new connection to Close() immediately so it can
		// unblock ReadMessage if the client is shut down mid-handshake.
		c.mu.Lock()
		c.conn = newConn
		c.mu.Unlock()

		keepalive, sessionID, err := c.readWelcome(newConn)
		if err != nil {
			newConn.Close()
			c.mu.Lock()
			if c.conn == newConn {
				c.conn = nil
			}
			c.mu.Unlock()
			return connected, err
		}

		// Server confirmed the session — signal connectLoop to reset backoff.
		connected = true

		// Welcome received on the new connection — close old one if reconnecting.
		if conn != nil {
			conn.Close()
		}
		conn = newConn

		slog.Info("eventsub: connected", "session_id", sessionID, "keepalive", keepalive)

		// Subscribe only once: Twitch automatically migrates subscriptions
		// to the new session on reconnect (session_reconnect).
		if !subscribed {
			if err := c.subscribeFn(sessionID); err != nil {
				return connected, err
			}
			subscribed = true
		}

		// Resync state: Twitch does not replay events lost during downtime.
		// On first connect this is mostly redundant (frontend loads state on startup),
		// but it's needed when replacing a client (e.g. dev mode toggle).
		c.mu.Lock()
		wasReconnect := c.hadSession
		c.hadSession = true
		c.mu.Unlock()
		if wasReconnect {
			slog.Info("eventsub: reconnected, resyncing state")
		}
		c.handler.OnReconnect()

		reconnectURL, err := c.readLoop(ctx, conn, keepalive)
		if err != nil {
			return connected, err
		}
		if reconnectURL == "" {
			return connected, nil
		}

		slog.Info("eventsub: reconnecting to new URL", "url", reconnectURL)
		wsURL = reconnectURL
	}
}

func (c *Client) readLoop(
	ctx context.Context, conn *websocket.Conn, keepalive time.Duration,
) (string, error) {
	for {
		if ctx.Err() != nil {
			return "", fmt.Errorf("context done: %w", ctx.Err())
		}

		if err := conn.SetReadDeadline(time.Now().Add(keepalive + keepaliveBuffer)); err != nil {
			return "", fmt.Errorf("set read deadline: %w", err)
		}

		_, raw, err := conn.ReadMessage()
		if err != nil {
			return "", fmt.Errorf("read message: %w", err)
		}

		var msg wsMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			slog.Warn("eventsub: unmarshal message", "error", err)
			continue
		}

		if reconnectURL, done := c.dispatch(msg); done {
			return reconnectURL, nil
		}
	}
}

func (c *Client) dispatch(msg wsMessage) (string, bool) {
	switch msg.Metadata.MessageType {
	case "session_keepalive":
		// deadline already reset in readLoop

	case "notification":
		c.handleNotification(msg.Payload)

	case "session_reconnect":
		reconnectURL, parseErr := c.parseReconnect(msg.Payload)
		if parseErr != nil {
			slog.Warn("eventsub: parse reconnect", "error", parseErr)
			return "", false
		}
		return reconnectURL, true

	case "revocation":
		c.handleRevocation(msg.Payload)
	}

	return "", false
}

func (c *Client) readWelcome(conn *websocket.Conn) (time.Duration, string, error) {
	if err := conn.SetReadDeadline(time.Now().Add(30 * time.Second)); err != nil {
		return 0, "", fmt.Errorf("set welcome deadline: %w", err)
	}

	_, raw, err := conn.ReadMessage()
	if err != nil {
		return 0, "", fmt.Errorf("read welcome: %w", err)
	}

	var msg wsMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		return 0, "", fmt.Errorf("unmarshal welcome: %w", err)
	}

	if msg.Metadata.MessageType != "session_welcome" {
		return 0, "", errUnexpectedMessage(msg.Metadata.MessageType)
	}

	var payload welcomePayload
	if err := json.Unmarshal(msg.Payload, &payload); err != nil {
		return 0, "", fmt.Errorf("unmarshal welcome payload: %w", err)
	}

	keepalive := time.Duration(payload.Session.KeepaliveTimeoutSeconds) * time.Second
	if keepalive == 0 {
		keepalive = 10 * time.Second
	}

	return keepalive, payload.Session.ID, nil
}

func (c *Client) handleNotification(raw json.RawMessage) {
	var payload notificationPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		slog.Warn("eventsub: unmarshal notification", "error", err)
		return
	}

	switch payload.Subscription.Type {
	case "channel.prediction.begin",
		"channel.prediction.progress",
		"channel.prediction.lock",
		"channel.prediction.end":
		c.handler.OnPredictionEvent(payload.Subscription.Type, payload.Event)

	case "stream.online":
		c.handler.OnStreamOnline()

	case "stream.offline":
		c.handler.OnStreamOffline()

	default:
		slog.Debug("eventsub: unhandled subscription type", "type", payload.Subscription.Type)
	}
}

func (c *Client) parseReconnect(raw json.RawMessage) (string, error) {
	var payload reconnectPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", fmt.Errorf("unmarshal reconnect: %w", err)
	}
	return payload.Session.ReconnectURL, nil
}

func (c *Client) handleRevocation(raw json.RawMessage) {
	var payload revocationPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		slog.Warn("eventsub: unmarshal revocation", "error", err)
		return
	}

	slog.Warn("eventsub: subscription revoked",
		"type", payload.Subscription.Type,
		"status", payload.Subscription.Status,
	)

	if payload.Subscription.Status == "authorization_revoked" {
		c.handler.OnAuthRevoked()
	}
}

type unexpectedMessageError struct {
	messageType string
}

func (e *unexpectedMessageError) Error() string {
	return "eventsub: expected session_welcome, got " + e.messageType
}

func errUnexpectedMessage(messageType string) error {
	return &unexpectedMessageError{messageType: messageType}
}
