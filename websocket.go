package jmap

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/coder/websocket"
)

// WebSocketCapability represents the urn:ietf:params:jmap:websocket capability
// (RFC 8887).
type WebSocketCapability struct {
	// URL is the WebSocket endpoint URL.
	URL string `json:"url"`

	// SupportsPush indicates whether the server supports push over WebSocket.
	SupportsPush bool `json:"supportsPush"`
}

// URI implements Capability.
func (c *WebSocketCapability) URI() URI { return WebSocketURI }

// New implements Capability.
func (c *WebSocketCapability) New() Capability { return &WebSocketCapability{} }

// RegisterWebSocket registers the WebSocket capability.
func RegisterWebSocket() {
	RegisterCapability(&WebSocketCapability{})
}

// WebSocketRequest is the JSON structure sent over WebSocket for API requests
// (RFC 8887 Section 4.1).
type WebSocketRequest struct {
	Type string `json:"@type"` // Must be "Request"
	ID   string `json:"id,omitempty"`

	Using      []URI         `json:"using"`
	Calls      []*Invocation `json:"methodCalls"`
	CreatedIDs map[ID]ID     `json:"createdIds,omitempty"`
}

// WebSocketResponse is the JSON structure received over WebSocket for API
// responses (RFC 8887 Section 4.2).
type WebSocketResponse struct {
	Type string `json:"@type"` // "Response" or "RequestError"
	// RequestID correlates the response to the request.
	RequestID string `json:"requestId,omitempty"`

	// Response fields (when @type is "Response")
	Responses    []*Invocation `json:"methodResponses,omitempty"`
	CreatedIDs   map[ID]ID     `json:"createdIds,omitempty"`
	SessionState string        `json:"sessionState,omitempty"`

	// Error fields (when @type is "RequestError")
	ErrorType string  `json:"type,omitempty"`
	Status    int     `json:"status,omitempty"`
	Detail    string  `json:"detail,omitempty"`
	Limit     *string `json:"limit,omitempty"`
}

// WebSocketPushEnable enables push notifications over a WebSocket connection
// (RFC 8887 Section 4.3).
type WebSocketPushEnable struct {
	Type      string      `json:"@type"` // Must be "WebSocketPushEnable"
	DataTypes []EventType `json:"dataTypes,omitempty"`
	PushState string      `json:"pushState,omitempty"`
}

// WebSocketPushDisable disables push notifications over WebSocket
// (RFC 8887 Section 4.3).
type WebSocketPushDisable struct {
	Type string `json:"@type"` // Must be "WebSocketPushDisable"
}

// WebSocketClient provides a JMAP client using the WebSocket transport
// defined in RFC 8887.
type WebSocketClient struct {
	mu   sync.Mutex
	conn *websocket.Conn

	// Client is the JMAP client used for session discovery.
	Client *Client

	// PushHandler is called when a StateChange push is received.
	PushHandler func(*StateChange)

	// pending tracks in-flight requests awaiting responses.
	pending map[string]chan *WebSocketResponse

	// requestID is an atomic counter for generating unique request IDs.
	requestID atomic.Uint64

	// done signals the read loop to stop.
	done chan struct{}
}

// Connect establishes a WebSocket connection to the JMAP server.
// The session must already contain the WebSocket capability.
func (ws *WebSocketClient) Connect(ctx context.Context) error {
	if err := ws.Client.ensureSession(); err != nil {
		return err
	}

	wsCap := GetCapability[*WebSocketCapability](ws.Client.Session, WebSocketURI)
	if wsCap == nil {
		return fmt.Errorf("jmap: server does not support WebSocket capability")
	}

	conn, _, err := websocket.Dial(ctx, wsCap.URL, &websocket.DialOptions{
		HTTPClient:   ws.Client.httpClient(),
		Subprotocols: []string{"jmap"},
	})
	if err != nil {
		return fmt.Errorf("jmap: websocket dial: %w", err)
	}

	ws.mu.Lock()
	ws.conn = conn
	ws.pending = make(map[string]chan *WebSocketResponse)
	ws.done = make(chan struct{})
	ws.mu.Unlock()

	// Start the read loop
	go ws.readLoop(ctx)

	return nil
}

