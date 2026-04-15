package jmap

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientAuthenticate(t *testing.T) {
	RegisterCore()
	defer func() {
		delete(capabilityRegistry, CoreURI)
	}()

	sessionData := `{
		"capabilities": {
			"urn:ietf:params:jmap:core": {
				"maxSizeUpload": 50000000,
				"maxConcurrentUpload": 8,
				"maxSizeRequest": 10000000,
				"maxConcurrentRequests": 8,
				"maxCallsInRequest": 32,
				"maxObjectsInGet": 256,
				"maxObjectsInSet": 128,
				"collationAlgorithms": []
			}
		},
		"accounts": {},
		"primaryAccounts": {},
		"username": "user@example.com",
		"apiUrl": "https://example.com/api/",
		"downloadUrl": "https://example.com/download/{accountId}/{blobId}/{name}",
		"uploadUrl": "https://example.com/upload/{accountId}/",
		"eventSourceUrl": "https://example.com/eventsource/",
		"state": "s1"
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(sessionData))
	}))
	defer server.Close()

	c := &Client{
		SessionEndpoint: server.URL,
		HTTPClient:      server.Client(),
	}

	if err := c.Authenticate(); err != nil {
		t.Fatalf("Authenticate error: %v", err)
	}

	if c.Session == nil {
		t.Fatal("Session is nil after Authenticate")
	}
	if c.Session.Username != "user@example.com" {
		t.Errorf("Username = %q", c.Session.Username)
	}
}

func TestClientAuthenticateNoEndpoint(t *testing.T) {
	c := &Client{}
	if err := c.Authenticate(); err == nil {
		t.Error("expected error for empty session endpoint")
	}
}

func TestClientDo(t *testing.T) {
	RegisterCore()
	RegisterMethod("Test/get", func() MethodResponse {
		return &clientTestResponse{}
	})
	defer func() {
		delete(capabilityRegistry, CoreURI)
		delete(methodRegistry, "Test/get")
	}()

	respData := `{
		"methodResponses": [["Test/get", {"state": "s2"}, "0"]],
		"sessionState": "ss1"
	}`

	apiCalled := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "POST" {
			apiCalled = true
			// Verify request body
			body, _ := io.ReadAll(r.Body)
			var req map[string]json.RawMessage
			_ = json.Unmarshal(body, &req)
			_, _ = w.Write([]byte(respData))
		}
	}))
	defer server.Close()

	c := &Client{
		HTTPClient: server.Client(),
		Session: &Session{
			APIURL: server.URL,
			RawCapabilities: map[URI]json.RawMessage{
				CoreURI: json.RawMessage(`{}`),
			},
		},
	}

	req := &Request{}
	req.Invoke(&clientTestMethod{})

	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("Do error: %v", err)
	}

	if !apiCalled {
		t.Error("API endpoint was not called")
	}
	if len(resp.Responses) != 1 {
		t.Fatalf("Responses len = %d, want 1", len(resp.Responses))
	}
	if resp.SessionState != "ss1" {
		t.Errorf("SessionState = %q", resp.SessionState)
	}

	result, err := GetInvocation[*clientTestResponse](resp, 0)
	if err != nil {
		t.Fatalf("GetInvocation error: %v", err)
	}
	if result.State != "s2" {
		t.Errorf("State = %q, want %q", result.State, "s2")
	}
}

func TestClientDoMissingCapability(t *testing.T) {
	c := &Client{
		Session: &Session{
			APIURL: "https://example.com/api/",
			RawCapabilities: map[URI]json.RawMessage{
				CoreURI: json.RawMessage(`{}`),
			},
		},
	}

	req := &Request{
		Using: []URI{URI("urn:missing:capability")},
	}

	_, err := c.Do(req)
	if err == nil {
		t.Error("expected error for missing capability")
	}
	if !strings.Contains(err.Error(), "does not support") {
		t.Errorf("error = %q, want containing 'does not support'", err.Error())
	}
}

func TestClientUpload(t *testing.T) {
	uploadResp := `{"accountId":"acc1","blobId":"blob1","type":"text/plain","size":11}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Upload method = %q, want POST", r.Method)
		}
		body, _ := io.ReadAll(r.Body)
		if string(body) != "hello world" {
			t.Errorf("Upload body = %q", string(body))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(uploadResp))
	}))
	defer server.Close()

	c := &Client{
		HTTPClient: server.Client(),
		Session: &Session{
			UploadURL: server.URL + "/{accountId}/",
		},
	}

	resp, err := c.Upload(ID("acc1"), strings.NewReader("hello world"))
	if err != nil {
		t.Fatalf("Upload error: %v", err)
	}
	if resp.BlobID != "blob1" {
		t.Errorf("BlobID = %q", resp.BlobID)
	}
	if resp.Size != 11 {
		t.Errorf("Size = %d", resp.Size)
	}
}

func TestClientDownload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("binary data"))
	}))
	defer server.Close()

	c := &Client{
		HTTPClient: server.Client(),
		Session: &Session{
			DownloadURL: server.URL + "/{accountId}/{blobId}/{name}?accept={type}",
		},
	}

	body, err := c.Download(ID("acc1"), ID("blob1"))
	if err != nil {
		t.Fatalf("Download error: %v", err)
	}
	defer func() { _ = body.Close() }()

	data, err := io.ReadAll(body)
	if err != nil {
		t.Fatalf("ReadAll error: %v", err)
	}
	if string(data) != "binary data" {
		t.Errorf("body = %q", string(data))
	}
}

func TestClientHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"type":"urn:ietf:params:jmap:error:limit","status":400,"detail":"too big","limit":"maxSizeRequest"}`))
	}))
	defer server.Close()

	c := &Client{
		SessionEndpoint: server.URL,
		HTTPClient:      server.Client(),
	}

	err := c.Authenticate()
	if err == nil {
		t.Fatal("expected error")
	}

	var reqErr *RequestError
	if !errors.As(err, &reqErr) {
		t.Fatal("expected *RequestError")
	}
	if reqErr.Type != "urn:ietf:params:jmap:error:limit" {
		t.Errorf("Type = %q", reqErr.Type)
	}
	if reqErr.Limit == nil || *reqErr.Limit != "maxSizeRequest" {
		t.Errorf("Limit = %v", reqErr.Limit)
	}
}

type clientTestMethod struct{}

func (m *clientTestMethod) Name() string    { return "Test/get" }
func (m *clientTestMethod) Requires() []URI { return []URI{CoreURI} }

type clientTestResponse struct {
	State string `json:"state"`
}

func (r *clientTestResponse) Name() string { return "Test/get" }
