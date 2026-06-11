package jmap

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestWebSocketClientHTTPFlow(t *testing.T) {
	RegisterCore()
	RegisterMethod("Test/get", func() MethodResponse { return &websocketTestResponse{} })
	defer delete(methodRegistry, "Test/get")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			Subprotocols: []string{"jmap"},
		})
		if err != nil {
			t.Errorf("accept websocket: %v", err)
			return
		}
		defer func() { _ = conn.Close(websocket.StatusNormalClosure, "done") }()

		_, data, err := conn.Read(r.Context())
		if err != nil {
			t.Errorf("read request: %v", err)
			return
		}
		var request WebSocketRequest
		if err := json.Unmarshal(data, &request); err != nil {
			t.Errorf("decode websocket request: %v", err)
			return
		}
		if request.Type != "Request" || request.ID != "1" {
			t.Errorf("request type/id = %q/%q, want Request/1", request.Type, request.ID)
		}
		if !containsURIForTest(request.Using, CoreURI) {
			t.Errorf("request using = %v, missing core", request.Using)
		}
		if len(request.Calls) != 1 || request.Calls[0].Name != "Test/get" {
			t.Errorf("request calls = %#v, want Test/get", request.Calls)
		}

		response := WebSocketResponse{
			Type:         "Response",
			RequestID:    request.ID,
			Responses:    []*Invocation{{Name: "Test/get", Args: &websocketTestResponse{State: "s2"}, CallID: "0"}},
			SessionState: "session-state-2",
		}
		data, err = json.Marshal(&response)
		if err != nil {
			t.Errorf("marshal response: %v", err)
			return
		}
		if err := conn.Write(r.Context(), websocket.MessageText, data); err != nil {
			t.Errorf("write response: %v", err)
			return
		}

		_, data, err = conn.Read(r.Context())
		if err != nil {
			t.Errorf("read push enable: %v", err)
			return
		}
		var pushEnable WebSocketPushEnable
		if err := json.Unmarshal(data, &pushEnable); err != nil {
			t.Errorf("decode push enable: %v", err)
			return
		}
		if pushEnable.Type != "WebSocketPushEnable" || pushEnable.PushState != "push-state-1" {
			t.Errorf("push enable = %#v", pushEnable)
		}

		_, data, err = conn.Read(r.Context())
		if err != nil {
			t.Errorf("read push disable: %v", err)
			return
		}
		var pushDisable WebSocketPushDisable
		if err := json.Unmarshal(data, &pushDisable); err != nil {
			t.Errorf("decode push disable: %v", err)
			return
		}
		if pushDisable.Type != "WebSocketPushDisable" {
			t.Errorf("push disable type = %q", pushDisable.Type)
		}
	}))
	defer server.Close()

	client := &Client{
		Session:    websocketTestSession(webSocketURL(server.URL)),
		HTTPClient: server.Client(),
	}
	ws := &WebSocketClient{Client: client}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := ws.Connect(ctx); err != nil {
		t.Fatalf("Connect returned error: %v", err)
	}

	request := &Request{}
	request.Invoke(&websocketTestMethod{})
	response, err := ws.Do(ctx, request)
	if err != nil {
		t.Fatalf("Do returned error: %v", err)
	}
	if response.SessionState != "session-state-2" {
		t.Fatalf("SessionState = %q, want session-state-2", response.SessionState)
	}
	got, err := GetInvocation[*websocketTestResponse](response, 0)
	if err != nil {
		t.Fatalf("GetInvocation returned error: %v", err)
	}
	if got.State != "s2" {
		t.Fatalf("State = %q, want s2", got.State)
	}

	if err := ws.EnablePush(ctx, []EventType{"Email"}, "push-state-1"); err != nil {
		t.Fatalf("EnablePush returned error: %v", err)
	}
	if err := ws.DisablePush(ctx); err != nil {
		t.Fatalf("DisablePush returned error: %v", err)
	}
	if err := ws.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
}

