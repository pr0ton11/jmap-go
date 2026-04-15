package jmap

import (
	"strings"
	"testing"
)

func TestRequestErrorError(t *testing.T) {
	tests := []struct {
		name string
		err  RequestError
		want string
	}{
		{
			"with limit",
			RequestError{Detail: "too many", Limit: new("maxCallsInRequest")},
			"too many: maxCallsInRequest",
		},
		{
			"without limit",
			RequestError{Detail: "bad request"},
			"bad request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMethodErrorError(t *testing.T) {
	tests := []struct {
		name string
		err  MethodError
		want string
	}{
		{
			"with description",
			MethodError{Type: "invalidArguments", Description: new("bad param")},
			"invalidArguments: bad param",
		},
		{
			"without description",
			MethodError{Type: "serverFail"},
			"serverFail",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMethodErrorName(t *testing.T) {
	me := &MethodError{Type: "serverFail"}
	if me.Name() != "error" {
		t.Errorf("Name() = %q, want %q", me.Name(), "error")
	}
}

func TestSetErrorError(t *testing.T) {
	tests := []struct {
		name string
		err  SetError
		want string
	}{
		{
			"with description",
			SetError{Type: "invalidProperties", Description: new("bad prop")},
			"invalidProperties: bad prop",
		},
		{
			"without description",
			SetError{Type: "notFound"},
			"notFound",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestErrorInterfaces(_ *testing.T) {
	// Verify all error types implement the error interface
	var _ error = &RequestError{}
	var _ error = &MethodError{}
	var _ error = &SetError{}

	// Verify MethodError implements MethodResponse
	var _ MethodResponse = &MethodError{}
}

func TestMethodErrorRegistered(t *testing.T) {
	// The "error" method should be registered by init()
	factory, ok := methodRegistry["error"]
	if !ok {
		t.Fatal("error method not registered")
	}
	resp := factory()
	if _, ok := resp.(*MethodError); !ok {
		t.Errorf("factory returned %T, want *MethodError", resp)
	}
}

func TestSetErrorWithProperties(t *testing.T) {
	props := []string{"name", "email"}
	se := SetError{
		Type:       "invalidProperties",
		Properties: &props,
	}
	if se.Properties == nil {
		t.Fatal("Properties is nil")
	}
	if len(*se.Properties) != 2 {
		t.Errorf("Properties len = %d, want 2", len(*se.Properties))
	}
	if !strings.Contains(se.Error(), "invalidProperties") {
		t.Errorf("Error() should contain type")
	}
}
