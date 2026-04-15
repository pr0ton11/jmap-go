package jmap

import "fmt"

// RequestError occurs when there is an error with the HTTP request itself,
// before any method processing occurs.
type RequestError struct {
	// Type is the error type URI, e.g. "urn:ietf:params:jmap:error:limit".
	Type string `json:"type"`

	// Status is the HTTP status code of the response.
	Status int `json:"status"`

	// Detail is a human-readable description of the error.
	Detail string `json:"detail"`

	// Limit is present when Type is "urn:ietf:params:jmap:error:limit",
	// containing the name of the exceeded limit.
	Limit *string `json:"limit,omitempty"`
}

// Error implements the error interface.
func (e *RequestError) Error() string {
	if e.Limit != nil {
		return fmt.Sprintf("%s: %s", e.Detail, *e.Limit)
	}
	return e.Detail
}

// MethodError is returned as an Invocation response when method processing
// fails. It replaces the normal method response in the response array.
type MethodError struct {
	// Type is the error type, e.g. "invalidArguments", "serverFail".
	Type string `json:"type"`

	// Description provides additional detail about the error.
	Description *string `json:"description,omitempty"`
}

// Name implements MethodResponse so MethodError can appear in response arrays.
func (m *MethodError) Name() string { return "error" }

// Error implements the error interface.
func (m *MethodError) Error() string {
	if m.Description != nil {
		return fmt.Sprintf("%s: %s", m.Type, *m.Description)
	}
	return m.Type
}

// newMethodError creates a new MethodError for the method registry.
func newMethodError() MethodResponse { return &MethodError{} }

// SetError is returned in /set responses for individual record failures.
type SetError struct {
	// Type is the error type, e.g. "invalidProperties", "notFound".
	Type string `json:"type"`

	// Description provides a debugging explanation of the problem.
	Description *string `json:"description,omitempty"`

	// Properties lists the invalid properties (for "invalidProperties" errors).
	Properties *[]string `json:"properties,omitempty"`
}

// Error implements the error interface.
func (e *SetError) Error() string {
	if e.Description != nil {
		return fmt.Sprintf("%s: %s", e.Type, *e.Description)
	}
	return e.Type
}
