package jmap

import (
	"encoding/json"
	"testing"
)

func TestRequestInvoke(t *testing.T) {
	req := &Request{}
	callID := req.Invoke(&testMethod{})

	if callID != "0" {
		t.Errorf("first callID = %q, want %q", callID, "0")
	}
	if len(req.Calls) != 1 {
		t.Fatalf("Calls len = %d, want 1", len(req.Calls))
	}
	if req.Calls[0].Name != "Test/method" {
		t.Errorf("Calls[0].Name = %q, want %q", req.Calls[0].Name, "Test/method")
	}

	// Second invoke
	callID2 := req.Invoke(&testMethod{})
	if callID2 != "1" {
		t.Errorf("second callID = %q, want %q", callID2, "1")
	}
}

func TestRequestInvokeGeneric(t *testing.T) {
	req := &Request{}
	callID := Invoke[*testMethod, *testMethodResponse](req, &testMethod{})
	if callID != "0" {
		t.Errorf("callID = %q, want %q", callID, "0")
	}
}

func TestRequestMarshalJSON(t *testing.T) {
	req := &Request{}
	req.Invoke(&echoMethod{Hello: "world"})

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	// Parse to verify structure
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	// Verify methodCalls is present
	if _, ok := raw["methodCalls"]; !ok {
		t.Error("missing methodCalls field")
	}

	// Verify using is present
	if _, ok := raw["using"]; !ok {
		t.Error("missing using field")
	}
}

func TestRequestURIMerging(t *testing.T) {
	req := &Request{}
	req.Invoke(&testMethod{})
	req.Invoke(&testMethod{}) // Same method again

	// Should deduplicate URIs
	uriCount := make(map[URI]int)
	for _, u := range req.Using {
		uriCount[u]++
	}
	for uri, count := range uriCount {
		if count > 1 {
			t.Errorf("URI %q appears %d times, should be deduplicated", uri, count)
		}
	}
}

// echoMethod is a test helper mimicking Core/echo.
type echoMethod struct {
	Hello string `json:"hello"`
}

func (e *echoMethod) Name() string    { return "Core/echo" }
func (e *echoMethod) Requires() []URI { return []URI{CoreURI} }

// testMethod is a test helper.
type testMethod struct{}

func (m *testMethod) Name() string    { return "Test/method" }
func (m *testMethod) Requires() []URI { return []URI{URI("urn:test")} }
