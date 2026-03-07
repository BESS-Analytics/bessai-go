package bessai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"nhooyr.io/websocket"
)

// StreamEvent represents a single event from a streaming connection.
type StreamEvent struct {
	Event string          `json:"event"`
	Data  json.RawMessage `json:"data"`
}

// StreamHandler is called for each event received on a stream.
type StreamHandler func(event StreamEvent)

// StreamConnection manages a WebSocket streaming connection.
type StreamConnection struct {
	conn   *websocket.Conn
	cancel context.CancelFunc
}

// Close terminates the streaming connection.
func (s *StreamConnection) Close() error {
	if s.cancel != nil {
		s.cancel()
	}
	if s.conn != nil {
		return s.conn.Close(websocket.StatusNormalClosure, "client closed")
	}
	return nil
}

// ConnectStream opens a WebSocket connection to listen for events.
// It reads messages in a loop and calls handler for each StreamEvent.
// The connection runs until the context is cancelled or an error occurs.
func (c *Client) ConnectStream(ctx context.Context, roomName string, handler StreamHandler) (*StreamConnection, error) {
	wsURL := c.HTTP.config.BaseURL
	// Convert http(s) to ws(s)
	if len(wsURL) >= 5 && wsURL[:5] == "https" {
		wsURL = "wss" + wsURL[5:]
	} else if len(wsURL) >= 4 && wsURL[:4] == "http" {
		wsURL = "ws" + wsURL[4:]
	}
	wsURL = fmt.Sprintf("%s/v1/stream/%s", wsURL, roomName)

	headers := http.Header{}
	headers.Set("Authorization", "Bearer "+c.HTTP.config.APIKey)
	for k, v := range c.HTTP.config.Headers {
		headers.Set(k, v)
	}

	ctx, cancel := context.WithCancel(ctx)

	conn, _, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{
		HTTPHeader: headers,
	})
	if err != nil {
		cancel()
		return nil, &ConnectionError{BessAIError: BessAIError{Message: fmt.Sprintf("websocket dial failed: %s", err.Error())}}
	}

	sc := &StreamConnection{conn: conn, cancel: cancel}

	go func() {
		defer conn.Close(websocket.StatusNormalClosure, "done")
		for {
			_, msg, err := conn.Read(ctx)
			if err != nil {
				return
			}
			var event StreamEvent
			if err := json.Unmarshal(msg, &event); err != nil {
				continue
			}
			handler(event)
		}
	}()

	return sc, nil
}
