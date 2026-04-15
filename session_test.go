package jmap

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestSessionUnmarshalJSON(t *testing.T) {
	RegisterCore()
	defer func() {
		delete(capabilityRegistry, CoreURI)
	}()

	sessionJSON := `{
		"capabilities": {
			"urn:ietf:params:jmap:core": {
				"maxSizeUpload": 50000000,
				"maxConcurrentUpload": 8,
				"maxSizeRequest": 10000000,
				"maxConcurrentRequests": 8,
				"maxCallsInRequest": 32,
				"maxObjectsInGet": 256,
				"maxObjectsInSet": 128,
				"collationAlgorithms": ["i;ascii-numeric", "i;ascii-casemap"]
			}
		},
		"accounts": {
			"acc1": {
				"name": "test@example.com",
				"isPersonal": true,
				"isReadOnly": false,
				"accountCapabilities": {
					"urn:ietf:params:jmap:core": {}
				}
			}
		},
		"primaryAccounts": {
			"urn:ietf:params:jmap:core": "acc1"
		},
		"username": "test@example.com",
		"apiUrl": "https://jmap.example.com/api/",
		"downloadUrl": "https://jmap.example.com/download/{accountId}/{blobId}/{name}?accept={type}",
		"uploadUrl": "https://jmap.example.com/upload/{accountId}/",
		"eventSourceUrl": "https://jmap.example.com/eventsource/?types={types}&closeafter={closeafter}&ping={ping}",
		"state": "abc123"
	}`

	var s Session
	if err := json.Unmarshal([]byte(sessionJSON), &s); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if s.Username != "test@example.com" {
		t.Errorf("Username = %q", s.Username)
	}
	if s.APIURL != "https://jmap.example.com/api/" {
		t.Errorf("APIURL = %q", s.APIURL)
	}
	if s.State != "abc123" {
		t.Errorf("State = %q", s.State)
	}

	// Check capabilities were resolved
	if len(s.Capabilities) == 0 {
		t.Fatal("Capabilities is empty")
	}

	core := GetCapability[*CoreCapability](&s, CoreURI)
	if core == nil {
		t.Fatal("CoreCapability not found")
	}
	if core.MaxSizeUpload != 50000000 {
		t.Errorf("MaxSizeUpload = %d, want 50000000", core.MaxSizeUpload)
	}
	if core.MaxCallsInRequest != 32 {
		t.Errorf("MaxCallsInRequest = %d, want 32", core.MaxCallsInRequest)
	}
	if len(core.CollationAlgorithms) != 2 {
		t.Errorf("CollationAlgorithms len = %d, want 2", len(core.CollationAlgorithms))
	}

	// Check accounts
	acc, ok := s.Accounts[ID("acc1")]
	if !ok {
		t.Fatal("Account acc1 not found")
	}
	if acc.Name != "test@example.com" {
		t.Errorf("Account.Name = %q", acc.Name)
	}
	if !acc.IsPersonal {
		t.Error("Account.IsPersonal should be true")
	}

	// Check primary accounts
	if s.PrimaryAccounts[CoreURI] != ID("acc1") {
		t.Errorf("PrimaryAccounts[Core] = %q", s.PrimaryAccounts[CoreURI])
	}
}

func TestGetCapabilityNil(t *testing.T) {
	// Test with nil session
	result := GetCapability[*CoreCapability](nil, CoreURI)
	if result != nil {
		t.Error("expected nil for nil session")
	}

	// Test with empty capabilities
	s := &Session{}
	result = GetCapability[*CoreCapability](s, CoreURI)
	if result != nil {
		t.Error("expected nil for empty capabilities")
	}
}

func TestGetInvocation(t *testing.T) {
	RegisterMethod("Test/get", func() MethodResponse {
		return &testGetResponse{}
	})
	defer func() {
		delete(methodRegistry, "Test/get")
	}()

	resp := &Response{
		Responses: []*Invocation{
			{Name: "Test/get", Args: &testGetResponse{State: "s1"}, CallID: "0"},
		},
	}

	result, err := GetInvocation[*testGetResponse](resp, 0)
	if err != nil {
		t.Fatalf("GetInvocation error: %v", err)
	}
	if result.State != "s1" {
		t.Errorf("State = %q, want %q", result.State, "s1")
	}
}

func TestGetInvocationOutOfRange(t *testing.T) {
	resp := &Response{}
	_, err := GetInvocation[*testGetResponse](resp, 0)
	if err == nil {
		t.Error("expected error for out of range index")
	}
}

func TestGetInvocationMethodError(t *testing.T) {
	resp := &Response{
		Responses: []*Invocation{
			{Name: "error", Args: &MethodError{Type: "serverFail"}, CallID: "0"},
		},
	}

	_, err := GetInvocation[*testGetResponse](resp, 0)
	if err == nil {
		t.Fatal("expected error for MethodError response")
	}
	var me *MethodError
	if !errors.As(err, &me) {
		t.Fatal("expected *MethodError")
	}
	if me.Type != "serverFail" {
		t.Errorf("error type = %q, want %q", me.Type, "serverFail")
	}
}

type testGetResponse struct {
	State string `json:"state"`
}

func (r *testGetResponse) Name() string { return "Test/get" }