func TestWebSocketClientRequestError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			Subprotocols: []string{"jmap"},
		})
		if err != nil {
			t.Errorf("accept websocket: %v", err)
			return
		}
		defer func() { _ = conn.Close(websocket.StatusNormalClosure, "done") }()

		_, data, err := conn.Read(r.Context())
		if err != nil {
			t.Errorf("read request: %v", err)
			return
		}
		var request WebSocketRequest
		if err := json.Unmarshal(data, &request); err != nil {
			t.Errorf("decode websocket request: %v", err)
			return
		}
		response := WebSocketResponse{
			Type:      "RequestError",
			RequestID: request.ID,
			ErrorType: "urn:ietf:params:jmap:error:limit",
			Status:    http.StatusTooManyRequests,
			Detail:    "too many requests",
		}
		data, err = json.Marshal(&response)
		if err != nil {
			t.Errorf("marshal request error: %v", err)
			return
		}
		if err := conn.Write(r.Context(), websocket.MessageText, data); err != nil {
			t.Errorf("write request error: %v", err)
		}
	}))
	defer server.Close()

	ws := &WebSocketClient{
		Client: &Client{
			Session:    websocketTestSession(webSocketURL(server.URL)),
			HTTPClient: server.Client(),
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := ws.Connect(ctx); err != nil {
		t.Fatalf("Connect returned error: %v", err)
	}
	defer func() { _ = ws.Close() }()

	_, err := ws.Do(ctx, &Request{})
	if err == nil {
		t.Fatal("expected RequestError")
	}
	var reqErr *RequestError
	if !errors.As(err, &reqErr) {
		t.Fatalf("error = %T %v, want *RequestError", err, err)
	}
	if reqErr.Status != http.StatusTooManyRequests || reqErr.Detail != "too many requests" {
		t.Fatalf("unexpected request error: %#v", reqErr)
	}
}

func TestWebSocketClientConnectWithoutCapability(t *testing.T) {
	ws := &WebSocketClient{
		Client: &Client{Session: &Session{}},
	}
	if err := ws.Connect(context.Background()); err == nil {
		t.Fatal("expected missing capability error")
	}
}

func TestEventSourceListen(t *testing.T) {
	var requestedPath string
	var requestedQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPath = r.URL.Path
		requestedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, ": hello\n")
		_, _ = io.WriteString(w, "event: state\n")
		_, _ = io.WriteString(w, `data: {"@type":"StateChange","changed":{"acc1":{"Email":"s2"}}}`+"\n")
	}))
	defer server.Close()

	received := make(chan *StateChange, 1)
	es := &EventSource{
		Client: &Client{
			Session:    &Session{EventSourceURL: server.URL + "/events"},
			HTTPClient: server.Client(),
		},
		Events:          []EventType{"Email", "Mailbox"},
		Ping:            30,
		CloseAfterState: true,
		Handler: func(sc *StateChange) {
			received <- sc
		},
	}

	if err := es.Listen(); err != nil {
		t.Fatalf("Listen returned error: %v", err)
	}
	if requestedPath != "/events" {
		t.Fatalf("path = %q, want /events", requestedPath)
	}
	if !strings.Contains(requestedQuery, "types=Email%2CMailbox") ||
		!strings.Contains(requestedQuery, "ping=30") ||
		!strings.Contains(requestedQuery, "closeafter=state") {
		t.Fatalf("query = %q", requestedQuery)
	}

	select {
	case sc := <-received:
		if sc.Changed["acc1"]["Email"] != "s2" {
			t.Fatalf("state change = %#v", sc)
		}
	default:
		t.Fatal("handler was not called")
	}
}

func TestEventSourceListenDecodeError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "event: state\n")
		_, _ = io.WriteString(w, "data: {\n")
	}))
	defer server.Close()

	es := &EventSource{
		Client: &Client{
			Session:    &Session{EventSourceURL: server.URL},
			HTTPClient: server.Client(),
		},
		Handler: func(*StateChange) {},
	}
	if err := es.Listen(); err == nil {
		t.Fatal("expected decode error")
	}
}