// Do sends a JMAP request over the WebSocket and waits for the response.
func (ws *WebSocketClient) Do(ctx context.Context, req *Request) (*Response, error) {
	reqID := fmt.Sprintf("%d", ws.requestID.Add(1))

	// Ensure core capability
	hasCore := slices.Contains(req.Using, CoreURI)
	if !hasCore {
		req.Using = append(req.Using, CoreURI)
	}

	wsReq := &WebSocketRequest{
		Type:       "Request",
		ID:         reqID,
		Using:      req.Using,
		Calls:      req.Calls,
		CreatedIDs: req.CreatedIDs,
	}

	respCh := make(chan *WebSocketResponse, 1)
	ws.mu.Lock()
	ws.pending[reqID] = respCh
	ws.mu.Unlock()

	defer func() {
		ws.mu.Lock()
		delete(ws.pending, reqID)
		ws.mu.Unlock()
	}()

	data, err := json.Marshal(wsReq)
	if err != nil {
		return nil, fmt.Errorf("jmap: marshal websocket request: %w", err)
	}

	ws.mu.Lock()
	conn := ws.conn
	ws.mu.Unlock()

	if err := conn.Write(ctx, websocket.MessageText, data); err != nil {
		return nil, fmt.Errorf("jmap: websocket write: %w", err)
	}

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("websocket request: %w", ctx.Err())
	case wsResp := <-respCh:
		if wsResp.Type == "RequestError" {
			return nil, &RequestError{
				Type:   wsResp.ErrorType,
				Status: wsResp.Status,
				Detail: wsResp.Detail,
				Limit:  wsResp.Limit,
			}
		}
		return &Response{
			Responses:    wsResp.Responses,
			CreatedIDs:   wsResp.CreatedIDs,
			SessionState: wsResp.SessionState,
		}, nil
	}
}

// EnablePush sends a WebSocketPushEnable message to start receiving push
// notifications over the WebSocket connection.
func (ws *WebSocketClient) EnablePush(ctx context.Context, dataTypes []EventType, pushState string) error {
	msg := &WebSocketPushEnable{
		Type:      "WebSocketPushEnable",
		DataTypes: dataTypes,
		PushState: pushState,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("jmap: marshal push enable: %w", err)
	}

	ws.mu.Lock()
	conn := ws.conn
	ws.mu.Unlock()

	if err := conn.Write(ctx, websocket.MessageText, data); err != nil {
		return fmt.Errorf("websocket write: %w", err)
	}
	return nil
}

// DisablePush sends a WebSocketPushDisable message.
func (ws *WebSocketClient) DisablePush(ctx context.Context) error {
	msg := &WebSocketPushDisable{Type: "WebSocketPushDisable"}
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("jmap: marshal push disable: %w", err)
	}

	ws.mu.Lock()
	conn := ws.conn
	ws.mu.Unlock()

	if err := conn.Write(ctx, websocket.MessageText, data); err != nil {
		return fmt.Errorf("websocket write: %w", err)
	}
	return nil
}

// Close closes the WebSocket connection.
func (ws *WebSocketClient) Close() error {
	ws.mu.Lock()
	conn := ws.conn
	ws.mu.Unlock()

	if conn == nil {
		return nil
	}
	if err := conn.Close(websocket.StatusNormalClosure, "closing"); err != nil {
		return fmt.Errorf("websocket close: %w", err)
	}
	return nil
}

// readLoop reads messages from the WebSocket and dispatches them.
func (ws *WebSocketClient) readLoop(ctx context.Context) {
	for {
		select {
		case <-ws.done:
			return
		default:
		}

		ws.mu.Lock()
		conn := ws.conn
		ws.mu.Unlock()

		_, data, err := conn.Read(ctx)
		if err != nil {
			return
		}

		// Peek at @type to determine message type
		var peek struct {
			Type string `json:"@type"`
		}
		if err := json.Unmarshal(data, &peek); err != nil {
			continue
		}

		switch peek.Type {
		case "Response", "RequestError":
			var wsResp WebSocketResponse
			if err := json.Unmarshal(data, &wsResp); err != nil {
				continue
			}

			ws.mu.Lock()
			ch, ok := ws.pending[wsResp.RequestID]
			ws.mu.Unlock()

			if ok {
				ch <- &wsResp
			}

		case "StateChange":
			if ws.PushHandler != nil {
				var sc StateChange
				if err := json.Unmarshal(data, &sc); err == nil {
					ws.PushHandler(&sc)
				}
			}
		}
	}
}
