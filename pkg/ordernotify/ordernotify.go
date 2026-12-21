// Package ordernotify sends order events to the n8n webhook that forwards
// them to the shop's Telegram group. Sending is best effort: it runs in the
// background and never fails the request that triggered it.
package ordernotify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/rs/zerolog"
)

type Client struct {
	url    string
	token  string
	http   *http.Client
	logger zerolog.Logger
}

// New returns nil when url is empty; a nil *Client ignores every Send.
func New(url, token string, logger zerolog.Logger) *Client {
	if url == "" {
		return nil
	}
	return &Client{url: url, token: token, http: &http.Client{Timeout: 15 * time.Second}, logger: logger}
}

// Send posts {"event": event, "order": order} in the background.
func (c *Client) Send(event string, order any) {
	if c == nil {
		return
	}
	body, err := json.Marshal(map[string]any{"event": event, "order": order})
	if err != nil {
		c.logger.Error().Err(err).Str("event", event).Msg("order notify: marshal failed")
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := c.post(ctx, body); err != nil {
			c.logger.Warn().Err(err).Str("event", event).Msg("order notify failed")
		}
	}()
}

func (c *Client) post(ctx context.Context, body []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Pisaupedia-Token", c.token)
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("webhook status %d", res.StatusCode)
	}
	return nil
}