func TestClientAuthAndHTTPErrorBranches(t *testing.T) {
	basic := (&Client{}).WithBasicAuth("user", "pass")
	bearer := (&Client{}).WithAccessToken("token")

	authHeaders := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		authHeaders <- r.Header.Get("Authorization")
	}))
	defer server.Close()

	if _, err := basic.HTTPClient.Get(server.URL); err != nil {
		t.Fatalf("basic GET: %v", err)
	}
	if got := <-authHeaders; got != "Basic dXNlcjpwYXNz" {
		t.Fatalf("basic Authorization = %q", got)
	}

	if _, err := bearer.HTTPClient.Get(server.URL); err != nil {
		t.Fatalf("bearer GET: %v", err)
	}
	if got := <-authHeaders; got != "Bearer token" {
		t.Fatalf("bearer Authorization = %q", got)
	}

	resp := &http.Response{
		StatusCode: http.StatusInternalServerError,
		Status:     "500 Internal Server Error",
		Header:     http.Header{"Content-Type": []string{"text/plain"}},
		Body:       io.NopCloser(strings.NewReader("server error")),
	}
	if got := decodeHTTPError(resp).Error(); got != "HTTP 500 500 Internal Server Error" {
		t.Fatalf("decodeHTTPError = %q", got)
	}
}

func TestRootCapabilityAndPushHelpers(t *testing.T) {
	wsCap := (&WebSocketCapability{}).New()
	if _, ok := wsCap.(*WebSocketCapability); !ok {
		t.Fatalf("WebSocketCapability.New() = %T, want *WebSocketCapability", wsCap)
	}
	vapidCap := (&VAPIDCapability{}).New()
	if _, ok := vapidCap.(*VAPIDCapability); !ok {
		t.Fatalf("VAPIDCapability.New() = %T, want *VAPIDCapability", vapidCap)
	}

	get := &PushSubscriptionGet{}
	if get.Name() != "PushSubscription/get" || !containsURIForTest(get.Requires(), CoreURI) {
		t.Fatalf("PushSubscriptionGet name/requires = %q/%v", get.Name(), get.Requires())
	}
	if (&PushSubscriptionGetResponse{}).Name() != "PushSubscription/get" {
		t.Fatalf("PushSubscriptionGetResponse name mismatch")
	}

	set := &PushSubscriptionSet{}
	if set.Name() != "PushSubscription/set" || !containsURIForTest(set.Requires(), CoreURI) {
		t.Fatalf("PushSubscriptionSet name/requires = %q/%v", set.Name(), set.Requires())
	}
	if (&PushSubscriptionSetResponse{}).Name() != "PushSubscription/set" {
		t.Fatalf("PushSubscriptionSetResponse name mismatch")
	}

	RegisterPush()
	if _, ok := methodRegistry["PushSubscription/get"]; !ok {
		t.Fatalf("PushSubscription/get was not registered")
	}
	if _, ok := methodRegistry["PushSubscription/set"]; !ok {
		t.Fatalf("PushSubscription/set was not registered")
	}

	account := &Account{
		Capabilities: map[URI]Capability{
			CoreURI: &CoreCapability{MaxCallsInRequest: 10},
		},
	}
	core := GetAccountCapability[*CoreCapability](account, CoreURI)
	if core == nil || core.MaxCallsInRequest != 10 {
		t.Fatalf("GetAccountCapability = %#v", core)
	}
	if missing := GetAccountCapability[*CoreCapability](nil, CoreURI); missing != nil {
		t.Fatalf("nil account capability = %#v, want nil", missing)
	}
}

type websocketTestMethod struct{}

func (m *websocketTestMethod) Name() string    { return "Test/get" }
func (m *websocketTestMethod) Requires() []URI { return []URI{CoreURI} }

type websocketTestResponse struct {
	State string `json:"state"`
}

func (r *websocketTestResponse) Name() string { return "Test/get" }

func websocketTestSession(url string) *Session {
	return &Session{
		Capabilities: map[URI]Capability{
			WebSocketURI: &WebSocketCapability{URL: url, SupportsPush: true},
		},
	}
}

func webSocketURL(httpURL string) string {
	return "ws" + strings.TrimPrefix(httpURL, "http")
}

func containsURIForTest(uris []URI, want URI) bool {
	return slices.Contains(uris, want)
}
