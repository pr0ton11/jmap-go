package jmap

import (
	"encoding/json"
	"testing"
)

func TestInvocationMarshalJSON(t *testing.T) {
	type echoArgs struct {
		Hello string `json:"hello"`
	}

	inv := &Invocation{
		Name:   "Core/echo",
		Args:   &echoArgs{Hello: "world"},
		CallID: "0",
	}

	data, err := json.Marshal(inv)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	expected := `["Core/echo",{"hello":"world"},"0"]`
	if string(data) != expected {
		t.Errorf("Marshal = %s, want %s", data, expected)
	}
}

func TestInvocationUnmarshalJSON(t *testing.T) {
	// Register a test method
	RegisterMethod("Test/method", func() MethodResponse {
		return &testMethodResponse{}
	})
	defer func() {
		delete(methodRegistry, "Test/method")
	}()

	data := `["Test/method",{"value":"hello"},"call1"]`
	var inv Invocation
	if err := json.Unmarshal([]byte(data), &inv); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if inv.Name != "Test/method" {
		t.Errorf("Name = %q, want %q", inv.Name, "Test/method")
	}
	if inv.CallID != "call1" {
		t.Errorf("CallID = %q, want %q", inv.CallID, "call1")
	}

	resp, ok := inv.Args.(*testMethodResponse)
	if !ok {
		t.Fatalf("Args type = %T, want *testMethodResponse", inv.Args)
	}
	if resp.Value != "hello" {
		t.Errorf("Args.Value = %q, want %q", resp.Value, "hello")
	}
}

func TestInvocationUnmarshalUnregistered(t *testing.T) {
	data := `["Unknown/method",{},"0"]`
	var inv Invocation
	err := json.Unmarshal([]byte(data), &inv)
	if err == nil {
		t.Fatal("expected error for unregistered method")
	}
}

func TestInvocationUnmarshalInvalidTuple(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{"too few elements", `["Core/echo","0"]`},
		{"too many elements", `["Core/echo",{},"0","extra"]`},
		{"not an array", `{"name":"Core/echo"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var inv Invocation
			if err := json.Unmarshal([]byte(tt.data), &inv); err == nil {
				t.Error("expected error")
			}
		})
	}
}

func TestInvocationUnmarshalError(t *testing.T) {
	// "error" is registered by init()
	data := `["error",{"type":"serverFail","description":"something broke"},"0"]`
	var inv Invocation
	if err := json.Unmarshal([]byte(data), &inv); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	me, ok := inv.Args.(*MethodError)
	if !ok {
		t.Fatalf("Args type = %T, want *MethodError", inv.Args)
	}
	if me.Type != "serverFail" {
		t.Errorf("Type = %q, want %q", me.Type, "serverFail")
	}
	if me.Description == nil || *me.Description != "something broke" {
		t.Errorf("Description unexpected: %v", me.Description)
	}
}

// testMethodResponse is a helper for testing.
type testMethodResponse struct {
	Value string `json:"value"`
}

func (r *testMethodResponse) Name() string { return "Test/method" }
